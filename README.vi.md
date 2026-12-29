<!--
  ======================================================================
   mtproto-store  ::  Telegram as unlimited object storage over MTProto
   A single self-contained CLI: log in, upload, download, list, verify,
   split and optionally encrypt, over the native MTProto protocol.

   Copyright (C) 2026  Ash (@ash-iir) & VictorGabriel7Dev
   SPDX-License-Identifier: AGPL-3.0-or-later

   Originally authored by @ash-iir; full credit for the original work
   goes to its author. Packaged and maintained by VictorGabriel7Dev.

   Free software under the GNU AGPL v3 or later. NETWORK COPYLEFT: run a
   modified version, even as a service, and you MUST offer its source.

   Site      : https://victorgabriel.dev
   Project   : https://victorgabriel.dev/projetos/mtproto-store/
   Source    : https://github.com/VictorGabriel7Dev/mtproto-store
   GitHub    : @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
   Telegram  : @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
   Discord   : @VictorGabriel.dev https://discord.com/users/1481407654458036265
   LinkedIn  : in/victorgabriel-dev https://www.linkedin.com/in/victorgabriel-dev
   Instagram : @VictorGabriel_Dev https://www.instagram.com/VictorGabriel_Dev
   WhatsApp  : @VictorGabriel_Dev https://wa.me/@VictorGabriel_Dev
   E-mail    : contato@victorgabriel.dev
  ======================================================================
-->

# mtproto-store

*Sử dụng Telegram làm kho lưu trữ đối tượng không giới hạn, chia theo khối, qua giao thức MTProto gốc, dưới dạng một tệp nhị phân CLI độc lập duy nhất.*

[![License: AGPL-3.0-or-later](https://img.shields.io/badge/license-AGPL--3.0--or--later-blue.svg)](LICENSE)
[![Release](https://img.shields.io/github/v/release/VictorGabriel7Dev/mtproto-store)](https://github.com/VictorGabriel7Dev/mtproto-store/releases)
[![Languages](https://img.shields.io/badge/languages-22-orange.svg)](README.md)

> **Languages:** [English](README.md) | [Português](README.pt.md) | [Español](README.es.md) | [Italiano](README.it.md) | [Deutsch](README.de.md) | [Français](README.fr.md) | [Русский](README.ru.md) | [Bahasa Indonesia](README.id.md) | [Türkçe](README.tr.md) | [Polski](README.pl.md) | [Nederlands](README.nl.md) | [Svenska](README.sv.md) | [Čeština](README.cs.md) | Tiếng Việt | [中文](README.zh.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | [فارسی](README.fa.md) | [हिन्दी](README.hi.md) | [العربية](README.ar.md) | [ไทย](README.th.md) | [Українська](README.uk.md)

Không Python, không bot API, không môi trường chạy bên ngoài. Một tệp nhị phân Go tĩnh duy nhất đăng nhập vào tài khoản người dùng Telegram qua MTProto và lưu trữ các tệp tùy ý dưới dạng tải lên theo khối trong một kênh riêng tư.

## Chức năng

- Đăng nhập vào **tài khoản người dùng** Telegram (số điện thoại -> mã đăng nhập -> mật khẩu 2FA tùy chọn), mô phỏng ứng dụng khách Telegram Desktop chính thức, giúp giữ phiên ổn định và tránh xung đột đăng xuất với các ứng dụng khách khác.
- Lưu trữ các tệp tùy ý dưới dạng **tải lên theo khối** trong một kênh riêng tư, vượt qua giới hạn kích thước của bot. Mỗi tài liệu được lưu chứa tối đa 1999 MiB, và các tệp lớn hơn được tự động chia nhỏ.
- Tạo hoặc tái sử dụng **kênh lưu trữ** riêng của chính nó, được gắn thẻ bằng một hậu tố có thể cấu hình, và chỉ chọn các kênh do tài khoản của bạn tạo (hoặc kênh bạn chỉ định bằng `--channel-id`).
- Chia nhỏ các tệp **có kích thước bất kỳ** thành nhiều tài liệu được liên kết bằng một manifest, nên giới hạn trên mỗi tệp không bao giờ hạn chế một đối tượng đơn lẻ, và các phần được ghép lại và kiểm tra tính toàn vẹn khi tải xuống.
- Xác minh tính toàn vẹn bằng một **sha256** đã lưu, được kiểm tra tự động khi tải xuống, và lệnh `verify` kiểm tra lại một đối tượng đã lưu mà không ghi ra đĩa.
- **Mã hóa phía máy khách** tùy chọn bằng [age](https://age-encryption.org) (chọn tham gia, mặc định tắt), giữ cho phần tải trọng riêng tư khỏi máy chủ.
- **Truyền luồng** một đối tượng trực tiếp từ stdin (`upload --stdin`) hoặc ra stdout (`download --stdout`), nhờ đó bên tạo hoặc bên nhận dữ liệu có thể chuyển dữ liệu lớn tùy ý qua `tar` mà không cần lưu tạm toàn bộ đối tượng ra đĩa (khi tải lên, mỗi lần chỉ có một phần được giữ trong thư mục trạng thái).
- Liệt kê các mục đã lưu, chống lại việc điều tiết FLOOD_WAIT, và in JSON máy đọc được ra stdout (mã thoát khác không khi có lỗi) để dễ dàng viết kịch bản.

Được xây dựng trên [`gotd/td`](https://github.com/gotd/td) (MTProto thuần Go).

## Cài đặt

Tải xuống một tệp nhị phân dựng sẵn cho nền tảng của bạn từ [bản phát hành mới nhất](https://github.com/VictorGabriel7Dev/mtproto-store/releases/latest) cho Linux (arm64, armv7, amd64, 386), macOS (amd64, arm64) và Windows (amd64, arm64), mỗi bản phát hành cũng kèm theo `SHA256SUMS.txt`. Các tệp nhị phân Linux tĩnh cũng chạy trên Android. Hoặc biên dịch từ mã nguồn (bên dưới).

## Biên dịch

Cần Go 1.26 trở lên.

```sh
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o mtproto-store .
```

`-ldflags="-s -w" -trimpath` loại bỏ các ký hiệu gỡ lỗi và bảng DWARF (từ khoảng 23 MB xuống 16 MB). Nó biên dịch chéo tĩnh cho bất kỳ nền tảng đích nào (không CGO), và cùng các tệp nhị phân Linux tĩnh đó chạy trên Android (arm64-v8a, armeabi-v7a, x86_64, x86):

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o mtproto-store .
```

### Kích thước tệp nhị phân

| Bản dựng | Kích thước (một kiến trúc) |
|---|---|
| mặc định (`go build`) | ~23 MB |
| `-s -w -trimpath` | ~16 MB |
| như trên, rồi `upx --best --lzma` | ~5-6 MB |

Ngăn xếp MTProto (`gotd/td` cộng với một bộ phân giải ngụy trang TLS mô phỏng Telegram Desktop) chiếm phần lớn kích thước. CI nén các tệp nhị phân phát hành cho Linux bằng **UPX**, vốn tự giải nén khi khởi động với chi phí không đáng kể. Các tệp nhị phân cho macOS và Windows được phát hành ở dạng không nén. Nếu bạn không muốn phân phối các tệp nhị phân đã đóng gói, bản dựng `-s -w` không nén là phương án dự phòng.

## Sử dụng

Mỗi lệnh in một đối tượng JSON duy nhất ra stdout (`"ok": true | false`), trừ `download --stdout`, lệnh này ghi ra chính đối tượng đó.

| Lệnh | Mục đích |
|---|---|
| `send-code --phone <number>` | Bắt đầu đăng nhập, Telegram gửi mã đăng nhập |
| `sign-in --phone <number> --code <code> [--password <2fa>]` | Hoàn tất đăng nhập |
| `bot-login --token <token>` | Đăng nhập dưới dạng bot (hạn chế) |
| `check-auth` (alias `status`) | Báo cáo trạng thái xác thực |
| `init-storage [--title <title>] [--channel-id <id>]` | Tạo hoặc tái sử dụng kênh lưu trữ riêng tư |
| `upload --dir <path> [flags]` | Tải lên các tệp trong một thư mục theo từng phần |
| `upload --stdin --name <name>` | Tải lên một luồng đọc từ stdin dưới dạng một đối tượng duy nhất |
| `download --ref <id> --out <path> [flags]` | Tải xuống một đối tượng đã lưu (được ghép lại và xác minh tính toàn vẹn) |
| `download --ref <id> --stdout` | Ghi một đối tượng đã lưu ra stdout (dữ liệu ra stdout, lỗi ra stderr) |
| `verify --ref <id>` | Kiểm tra lại sha256 của một đối tượng đã lưu mà không ghi ra đĩa (dữ liệu vẫn được truyền) |
| `delete --ref <id>[,<id>...]` | Xóa một hoặc nhiều mục đã lưu (bao gồm cả các phần của một đối tượng bị chia nhỏ) |
| `list-remote` (alias `list-backups`) | Liệt kê các mục đã lưu |
| `meta --ref <id>` | Hiển thị siêu dữ liệu đã lưu của một mục mà không tải xuống |
| `usage` | Báo cáo có bao nhiêu đối tượng và byte đang được lưu trữ |
| `version` (aliases `--version`, `-v`) | In phiên bản và commit của bản dựng |
| `logout` | Kết thúc phiên trên Telegram và xóa phiên cục bộ |

## Cấu hình (môi trường)

| Biến | Mặc định | Ý nghĩa |
|---|---|---|
| `MTPROTO_STORE_STATE` | `$HOME/.mtproto-store` | Thư mục trạng thái (phiên, cấu hình đích, nhật ký) |
| `MTPROTO_STORE_TAG` | `MTPS` | Hậu tố đánh dấu các kênh lưu trữ của công cụ này |
| `MTPROTO_STORE_LABEL` | (không có) | Tên tùy chọn được lưu dưới dạng `label` trong siêu dữ liệu của mỗi mục đã tải lên (được trả về trong `list-remote`) |
| `MTPROTO_STORE_API_ID` | Telegram Desktop | `api_id` của riêng bạn từ my.telegram.org |
| `MTPROTO_STORE_API_HASH` | Telegram Desktop | `api_hash` của riêng bạn |
| `MTPROTO_STORE_CHUNK_MB` | `1900` | Số MiB tối đa mỗi phần, tệp lớn hơn được chia thành các phần cộng với một manifest |
| `MTPROTO_STORE_THREADS` | `4` | Số luồng truyền song song |
| `MTPROTO_STORE_PART_KB` | `512` | Kích thước phần truyền, tính bằng KiB |
| `MTPROTO_STORE_AGE_PASSPHRASE` | (không có) | Cụm mật khẩu [age](https://age-encryption.org) tùy chọn (đối xứng: mã hóa và giải mã) |
| `MTPROTO_STORE_AGE_PASSPHRASE_FILE` | (không có) | Đọc cụm mật khẩu age từ một tệp thay vì môi trường (giữ nó nằm ngoài `/proc/<pid>/environ`) |
| `MTPROTO_STORE_AGE_RECIPIENT` | (không có) | (Các) khóa công khai age X25519 để mã hóa tới (bất đối xứng) |
| `MTPROTO_STORE_AGE_IDENTITY` | (không có) | Khóa bí mật age X25519, hoặc đường dẫn tới nó, để giải mã |
| `MTPROTO_STORE_REQUIRE_ENCRYPTION` | (không có) | Đặt thành `1` để từ chối lưu trữ hoặc khôi phục bất cứ thứ gì không được mã hóa |
| `MTPROTO_STORE_TIMEOUT_SEC` | `1800` | Thời gian chờ của một lần truyền hoặc liệt kê, tính bằng giây |

**Lưu ý về mã hóa:** Các kênh Telegram không được mã hóa đầu cuối. Hãy đặt `MTPROTO_STORE_AGE_PASSPHRASE` (hoặc `MTPROTO_STORE_AGE_PASSPHRASE_FILE`, hoặc một người nhận) để lưu trữ bản mã, khi đó phần tải trọng riêng tư khỏi máy chủ, mặc dù siêu dữ liệu chú thích (tên, kích thước, nhãn, mã thao tác và thời điểm tải lên) thì không. age là định dạng có xác thực, nên khóa sai hoặc bất kỳ sự can thiệp nào sẽ khiến việc giải mã thất bại thay vì trả về dữ liệu hỏng, và không có mã băm riêng nào của bản rõ được lưu trữ. Hãy giữ cụm mật khẩu hoặc khóa an toàn: nếu không có nó, các đối tượng đã mã hóa không thể khôi phục được.

**Lưu ý về Điều khoản Dịch vụ:** các giá trị mặc định tích hợp mô phỏng ứng dụng khách Telegram Desktop chính thức. Đối với các triển khai của riêng bạn, hãy lấy và đặt `api_id` / `api_hash` của riêng bạn tại <https://my.telegram.org> và xem lại Điều khoản Dịch vụ của Telegram. Bạn chịu trách nhiệm về cách bạn sử dụng tài khoản của mình.

### Phiên và trạng thái

Thư mục trạng thái lưu giữ mọi thứ mà công cụ giữ lại giữa các lần chạy, trong `$MTPROTO_STORE_STATE`:

| Đường dẫn | Nội dung |
|---|---|
| `creds/telegram.session` | **phiên** đã được xác thực |
| `dests/telegram.json` | tham chiếu kênh lưu trữ, cùng với ID, tên và số điện thoại của tài khoản |
| `staging/tg_auth.json` | trạng thái đăng nhập ngắn hạn (giữa `send-code` và `sign-in`) |
| `staging/*.mtps` | các tệp tải lên tạm thời, bị xóa khi quá trình tải lên kết thúc |
| `logs/progress-*.json` | tiến trình theo từng thao tác |

**Phiên là một thông tin xác thực nhạy cảm**: bất kỳ ai có thể đọc được nó đều kiểm soát tài khoản, mà không cần mật khẩu hay lời nhắc 2FA. Công cụ tạo thư mục `0700` (thư mục đã tồn tại giữ nguyên quyền của nó) và ghi phiên `0600`, nhưng sự bảo vệ thực sự nằm ở *nơi* bạn trỏ `MTPROTO_STORE_STATE` tới. Hãy giữ nó trên bộ lưu trữ riêng tư. Cụ thể trên Android, hãy ưu tiên bộ lưu trữ **Credential-Encrypted** (ví dụ dưới `/data/misc_ce/<user>`), vốn chỉ được mở khóa sau khi người dùng xác thực, hơn là bộ lưu trữ **Device-Encrypted** (ví dụ `/data/adb`, có thể đọc được trước lần mở khóa đầu tiên).

## Ghi công

Phần lõi của công cụ này ban đầu được viết bởi **Ash ([@ash-iir](https://github.com/ash-iir))**, người đã thiết kế ứng dụng khách lưu trữ MTProto được biên dịch mà nó dựa trên. Toàn bộ công lao cho tác phẩm gốc thuộc về tác giả của nó. Kho lưu trữ này trích xuất, gỡ bỏ thương hiệu và tổng quát hóa công việc đó thành một công cụ độc lập, có thể tái sử dụng.

## Tác nhân AI

Dự án này hoan nghênh những người đóng góp là AI và tác nhân. Công cụ này chạy không giao diện và có thể viết kịch bản: mỗi lệnh trả lời bằng JSON (`"ok": true | false`), được đặc tả trong [CONTRACT.md](CONTRACT.md) và giải thích cho việc tự động hóa trong [docs/AI-AGENTS.md](docs/AI-AGENTS.md). Các thay đổi do tác nhân tạo ra phải đạt cùng tiêu chuẩn rà soát như của con người, xem [CONTRIBUTING.md](CONTRIBUTING.md).

## Tài liệu

Tài liệu đầy đủ nằm trong [Wiki](https://github.com/VictorGabriel7Dev/mtproto-store/wiki), mỗi ngôn ngữ một trang. Hợp đồng lệnh máy đọc được nằm trong [CONTRACT.md](CONTRACT.md), lịch sử phiên bản trong [CHANGELOG.md](CHANGELOG.md), và hướng dẫn báo cáo trong [SECURITY.md](SECURITY.md). Mọi trang wiki trừ hợp đồng lệnh đều được dịch, hãy chọn ngôn ngữ của bạn ở đầu trang.

## Xem thêm

- [build.prop](https://github.com/VictorGabriel7Dev/build.prop): một kho lưu trữ dữ liệu `build.prop` Pixel thật, có thể duyệt và tự động cập nhật.

## Liên hệ

- https://victorgabriel.dev
- **Dự án:** https://victorgabriel.dev/projetos/mtproto-store/
- **GitHub:** @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
- **Telegram:** @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
- **Discord:** @VictorGabriel.dev https://discord.com/users/1481407654458036265
- **LinkedIn:** in/victorgabriel-dev https://www.linkedin.com/in/victorgabriel-dev
- **Instagram:** @VictorGabriel_Dev https://www.instagram.com/VictorGabriel_Dev
- **WhatsApp:** @VictorGabriel_Dev https://wa.me/@VictorGabriel_Dev
- **E-mail:** contato@victorgabriel.dev

## Giấy phép

**AGPL-3.0-or-later**, (C) Ash ([@ash-iir](https://github.com/ash-iir)) và những người đóng góp. Xem [LICENSE](LICENSE). Việc chạy một phiên bản đã sửa đổi như một dịch vụ mạng buộc bạn phải cung cấp mã nguồn của nó.

## Thương hiệu

Telegram là thương hiệu của Telegram FZ-LLC. MTProto là một giao thức do Telegram phát triển. Dự án này độc lập và không liên kết với, không được chứng thực bởi, cũng không được tài trợ bởi Telegram. Tất cả các tên và thương hiệu khác là tài sản của các chủ sở hữu tương ứng.

## Thẻ

`telegram` `mtproto` `gotd` `cloud-storage` `object-storage` `unlimited-storage` `cli` `golang` `static-binary` `cross-platform` `self-hosted` `file-storage` `chunked-upload` `encryption` `mtproto-store`
