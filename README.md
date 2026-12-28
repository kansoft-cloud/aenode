<div align="center">
  <img src="web/public/pwa-192x192.png" alt="Automation Engine Node" width="64" height="64" />
  <h1>Automation Engine Node</h1>
  <p>
    Hệ thống tự động hóa cục bộ gọn nhẹ trong một file binary, đi kèm giao diện <strong>Web PWA</strong> hiện đại.<br />
    Chạy trên mọi hệ điều hành — chỉ cần cài PWA là xong, không cần app native.
  </p>

  <p>
    <img src="https://img.shields.io/badge/Web%20PWA-Cross--Platform-16a34a?style=flat-square" alt="Web PWA Cross-Platform" />
    <img src="https://img.shields.io/badge/Node%20OS-macOS%20%C2%B7%20Linux%20%C2%B7%20Windows-334155?style=flat-square" alt="Node OS" />
    <img src="https://img.shields.io/badge/Client-iOS%20%C2%B7%20Android%20%C2%B7%20Desktop-2563eb?style=flat-square" alt="Client Platforms" />
    <img src="https://img.shields.io/badge/Runtime-Single%20Binary%20%C2%B7%20SQLite%20%2B%20MQTT-0d9488?style=flat-square" alt="Single Binary Runtime" />
  </p>

  <p>
    <a href="#web-pwa">Web PWA</a> ·
    <a href="#tinh-nang">Tính năng</a> ·
    <a href="#huong-dan-nhanh">Hướng dẫn nhanh</a> ·
    <a href="#lenh-cli">Lệnh CLI</a> ·
    <a href="#cau-hinh-env">Cấu hình <code>.env</code></a> ·
    <a href="#cap-nhat">Cập nhật</a>
  </p>
</div>

<table align="center">
  <tr>
    <td width="74%" align="center" valign="middle">
      <img src="docs/images/desktop-pwa.png" alt="Giao diện Desktop Web PWA" width="100%" />
      <br />
      <sub><b>Desktop Web PWA</b> — macOS, Windows, Linux</sub>
    </td>
    <td width="26%" align="center" valign="middle">
      <img src="docs/images/mobile-pwa.png" alt="Giao diện Mobile Web PWA" width="100%" />
      <br />
      <sub><b>Mobile Web PWA</b> — iOS, Android (Standalone)</sub>
    </td>
  </tr>
</table>

<a id="web-pwa"></a>

## Web PWA: Cài một lần, dùng mọi hệ điều hành

Giao diện điều khiển của **Automation Engine Node** là **Web PWA (Progressive Web App)** được tích hợp sẵn bên trong binary — **không phải ứng dụng native** trên App Store hay CH Play.

- **Dùng cho mọi hệ điều hành:** Windows, macOS, Linux, iOS, iPadOS, Android — chỉ cần trình duyệt và cài PWA là dùng ngay.
- **Không qua kho ứng dụng:** Không cần tìm tải app riêng, không chờ duyệt hay cập nhật thủ công trên từng điện thoại hoặc máy tính.
- **Trải nghiệm như ứng dụng độc lập:** Mở toàn màn hình không thanh địa chỉ, có biểu tượng riêng trên màn hình chính hoặc Dock, tối ưu cho cả desktop lẫn cảm ứng di động.
- **Tự động đồng bộ phiên bản:** Khi cập nhật `aenode`, giao diện PWA trên mọi thiết bị tự động nhận bản mới.

### Cách cài đặt Web PWA

- **Desktop (Chrome / Edge):** Mở giao diện Node → bấm biểu tượng **Cài đặt** trên thanh địa chỉ, hoặc vào **Cài đặt → Ứng dụng** ngay trong Node để cài 1 chạm.
- **iOS / iPadOS (Safari):** Mở bằng Safari → bấm nút **Chia sẻ (Share)** → chọn **Thêm vào MH chính (Add to Home Screen)**.
- **Android (Chrome):** Mở bằng Chrome → chọn **Cài đặt ứng dụng** khi trình duyệt gợi ý (hoặc menu `⋮` → **Thêm vào màn hình chính**).

> [!NOTE]
> Trình duyệt yêu cầu ngữ cảnh bảo mật (`HTTPS` — ví dụ truy cập qua **Cloud Tunnel** — hoặc `localhost`) để bật đầy đủ nút cài đặt PWA tự động và Service Worker.

<a id="tinh-nang"></a>

## Tính năng nổi bật

- **Giám sát sức khỏe Node thời gian thực:** Theo dõi CPU, RAM, ổ đĩa, dung lượng database, lưu lượng mạng và trạng thái kết nối tức thì.
- **Điều khiển thiết bị & khu vực tập trung:** Quản lý thiết bị, phân nhóm khu vực và thao tác trực tiếp trên mọi kích thước màn hình.
- **Tự động hóa linh hoạt (Rules & Scenes):** Tạo quy tắc tự động, lịch trình và kịch bản vận hành kèm nhật ký hoạt động chi tiết.
- **Quản lý bộ điều khiển (ESP32):** Hỗ trợ ghép nối (Pairing), cấu hình runtime, kiểm thử IO Point và cập nhật firmware.
- **Cloud Tunnel tích hợp sẵn:** Truy cập Node từ xa qua HTTPS an toàn mà không cần mở port router hay cấu hình DDNS.
- **Gọn nhẹ trong 1 file binary:** Tích hợp sẵn Web PWA, MQTT Broker nội bộ và SQLite — chạy ngay không cần Docker hay DB ngoài.

<a id="huong-dan-nhanh"></a>

## Hướng dẫn nhanh

Bộ cài đặt chính thức cho **Automation Engine Node** hỗ trợ **macOS, Linux, Windows**.

**1. Cài đặt** (tạo `./aenode` tại thư mục hiện tại, tự cấu hình `PATH`/symlink):

macOS / Linux:

```bash
curl -fsSL https://raw.githubusercontent.com/kansoft-cloud/aenode/main/install.sh | sh
```

Windows (PowerShell):

```powershell
irm https://raw.githubusercontent.com/kansoft-cloud/aenode/main/install.ps1 | iex
```

*(Windows: mở terminal mới sau khi cài xong.)*

<details>
<summary>Tùy chọn khác: Alpine Linux &amp; Windows CMD</summary>

Alpine Linux (mặc định dùng `wget`):

```sh
wget -qO- https://raw.githubusercontent.com/kansoft-cloud/aenode/main/install.sh | sh
```

*(Nếu Alpine tối giản chưa có chứng chỉ HTTPS, chạy `apk add --no-cache ca-certificates` trước.)*

Windows (CMD):

```bat
powershell -NoProfile -ExecutionPolicy Bypass -Command "irm https://raw.githubusercontent.com/kansoft-cloud/aenode/main/install.ps1 | iex"
```

</details>

**2. Cấu hình `.env` (tùy chọn):** Đã tạo sẵn `./aenode/.env` từ `env.example` (gồm 5 biến cơ bản: `PORT`, tài khoản admin mặc định, tài khoản MQTT mặc định). Nếu tự sao chép lại mẫu cơ bản:

```bash
cp ./aenode/env.example ./aenode/.env
```

Mặc định `PORT=80` để truy cập gọn `http://ae.local` (trên Linux chạy bằng user thường cần cấp quyền `sudo setcap cap_net_bind_service=+ep ./aenode/aenode`, hoặc đổi `PORT=8080`).

> Cấu hình nâng cao (dev / tùy chỉnh toàn bộ biến hệ thống): xem file [`.env.advanced.example`](https://github.com/kansoft-cloud/aenode/blob/main/.env.advanced.example) trên GitHub để sao chép và cấu hình thêm.

**3. Khởi chạy:**

Chạy nền dạng service (tự chạy lại khi mở máy):

```bash
aenode start
```

Hoặc chạy trực tiếp trên terminal:

```bash
aenode
```

**4. Truy cập:** **http://ae.local** (hoặc **http://ae.local:8080** nếu đổi `PORT=8080`).

- **Tài khoản mặc định lần đầu:** `admin` / `Admin@123`.
- Nên đổi mật khẩu sau khi đăng nhập, hoặc chỉnh `ADMIN_DEFAULT_USERNAME` và `ADMIN_DEFAULT_PASSWORD` trong `./aenode/.env` **trước lần khởi chạy đầu tiên** (khi DB đã tạo tài khoản admin rồi, sửa `ADMIN_DEFAULT_PASSWORD` trong `.env` sẽ không ghi đè mật khẩu cũ).

<a id="lenh-cli"></a>

## Chi tiết lệnh CLI (`aenode`)

| Lệnh | Mô tả |
| :--- | :--- |
| `aenode` | Chạy trực tiếp trên terminal (foreground) |
| `aenode start` | Khởi chạy dạng service nền và tự động chạy khi khởi động máy |
| `aenode stop` | Dừng service và tắt tự khởi động |
| `aenode restart` | Khởi động lại service (dùng sau khi sửa `.env`) |
| `aenode status` | Kiểm tra trạng thái service hiện tại |
| `aenode install` | Tạo lại symlink `/usr/local/bin/aenode` (macOS/Linux) hoặc User `PATH` (Windows) |
| `aenode uninstall` | Dừng service, gỡ symlink/`PATH` và xóa cấu hình service (giữ nguyên `data/`) |
| `aenode update` | Kiểm tra và cập nhật `aenode` (`--check`, `-y`, `--version <tag>`, `--force`) |
| `aenode --help` | Hiển thị danh sách lệnh |

> Nếu đã chạy `aenode uninstall`, chạy lại `./aenode/aenode install` (macOS/Linux) hoặc `.\aenode\aenode.exe install` (Windows) để khôi phục lệnh `aenode`.

<a id="cau-hinh-env"></a>

## Cấu hình `.env`

File `.env` và thư mục dữ liệu `data/` nằm ngay trong thư mục `aenode/`. File `env.example` đi kèm chỉ chứa **5 biến cơ bản** bên dưới để khởi chạy nhanh; toàn bộ biến nâng cao (như `ACTIVITY_*`, `AUDIT_RETENTION_DAYS`, `STARTUP_CONTROLLER_WAIT_TIMEOUT_SEC`, `AE_REPO`, `NO_COLOR`) được giải thích chi tiết bằng tiếng Việt trong [`.env.advanced.example`](https://github.com/kansoft-cloud/aenode/blob/main/.env.advanced.example). Sau khi sửa `.env`, chạy `aenode restart` để áp dụng.

<details>
<summary>Xem đầy đủ bảng giải thích 15 biến cấu hình (.env)</summary>

| Biến | Mặc định | Ý nghĩa |
| :--- | :--- | :--- |
| `PORT` | `80` *(trong `env.example`)* / `8080` *(mặc định code)* | Port HTTP của Node. Đặt `80` để truy cập `http://ae.local` không cần `:8080` |
| `DATA_DIR` | `data` | Thư mục lưu DB (`node.db`), `logs/`, `pki/`. Đường dẫn tương đối tính theo vị trí binary |
| `JWT_SECRET` | *(chuỗi mẫu)* | Khóa ký JWT xác thực phiên đăng nhập; nên đổi thành chuỗi ngẫu nhiên bảo mật |
| `ADMIN_DEFAULT_USERNAME` | `admin` | Tên đăng nhập tài khoản admin khởi tạo lần đầu khi chưa có DB |
| `ADMIN_DEFAULT_PASSWORD` | `Admin@123` | Mật khẩu tài khoản admin khởi tạo lần đầu khi chưa có DB |
| `LOG_RETENTION_DAYS` | `30` | Số ngày lưu giữ file log trước khi tự dọn |
| `DISCOVERY_ENABLED` | `true` | Bật/tắt quảng bá Node trong mạng LAN (mDNS + UDP discovery) |
| `DISCOVERY_PORT` | `41235` | Port UDP lắng nghe gói dò tìm thiết bị trong LAN |
| `MDNS_HOST` | `ae` | Tên miền `.local` (`ae` -> `ae.local`). Đặt `auto` hoặc để trống nếu chạy nhiều Node cùng LAN |
| `MDNS_IFACES` | `auto` | Danh sách card mạng cho mDNS (vd `en0` hoặc `eth0,wlan0`). `auto` hoặc để trống tự lọc bỏ card ảo |
| `MQTT_PORT` | `1883` | Port TCP của MQTT broker |
| `MQTT_TLS_PORT` | `8883` | Port TLS/mTLS của MQTT broker |
| `MQTT_ADMIN_USERNAME` | `admin` | Tên đăng nhập quản trị MQTT nội bộ |
| `MQTT_ADMIN_PASSWORD` | `Admin@123` | Mật khẩu quản trị MQTT nội bộ |
| `CLOUD_URL` | `https://ae.kansoft.cloud` | Địa chỉ Cloud Platform; đặt `CLOUD_URL=` (rỗng) để tắt kết nối Cloud |
| `CLOUD_NODE_TOKEN` | *(trống)* | Token ghép nối Node với Cloud Platform |

</details>

<a id="cap-nhat"></a>

## Cập nhật & Phiên bản

### Cập nhật bản mới nhất

Chạy lại lệnh cài đặt ở **Bước 1**. Trên macOS / Linux, bộ cài sẽ:
- Tự phát hiện thư mục `aenode` đã cài (thư mục hiện tại, `/usr/local/bin/aenode`, hoặc trong `PATH`). Dùng `AE_INSTALL_DIR=...` nếu muốn cài bản mới ở thư mục khác.
- So sánh SHA256 trước khi tải và bỏ qua nếu đã ở bản mới nhất (dùng `AE_FORCE=1` để ép ghi đè).
- **Giữ nguyên `.env` cùng thư mục `data/`**; tự dừng và khởi động lại service nếu đang chạy (tự khôi phục binary cũ nếu khởi động lại thất bại).

<details>
<summary>Cài phiên bản cụ thể (AE_VERSION)</summary>

- **macOS / Linux:**

```bash
AE_VERSION=v1.0.0 curl -fsSL https://raw.githubusercontent.com/kansoft-cloud/aenode/main/install.sh | AE_VERSION=v1.0.0 sh
```

- **Windows (PowerShell):**

```powershell
$env:AE_VERSION="v1.0.0"; irm https://raw.githubusercontent.com/kansoft-cloud/aenode/main/install.ps1 | iex
```

</details>
