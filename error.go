package yovo

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

// Stable API error codes.
const (
	ErrorCodeInvalidRequest         = "invalid_request"
	ErrorCodeInvalidVersion         = "invalid_version"
	ErrorCodeAuthenticationRequired = "authentication_required"
	ErrorCodeForbidden              = "forbidden"
	ErrorCodeNotFound               = "not_found"
	ErrorCodeIdempotencyConflict    = "idempotency_conflict"
	ErrorCodeIdempotencyInProgress  = "idempotency_in_progress"
	ErrorCodeConflict               = "conflict"
	ErrorCodeRateLimited            = "rate_limited"
	ErrorCodeInternalError          = "internal_error"
	ErrorCodeUnavailable            = "unavailable"
)

// Error is a non-2xx /v1 response.
type Error struct {
	HTTPStatusCode int             `json:"status"`
	Code           string          `json:"code"`
	Message        string          `json:"message"`
	Param          string          `json:"param,omitempty"`
	RetryAfter     int             `json:"retry_after,omitempty"`
	Details        json.RawMessage `json:"details,omitempty"`
	RequestID      string          `json:"-"`
	RawBody        []byte          `json:"-"`
}

func (e *Error) Error() string {
	if e == nil {
		return "<nil>"
	}
	id := ""
	if e.RequestID != "" {
		id = " request_id=" + e.RequestID
	}
	param := ""
	if e.Param != "" {
		param = " param=" + e.Param
	}
	return fmt.Sprintf("yovo: %s (%d)%s%s: %s", e.Code, e.HTTPStatusCode, param, id, e.Message)
}

// SignatureVerificationError is returned when a webhook signature check fails.
type SignatureVerificationError struct {
	Message string
}

func (e *SignatureVerificationError) Error() string {
	if e == nil {
		return "<nil>"
	}
	return "yovo: " + e.Message
}

// IsNotFound reports whether err is an API not_found error.
func IsNotFound(err error) bool {
	var apiErr *Error
	return errors.As(err, &apiErr) && apiErr.Code == ErrorCodeNotFound
}

// IsRateLimited reports whether err is a rate_limited error.
func IsRateLimited(err error) bool {
	var apiErr *Error
	return errors.As(err, &apiErr) && apiErr.Code == ErrorCodeRateLimited
}

func errorFromResponse(status int, body []byte, requestID string) *Error {
	apiErr := &Error{
		HTTPStatusCode: status,
		Code:           "unknown",
		Message:        http.StatusText(status),
		RequestID:      requestID,
		RawBody:        append([]byte(nil), body...),
	}
	if len(body) == 0 {
		return apiErr
	}

	var envelope struct {
		Object     string          `json:"object"`
		Status     int             `json:"status"`
		Code       string          `json:"code"`
		Message    string          `json:"message"`
		Param      string          `json:"param"`
		RetryAfter int             `json:"retry_after"`
		Details    json.RawMessage `json:"details"`
		Error      *struct {
			Code       string `json:"code"`
			Message    string `json:"message"`
			Param      string `json:"param"`
			RetryAfter int    `json:"retry_after"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		apiErr.Message = fmt.Sprintf("non-JSON error body (%d)", status)
		return apiErr
	}

	if envelope.Code != "" {
		apiErr.Code = envelope.Code
	}
	if envelope.Message != "" {
		apiErr.Message = envelope.Message
	}
	if envelope.Param != "" {
		apiErr.Param = envelope.Param
	}
	if envelope.RetryAfter > 0 {
		apiErr.RetryAfter = envelope.RetryAfter
	}
	if len(envelope.Details) > 0 {
		apiErr.Details = envelope.Details
	}
	if envelope.Status > 0 {
		apiErr.HTTPStatusCode = envelope.Status
	}
	if envelope.Error != nil {
		if envelope.Error.Code != "" {
			apiErr.Code = envelope.Error.Code
		}
		if envelope.Error.Message != "" {
			apiErr.Message = envelope.Error.Message
		}
		if envelope.Error.Param != "" {
			apiErr.Param = envelope.Error.Param
		}
		if envelope.Error.RetryAfter > 0 {
			apiErr.RetryAfter = envelope.Error.RetryAfter
		}
	}
	return apiErr
}
