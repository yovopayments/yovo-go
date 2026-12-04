package yovo_test

import (
	"fmt"

	"github.com/yovopayments/yovo-go"
)

func ExampleNewClient() {
	client := yovo.NewClient("sk_test_…", yovo.WithPublishableKey("pk_test_…"))
	fmt.Println(client != nil)
	// Output: true
}
