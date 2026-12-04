package yovo

import (
	"context"
	"iter"
	"net/http"
	"net/url"
)

// Customer is a customer object.
type Customer struct {
	ID       string   `json:"id"`
	Object   string   `json:"object"`
	Email    *string  `json:"email"`
	Name     *string  `json:"name"`
	Metadata Metadata `json:"metadata"`
	Created  UnixTime `json:"created"`
	APIResource
}

// CustomerCreateParams creates a customer.
type CustomerCreateParams struct {
	Email    *string  `json:"email,omitempty"`
	Name     *string  `json:"name,omitempty"`
	Metadata Metadata `json:"metadata,omitempty"`
}

// CustomerUpdateParams updates a customer (PATCH). Metadata merges.
type CustomerUpdateParams struct {
	Email    *string  `json:"email,omitempty"`
	Name     *string  `json:"name,omitempty"`
	Metadata Metadata `json:"metadata,omitempty"`
}

// CustomerListParams filters GET /customers.
type CustomerListParams struct {
	ListParams
	Email   *string
	Created *RangeQuery
}

func (p *CustomerListParams) appendQuery(values url.Values) {
	if p == nil {
		return
	}
	p.ListParams.appendListQuery(values)
	setQueryString(values, "email", p.Email)
	p.Created.appendQuery(values, "created")
}

// CustomerService talks to /v1/customers.
type CustomerService struct {
	client *Client
}

// Create creates a customer.
func (s *CustomerService) Create(ctx context.Context, params *CustomerCreateParams, opts ...RequestOption) (*Customer, error) {
	raw, err := encodeJSONBody(params)
	if err != nil {
		return nil, err
	}
	cfg := applyRequestOptions(opts)
	out := &Customer{}
	_, err = s.client.do(ctx, apiRequest{
		method:         http.MethodPost,
		path:           "/v1/customers",
		body:           raw,
		idempotencyKey: cfg.idempotencyKey,
		expectJSON:     true,
	}, out)
	return out, err
}

// Retrieve fetches a customer.
func (s *CustomerService) Retrieve(ctx context.Context, id string) (*Customer, error) {
	out := &Customer{}
	_, err := s.client.do(ctx, apiRequest{
		method:     http.MethodGet,
		path:       "/v1/customers/" + url.PathEscape(id),
		expectJSON: true,
	}, out)
	return out, err
}

// Update patches a customer.
func (s *CustomerService) Update(ctx context.Context, id string, params *CustomerUpdateParams) (*Customer, error) {
	raw, err := encodeJSONBody(params)
	if err != nil {
		return nil, err
	}
	out := &Customer{}
	_, err = s.client.do(ctx, apiRequest{
		method:     http.MethodPatch,
		path:       "/v1/customers/" + url.PathEscape(id),
		body:       raw,
		expectJSON: true,
	}, out)
	return out, err
}

// List returns one page of customers.
func (s *CustomerService) List(ctx context.Context, params *CustomerListParams) (*List[Customer], error) {
	q := url.Values{}
	params.appendQuery(q)
	out := &List[Customer]{}
	_, err := s.client.do(ctx, apiRequest{
		method:     http.MethodGet,
		path:       "/v1/customers",
		query:      q,
		expectJSON: true,
	}, out)
	return out, err
}

// ListAll iterates all customers.
func (s *CustomerService) ListAll(ctx context.Context, params *CustomerListParams) iter.Seq2[*Customer, error] {
	base := cloneCustomerListParams(params)
	if base.Limit == nil {
		base.Limit = Int64(100)
	}
	return listAll(ctx, func(ctx context.Context, startingAfter *string) (*List[Customer], error) {
		p := *base
		p.StartingAfter = startingAfter
		return s.List(ctx, &p)
	}, func(c *Customer) string { return c.ID }, nil)
}

func cloneCustomerListParams(p *CustomerListParams) *CustomerListParams {
	if p == nil {
		return &CustomerListParams{}
	}
	cp := *p
	return &cp
}
