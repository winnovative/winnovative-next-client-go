package winnovativenext

import (
	"errors"
	"strings"
)

// The categories of service errors, one per error code of the service, for errors.Is.
var (
	// ErrAuth: the service refused the API key: missing, unknown or revoked (401).
	ErrAuth = errors.New("the service refused the API key")
	// ErrInvalidOptions: the request was malformed or an option value was invalid (400); the
	// detail names the field.
	ErrInvalidOptions = errors.New("the request or an option value is invalid")
	// ErrPayloadTooLarge: the request exceeded the service's size limit (413 payload_too_large).
	ErrPayloadTooLarge = errors.New("the request exceeds the size limit of the service")
	// ErrRenderTimeout: the page load or the rendering exceeded the service's time limit (422
	// render_timeout).
	ErrRenderTimeout = errors.New("the page load or the rendering exceeded the time limit")
	// ErrSourcePdf: the PDF given to an edit, merge or processing operation is not a valid PDF or
	// its password is wrong (422 source_pdf_invalid).
	ErrSourcePdf = errors.New("the source PDF is invalid or its password is wrong")
	// ErrConversion: the engine could not produce the document (500 conversion_failed); the
	// server log has the cause under the request id.
	ErrConversion = errors.New("the engine could not produce the document")
	// ErrServiceBusy: the service is saturated (503 service_busy) or the request rate was
	// exceeded (429 rate_limited); retry after the Retry-After delay, or set RetryOnBusy.
	ErrServiceBusy = errors.New("the service is busy")
	// ErrLicense: the service's own license key is rejected by the engine (503 license_invalid);
	// an operator problem, not a client one.
	ErrLicense = errors.New("the license key of the service is rejected")
	// ErrVersionMismatch: the service cannot serve the API version this client speaks (426
	// api_version_mismatch); update the client or the service.
	ErrVersionMismatch = errors.New("the service cannot serve the API version of this client")
)

// ServiceError is the error of a failed request: the service's stable code, the HTTP status,
// the detail and the request id. It wraps the sentinel of its category, so
// errors.Is(err, ErrServiceBusy) picks the category and errors.As(err, &serviceError) the details.
type ServiceError struct {
	// Code is the service's error code, for example invalid_request; http_<status> when the
	// service gave no error code.
	Code string
	// HTTPStatus is the HTTP status code of the failed response.
	HTTPStatus int
	// Detail is the human-readable detail the service attached to the error, when any.
	Detail string
	// RequestID is the request id the service assigned; quote it when asking about a failure,
	// it is the key to the server log.
	RequestID string
	kind      error
}

// Error returns the code, followed by the detail when there is one.
func (e *ServiceError) Error() string {
	if e.Detail == "" {
		return e.Code
	}
	return e.Code + ": " + e.Detail
}

// Unwrap returns the sentinel of the category, or nil for a code without one.
func (e *ServiceError) Unwrap() error {
	return e.kind
}

var errorKinds = map[string]error{
	"invalid_api_key":      ErrAuth,
	"unauthorized":         ErrAuth,
	"invalid_request":      ErrInvalidOptions,
	"invalid_options":      ErrInvalidOptions,
	"payload_too_large":    ErrPayloadTooLarge,
	"render_timeout":       ErrRenderTimeout,
	"source_pdf_invalid":   ErrSourcePdf,
	"conversion_failed":    ErrConversion,
	"service_busy":         ErrServiceBusy,
	"rate_limited":         ErrServiceBusy,
	"license_invalid":      ErrLicense,
	"api_version_mismatch": ErrVersionMismatch,
}

func newServiceError(code string, status int, detail string, requestID string) *ServiceError {
	return &ServiceError{Code: code, HTTPStatus: status, Detail: detail, RequestID: requestID, kind: errorKinds[strings.ToLower(code)]}
}
