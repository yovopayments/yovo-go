package yovo

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func testClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return NewClient("sk_test_abc",
		WithPublishableKey("pk_test_abc"),
		WithHTTPClient(srv.Client()),
		withBaseURL(srv.URL),
		WithMaxNetworkRetries(2),
	)
}

func TestInferBaseURL(t *testing.T) {
	if got := inferBaseURL("sk_live_x"); got != liveBaseURL {
		t.Fatalf("live: got %s", got)
	}
	if got := inferBaseURL("sk_test_x"); got != sandboxBaseURL {
		t.Fatalf("test: got %s", got)
	}
	if got := inferBaseURL("sk_other"); got != sandboxBaseURL {
		t.Fatalf("fallback: got %s", got)
	}
}

func TestClientRedactsSecrets(t *testing.T) {
	c := NewClient("sk_test_secretvalue", WithPublishableKey("pk_test_pubvalue"))
	s := c.String()
	if strings.Contains(s, "secretvalue") {
		t.Fatalf("secret leaked: %s", s)
	}
}

func TestCheckoutCreateHeadersAndBody(t *testing.T) {
	var gotMethod, gotPath, gotIdem, gotUA, gotVersion string
	var gotBody map[string]any
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotIdem = r.Header.Get("Idempotency-Key")
		gotUA = r.Header.Get("User-Agent")
		gotVersion = r.Header.Get("Yovo-Version")
		if r.Header.Get("X-Secret-Key") == "" || r.Header.Get("X-Publishable-Key") == "" {
			t.Error("missing keys")
		}
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.Header().Set("Request-Id", "req_123")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id":             "cs_1",
			"object":         "checkout.session",
			"mode":           "payment",
			"ui_mode":        "embedded",
			"status":         "open",
			"payment_status": "unpaid",
			"amount_total":   4900,
			"currency":       "eur",
			"return_url":     "https://shop.example/return",
			"created":        1710000000,
			"expires_at":     1710003600,
		})
	})

	sess, err := client.CheckoutSessions.Create(context.Background(), &CheckoutSessionCreateParams{
		UIMode:    UIModeEmbedded,
		Mode:      CheckoutModePayment,
		ReturnURL: String("https://shop.example/return"),
		LineItems: []LineItemParams{{Name: String("Item"), Amount: Int64(4900), Currency: String("eur"), Quantity: Int64(1)}},
		Metadata:  Metadata{"order_id": "order_123"},
	}, WithIdempotencyKey("order-123"))
	if err != nil {
		t.Fatal(err)
	}
	if gotMethod != http.MethodPost || gotPath != "/v1/checkout/sessions" {
		t.Fatalf("request %s %s", gotMethod, gotPath)
	}
	if gotIdem != "order-123" {
		t.Fatalf("idempotency: %q", gotIdem)
	}
	if !strings.HasPrefix(gotUA, "Yovo/Go/") {
		t.Fatalf("user-agent: %q", gotUA)
	}
	if gotVersion != DefaultAPIVersion {
		t.Fatalf("version: %q", gotVersion)
	}
	if _, ok := gotBody["success_url"]; ok {
		t.Fatalf("embedded should not send success_url: %#v", gotBody)
	}
	if gotBody["return_url"] != "https://shop.example/return" {
		t.Fatalf("return_url: %#v", gotBody["return_url"])
	}
	if sess.ID != "cs_1" || sess.LastResponse == nil || sess.LastResponse.RequestID != "req_123" {
		t.Fatalf("session %#v last %#v", sess, sess.LastResponse)
	}
}

func TestCheckoutNormalizeURLFields(t *testing.T) {
	var gotBody map[string]any
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		_, _ = w.Write([]byte(`{"id":"cs_1","object":"checkout.session","mode":"payment","ui_mode":"hosted","status":"open","payment_status":"unpaid","amount_total":0,"currency":"eur","created":1,"expires_at":2}`))
	})
	_, err := client.CheckoutSessions.Create(context.Background(), &CheckoutSessionCreateParams{
		UIMode:    UIModeHosted,
		Mode:      CheckoutModePayment,
		ReturnURL: String("https://legacy.example/return"), // mapped to success_url
	})
	if err != nil {
		t.Fatal(err)
	}
	if gotBody["success_url"] != "https://legacy.example/return" {
		t.Fatalf("hosted success_url: %#v", gotBody)
	}
	if _, ok := gotBody["return_url"]; ok {
		t.Fatalf("hosted must drop return_url: %#v", gotBody)
	}
}

func TestErrorEnvelope(t *testing.T) {
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Request-Id", "req_err")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"object":"error","ok":false,"status":400,"code":"invalid_request","message":"line_items is required.","param":"line_items","retry_after":2}`))
	})
	_, err := client.CheckoutSessions.Create(context.Background(), &CheckoutSessionCreateParams{
		UIMode: UIModeHosted,
		Mode:   CheckoutModePayment,
	})
	apiErr, ok := err.(*Error)
	if !ok {
		t.Fatalf("want *Error, got %T %v", err, err)
	}
	if apiErr.Code != ErrorCodeInvalidRequest || apiErr.Param != "line_items" || apiErr.RetryAfter != 2 || apiErr.RequestID != "req_err" {
		t.Fatalf("%#v", apiErr)
	}
	if !IsNotFound(&Error{Code: ErrorCodeNotFound}) {
		t.Fatal("IsNotFound")
	}
}

func TestRetryOn503ThenSuccess(t *testing.T) {
	var hits atomic.Int32
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		n := hits.Add(1)
		if n == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"code":"unavailable","message":"down"}`))
			return
		}
		_, _ = w.Write([]byte(`{"id":"cus_1","object":"customer","email":"a@b.c","created":1}`))
	})
	client.maxNetworkRetries = 2
	cus, err := client.Customers.Retrieve(context.Background(), "cus_1")
	if err != nil {
		t.Fatal(err)
	}
	if hits.Load() < 2 || cus.ID != "cus_1" {
		t.Fatalf("hits=%d cus=%#v", hits.Load(), cus)
	}
}

func TestPostWithoutIdempotencyNotRetried(t *testing.T) {
	var hits atomic.Int32
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`{"code":"unavailable","message":"down"}`))
	})
	_, err := client.Customers.Create(context.Background(), &CustomerCreateParams{Email: String("a@b.c")})
	if err == nil {
		t.Fatal("expected error")
	}
	if hits.Load() != 1 {
		t.Fatalf("should not retry POST without idempotency key, hits=%d", hits.Load())
	}
}

func TestRetryHonorsRetryAfter(t *testing.T) {
	var hits atomic.Int32
	start := time.Now()
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		n := hits.Add(1)
		if n == 1 {
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"code":"rate_limited","message":"slow","retry_after":1}`))
			return
		}
		_, _ = w.Write([]byte(`{"id":"cus_1","object":"customer","created":1}`))
	})
	_, err := client.Customers.Retrieve(context.Background(), "cus_1")
	if err != nil {
		t.Fatal(err)
	}
	if time.Since(start) < 900*time.Millisecond {
		t.Fatalf("expected ~1s wait, elapsed %s", time.Since(start))
	}
}

func TestRetryCanceledByContext(t *testing.T) {
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`{"code":"unavailable","message":"down"}`))
	})
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	_, err := client.Customers.Retrieve(ctx, "cus_1")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestDecodeUnknownFieldsAndNulls(t *testing.T) {
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{
			"id":"pay_1","object":"payment","status":"brand_new_status",
			"amount":100,"currency":"eur","customer":null,
			"checkout_session":null,"metadata":{"n":123},"created":1,
			"future_field":true
		}`))
	})
	pay, err := client.Payments.Retrieve(context.Background(), "pay_1")
	if err != nil {
		t.Fatal(err)
	}
	if pay.Status != "brand_new_status" {
		t.Fatalf("status %q", pay.Status)
	}
	if pay.Customer != nil {
		t.Fatalf("customer should be nil")
	}
	n, ok := pay.Metadata["n"].(json.Number)
	if !ok || n.String() != "123" {
		t.Fatalf("metadata number %#v", pay.Metadata["n"])
	}
}

func TestListQueryEncoding(t *testing.T) {
	var gotQuery string
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		_, _ = w.Write([]byte(`{"object":"list","data":[],"has_more":false}`))
	})
	_, err := client.Payments.List(context.Background(), &PaymentListParams{
		ListParams: ListParams{Limit: Int64(10), StartingAfter: String("pay_0")},
		Customer:   String("cus_1"),
		Created:    &RangeQuery{GTE: Int64(100)},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"limit=10", "starting_after=pay_0", "customer=cus_1", "created%5Bgte%5D=100"} {
		if !strings.Contains(gotQuery, want) {
			t.Fatalf("query %q missing %q", gotQuery, want)
		}
	}
}

func TestListAllPagination(t *testing.T) {
	var hits atomic.Int32
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		n := hits.Add(1)
		if n == 1 {
			_, _ = w.Write([]byte(`{"object":"list","data":[{"id":"cus_1","object":"customer","created":1}],"has_more":true}`))
			return
		}
		if r.URL.Query().Get("starting_after") != "cus_1" {
			t.Errorf("cursor=%q", r.URL.Query().Get("starting_after"))
		}
		_, _ = w.Write([]byte(`{"object":"list","data":[{"id":"cus_2","object":"customer","created":2}],"has_more":false}`))
	})
	var ids []string
	for cus, err := range client.Customers.ListAll(context.Background(), &CustomerListParams{}) {
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, cus.ID)
	}
	if len(ids) != 2 || ids[0] != "cus_1" || ids[1] != "cus_2" {
		t.Fatalf("%v", ids)
	}
}

func TestInvoicePDF(t *testing.T) {
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/pdf") {
			t.Errorf("path %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/pdf")
		_, _ = w.Write([]byte("%PDF-1.4"))
	})
	b, err := client.Invoices.PDF(context.Background(), "inv_1")
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "%PDF-1.4" {
		t.Fatalf("%q", b)
	}
}

func TestEndpointMatrix(t *testing.T) {
	type call struct {
		name   string
		method string
		path   string
		fn     func(*Client) error
	}
	calls := []call{
		{"customers.create", "POST", "/v1/customers", func(c *Client) error {
			_, err := c.Customers.Create(context.Background(), &CustomerCreateParams{Email: String("a@b.c")}, WithIdempotencyKey("k"))
			return err
		}},
		{"customers.update", "PATCH", "/v1/customers/cus_1", func(c *Client) error {
			_, err := c.Customers.Update(context.Background(), "cus_1", &CustomerUpdateParams{Name: String("A")})
			return err
		}},
		{"products.create", "POST", "/v1/products", func(c *Client) error {
			_, err := c.Products.Create(context.Background(), &ProductCreateParams{Name: "P"}, WithIdempotencyKey("k"))
			return err
		}},
		{"subscriptions.cancel", "POST", "/v1/subscriptions/sub_1/cancel", func(c *Client) error {
			_, err := c.Subscriptions.Cancel(context.Background(), "sub_1", nil, WithIdempotencyKey("k"))
			return err
		}},
		{"payments.retrieve", "GET", "/v1/payments/pay_1", func(c *Client) error {
			_, err := c.Payments.Retrieve(context.Background(), "pay_1")
			return err
		}},
		{"refunds.create", "POST", "/v1/payments/pay_1/refund", func(c *Client) error {
			_, err := c.Refunds.Create(context.Background(), "pay_1", &RefundCreateParams{Amount: Int64(100)}, WithIdempotencyKey("k"))
			return err
		}},
		{"billing_portal.create", "POST", "/v1/billing_portal/sessions", func(c *Client) error {
			_, err := c.BillingPortalSessions.Create(context.Background(), &BillingPortalSessionCreateParams{Customer: "cus_1"}, WithIdempotencyKey("k"))
			return err
		}},
		{"webhook_endpoints.delete", "DELETE", "/v1/webhook_endpoints/we_1", func(c *Client) error {
			_, err := c.WebhookEndpoints.Delete(context.Background(), "we_1")
			return err
		}},
		{"payment_methods.detach", "POST", "/v1/payment_methods/pm_1/detach", func(c *Client) error {
			_, err := c.PaymentMethods.Detach(context.Background(), "pm_1", WithIdempotencyKey("k"))
			return err
		}},
		{"promotion_codes.list", "GET", "/v1/promotion_codes", func(c *Client) error {
			_, err := c.PromotionCodes.List(context.Background(), &PromotionCodeListParams{Active: Bool(true)})
			return err
		}},
		{"checkout.expire", "POST", "/v1/checkout/sessions/cs_1/expire", func(c *Client) error {
			_, err := c.CheckoutSessions.Expire(context.Background(), "cs_1", WithIdempotencyKey("k"))
			return err
		}},
		{"invoices.pay", "POST", "/v1/invoices/inv_1/pay", func(c *Client) error {
			_, err := c.Invoices.Pay(context.Background(), "inv_1", nil, WithIdempotencyKey("k"))
			return err
		}},
	}

	for _, tc := range calls {
		t.Run(tc.name, func(t *testing.T) {
			var gotMethod, gotPath string
			client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
				gotMethod = r.Method
				gotPath = r.URL.Path
				_, _ = io.Copy(io.Discard, r.Body)
				switch {
				case strings.Contains(tc.path, "/list") || tc.method == "GET" && strings.HasSuffix(tc.path, "s"):
					_, _ = w.Write([]byte(`{"object":"list","data":[],"has_more":false}`))
				case tc.name == "billing_portal.create":
					_, _ = w.Write([]byte(`{"id":"bps_1","object":"billing_portal.session","url":"https://x","customer":"cus_1","created":1}`))
				default:
					_, _ = w.Write([]byte(`{"id":"x","object":"x","created":1,"status":"open","amount":0,"currency":"eur","name":"n","active":true,"code":"C","url":"https://x","customer":"cus_1","events":[]}`))
				}
			})
			if err := tc.fn(client); err != nil {
				t.Fatal(err)
			}
			if gotMethod != tc.method || gotPath != tc.path {
				t.Fatalf("got %s %s want %s %s", gotMethod, gotPath, tc.method, tc.path)
			}
		})
	}
}
