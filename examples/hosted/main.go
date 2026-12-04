package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/yovopayments/yovo-go"
)

func main() {
	client := yovo.NewClient(os.Getenv("YOVO_SECRET_KEY"),
		yovo.WithPublishableKey(os.Getenv("YOVO_PUBLISHABLE_KEY")),
	)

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
	}, yovo.WithIdempotencyKey("order-123-checkout"))
	if err != nil {
		log.Fatal(err)
	}
	if sess.URL == nil {
		log.Fatal("missing hosted url")
	}
	fmt.Println(*sess.URL)
}
