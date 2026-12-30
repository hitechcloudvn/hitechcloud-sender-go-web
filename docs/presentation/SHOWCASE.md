<p align="center"><img src="images/banner-en.png" alt="HiTechCloud Sender for Go web"></p>

# HiTechCloud Sender for Go web: showcase

**English** · [Tiếng Việt](SHOWCASE.vi.md) · [Back to README](../../README.md)

Verified HiTechCloud Sender webhooks for net/http, Gin, Echo and Fiber.

Download: [PowerPoint](hitechcloud-sender-go-web-en.pptx) · [PDF](hitechcloud-sender-go-web-en.pdf)

## One webhook check, written once

| Before | With this project |
| --- | --- |
| A bounced address keeps receiving mail for weeks | The bounce event reaches your handler and the address is flagged |
| Raw body, header and time checks are copied into every service | One middleware does them the same way in four frameworks |
| Adding a webhook package pulls in frameworks you do not use | Each adapter is its own module, net/http stays small |

## Mail delivery webhooks in Go

<img src="images/features-en.png" alt="Signature check; Parsed events; Four frameworks; Shared client; Clear failures; Settings from the environment">

## The path of one delivery

<img src="images/flow-en.png" alt="Event happens → The middleware checks it → Handler runs → Bad requests stop">

## Modules and what they do

| Part | What it does |
| --- | --- |
| senderweb | net/http handler, middleware, verifier and client |
| sendergin | Adapter for Gin |
| senderecho | Adapter for Echo v5 |
| senderfiber | Adapter for Fiber v3 |
| hitechcloud-go-core | Shared base: configuration and webhook middleware |
| hitechcloud-sender-sdk/go | API client and VerifyWebhook |
| examples/ | A runnable server for each framework |

## Receive the first event

1. Add the module for your framework
2. Set HITECHCLOUD_SENDER_WEBHOOK_SECRET
3. Mount the handler on your webhook path
4. Send a test delivery from the portal

```bash
# in your go.mod folder
MOD=github.com/hitechcloudvn/hitechcloud-sender-go-web
go get $MOD@v0.1.0
go get $MOD/gin@v0.1.0      # or /echo, /fiber

# run the example from a clone of this repository
export HITECHCLOUD_SENDER_WEBHOOK_SECRET=...
go run ./examples/nethttp
```

## Before production

- **Answer quickly.** Queue slow work: many messages mean many events in a short time
- **Body limit of 2 MiB.** Larger requests are refused with 413; change it with hitechcloud.WithMaxBodyBytes
- **Version 0.1.** The API may still change between minor versions: pin the tag you tested

## Deck preview

[<img src="images/deck-en.png" alt="Deck preview">](hitechcloud-sender-go-web-en.pdf)
