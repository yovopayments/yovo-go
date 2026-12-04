package yovo

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"math/rand"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type apiRequest struct {
	method         string
	path           string
	query          url.Values
	body           []byte
	idempotencyKey string
	expectJSON     bool
}

func (c *Client) do(ctx context.Context, req apiRequest, v any) (*APIResponse, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if !strings.HasPrefix(req.path, "/") {
		req.path = "/" + req.path
	}

	u, err := url.Parse(c.baseURL + req.path)
	if err != nil {
		return nil, fmt.Errorf("yovo: invalid URL: %w", err)
	}
	if len(req.query) > 0 {
		u.RawQuery = req.query.Encode()
	}

	maxAttempts := c.maxNetworkRetries + 1
	var lastErr error

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		httpReq, err := http.NewRequestWithContext(ctx, req.method, u.String(), bytesBody(req.body))
		if err != nil {
			return nil, fmt.Errorf("yovo: build request: %w", err)
		}
		c.setHeaders(httpReq, req.idempotencyKey, len(req.body) > 0)

		resp, err := c.httpClient.Do(httpReq)
		if err != nil {
			lastErr = fmt.Errorf("yovo: network error: %w", err)
			if attempt >= maxAttempts || !shouldRetryNetwork(req.method, req.idempotencyKey) {
				return nil, lastErr
			}
			if err := sleepCtx(ctx, backoffDuration(attempt-1, 0)); err != nil {
				return nil, err
			}
			continue
		}

		body, readErr := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
		_ = resp.Body.Close()
		if readErr != nil {
			lastErr = fmt.Errorf("yovo: read body: %w", readErr)
			if attempt >= maxAttempts {
				return nil, lastErr
			}
			if err := sleepCtx(ctx, backoffDuration(attempt-1, 0)); err != nil {
				return nil, err
			}
			continue
		}

		requestID := resp.Header.Get("Request-Id")
		apiResp := &APIResponse{
			StatusCode: resp.StatusCode,
			Header:     resp.Header.Clone(),
			RequestID:  requestID,
			RawBody:    append([]byte(nil), body...),
		}

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			if !req.expectJSON {
				if sink, ok := v.(*[]byte); ok {
					*sink = append([]byte(nil), body...)
				}
				return apiResp, nil
			}
			if v != nil && len(body) > 0 {
				dec := json.NewDecoder(bytes.NewReader(body))
				dec.UseNumber()
				if err := dec.Decode(v); err != nil {
					return apiResp, fmt.Errorf("yovo: decode response: %w", err)
				}
			}
			if setter, ok := v.(interface{ setLastResponse(*APIResponse) }); ok {
				setter.setLastResponse(apiResp)
			}
			return apiResp, nil
		}

		apiErr := errorFromResponse(resp.StatusCode, body, requestID)
		if apiErr.RetryAfter == 0 {
			if ra := resp.Header.Get("Retry-After"); ra != "" {
				if secs, err := strconv.Atoi(ra); err == nil {
					apiErr.RetryAfter = secs
				}
			}
		}
		lastErr = apiErr

		if attempt >= maxAttempts || !shouldRetryStatus(req.method, resp.StatusCode, req.idempotencyKey) {
			return apiResp, apiErr
		}
		wait := backoffDuration(attempt-1, apiErr.RetryAfter)
		if err := sleepCtx(ctx, wait); err != nil {
			return apiResp, err
		}
	}

	return nil, lastErr
}

func (c *Client) setHeaders(req *http.Request, idempotencyKey string, hasBody bool) {
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Secret-Key", c.secretKey)
	req.Header.Set("Yovo-Version", c.apiVersion)
	req.Header.Set("User-Agent", c.userAgent)
	if c.publishableKey != "" {
		req.Header.Set("X-Publishable-Key", c.publishableKey)
	}
	if idempotencyKey != "" {
		req.Header.Set("Idempotency-Key", idempotencyKey)
	}
	if hasBody {
		req.Header.Set("Content-Type", "application/json")
	}
}

func shouldRetryStatus(method string, status int, idempotencyKey string) bool {
	if status != 409 && status != 429 && status < 500 {
		return false
	}
	switch strings.ToUpper(method) {
	case http.MethodGet, http.MethodDelete:
		return true
	case http.MethodPost, http.MethodPatch:
		return idempotencyKey != ""
	default:
		return false
	}
}

func shouldRetryNetwork(method string, idempotencyKey string) bool {
	return shouldRetryStatus(method, 503, idempotencyKey)
}

func backoffDuration(attemptZeroBased int, retryAfterSecs int) time.Duration {
	if retryAfterSecs > 0 {
		return time.Duration(retryAfterSecs) * time.Second
	}
	exp := math.Min(math.Pow(2, float64(attemptZeroBased)), 4)
	// Small jitter so concurrent callers don't stampede.
	jitter := 0.8 + rand.Float64()*0.4
	d := time.Duration(exp * jitter * float64(time.Second))
	if attemptZeroBased == 0 {
		d += 500 * time.Millisecond
	}
	return d
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

func bytesBody(b []byte) io.Reader {
	if len(b) == 0 {
		return nil
	}
	return bytes.NewReader(b)
}

func encodeJSONBody(v any) ([]byte, error) {
	if v == nil {
		return nil, nil
	}
	return json.Marshal(v)
}

func inferBaseURL(secretKey string) string {
	if strings.HasPrefix(secretKey, "sk_live_") {
		return liveBaseURL
	}
	return sandboxBaseURL
}
