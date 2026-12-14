package yovo

import (
	"context"
	"net/http"
	"net/url"
	"strings"
)

// Checkout UI / mode enums (unknown values still decode).
type (
	UIMode                string
	CheckoutMode          string
	CheckoutSessionStatus string
	PaymentStatusClock    string
)

const (
	UIModeHosted   UIMode = "hosted"
	UIModeEmbedded UIMode = "embedded"

	CheckoutModePayment      CheckoutMode = "payment"
	CheckoutModeSubscription CheckoutMode = "subscription"
	CheckoutModeSetup        CheckoutMode = "setup"

	CheckoutSessionStatusOpen     CheckoutSessionStatus = "open"
	CheckoutSessionStatusComplete CheckoutSessionStatus = "complete"
	CheckoutSessionStatusExpired  CheckoutSessionStatus = "expired"

	PaymentStatusUnpaid     PaymentStatusClock = "unpaid"
	PaymentStatusProcessing PaymentStatusClock = "processing"
	PaymentStatusPaid       PaymentStatusClock = "paid"
)

// BillingAddress is an optional billing-address prefill on a checkout session.
// All fields are optional; inputs remain visible and editable by the shopper.
// For US and CA, StateOrProvince should be a 2-letter ISO 3166-2 code (e.g. "CA", "NY", "ON").
type BillingAddress struct {
	Country           *string `json:"country,omitempty"`
	Street            *string `json:"street,omitempty"`
	HouseNumberOrName *string `json:"house_number_or_name,omitempty"`
	PostalCode        *string `json:"postal_code,omitempty"`
	City              *string `json:"city,omitempty"`
	StateOrProvince   *string `json:"state_or_province,omitempty"`
}

// CheckoutSession is a checkout.session object.
type CheckoutSession struct {
	ID                  string                `json:"id"`
	Object              string                `json:"object"`
	Mode                CheckoutMode          `json:"mode"`
	UIMode              UIMode                `json:"ui_mode"`
	URL                 *string               `json:"url"`
	Locale              *string               `json:"locale"`
	ClientSecret        *string               `json:"client_secret"`
	Status              CheckoutSessionStatus `json:"status"`
	PaymentStatus       PaymentStatusClock    `json:"payment_status"`
	Customer            *string               `json:"customer"`
	BillingAddress      *BillingAddress       `json:"billing_address"`
	Payment             *string               `json:"payment"`
	Subscription        *string               `json:"subscription"`
	Product             *string               `json:"product"`
	AmountTotal         int64                 `json:"amount_total"`
	AmountSubtotal      *int64                `json:"amount_subtotal"`
	AmountDiscount      *int64                `json:"amount_discount"`
	Currency            string                `json:"currency"`
	AllowPromotionCodes bool                  `json:"allow_promotion_codes"`
	SuccessURL          *string               `json:"success_url"`
	ReturnURL           *string               `json:"return_url"`
	CancelURL           *string               `json:"cancel_url"`
	Metadata            Metadata              `json:"metadata"`
	ExpiresAt           UnixTime              `json:"expires_at"`
	Created             UnixTime              `json:"created"`
	APIResource
}

// LineItemParams is a line item on session create.
type LineItemParams struct {
	Product  *string `json:"product,omitempty"`
	Price    *string `json:"price,omitempty"`
	Name     *string `json:"name,omitempty"`
	Amount   *int64  `json:"amount,omitempty"`
	Currency *string `json:"currency,omitempty"`
	Quantity *int64  `json:"quantity,omitempty"`
}

// DiscountParams is a pre-applied discount on session create.
type DiscountParams struct {
	PromotionCode *string `json:"promotion_code,omitempty"`
	Coupon        *string `json:"coupon,omitempty"`
}

// CheckoutSessionCreateParams creates a checkout session.
type CheckoutSessionCreateParams struct {
	UIMode              UIMode           `json:"ui_mode"`
	Mode                CheckoutMode     `json:"mode"`
	LineItems           []LineItemParams `json:"line_items,omitempty"`
	Customer            *string          `json:"customer,omitempty"`
	CustomerEmail       *string          `json:"customer_email,omitempty"`
	BillingAddress      *BillingAddress  `json:"billing_address,omitempty"`
	Locale              *string          `json:"locale,omitempty"`
	SuccessURL          *string          `json:"success_url,omitempty"`
	ReturnURL           *string          `json:"return_url,omitempty"`
	CancelURL           *string          `json:"cancel_url,omitempty"`
	AllowPromotionCodes *bool            `json:"allow_promotion_codes,omitempty"`
	Discounts           []DiscountParams `json:"discounts,omitempty"`
	PromotionCode       *string          `json:"promotion_code,omitempty"`
	Metadata            Metadata         `json:"metadata,omitempty"`
	Style               *string          `json:"style,omitempty"`
}

// CheckoutSessionService talks to /v1/checkout/sessions.
type CheckoutSessionService struct {
	client *Client
}

// Create creates a checkout session.
func (s *CheckoutSessionService) Create(ctx context.Context, params *CheckoutSessionCreateParams, opts ...RequestOption) (*CheckoutSession, error) {
	if params == nil {
		params = &CheckoutSessionCreateParams{}
	}
	body := normalizeCheckoutCreate(*params)
	raw, err := encodeJSONBody(body)
	if err != nil {
		return nil, err
	}
	cfg := applyRequestOptions(opts)
	out := &CheckoutSession{}
	_, err = s.client.do(ctx, apiRequest{
		method:         http.MethodPost,
		path:           "/v1/checkout/sessions",
		body:           raw,
		idempotencyKey: cfg.idempotencyKey,
		expectJSON:     true,
	}, out)
	return out, err
}

// Retrieve fetches a checkout session.
func (s *CheckoutSessionService) Retrieve(ctx context.Context, id string, opts ...RequestOption) (*CheckoutSession, error) {
	_ = opts
	out := &CheckoutSession{}
	_, err := s.client.do(ctx, apiRequest{
		method:     http.MethodGet,
		path:       "/v1/checkout/sessions/" + url.PathEscape(id),
		expectJSON: true,
	}, out)
	return out, err
}

// Expire expires an open checkout session.
func (s *CheckoutSessionService) Expire(ctx context.Context, id string, opts ...RequestOption) (*CheckoutSession, error) {
	cfg := applyRequestOptions(opts)
	out := &CheckoutSession{}
	_, err := s.client.do(ctx, apiRequest{
		method:         http.MethodPost,
		path:           "/v1/checkout/sessions/" + url.PathEscape(id) + "/expire",
		idempotencyKey: cfg.idempotencyKey,
		expectJSON:     true,
	}, out)
	return out, err
}

// Stripe twin: embedded → return_url only; hosted → success_url only.
func normalizeCheckoutCreate(p CheckoutSessionCreateParams) CheckoutSessionCreateParams {
	ui := UIMode(strings.ToLower(string(p.UIMode)))
	switch ui {
	case UIModeEmbedded:
		if p.ReturnURL == nil && p.SuccessURL != nil {
			p.ReturnURL = p.SuccessURL
		}
		p.SuccessURL = nil
	case UIModeHosted:
		if p.SuccessURL == nil && p.ReturnURL != nil {
			p.SuccessURL = p.ReturnURL
		}
		p.ReturnURL = nil
	}
	return p
}
