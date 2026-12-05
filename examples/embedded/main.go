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
		UIMode: yovo.UIModeEmbedded,
		Mode:   yovo.CheckoutModePayment,
		LineItems: []yovo.LineItemParams{{
			Product:  yovo.String("prod_…"),
			Quantity: yovo.Int64(1),
		}},
		ReturnURL: yovo.String("https://shop.example/return?session_id={CHECKOUT_SESSION_ID}"),
	}, yovo.WithIdempotencyKey("order-123-embedded"))
	if err != nil {
		log.Fatal(err)
	}
	if sess.ClientSecret == nil {
		log.Fatal("missing client_secret")
	}
	// Pass client_secret + publishable key to @yovopayments/checkout in the browser.
	fmt.Println(*sess.ClientSecret)
}
