<p align="center"><img src="images/banner-vi.png" alt="HiTechCloud Sender cho Go web"></p>

# Showcase: HiTechCloud Sender cho Go web

[English](SHOWCASE.md) · **Tiếng Việt** · [Về README](../../README.vi.md)

Webhook HiTechCloud Sender đã kiểm chữ ký cho net/http, Gin, Echo và Fiber.

Tải về: [PowerPoint](hitechcloud-sender-go-web-vi.pptx) · [PDF](hitechcloud-sender-go-web-vi.pdf)

## Kiểm webhook, chỉ viết một lần

| Trước đây | Với dự án này |
| --- | --- |
| Địa chỉ bị trả thư vẫn được gửi tiếp hàng tuần | Sự kiện trả thư tới handler và địa chỉ được đánh dấu |
| Đoạn kiểm thân thô, header và thời gian bị chép vào từng dịch vụ | Một middleware làm việc đó như nhau trong bốn framework |
| Thêm gói webhook là kéo theo framework không dùng tới | Mỗi adapter là một module riêng, bản net/http vẫn gọn |

## Webhook gửi thư trong Go

<img src="images/features-vi.png" alt="Kiểm chữ ký; Sự kiện đã đọc; Bốn framework; Client dùng chung; Lỗi rõ ràng; Cấu hình từ biến môi trường">

## Đường đi của một webhook

<img src="images/flow-vi.png" alt="Có sự kiện → Middleware kiểm tra → Handler chạy → Yêu cầu sai bị chặn">

## Các module và nhiệm vụ

| Thành phần | Nhiệm vụ |
| --- | --- |
| senderweb | Handler, middleware, verifier và client cho net/http |
| sendergin | Adapter cho Gin |
| senderecho | Adapter cho Echo v5 |
| senderfiber | Adapter cho Fiber v3 |
| hitechcloud-go-core | Nền chung: cấu hình và middleware webhook |
| hitechcloud-sender-sdk/go | Client API và VerifyWebhook |
| examples/ | Máy chủ mẫu chạy được cho từng framework |

## Nhận sự kiện đầu tiên

1. Thêm module cho framework bạn dùng
2. Đặt HITECHCLOUD_SENDER_WEBHOOK_SECRET
3. Gắn handler vào đường dẫn webhook
4. Gửi thử một webhook từ cổng quản lý

```bash
# in your go.mod folder
MOD=github.com/hitechcloudvn/hitechcloud-sender-go-web
go get $MOD@v0.1.0
go get $MOD/gin@v0.1.0      # or /echo, /fiber

# run the example from a clone of this repository
export HITECHCLOUD_SENDER_WEBHOOK_SECRET=...
go run ./examples/nethttp
```

## Trước khi chạy thật

- **Trả lời nhanh.** Hãy đưa việc chậm vào hàng đợi: nhiều thư nghĩa là nhiều sự kiện dồn dập
- **Giới hạn thân 2 MiB.** Yêu cầu lớn hơn bị từ chối với mã 413; đổi bằng hitechcloud.WithMaxBodyBytes
- **Phiên bản 0.1.** API còn có thể thay đổi giữa các bản nhỏ: hãy ghim đúng tag đã thử

## Xem trước bài giới thiệu

[<img src="images/deck-vi.png" alt="Xem trước bài giới thiệu">](hitechcloud-sender-go-web-vi.pdf)
