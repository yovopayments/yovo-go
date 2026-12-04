package yovo

import (
	"context"
	"iter"
	"net/http"
	"net/url"
)

// PaymentStatus values.
type PaymentStatus string

const (
	PaymentStatusProcessingVal PaymentStatus = "processing"
	PaymentStatusPaidVal       PaymentStatus = "paid"
	PaymentStatusRefunded      PaymentStatus = "refunded"
	PaymentStatusDisputed      PaymentStatus = "disputed"
	PaymentStatusFailed        PaymentStatus = "failed"
	PaymentStatusCancelled     PaymentStatus = "cancelled"
)

// Payment is a payment object.
type Payment struct {
	ID              string        `json:"id"`
	Object          string        `json:"object"`
	Status          PaymentStatus `json:"status"`
	Amount          int64         `json:"amount"`
	Currency        string        `json:"currency"`
	Customer        *string       `json:"customer"`
	CheckoutSession *string       `json:"checkout_session"`
	Metadata        Metadata      `json:"metadata"`
	Created         UnixTime      `json:"created"`
	APIResource
}

// PaymentListParams filters GET /payments.
type PaymentListParams struct {
	ListParams
	Customer        *string
	Status          *string
	CheckoutSession *string
	Created         *RangeQuery
}

func (p *PaymentListParams) appendQuery(values url.Values) {
	if p == nil {
		return
	}
	p.ListParams.appendListQuery(values)
	setQueryString(values, "customer", p.Customer)
	setQueryString(values, "status", p.Status)
	setQueryString(values, "checkout_session", p.CheckoutSession)
	p.Created.appendQuery(values, "created")
}

// PaymentService talks to /v1/payments.
type PaymentService struct {
	client *Client
}

// Retrieve fetches a payment.
func (s *PaymentService) Retrieve(ctx context.Context, id string) (*Payment, error) {
	out := &Payment{}
	_, err := s.client.do(ctx, apiRequest{
		method:     http.MethodGet,
		path:       "/v1/payments/" + url.PathEscape(id),
		expectJSON: true,
	}, out)
	return out, err
}

// List returns one page of payments.
func (s *PaymentService) List(ctx context.Context, params *PaymentListParams) (*List[Payment], error) {
	q := url.Values{}
	params.appendQuery(q)
	out := &List[Payment]{}
	_, err := s.client.do(ctx, apiRequest{
		method:     http.MethodGet,
		path:       "/v1/payments",
		query:      q,
		expectJSON: true,
	}, out)
	return out, err
}

// ListAll iterates all payments.
func (s *PaymentService) ListAll(ctx context.Context, params *PaymentListParams) iter.Seq2[*Payment, error] {
	base := &PaymentListParams{}
	if params != nil {
		cp := *params
		base = &cp
	}
	if base.Limit == nil {
		base.Limit = Int64(100)
	}
	return listAll(ctx, func(ctx context.Context, startingAfter *string) (*List[Payment], error) {
		p := *base
		p.StartingAfter = startingAfter
		return s.List(ctx, &p)
	}, func(p *Payment) string { return p.ID }, nil)
}
