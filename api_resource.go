package yovo

import (
	"net/http"
	"time"
)

// APIResponse is the raw HTTP response attached to decoded resources.
type APIResponse struct {
	StatusCode int
	Header     http.Header
	RequestID  string
	RawBody    []byte
}

// APIResource is embedded in every response type.
type APIResource struct {
	LastResponse *APIResponse `json:"-"`
}

func (r *APIResource) setLastResponse(resp *APIResponse) {
	if r != nil {
		r.LastResponse = resp
	}
}

// UnixTime is unix seconds on the wire.
type UnixTime int64

// Time converts to time.Time in UTC.
func (t UnixTime) Time() time.Time {
	if t == 0 {
		return time.Time{}
	}
	return time.Unix(int64(t), 0).UTC()
}
