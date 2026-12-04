package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/yovopayments/yovo-go"
)

func main() {
	secret := os.Getenv("YOVO_WEBHOOK_SECRET")
	mux := http.NewServeMux()
	mux.HandleFunc("/webhooks", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "read body", http.StatusBadRequest)
			return
		}
		event, err := yovo.ConstructEvent(raw, r.Header.Get("Yovo-Signature"), secret)
		if err != nil {
			http.Error(w, "invalid signature", http.StatusBadRequest)
			return
		}
		fmt.Println(event.Type, event.ID)
		w.WriteHeader(http.StatusOK)
	})
	log.Fatal(http.ListenAndServe(":8080", mux))
}
