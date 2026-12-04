package yovo

import (
	"context"
	"iter"
	"net/http"
	"net/url"
)

// WebhookEndpoint is a webhook endpoint configuration.
type WebhookEndpoint struct {
	ID          string   `json:"id"`
	Object      string   `json:"object"`
	URL         string   `json:"url"`
	Enabled     bool     `json:"enabled"`
	Description *string  `json:"description"`
	Events      []string `json:"events"`
	Secret      *string  `json:"secret"` // only on create
	Created     UnixTime `json:"created"`
	APIResource
}

// WebhookEndpointCreateParams creates a webhook endpoint.
type WebhookEndpointCreateParams struct {
	URL         string   `json:"url"`
	Events      []string `json:"events"`
	Description *string  `json:"description,omitempty"`
	Enabled     *bool    `json:"enabled,omitempty"`
}

// WebhookEndpointUpdateParams updates a webhook endpoint.
type WebhookEndpointUpdateParams struct {
	URL         *string  `json:"url,omitempty"`
	Events      []string `json:"events,omitempty"`
	Description *string  `json:"description,omitempty"`
	Enabled     *bool    `json:"enabled,omitempty"`
}

// WebhookEndpointListParams filters GET /webhook_endpoints.
type WebhookEndpointListParams struct {
	ListParams
}

func (p *WebhookEndpointListParams) appendQuery(values url.Values) {
	if p == nil {
		return
	}
	p.ListParams.appendListQuery(values)
}

// WebhookEndpointService talks to /v1/webhook_endpoints.
type WebhookEndpointService struct {
	client *Client
}

// Create creates a webhook endpoint.
func (s *WebhookEndpointService) Create(ctx context.Context, params *WebhookEndpointCreateParams, opts ...RequestOption) (*WebhookEndpoint, error) {
	raw, err := encodeJSONBody(params)
	if err != nil {
		return nil, err
	}
	cfg := applyRequestOptions(opts)
	out := &WebhookEndpoint{}
	_, err = s.client.do(ctx, apiRequest{
		method:         http.MethodPost,
		path:           "/v1/webhook_endpoints",
		body:           raw,
		idempotencyKey: cfg.idempotencyKey,
		expectJSON:     true,
	}, out)
	return out, err
}

// Retrieve fetches a webhook endpoint.
func (s *WebhookEndpointService) Retrieve(ctx context.Context, id string) (*WebhookEndpoint, error) {
	out := &WebhookEndpoint{}
	_, err := s.client.do(ctx, apiRequest{
		method:     http.MethodGet,
		path:       "/v1/webhook_endpoints/" + url.PathEscape(id),
		expectJSON: true,
	}, out)
	return out, err
}

// Update patches a webhook endpoint.
func (s *WebhookEndpointService) Update(ctx context.Context, id string, params *WebhookEndpointUpdateParams) (*WebhookEndpoint, error) {
	raw, err := encodeJSONBody(params)
	if err != nil {
		return nil, err
	}
	out := &WebhookEndpoint{}
	_, err = s.client.do(ctx, apiRequest{
		method:     http.MethodPatch,
		path:       "/v1/webhook_endpoints/" + url.PathEscape(id),
		body:       raw,
		expectJSON: true,
	}, out)
	return out, err
}

// List returns one page of webhook endpoints.
func (s *WebhookEndpointService) List(ctx context.Context, params *WebhookEndpointListParams) (*List[WebhookEndpoint], error) {
	q := url.Values{}
	params.appendQuery(q)
	out := &List[WebhookEndpoint]{}
	_, err := s.client.do(ctx, apiRequest{
		method:     http.MethodGet,
		path:       "/v1/webhook_endpoints",
		query:      q,
		expectJSON: true,
	}, out)
	return out, err
}

// ListAll iterates all webhook endpoints.
func (s *WebhookEndpointService) ListAll(ctx context.Context, params *WebhookEndpointListParams) iter.Seq2[*WebhookEndpoint, error] {
	base := &WebhookEndpointListParams{}
	if params != nil {
		cp := *params
		base = &cp
	}
	if base.Limit == nil {
		base.Limit = Int64(100)
	}
	return listAll(ctx, func(ctx context.Context, startingAfter *string) (*List[WebhookEndpoint], error) {
		p := *base
		p.StartingAfter = startingAfter
		return s.List(ctx, &p)
	}, func(e *WebhookEndpoint) string { return e.ID }, nil)
}

// Delete deletes a webhook endpoint.
func (s *WebhookEndpointService) Delete(ctx context.Context, id string) (*WebhookEndpoint, error) {
	out := &WebhookEndpoint{}
	_, err := s.client.do(ctx, apiRequest{
		method:     http.MethodDelete,
		path:       "/v1/webhook_endpoints/" + url.PathEscape(id),
		expectJSON: true,
	}, out)
	return out, err
}
