# Automation Engine Node

Bộ cài đặt chính thức cho **Automation Engine Node** (macOS, Linux, Windows).

## Hướng dẫn nhanh

**1. Cài đặt** (tạo `./aenode` tại thư mục hiện tại, tự cấu hình `PATH`/symlink):

macOS / Linux:

```bash
curl -fsSL https://raw.githubusercontent.com/kansoft-cloud/aenode/main/install.sh | sh
```

Alpine Linux (mặc định dùng `wget`):

```sh
wget -qO- https://raw.githubusercontent.com/kansoft-cloud/aenode/main/install.sh | sh
```

*(Nếu Alpine tối giản chưa có chứng chỉ HTTPS, chạy `apk add --no-cache ca-certificates` trước.)*

Windows (PowerShell):

```powershell
irm https://raw.githubusercontent.com/kansoft-cloud/aenode/main/install.ps1 | iex
```

Windows (CMD):

```bat
powershell -NoProfile -ExecutionPolicy Bypass -Command "irm https://raw.githubusercontent.com/kansoft-cloud/aenode/main/install.ps1 | iex"
```

*(Windows: mở terminal mới sau khi cài xong.)*

**2. Cấu hình `.env` (tùy chọn):** Đã tạo sẵn `./aenode/.env` từ `env.example`. Sửa `PORT=80` nếu muốn truy cập `http://ae.local` không cần `:8080`.

**3. Khởi chạy:**

Chạy nền dạng service (tự chạy lại khi mở máy):

```bash
aenode start
```

Hoặc chạy trực tiếp trên terminal:

```bash
aenode
```

**4. Truy cập:** **http://ae.local:8080** (`http://ae.local` nếu `PORT=80`).

- **Tài khoản mặc định lần đầu:** `admin` / `Admin@123`.
- Nên đổi mật khẩu sau khi đăng nhập, hoặc chỉnh `ADMIN_DEFAULT_USERNAME` và `ADMIN_DEFAULT_PASSWORD` trong `./aenode/.env` **trước lần khởi chạy đầu tiên** (khi DB đã tạo tài khoản admin rồi, sửa `ADMIN_DEFAULT_PASSWORD` trong `.env` sẽ không ghi đè mật khẩu cũ).

---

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

## Giải thích biến cấu hình (`.env`)

File `.env` và thư mục dữ liệu `data/` nằm ngay trong thư mục `aenode/`. Sau khi sửa `.env`, chạy `aenode restart` để áp dụng.

| Biến | Mặc định | Ý nghĩa |
| :--- | :--- | :--- |
| `PORT` | `8080` | Port HTTP của Node. Đặt `80` để truy cập `http://ae.local` không cần `:8080` |
| `DATA_DIR` | `data` | Thư mục lưu DB (`node.db`), `logs/`, `pki/`. Đường dẫn tương đối tính theo vị trí binary |
| `JWT_SECRET` | *(chuỗi mẫu)* | Khóa ký JWT xác thực phiên đăng nhập; nên đổi thành chuỗi ngẫu nhiên bảo mật |
| `ADMIN_DEFAULT_USERNAME` | `admin` | Tên đăng nhập tài khoản admin khởi tạo lần đầu khi chưa có DB |
| `ADMIN_DEFAULT_PASSWORD` | `Admin@123` | Mật khẩu tài khoản admin khởi tạo lần đầu khi chưa có DB |
| `LOG_RETENTION_DAYS` | `30` | Số ngày lưu giữ file log trước khi tự dọn |
| `NODE_NAME` | `Automation Engine` | Tên hiển thị của Node trong LAN và giao diện (để trống tự lấy `Automation Engine (<hostname>)`) |
| `SERVER_ID` | *(tự sinh)* | Mã định danh duy nhất của Node; để trống sẽ tự sinh theo máy/DB |
| `DISCOVERY_ENABLED` | `true` | Bật/tắt quảng bá Node trong mạng LAN (mDNS + UDP discovery) |
| `DISCOVERY_PORT` | `41235` | Port UDP lắng nghe gói dò tìm thiết bị trong LAN |
| `MDNS_HOST` | `ae` | Tên miền `.local` (`ae` -> `ae.local`). Đặt `auto` hoặc để trống nếu chạy nhiều Node cùng LAN |
| `MDNS_IFACES` | *(tự động)* | Danh sách card mạng cho mDNS (vd `en0` hoặc `eth0,wlan0`). Để trống tự lọc bỏ card ảo |
| `MQTT_ENABLED` | `true` | Bật/tắt MQTT broker nhúng cho controller kết nối |
| `MQTT_PORT` | `1883` | Port TCP của MQTT broker |
| `MQTT_TLS_PORT` | `8883` | Port TLS/mTLS của MQTT broker |
| `MQTT_ADMIN_USERNAME` | `admin` | Tên đăng nhập quản trị MQTT nội bộ |
| `MQTT_ADMIN_PASSWORD` | `admin123` | Mật khẩu quản trị MQTT nội bộ |
| `MQTT_BROKER_URL` | *(tự động)* | URL MQTT quảng bá cho controller (vd `tcp://192.168.1.100:1883`); để trống tự lấy IP LAN |
| `CLOUD_URL` | `https://ae.kansoft.cloud` | Địa chỉ Cloud Platform; đặt `CLOUD_URL=` (rỗng) để tắt kết nối Cloud |
| `CLOUD_NODE_TOKEN` | *(trống)* | Token ghép nối Node với Cloud Platform |

## Cập nhật & Cài phiên bản cụ thể

### Cập nhật bản mới nhất

Chạy lại lệnh cài đặt ở **Bước 1**. Trên macOS / Linux, bộ cài sẽ:
- Tự phát hiện thư mục `aenode` đã cài (thư mục hiện tại, `/usr/local/bin/aenode`, hoặc trong `PATH`). Dùng `AE_INSTALL_DIR=...` nếu muốn cài bản mới ở thư mục khác.
- So sánh SHA256 trước khi tải và bỏ qua nếu đã ở bản mới nhất (dùng `AE_FORCE=1` để ép ghi đè).
- **Giữ nguyên `.env` cùng thư mục `data/`**; tự dừng và khởi động lại service nếu đang chạy (tự khôi phục binary cũ nếu khởi động lại thất bại).

### Cài phiên bản cụ thể

- **macOS / Linux:**

```bash
AE_VERSION=v1.0.0 curl -fsSL https://raw.githubusercontent.com/kansoft-cloud/aenode/main/install.sh | AE_VERSION=v1.0.0 sh
```

- **Windows (PowerShell):**

```powershell
$env:AE_VERSION="v1.0.0"; irm https://raw.githubusercontent.com/kansoft-cloud/aenode/main/install.ps1 | iex
```
