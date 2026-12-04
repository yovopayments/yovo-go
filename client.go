package yovo

import (
	"fmt"
	"net/http"
	"runtime"
	"strings"
	"time"
)

// Client is the Yovo API client. It is safe for concurrent use after construction.
type Client struct {
	secretKey         string
	publishableKey    string
	apiVersion        string
	baseURL           string
	httpClient        *http.Client
	maxNetworkRetries int
	userAgent         string

	CheckoutSessions      *CheckoutSessionService
	Customers             *CustomerService
	Products              *ProductService
	Subscriptions         *SubscriptionService
	Payments              *PaymentService
	Invoices              *InvoiceService
	PaymentMethods        *PaymentMethodService
	Refunds               *RefundService
	BillingPortalSessions *BillingPortalSessionService
	WebhookEndpoints      *WebhookEndpointService
	PromotionCodes        *PromotionCodeService
}

// ClientOption configures NewClient.
type ClientOption func(*Client)

// WithPublishableKey sets X-Publishable-Key (required by the API).
func WithPublishableKey(pk string) ClientOption {
	return func(c *Client) { c.publishableKey = strings.TrimSpace(pk) }
}

// WithAPIVersion overrides the Yovo-Version header.
func WithAPIVersion(version string) ClientOption {
	return func(c *Client) {
		if v := strings.TrimSpace(version); v != "" {
			c.apiVersion = v
		}
	}
}

// WithHTTPClient replaces the default HTTP client (80s timeout).
func WithHTTPClient(httpClient *http.Client) ClientOption {
	return func(c *Client) {
		if httpClient != nil {
			c.httpClient = httpClient
		}
	}
}

// WithMaxNetworkRetries sets how many times to retry after the first attempt
// (default 2 → 3 attempts total).
func WithMaxNetworkRetries(n int) ClientOption {
	return func(c *Client) {
		if n >= 0 {
			c.maxNetworkRetries = n
		}
	}
}

// withBaseURL is for tests only (same package).
func withBaseURL(base string) ClientOption {
	return func(c *Client) {
		if b := strings.TrimRight(strings.TrimSpace(base), "/"); b != "" {
			c.baseURL = b
		}
	}
}

// NewClient creates a Client. The host follows the secret key
// (sk_test_ → sandbox, sk_live_ → live).
func NewClient(secretKey string, opts ...ClientOption) *Client {
	sk := strings.TrimSpace(secretKey)
	c := &Client{
		secretKey:         sk,
		apiVersion:        DefaultAPIVersion,
		baseURL:           inferBaseURL(sk),
		maxNetworkRetries: 2,
		httpClient: &http.Client{
			Timeout: 80 * time.Second,
		},
		userAgent: fmt.Sprintf("Yovo/Go/%s %s", Version, runtime.Version()),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(c)
		}
	}

	c.CheckoutSessions = &CheckoutSessionService{client: c}
	c.Customers = &CustomerService{client: c}
	c.Products = &ProductService{client: c}
	c.Subscriptions = &SubscriptionService{client: c}
	c.Payments = &PaymentService{client: c}
	c.Invoices = &InvoiceService{client: c}
	c.PaymentMethods = &PaymentMethodService{client: c}
	c.Refunds = &RefundService{client: c}
	c.BillingPortalSessions = &BillingPortalSessionService{client: c}
	c.WebhookEndpoints = &WebhookEndpointService{client: c}
	c.PromotionCodes = &PromotionCodeService{client: c}
	return c
}

// String redacts secrets.
func (c *Client) String() string {
	if c == nil {
		return "yovo.Client<nil>"
	}
	return fmt.Sprintf("yovo.Client{publishableKey:%s, secretKey:REDACTED, apiVersion:%s}",
		redactKey(c.publishableKey), c.apiVersion)
}

// GoString redacts secrets for %#v.
func (c *Client) GoString() string { return c.String() }

func redactKey(k string) string {
	if k == "" {
		return ""
	}
	if len(k) <= 12 {
		return "REDACTED"
	}
	return k[:8] + "…"
}

// RequestOption configures a single API call.
type RequestOption func(*requestConfig)

type requestConfig struct {
	idempotencyKey string
}

// WithIdempotencyKey sets Idempotency-Key for create/mutate calls.
func WithIdempotencyKey(key string) RequestOption {
	return func(c *requestConfig) {
		if k := strings.TrimSpace(key); k != "" {
			c.idempotencyKey = k
		}
	}
}

func applyRequestOptions(opts []RequestOption) requestConfig {
	var cfg requestConfig
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	return cfg
}
