# HiTechCloud Sender cho các framework web Go

[English](README.md)

Gói tích hợp Go cho webhook [HiTechCloud Sender](https://developers.hitechcloud.vn/sdk) và [SDK Go HiTechCloud Sender](https://github.com/hitechcloudvn/hitechcloud-sender-sdk): middleware net/http ở module gốc, adapter Gin, Echo v5 và Fiber v3 ở các module con, xây trên [`hitechcloud-go-core`](https://github.com/hitechcloudvn/hitechcloud-go-core).

| Module | Đường dẫn import |
| --- | --- |
| net/http | `github.com/hitechcloudvn/hitechcloud-sender-go-web` (package `senderweb`) |
| Gin | `github.com/hitechcloudvn/hitechcloud-sender-go-web/gin` (package `sendergin`) |
| Echo v5 | `github.com/hitechcloudvn/hitechcloud-sender-go-web/echo` (package `senderecho`) |
| Fiber v3 | `github.com/hitechcloudvn/hitechcloud-sender-go-web/fiber` (package `senderfiber`) |

## Cài đặt

```bash
go get github.com/hitechcloudvn/hitechcloud-sender-go-web@v0.1.0
go get github.com/hitechcloudvn/hitechcloud-sender-go-web/gin@v0.1.0     # hoặc /echo, /fiber
```

## Cấu hình

| Biến | Công dụng |
| --- | --- |
| `HITECHCLOUD_SENDER_WEBHOOK_SECRET` | Secret ký webhook (bắt buộc để nhận webhook; không đặt: 500 `webhook_secret_not_configured`) |
| `HITECHCLOUD_SENDER_URL` | Địa chỉ API (mặc định `https://api-sender.hitechcloud.vn/v1`) |
| `HITECHCLOUD_SENDER_KEY`, `HITECHCLOUD_SENDER_SECRET` | Thông tin xác thực API cho client dùng chung |
| `HITECHCLOUD_SENDER_TIMEOUT`, `HITECHCLOUD_SENDER_MAX_RETRIES` | Thời gian chờ (giây) và số lần thử lại của client |

## net/http

```go
client, err := senderweb.NewClientFromEnv()
mux.Handle("/webhooks/sender", senderweb.Handler(func(w http.ResponseWriter, r *http.Request, e senderweb.Event) {
	switch e.Type {
	case "email.accepted":
		// e.Data
	}
}))
handler := senderweb.ClientMiddleware(client)(mux) // senderweb.ClientFrom(r.Context())
```

## Gin, Echo, Fiber

```go
r.POST("/webhooks/sender", sendergin.Webhook(), func(c *gin.Context) {
	e, _ := sendergin.Event(c)
})

e.POST("/webhooks/sender", handler, senderecho.Webhook())        // senderecho.Event(c)

app.Post("/webhooks/sender", senderfiber.Webhook(), handler)      // senderfiber.Event(c)
```

`Client(client)` / `ClientFrom(c)` dùng chung client SDK trong mọi adapter.

## Xác minh webhook

Middleware đọc nguyên văn body, kiểm tra header `X-HiTechCloud-Signature` bằng `VerifyWebhook` của SDK (`stripe_like`, header thời gian `X-HiTechCloud-Timestamp`, dung sai 300 giây) rồi mới gọi handler. Khi lỗi trả JSON `{"ok": false, "error": "...", "message": "..."}`:

| Mã | `error` | Khi nào |
| --- | --- | --- |
| 401 | `invalid_signature` | thiếu header, sai chữ ký, timestamp quá hạn hoặc JSON không hợp lệ |
| 500 | `webhook_secret_not_configured` | chưa đặt `HITECHCLOUD_SENDER_WEBHOOK_SECRET` |
| 413 | `invalid_body` | body lớn hơn 2 MiB (`hitechcloud.WithMaxBodyBytes`) |

Các sự kiện được tài liệu hoá: `email.accepted`, `email.delivered`, `email.deferred`, `email.bounced`, `email.complained`, `email.suppressed`, `email.opened`, `email.clicked`, `email.unsubscribed`, `email.failed`, `inbound.received`, `webhook.test`.
Dùng `senderweb.NewVerifier(secret)` với `MiddlewareWith`, `HandlerWith` hoặc `WebhookWith` của adapter để tự truyền secret; đặt `Verifier.Tolerance` để đổi khoảng thời gian chấp nhận (giá trị âm sẽ tắt kiểm tra).

## Ví dụ

```bash
HITECHCLOUD_SENDER_WEBHOOK_SECRET=... go run ./examples/nethttp
cd gin && HITECHCLOUD_SENDER_WEBHOOK_SECRET=... go run ./example      # tương tự echo/, fiber/
```

## Phát triển

```bash
for m in . gin echo fiber; do (cd $m && gofmt -l . && go vet ./... && go test -race ./...); done
```

Mỗi bản phát hành gắn tag cho mọi module: `v0.1.0`, `gin/v0.1.0`, `echo/v0.1.0`, `fiber/v0.1.0`. Sinh tự động bởi hitechcloud-sdk-generator từ manifest HiTechCloud Sender; không sửa tay.

## Giấy phép

MIT, xem [LICENSE](LICENSE).
