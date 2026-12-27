// Command example receives HiTechCloud Sender webhooks with fiber.
//
//	HITECHCLOUD_SENDER_WEBHOOK_SECRET=<secret from the portal> go run ./example
//
// Then point the webhook of your HiTechCloud Sender account at https://<your host>/webhooks/sender.
package main

import (
	"log"
	"net/http"

	"github.com/gofiber/fiber/v3"
	senderweb "github.com/hitechcloudvn/hitechcloud-sender-go-web"
	senderfiber "github.com/hitechcloudvn/hitechcloud-sender-go-web/fiber"
)

func main() {
	client, err := senderweb.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}
	app := fiber.New()
	app.Use(senderfiber.Client(client))
	app.Post("/webhooks/sender", senderfiber.Webhook(), func(c fiber.Ctx) error {
		e, _ := senderfiber.Event(c)
		log.Printf("%s %v", e.Type, e.Data)
		return c.Status(http.StatusOK).JSON(fiber.Map{"ok": true})
	})
	log.Fatal(app.Listen(":8080"))
}
