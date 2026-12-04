package yovo

import (
	"context"
	"fmt"
	"iter"
	"net/http"
	"net/url"
)

// PaymentMethodCard is nested card details.
type PaymentMethodCard struct {
	Brand    string `json:"brand"`
	Last4    string `json:"last4"`
	ExpMonth int64  `json:"exp_month"`
	ExpYear  int64  `json:"exp_year"`
}

// PaymentMethod is a payment_method object.
type PaymentMethod struct {
	ID       string             `json:"id"`
	Object   string             `json:"object"`
	Type     string             `json:"type"`
	Customer *string            `json:"customer"`
	Card     *PaymentMethodCard `json:"card"`
	Created  UnixTime           `json:"created"`
	APIResource
}

// PaymentMethodListParams filters GET /payment_methods. Customer is required.
type PaymentMethodListParams struct {
	ListParams
	Customer *string
}

func (p *PaymentMethodListParams) appendQuery(values url.Values) {
	if p == nil {
		return
	}
	p.ListParams.appendListQuery(values)
	setQueryString(values, "customer", p.Customer)
}

// PaymentMethodService talks to /v1/payment_methods.
type PaymentMethodService struct {
	client *Client
}

// List returns one page of payment methods for a customer.
func (s *PaymentMethodService) List(ctx context.Context, params *PaymentMethodListParams) (*List[PaymentMethod], error) {
	if params == nil || params.Customer == nil || *params.Customer == "" {
		return nil, fmt.Errorf("yovo: payment_methods.list requires customer")
	}
	q := url.Values{}
	params.appendQuery(q)
	out := &List[PaymentMethod]{}
	_, err := s.client.do(ctx, apiRequest{
		method:     http.MethodGet,
		path:       "/v1/payment_methods",
		query:      q,
		expectJSON: true,
	}, out)
	return out, err
}

// ListAll iterates all payment methods for a customer.
func (s *PaymentMethodService) ListAll(ctx context.Context, params *PaymentMethodListParams) iter.Seq2[*PaymentMethod, error] {
	base := &PaymentMethodListParams{}
	if params != nil {
		cp := *params
		base = &cp
	}
	if base.Limit == nil {
		base.Limit = Int64(100)
	}
	return listAll(ctx, func(ctx context.Context, startingAfter *string) (*List[PaymentMethod], error) {
		p := *base
		p.StartingAfter = startingAfter
		return s.List(ctx, &p)
	}, func(pm *PaymentMethod) string { return pm.ID }, nil)
}

// Retrieve fetches a payment method.
func (s *PaymentMethodService) Retrieve(ctx context.Context, id string) (*PaymentMethod, error) {
	out := &PaymentMethod{}
	_, err := s.client.do(ctx, apiRequest{
		method:     http.MethodGet,
		path:       "/v1/payment_methods/" + url.PathEscape(id),
		expectJSON: true,
	}, out)
	return out, err
}

// Detach detaches a payment method from its customer.
func (s *PaymentMethodService) Detach(ctx context.Context, id string, opts ...RequestOption) (*PaymentMethod, error) {
	cfg := applyRequestOptions(opts)
	out := &PaymentMethod{}
	_, err := s.client.do(ctx, apiRequest{
		method:         http.MethodPost,
		path:           "/v1/payment_methods/" + url.PathEscape(id) + "/detach",
		idempotencyKey: cfg.idempotencyKey,
		expectJSON:     true,
	}, out)
	return out, err
}
