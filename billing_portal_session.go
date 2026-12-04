package yovo

import (
	"context"
	"net/http"
)

// BillingPortalSession is a billing portal session.
type BillingPortalSession struct {
	ID        string   `json:"id"`
	Object    string   `json:"object"`
	URL       string   `json:"url"`
	Customer  string   `json:"customer"`
	ReturnURL *string  `json:"return_url"`
	Created   UnixTime `json:"created"`
	APIResource
}

// BillingPortalSessionCreateParams creates a portal session.
type BillingPortalSessionCreateParams struct {
	Customer  string  `json:"customer"`
	ReturnURL *string `json:"return_url,omitempty"`
}

// BillingPortalSessionService talks to /v1/billing_portal/sessions.
type BillingPortalSessionService struct {
	client *Client
}

// Create creates a billing portal session.
func (s *BillingPortalSessionService) Create(ctx context.Context, params *BillingPortalSessionCreateParams, opts ...RequestOption) (*BillingPortalSession, error) {
	raw, err := encodeJSONBody(params)
	if err != nil {
		return nil, err
	}
	cfg := applyRequestOptions(opts)
	out := &BillingPortalSession{}
	_, err = s.client.do(ctx, apiRequest{
		method:         http.MethodPost,
		path:           "/v1/billing_portal/sessions",
		body:           raw,
		idempotencyKey: cfg.idempotencyKey,
		expectJSON:     true,
	}, out)
	return out, err
}
