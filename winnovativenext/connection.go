package winnovativenext

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Version is the version of this client library, sent in the User-Agent header.
const Version = "21.1.0"

// ClientApiVersion is the API version this client library implements.
const ClientApiVersion = 2

// DefaultEndpoint is the endpoint a self-hosted Winnovative.Pdf.Next service answers on by default.
const DefaultEndpoint = "http://127.0.0.1:8460"

const userAgent = "winnovative-next-client-go/" + Version

// ServiceInfo holds the versions and license mode a service reports.
type ServiceInfo struct {
	// ServiceVersion is the version of the service itself.
	ServiceVersion string
	// ApiVersion is the newest API version the service serves.
	ApiVersion int
	// MinApiVersion is the oldest API version the service still serves.
	MinApiVersion int
	// EngineVersion is the version of the Winnovative.Pdf.Next engine the service runs.
	EngineVersion string
	// LicenseMode is licensed, or demo when the service runs without a license key.
	LicenseMode string
}

// ServiceConnection holds the endpoint, key and timeout every converter and builder uses.
type ServiceConnection struct {
	// Endpoint is the base URL of the service.
	Endpoint string
	// ApiKey is the API key sent as Authorization: Bearer on every request; empty sends none.
	ApiKey string
	// TimeoutSeconds is the timeout of one request, in seconds; large documents can take
	// minutes. 0 means no timeout.
	TimeoutSeconds int
	// RetryOnBusy resends a request answered 503 service_busy or 429 rate_limited, honoring
	// Retry-After or backing off 1, 2, 4 seconds. Off by default.
	RetryOnBusy bool
	// MaxRetries is the number of attempts made after the first answer when RetryOnBusy is on.
	MaxRetries int
	// ValidateOnFirstUse checks the version of the service before the first request, so an incompatible API
	// version fails before a large body is uploaded. On by default.
	ValidateOnFirstUse bool
	// HTTPClient is the client used for the requests; one is created when nil. A client
	// supplied by the application is used as given: the headers and the timeout are per request.
	HTTPClient *http.Client

	validateMutex sync.Mutex
	validated     bool
}

// NewServiceConnection creates a connection to the service at the endpoint, with the API key
// sent on every request; an empty endpoint means DefaultEndpoint, an empty key sends none.
func NewServiceConnection(endpoint, apiKey string) *ServiceConnection {
	if strings.TrimSpace(endpoint) == "" {
		endpoint = DefaultEndpoint
	}
	return &ServiceConnection{
		Endpoint:           strings.TrimRight(endpoint, "/"),
		ApiKey:             apiKey,
		TimeoutSeconds:     300,
		MaxRetries:         3,
		ValidateOnFirstUse: true,
	}
}

var (
	defaultMutex      sync.Mutex
	defaultConnection *ServiceConnection
)

// DefaultConnection returns the connection every converter and builder created without one uses;
// preset to DefaultEndpoint without a key.
func DefaultConnection() *ServiceConnection {
	defaultMutex.Lock()
	defer defaultMutex.Unlock()
	if defaultConnection == nil {
		defaultConnection = NewServiceConnection(DefaultEndpoint, "")
	}
	return defaultConnection
}

// SetDefaultConnection sets the process-wide connection; call it once at application start.
func SetDefaultConnection(connection *ServiceConnection) *ServiceConnection {
	defaultMutex.Lock()
	defer defaultMutex.Unlock()
	if connection != nil {
		defaultConnection = connection
	}
	return defaultConnection
}

func resolveConnection(connection *ServiceConnection) *ServiceConnection {
	if connection != nil {
		return connection
	}
	return DefaultConnection()
}

// ApiVersion returns the API version this client speaks.
func (c *ServiceConnection) ApiVersion() int {
	return ClientApiVersion
}

// GetServiceInfo asks the service for its versions and license mode. It returns
// ErrVersionMismatch when the service cannot serve the API version of this client.
func (c *ServiceConnection) GetServiceInfo() (*ServiceInfo, error) {
	return c.GetServiceInfoContext(context.Background())
}

// GetServiceInfoContext is GetServiceInfo with a context.
func (c *ServiceConnection) GetServiceInfoContext(ctx context.Context) (*ServiceInfo, error) {
	tree, err := c.getJSON(ctx, "version")
	if err != nil {
		return nil, err
	}
	info := &ServiceInfo{
		ServiceVersion: jsonText(tree, "serviceVersion", ""),
		ApiVersion:     jsonInt(tree, "apiVersion", 0),
		MinApiVersion:  jsonInt(tree, "minApiVersion", 0),
		EngineVersion:  jsonText(tree, "engineVersion", ""),
		LicenseMode:    jsonText(tree, "licenseMode", ""),
	}
	if ClientApiVersion < info.MinApiVersion || ClientApiVersion > info.ApiVersion {
		return nil, newServiceError("api_version_mismatch", 426,
			fmt.Sprintf("This client speaks API version %d; the service serves %d to %d.",
				ClientApiVersion, info.MinApiVersion, info.ApiVersion), "")
	}
	return info, nil
}

type response struct {
	Status int
	Header http.Header
	Body   []byte
}

func (c *ServiceConnection) getJSON(ctx context.Context, path string) (any, error) {
	r, err := c.send(ctx, path, nil, "application/json")
	if err != nil {
		return nil, err
	}
	return parseJSON(r.Body)
}

func (c *ServiceConnection) postJSON(ctx context.Context, path string, body any, resources *resourceBag) (any, error) {
	r, err := c.post(ctx, path, body, resources, "application/json")
	if err != nil {
		return nil, err
	}
	return parseJSON(r.Body)
}

func (c *ServiceConnection) post(ctx context.Context, path string, body any, resources *resourceBag, accept string) (*response, error) {
	text, err := encode(body, resources)
	if err != nil {
		return nil, err
	}
	return c.send(ctx, path, []byte(text), accept)
}

func (c *ServiceConnection) send(ctx context.Context, path string, body []byte, accept string) (*response, error) {
	if body != nil && c.ValidateOnFirstUse {
		if err := c.validate(ctx); err != nil {
			return nil, err
		}
	}
	attempt := 0
	for {
		r, err := c.once(ctx, path, body, accept)
		if err != nil {
			return nil, err
		}
		if r.Status < 400 {
			return r, nil
		}
		failure := serviceError(r)
		if c.RetryOnBusy && isTransient(failure) && attempt < c.MaxRetries {
			if err := sleep(ctx, retryAfter(r.Header, attempt)); err != nil {
				return nil, err
			}
			attempt++
			continue
		}
		return nil, failure
	}
}

func (c *ServiceConnection) validate(ctx context.Context) error {
	c.validateMutex.Lock()
	defer c.validateMutex.Unlock()
	if c.validated {
		return nil
	}
	if _, err := c.GetServiceInfoContext(ctx); err != nil {
		return err
	}
	c.validated = true
	return nil
}

func (c *ServiceConnection) once(ctx context.Context, path string, body []byte, accept string) (*response, error) {
	if c.TimeoutSeconds > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Duration(c.TimeoutSeconds)*time.Second)
		defer cancel()
	}
	method := http.MethodGet
	var reader io.Reader
	if body != nil {
		method = http.MethodPost
		reader = bytes.NewReader(body)
	}
	request, err := http.NewRequestWithContext(ctx, method, c.Endpoint+"/"+strings.TrimLeft(path, "/"), reader)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", userAgent)
	request.Header.Set("X-Winnovative-Api-Version", strconv.Itoa(ClientApiVersion))
	request.Header.Set("Accept", accept+", application/json")
	if c.ApiKey != "" {
		request.Header.Set("Authorization", "Bearer "+c.ApiKey)
	}
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	client := c.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}
	answer, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	defer answer.Body.Close()
	payload, err := io.ReadAll(answer.Body)
	if err != nil {
		return nil, err
	}
	return &response{Status: answer.StatusCode, Header: answer.Header, Body: payload}, nil
}

func sleep(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func isTransient(failure error) bool {
	var service *ServiceError
	return errors.As(failure, &service) && (service.Code == "service_busy" || service.Code == "rate_limited")
}

func retryAfter(header http.Header, attempt int) time.Duration {
	if value := header.Get("Retry-After"); value != "" {
		if seconds, err := strconv.ParseFloat(value, 64); err == nil && seconds >= 0 {
			return time.Duration(seconds * float64(time.Second))
		}
	}
	return time.Duration(1<<uint(attempt)) * time.Second
}

func serviceError(r *response) error {
	code := "http_" + strconv.Itoa(r.Status)
	detail := ""
	requestID := r.Header.Get("X-Winnovative-Request-Id")
	if tree, err := parseJSON(r.Body); err == nil {
		code = jsonText(tree, "error", code)
		detail = jsonText(tree, "detail", "")
		requestID = jsonText(tree, "requestId", requestID)
	}
	return newServiceError(code, r.Status, detail, requestID)
}
