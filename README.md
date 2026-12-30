<p align="center"><img src="docs/presentation/images/banner-en.png" alt="HiTechCloud Sender for Go web: Verified HiTechCloud Sender webhooks for net/http, Gin, Echo and Fiber"></p>

# HiTechCloud Sender for Go web

**English** · [Tiếng Việt](README.vi.md)

Go middleware that receives webhooks from HiTechCloud Sender. It checks the signature, parses the event and only then calls your handler, so you can stop mailing the address with confidence in the sender. It also shares one SDK client between handlers. For Go services built with net/http, Gin, Echo v5 or Fiber v3; the root module needs Go 1.21 or newer.

**Showcase**: [features, flow, components](docs/presentation/SHOWCASE.md) · **Overview deck**: [PowerPoint](docs/presentation/hitechcloud-sender-go-web-en.pptx), [PDF](docs/presentation/hitechcloud-sender-go-web-en.pdf)

<p align="center"><img src="docs/presentation/images/features-en.png" alt="Mail delivery webhooks in Go: Signature check; Parsed events; Four frameworks; Shared client; Clear failures; Settings from the environment"></p>

## How it works

<p align="center"><img src="docs/presentation/images/flow-en.png" alt="Event happens → The middleware checks it → Handler runs → Bad requests stop"></p>

## Modules

[![CI](https://github.com/hitechcloudvn/hitechcloud-sender-go-web/actions/workflows/ci.yml/badge.svg)](https://github.com/hitechcloudvn/hitechcloud-sender-go-web/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

| Module | Import path |
| --- | --- |
| net/http | `github.com/hitechcloudvn/hitechcloud-sender-go-web` (package `senderweb`) |
| Gin | `github.com/hitechcloudvn/hitechcloud-sender-go-web/gin` (package `sendergin`) |
| Echo v5 | `github.com/hitechcloudvn/hitechcloud-sender-go-web/echo` (package `senderecho`) |
| Fiber v3 | `github.com/hitechcloudvn/hitechcloud-sender-go-web/fiber` (package `senderfiber`) |

Built on [`hitechcloud-go-core`](https://github.com/hitechcloudvn/hitechcloud-go-core) and the Go client of the [HiTechCloud Sender SDK](https://github.com/hitechcloudvn/hitechcloud-sender-sdk). Each adapter is a separate module, so a net/http service does not download the other frameworks.

## Installation

```bash
go get github.com/hitechcloudvn/hitechcloud-sender-go-web@v0.1.0
go get github.com/hitechcloudvn/hitechcloud-sender-go-web/gin@v0.1.0     # or /echo, /fiber
```

## Configuration

| Variable | Purpose |
| --- | --- |
| `HITECHCLOUD_SENDER_WEBHOOK_SECRET` | Webhook signing secret (required to receive webhooks; unset: 500 `webhook_secret_not_configured`) |
| `HITECHCLOUD_SENDER_URL` | API base URL (default `https://api-sender.hitechcloud.vn/v1`) |
| `HITECHCLOUD_SENDER_KEY`, `HITECHCLOUD_SENDER_SECRET` | API credentials for the shared client |
| `HITECHCLOUD_SENDER_TIMEOUT`, `HITECHCLOUD_SENDER_MAX_RETRIES` | Client timeout (seconds) and retries |

The Sender API uses a bearer key: only `_KEY` is needed, leave `_SECRET` empty.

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

`Client(client)` / `ClientFrom(c)` share the SDK client in every adapter.

## Webhook verification

The middleware reads the raw body, checks the `X-HiTechCloud-Signature` header with the SDK's `VerifyWebhook` (`stripe_like`, timestamp header `X-HiTechCloud-Timestamp`, tolerance 300 s) and only then calls the handler. Failures answer JSON `{"ok": false, "error": "...", "message": "..."}`:

| Status | `error` | When |
| --- | --- | --- |
| 401 | `invalid_signature` | missing header, bad signature, stale timestamp or invalid JSON |
| 500 | `webhook_secret_not_configured` | `HITECHCLOUD_SENDER_WEBHOOK_SECRET` is not set |
| 413 | `invalid_body` | body larger than 2 MiB (`hitechcloud.WithMaxBodyBytes`) |

Documented events: `email.accepted`, `email.delivered`, `email.deferred`, `email.bounced`, `email.complained`, `email.suppressed`, `email.opened`, `email.clicked`, `email.unsubscribed`, `email.failed`, `inbound.received`, `webhook.test`.
Use `senderweb.NewVerifier(secret)` with `MiddlewareWith`, `HandlerWith` or the adapters' `WebhookWith` to pass the secret yourself; set `Verifier.Tolerance` to change the timestamp window (negative disables it).

## Examples

```bash
HITECHCLOUD_SENDER_WEBHOOK_SECRET=... go run ./examples/nethttp
cd gin && HITECHCLOUD_SENDER_WEBHOOK_SECRET=... go run ./example      # also echo/, fiber/
```

## Development

```bash
for m in . gin echo fiber; do (cd $m && gofmt -l . && go vet ./... && go test -race ./...); done
```

Releases tag every module: `v0.1.0`, `gin/v0.1.0`, `echo/v0.1.0`, `fiber/v0.1.0`. Generated by hitechcloud-sdk-generator from the HiTechCloud Sender manifest; do not edit by hand.

## License

MIT, see [LICENSE](LICENSE).

## Project documents

[License](LICENSE) · [Security policy](SECURITY.md) · [Contributing](CONTRIBUTING.md) · [Code of conduct](CODE_OF_CONDUCT.md) · [Support](SUPPORT.md) · [Changelog](CHANGELOG.md)
