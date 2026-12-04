package yovo

import (
	"context"
	"iter"
	"net/http"
	"net/url"
)

// InvoiceStatus values.
type InvoiceStatus string

const (
	InvoiceStatusDraft         InvoiceStatus = "draft"
	InvoiceStatusOpen          InvoiceStatus = "open"
	InvoiceStatusPaid          InvoiceStatus = "paid"
	InvoiceStatusVoid          InvoiceStatus = "void"
	InvoiceStatusUncollectible InvoiceStatus = "uncollectible"
)

// Invoice is an invoice object.
type Invoice struct {
	ID           string        `json:"id"`
	Object       string        `json:"object"`
	Status       InvoiceStatus `json:"status"`
	Customer     *string       `json:"customer"`
	Subscription *string       `json:"subscription"`
	AmountDue    int64         `json:"amount_due"`
	Currency     string        `json:"currency"`
	DueAt        *UnixTime     `json:"due_at"`
	PaidAt       *UnixTime     `json:"paid_at"`
	Created      UnixTime      `json:"created"`
	APIResource
}

// InvoiceListParams filters GET /invoices.
type InvoiceListParams struct {
	ListParams
	Customer     *string
	Subscription *string
	Status       *string
	Created      *RangeQuery
}

func (p *InvoiceListParams) appendQuery(values url.Values) {
	if p == nil {
		return
	}
	p.ListParams.appendListQuery(values)
	setQueryString(values, "customer", p.Customer)
	setQueryString(values, "subscription", p.Subscription)
	setQueryString(values, "status", p.Status)
	p.Created.appendQuery(values, "created")
}

// InvoicePayParams is the optional body for POST /invoices/{id}/pay.
type InvoicePayParams struct{}

// InvoiceService talks to /v1/invoices.
type InvoiceService struct {
	client *Client
}

// Retrieve fetches an invoice.
func (s *InvoiceService) Retrieve(ctx context.Context, id string) (*Invoice, error) {
	out := &Invoice{}
	_, err := s.client.do(ctx, apiRequest{
		method:     http.MethodGet,
		path:       "/v1/invoices/" + url.PathEscape(id),
		expectJSON: true,
	}, out)
	return out, err
}

// List returns one page of invoices.
func (s *InvoiceService) List(ctx context.Context, params *InvoiceListParams) (*List[Invoice], error) {
	q := url.Values{}
	params.appendQuery(q)
	out := &List[Invoice]{}
	_, err := s.client.do(ctx, apiRequest{
		method:     http.MethodGet,
		path:       "/v1/invoices",
		query:      q,
		expectJSON: true,
	}, out)
	return out, err
}

// ListAll iterates all invoices.
func (s *InvoiceService) ListAll(ctx context.Context, params *InvoiceListParams) iter.Seq2[*Invoice, error] {
	base := &InvoiceListParams{}
	if params != nil {
		cp := *params
		base = &cp
	}
	if base.Limit == nil {
		base.Limit = Int64(100)
	}
	return listAll(ctx, func(ctx context.Context, startingAfter *string) (*List[Invoice], error) {
		p := *base
		p.StartingAfter = startingAfter
		return s.List(ctx, &p)
	}, func(inv *Invoice) string { return inv.ID }, nil)
}

// Pay collects an invoice.
func (s *InvoiceService) Pay(ctx context.Context, id string, params *InvoicePayParams, opts ...RequestOption) (*Invoice, error) {
	raw, err := encodeJSONBody(params)
	if err != nil {
		return nil, err
	}
	cfg := applyRequestOptions(opts)
	out := &Invoice{}
	_, err = s.client.do(ctx, apiRequest{
		method:         http.MethodPost,
		path:           "/v1/invoices/" + url.PathEscape(id) + "/pay",
		body:           raw,
		idempotencyKey: cfg.idempotencyKey,
		expectJSON:     true,
	}, out)
	return out, err
}

// PDF downloads the invoice PDF bytes.
func (s *InvoiceService) PDF(ctx context.Context, id string) ([]byte, error) {
	var out []byte
	_, err := s.client.do(ctx, apiRequest{
		method:     http.MethodGet,
		path:       "/v1/invoices/" + url.PathEscape(id) + "/pdf",
		expectJSON: false,
	}, &out)
	return out, err
}
