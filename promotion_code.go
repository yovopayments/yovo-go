package yovo

import (
	"context"
	"iter"
	"net/http"
	"net/url"
)

// PromotionCode is a promotion_code object.
type PromotionCode struct {
	ID        string    `json:"id"`
	Object    string    `json:"object"`
	Code      string    `json:"code"`
	Active    bool      `json:"active"`
	ExpiresAt *UnixTime `json:"expires_at"`
	Created   UnixTime  `json:"created"`
	APIResource
}

// PromotionCodeCreateParams creates a promotion code.
type PromotionCodeCreateParams struct {
	Code      string `json:"code"`
	Active    *bool  `json:"active,omitempty"`
	ExpiresAt *int64 `json:"expires_at,omitempty"`
}

// PromotionCodeListParams filters GET /promotion_codes.
type PromotionCodeListParams struct {
	ListParams
	Active *bool
}

func (p *PromotionCodeListParams) appendQuery(values url.Values) {
	if p == nil {
		return
	}
	p.ListParams.appendListQuery(values)
	setQueryBool(values, "active", p.Active)
}

// PromotionCodeService talks to /v1/promotion_codes.
type PromotionCodeService struct {
	client *Client
}

// Create creates a promotion code.
func (s *PromotionCodeService) Create(ctx context.Context, params *PromotionCodeCreateParams, opts ...RequestOption) (*PromotionCode, error) {
	raw, err := encodeJSONBody(params)
	if err != nil {
		return nil, err
	}
	cfg := applyRequestOptions(opts)
	out := &PromotionCode{}
	_, err = s.client.do(ctx, apiRequest{
		method:         http.MethodPost,
		path:           "/v1/promotion_codes",
		body:           raw,
		idempotencyKey: cfg.idempotencyKey,
		expectJSON:     true,
	}, out)
	return out, err
}

// Retrieve fetches a promotion code.
func (s *PromotionCodeService) Retrieve(ctx context.Context, id string) (*PromotionCode, error) {
	out := &PromotionCode{}
	_, err := s.client.do(ctx, apiRequest{
		method:     http.MethodGet,
		path:       "/v1/promotion_codes/" + url.PathEscape(id),
		expectJSON: true,
	}, out)
	return out, err
}

// List returns one page of promotion codes.
func (s *PromotionCodeService) List(ctx context.Context, params *PromotionCodeListParams) (*List[PromotionCode], error) {
	q := url.Values{}
	params.appendQuery(q)
	out := &List[PromotionCode]{}
	_, err := s.client.do(ctx, apiRequest{
		method:     http.MethodGet,
		path:       "/v1/promotion_codes",
		query:      q,
		expectJSON: true,
	}, out)
	return out, err
}

// ListAll iterates all promotion codes.
func (s *PromotionCodeService) ListAll(ctx context.Context, params *PromotionCodeListParams) iter.Seq2[*PromotionCode, error] {
	base := &PromotionCodeListParams{}
	if params != nil {
		cp := *params
		base = &cp
	}
	if base.Limit == nil {
		base.Limit = Int64(100)
	}
	return listAll(ctx, func(ctx context.Context, startingAfter *string) (*List[PromotionCode], error) {
		p := *base
		p.StartingAfter = startingAfter
		return s.List(ctx, &p)
	}, func(pc *PromotionCode) string { return pc.ID }, nil)
}
