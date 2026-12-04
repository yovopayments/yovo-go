# yovo-go

Go client for the [Yovo](https://yovo.de) Payments API.

```bash
go get github.com/yovopayments/yovo-go
```

Requires Go 1.23+.

## Quickstart

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/yovopayments/yovo-go"
)

func main() {
	client := yovo.NewClient("sk_test_…", yovo.WithPublishableKey("pk_test_…"))

	sess, err := client.CheckoutSessions.Create(context.Background(), &yovo.CheckoutSessionCreateParams{
		UIMode: yovo.UIModeHosted,
		Mode:   yovo.CheckoutModePayment,
		LineItems: []yovo.LineItemParams{{
			Name:     yovo.String("Weekend workshop"),
			Amount:   yovo.Int64(4900),
			Currency: yovo.String("eur"),
			Quantity: yovo.Int64(1),
		}},
		SuccessURL: yovo.String("https://shop.example/thanks?session_id={CHECKOUT_SESSION_ID}"),
		Metadata:   yovo.Metadata{"order_id": "order_123"},
	}, yovo.WithIdempotencyKey("order-123-checkout"))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(*sess.URL)
}
```

The API host follows the secret key: `sk_test_` → sandbox, `sk_live_` → live.

## Configuration

| Option | Default |
|--------|---------|
| `WithPublishableKey` | — (sent as `X-Publishable-Key`; required by the API) |
| `WithAPIVersion` | `2026-11-19` |
| `WithHTTPClient` | `http.Client` with 80s timeout |
| `WithMaxNetworkRetries` | `2` (3 attempts total) |

## Errors

```go
sess, err := client.CheckoutSessions.Create(ctx, params, yovo.WithIdempotencyKey("…"))
var apiErr *yovo.Error
if errors.As(err, &apiErr) {
	fmt.Println(apiErr.Code, apiErr.Param, apiErr.RequestID, apiErr.RetryAfter)
}
```

## Pagination

```go
for cus, err := range client.Customers.ListAll(ctx, &yovo.CustomerListParams{
	Limit: yovo.Int64(100),
}) {
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(cus.ID)
}
```

## Webhooks

```go
event, err := yovo.ConstructEvent(rawBody, r.Header.Get("Yovo-Signature"), whsec)
if err != nil {
	http.Error(w, "invalid signature", http.StatusBadRequest)
	return
}
```

Accepts multiple `v1` signatures (key rotation). Default clock skew is 300s (`WithTolerance`).

Webhook envelopes are camelCase (`createdAt`). REST responses are snake_case. Do not reuse REST structs for webhook `data` — use `event.UnmarshalData(&v)`.

## Retries

Retries 409 / 429 / 5xx and network errors:

- always for `GET` and `DELETE`
- for `POST` / `PATCH` only when `WithIdempotencyKey` was set

Honors body `retry_after` and the `Retry-After` header (unlike the current Node/Python SDKs). Backoff is exponential with jitter; the wait respects `context` cancellation.

## Resources

`CheckoutSessions`, `Customers`, `Products`, `Subscriptions`, `Payments`, `Invoices` (incl. `PDF`), `PaymentMethods`, `Refunds`, `BillingPortalSessions`, `WebhookEndpoints`, `PromotionCodes`.

## Development

```bash
go test ./...
```

## License

MIT
