package yovo

import (
	"context"
	"iter"
	"net/http"
	"net/url"
)

// Product is a product object.
type Product struct {
	ID       string   `json:"id"`
	Object   string   `json:"object"`
	Name     string   `json:"name"`
	Active   bool     `json:"active"`
	Metadata Metadata `json:"metadata"`
	Created  UnixTime `json:"created"`
	APIResource
}

// ProductCreateParams creates a product.
type ProductCreateParams struct {
	Name     string   `json:"name"`
	Active   *bool    `json:"active,omitempty"`
	Metadata Metadata `json:"metadata,omitempty"`
}

// ProductListParams filters GET /products.
type ProductListParams struct {
	ListParams
	Active  *bool
	Created *RangeQuery
}

func (p *ProductListParams) appendQuery(values url.Values) {
	if p == nil {
		return
	}
	p.ListParams.appendListQuery(values)
	setQueryBool(values, "active", p.Active)
	p.Created.appendQuery(values, "created")
}

// ProductService talks to /v1/products.
type ProductService struct {
	client *Client
}

// Create creates a product.
func (s *ProductService) Create(ctx context.Context, params *ProductCreateParams, opts ...RequestOption) (*Product, error) {
	raw, err := encodeJSONBody(params)
	if err != nil {
		return nil, err
	}
	cfg := applyRequestOptions(opts)
	out := &Product{}
	_, err = s.client.do(ctx, apiRequest{
		method:         http.MethodPost,
		path:           "/v1/products",
		body:           raw,
		idempotencyKey: cfg.idempotencyKey,
		expectJSON:     true,
	}, out)
	return out, err
}

// Retrieve fetches a product.
func (s *ProductService) Retrieve(ctx context.Context, id string) (*Product, error) {
	out := &Product{}
	_, err := s.client.do(ctx, apiRequest{
		method:     http.MethodGet,
		path:       "/v1/products/" + url.PathEscape(id),
		expectJSON: true,
	}, out)
	return out, err
}

// List returns one page of products.
func (s *ProductService) List(ctx context.Context, params *ProductListParams) (*List[Product], error) {
	q := url.Values{}
	params.appendQuery(q)
	out := &List[Product]{}
	_, err := s.client.do(ctx, apiRequest{
		method:     http.MethodGet,
		path:       "/v1/products",
		query:      q,
		expectJSON: true,
	}, out)
	return out, err
}

// ListAll iterates all products.
func (s *ProductService) ListAll(ctx context.Context, params *ProductListParams) iter.Seq2[*Product, error] {
	base := &ProductListParams{}
	if params != nil {
		cp := *params
		base = &cp
	}
	if base.Limit == nil {
		base.Limit = Int64(100)
	}
	return listAll(ctx, func(ctx context.Context, startingAfter *string) (*List[Product], error) {
		p := *base
		p.StartingAfter = startingAfter
		return s.List(ctx, &p)
	}, func(p *Product) string { return p.ID }, nil)
}
