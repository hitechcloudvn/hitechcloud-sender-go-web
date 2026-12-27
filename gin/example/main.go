// Command example receives HiTechCloud Sender webhooks with gin.
//
//	HITECHCLOUD_SENDER_WEBHOOK_SECRET=<secret from the portal> go run ./example
//
// Then point the webhook of your HiTechCloud Sender account at https://<your host>/webhooks/sender.
package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	senderweb "github.com/hitechcloudvn/hitechcloud-sender-go-web"
	sendergin "github.com/hitechcloudvn/hitechcloud-sender-go-web/gin"
)

func main() {
	client, err := senderweb.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}
	r := gin.Default()
	r.Use(sendergin.Client(client))
	r.POST("/webhooks/sender", sendergin.Webhook(), func(c *gin.Context) {
		e, _ := sendergin.Event(c)
		log.Printf("%s %v", e.Type, e.Data)
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})
	log.Fatal(r.Run(":8080"))
}
