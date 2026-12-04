package yovo

import (
	"context"
	"net/http"
	"net/url"
)

// RefundStatus values.
type RefundStatus string

const (
	RefundStatusPending   RefundStatus = "pending"
	RefundStatusSucceeded RefundStatus = "succeeded"
	RefundStatusFailed    RefundStatus = "failed"
)

// Refund is a refund object.
type Refund struct {
	ID       string       `json:"id"`
	Object   string       `json:"object"`
	Status   RefundStatus `json:"status"`
	Amount   int64        `json:"amount"`
	Currency string       `json:"currency"`
	Payment  *string      `json:"payment"`
	Reason   *string      `json:"reason"`
	Created  UnixTime     `json:"created"`
	APIResource
}

// RefundCreateParams creates a refund on a payment.
type RefundCreateParams struct {
	Amount *int64  `json:"amount,omitempty"`
	Reason *string `json:"reason,omitempty"`
}

// RefundService talks to /v1/payments/{id}/refund and /v1/refunds/{id}.
type RefundService struct {
	client *Client
}

// Create refunds a payment (POST /v1/payments/{paymentID}/refund).
func (s *RefundService) Create(ctx context.Context, paymentID string, params *RefundCreateParams, opts ...RequestOption) (*Refund, error) {
	raw, err := encodeJSONBody(params)
	if err != nil {
		return nil, err
	}
	cfg := applyRequestOptions(opts)
	out := &Refund{}
	_, err = s.client.do(ctx, apiRequest{
		method:         http.MethodPost,
		path:           "/v1/payments/" + url.PathEscape(paymentID) + "/refund",
		body:           raw,
		idempotencyKey: cfg.idempotencyKey,
		expectJSON:     true,
	}, out)
	return out, err
}

// Retrieve fetches a refund.
func (s *RefundService) Retrieve(ctx context.Context, id string) (*Refund, error) {
	out := &Refund{}
	_, err := s.client.do(ctx, apiRequest{
		method:     http.MethodGet,
		path:       "/v1/refunds/" + url.PathEscape(id),
		expectJSON: true,
	}, out)
	return out, err
}
