// Command example receives HiTechCloud Sender webhooks with echo.
//
//	HITECHCLOUD_SENDER_WEBHOOK_SECRET=<secret from the portal> go run ./example
//
// Then point the webhook of your HiTechCloud Sender account at https://<your host>/webhooks/sender.
package main

import (
	"log"
	"net/http"

	senderweb "github.com/hitechcloudvn/hitechcloud-sender-go-web"
	senderecho "github.com/hitechcloudvn/hitechcloud-sender-go-web/echo"
	"github.com/labstack/echo/v5"
)

func main() {
	client, err := senderweb.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}
	e := echo.New()
	e.Use(senderecho.Client(client))
	e.POST("/webhooks/sender", func(c *echo.Context) error {
		ev, _ := senderecho.Event(c)
		log.Printf("%s %v", ev.Type, ev.Data)
		return c.JSON(http.StatusOK, map[string]bool{"ok": true})
	}, senderecho.Webhook())
	log.Fatal(e.Start(":8080"))
}
