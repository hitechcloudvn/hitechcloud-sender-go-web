// Command nethttp receives HiTechCloud Sender webhooks with net/http.
//
//	HITECHCLOUD_SENDER_WEBHOOK_SECRET=<secret from the portal> go run ./examples/nethttp
//
// Then point the webhook of your HiTechCloud Sender account at https://<your host>/webhooks/sender.
package main

import (
	"log"
	"net/http"
	"time"

	senderweb "github.com/hitechcloudvn/hitechcloud-sender-go-web"
)

func main() {
	client, err := senderweb.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle("/webhooks/sender", senderweb.Handler(func(w http.ResponseWriter, r *http.Request, e senderweb.Event) {
		// The shared client is available to call the API about the event.
		_, _ = senderweb.ClientFrom(r.Context())
		log.Printf("%s %v", e.Type, e.Data)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	server := &http.Server{Addr: ":8080", Handler: senderweb.ClientMiddleware(client)(mux), ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(server.ListenAndServe())
}
