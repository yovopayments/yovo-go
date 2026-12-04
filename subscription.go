package yovo

import (
	"context"
	"iter"
	"net/http"
	"net/url"
)

// SubscriptionStatus values (unknown values still decode).
type SubscriptionStatus string

const (
	SubscriptionStatusPendingActivation SubscriptionStatus = "pending_activation"
	SubscriptionStatusActive            SubscriptionStatus = "active"
	SubscriptionStatusPastDue           SubscriptionStatus = "past_due"
	SubscriptionStatusPaused            SubscriptionStatus = "paused"
	SubscriptionStatusCanceled          SubscriptionStatus = "canceled"
)

// Subscription is a subscription object.
type Subscription struct {
	ID                 string             `json:"id"`
	Object             string             `json:"object"`
	Status             SubscriptionStatus `json:"status"`
	Customer           *string            `json:"customer"`
	Product            *string            `json:"product"`
	CancelAtPeriodEnd  bool               `json:"cancel_at_period_end"`
	CurrentPeriodStart UnixTime           `json:"current_period_start"`
	CurrentPeriodEnd   UnixTime           `json:"current_period_end"`
	Metadata           Metadata           `json:"metadata"`
	Created            UnixTime           `json:"created"`
	APIResource
}

// SubscriptionCreateParams creates a subscription.
type SubscriptionCreateParams struct {
	Customer *string  `json:"customer,omitempty"`
	Product  *string  `json:"product,omitempty"`
	Metadata Metadata `json:"metadata,omitempty"`
}

// SubscriptionUpdateParams updates a subscription. Metadata replaces the whole object.
type SubscriptionUpdateParams struct {
	CancelAtPeriodEnd *bool    `json:"cancel_at_period_end,omitempty"`
	Metadata          Metadata `json:"metadata,omitempty"`
}

// SubscriptionCancelParams cancels a subscription.
type SubscriptionCancelParams struct {
	CancelAtPeriodEnd *bool `json:"cancel_at_period_end,omitempty"`
}

// SubscriptionListParams filters GET /subscriptions.
type SubscriptionListParams struct {
	ListParams
	Customer *string
	Status   *string
	Product  *string
}

func (p *SubscriptionListParams) appendQuery(values url.Values) {
	if p == nil {
		return
	}
	p.ListParams.appendListQuery(values)
	setQueryString(values, "customer", p.Customer)
	setQueryString(values, "status", p.Status)
	setQueryString(values, "product", p.Product)
}

// SubscriptionService talks to /v1/subscriptions.
type SubscriptionService struct {
	client *Client
}

// Create creates a subscription.
func (s *SubscriptionService) Create(ctx context.Context, params *SubscriptionCreateParams, opts ...RequestOption) (*Subscription, error) {
	raw, err := encodeJSONBody(params)
	if err != nil {
		return nil, err
	}
	cfg := applyRequestOptions(opts)
	out := &Subscription{}
	_, err = s.client.do(ctx, apiRequest{
		method:         http.MethodPost,
		path:           "/v1/subscriptions",
		body:           raw,
		idempotencyKey: cfg.idempotencyKey,
		expectJSON:     true,
	}, out)
	return out, err
}

// Retrieve fetches a subscription.
func (s *SubscriptionService) Retrieve(ctx context.Context, id string) (*Subscription, error) {
	out := &Subscription{}
	_, err := s.client.do(ctx, apiRequest{
		method:     http.MethodGet,
		path:       "/v1/subscriptions/" + url.PathEscape(id),
		expectJSON: true,
	}, out)
	return out, err
}

// List returns one page of subscriptions.
func (s *SubscriptionService) List(ctx context.Context, params *SubscriptionListParams) (*List[Subscription], error) {
	q := url.Values{}
	params.appendQuery(q)
	out := &List[Subscription]{}
	_, err := s.client.do(ctx, apiRequest{
		method:     http.MethodGet,
		path:       "/v1/subscriptions",
		query:      q,
		expectJSON: true,
	}, out)
	return out, err
}

// ListAll iterates all subscriptions. Uses the page's starting_after when present.
func (s *SubscriptionService) ListAll(ctx context.Context, params *SubscriptionListParams) iter.Seq2[*Subscription, error] {
	base := &SubscriptionListParams{}
	if params != nil {
		cp := *params
		base = &cp
	}
	if base.Limit == nil {
		base.Limit = Int64(100)
	}
	return listAll(ctx, func(ctx context.Context, startingAfter *string) (*List[Subscription], error) {
		p := *base
		p.StartingAfter = startingAfter
		return s.List(ctx, &p)
	}, func(sub *Subscription) string { return sub.ID }, func(page *List[Subscription]) *string {
		if page.StartingAfter == "" {
			return nil
		}
		v := page.StartingAfter
		return &v
	})
}

// Update patches a subscription.
func (s *SubscriptionService) Update(ctx context.Context, id string, params *SubscriptionUpdateParams) (*Subscription, error) {
	raw, err := encodeJSONBody(params)
	if err != nil {
		return nil, err
	}
	out := &Subscription{}
	_, err = s.client.do(ctx, apiRequest{
		method:     http.MethodPatch,
		path:       "/v1/subscriptions/" + url.PathEscape(id),
		body:       raw,
		expectJSON: true,
	}, out)
	return out, err
}

// Cancel cancels a subscription.
func (s *SubscriptionService) Cancel(ctx context.Context, id string, params *SubscriptionCancelParams, opts ...RequestOption) (*Subscription, error) {
	raw, err := encodeJSONBody(params)
	if err != nil {
		return nil, err
	}
	cfg := applyRequestOptions(opts)
	out := &Subscription{}
	_, err = s.client.do(ctx, apiRequest{
		method:         http.MethodPost,
		path:           "/v1/subscriptions/" + url.PathEscape(id) + "/cancel",
		body:           raw,
		idempotencyKey: cfg.idempotencyKey,
		expectJSON:     true,
	}, out)
	return out, err
}

// Pause pauses a subscription.
func (s *SubscriptionService) Pause(ctx context.Context, id string, opts ...RequestOption) (*Subscription, error) {
	cfg := applyRequestOptions(opts)
	out := &Subscription{}
	_, err := s.client.do(ctx, apiRequest{
		method:         http.MethodPost,
		path:           "/v1/subscriptions/" + url.PathEscape(id) + "/pause",
		idempotencyKey: cfg.idempotencyKey,
		expectJSON:     true,
	}, out)
	return out, err
}

// Resume resumes a subscription.
func (s *SubscriptionService) Resume(ctx context.Context, id string, opts ...RequestOption) (*Subscription, error) {
	cfg := applyRequestOptions(opts)
	out := &Subscription{}
	_, err := s.client.do(ctx, apiRequest{
		method:         http.MethodPost,
		path:           "/v1/subscriptions/" + url.PathEscape(id) + "/resume",
		idempotencyKey: cfg.idempotencyKey,
		expectJSON:     true,
	}, out)
	return out, err
}
