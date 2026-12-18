# FEATURE_MAP.md — Bản đồ tính năng Automation Engine Node (`aenode`)

> **Mục tiêu:** Giúp AI agent định vị chính xác nơi chứa code Go backend, giao diện Web (`web/`), route và endpoint API của từng tính năng trước khi sửa code hoặc tái hiện bug.

---

## 1. Bản đồ tổng quan theo Tính năng / Màn hình

| Tính năng / Màn hình | Backend Go (`internal/modules/`) | Frontend Web (`web/src/features/`) | Route Web / API Endpoint (`/api/v1`) | Ghi chú phụ thuộc |
| :--- | :--- | :--- | :--- | :--- |
| **Đăng nhập / Phiên** | `auth/` | `auth/` | Web: `/login` · API: `/api/v1/auth/*` | Dùng `shared/lib/api-client.ts` (xử lý `401`) |
| **Tổng quan (Mission Control)** | `overview/` | `overview/` | Web: `/` · API: `/api/v1/overview` | Tổng hợp `device`, `controller`, `zone`, `system` |
| **Vận hành & Thiết bị** | `operation/`, `device/`, `iopoint/`, `zone/` | `operations/` | Web: `/operations`, `/devices` · API: `/api/v1/operations`, `/api/v1/devices/*`, `/api/v1/zones/*`, `/api/v1/io-points/*` | `/operations` thuần điều khiển; `/devices` quản lý Device, Zone và gắn IO Point |
| **Tự động hóa (Rules & Scenes)** | `automation/` | `automations/` | Web: `/automations` · API: `/api/v1/automation/rules/*`, `/api/v1/automation/scenes/*`, `/api/v1/automation/logs`, `/api/v1/automation/server-time` | Có loop-guard ở `GET /scenes/available` |
| **Bộ điều khiển & Nhật ký** | `controller/`, `iopoint/`, `auditlog/`, `activitylog/` | `system/` | Web: `/controllers`, `/logs` · API: `/api/v1/controllers/*`, `/api/v1/io-points/*`, `/api/v1/system/audit-logs/*`, `/api/v1/activity-logs/*` | Bao gồm duyệt Pairing ESP32, test IO Points, Runtime Config |
| **Cài đặt & Quản trị** | `user/`, `role/`, `zone/`, `device/`, `controller/`, `system/` | `settings/` | Web: `/settings`, `/settings/users`, `/settings/zone-types`, `/settings/device-types`, `/settings/controller-types`, `/settings/cloud`, `/settings/backup` · API: `/api/v1/users/*`, `/roles/*`, `/zone-types/*`, `/device-types/*`, `/controller-types/*`, `/system/cloud-config`, `/system/backup/*` | Tài khoản, phân quyền Role, danh mục Types, Cloud Tunnel, Sao lưu |
| **Nhật ký hoạt động** | `activitylog/` | *(Hiển thị trong Overview/Operations)* | API: `/api/v1/activity-logs/*` | Read-only |

---

## 2. Chi tiết các luồng phức tạp

### Tự động hóa (`automation`)
- **Backend:** `internal/modules/automation/` (`engine.go`, `evaluator.go`, `scheduler.go`, `scene_runner.go`, `handler.go`, `scene_handler.go`)
- **Frontend:** `web/src/features/automations/automations-page.tsx`
- **Lưu ý tái hiện:** Scene hỗ trợ `trigger`, `pause`, `resume`, `stop`; mọi luồng chọn scene lồng nhau phải gọi `GET /api/v1/automation/scenes/available` để tránh vòng lặp.

### Controller Pairing & Runtime Config (`controller`)
- **Backend:** `internal/modules/controller/` (`handler.go`, `handler_config.go`, `handler_runtime_config.go`, `config_compiler.go`, `pairing_store.go`, `presence_worker.go`)
- **Public handshake (ESP32):** `/api/v1/public/controller-pairings/*`
- **Quản trị & Config:** `/api/v1/controllers/*`, `/api/v1/controllers/{id}/config/*`, `/api/v1/controllers/{id}/runtime-config/*`, `/api/v1/controllers/{id}/firmware`, `/api/v1/controllers/{id}/firmware/binary`

---

## 3. Luồng dùng chung (Shared / Cross-cutting)

| Thành phần dùng chung | Vị trí trong code | Phạm vi sử dụng |
| :--- | :--- | :--- |
| **HTTP Router & SPA Embed** | `internal/transport/http/router.go`, `web/embed.go` | Định tuyến `/api/v1/*`, `/health` và phục vụ static SPA |
| **Auth & Permission Middleware** | `internal/middleware/auth.go` | Xác thực JWT / API Key / Cloud Token và kiểm tra quyền |
| **SQLite & Migrations** | `internal/database/database.go`, `migrations.go`, `sql/` | Lưu trữ pure Go (`modernc.org/sqlite`) |
| **Logger** | `internal/logger/`, `data/logs/` | Ghi log runtime theo ngày (`node-YYYY-MM-DD.log`) |
| **Web API & WS Client** | `web/src/shared/lib/api-client.ts`, `ws-client.ts` | Fetch chuẩn, tự bắt `401` về `/login`, WebSocket `/api/v1/ws` |
| **Web App Shell & i18n** | `web/src/layouts/app-shell.tsx`, `web/src/i18n/` | Layout responsive + đa ngôn ngữ `en.json` / `vi.json` |

---

## 4. Quy tắc cập nhật bản đồ

- Thêm module Go mới trong `internal/modules/` hoặc feature Web mới trong `web/src/features/` → cập nhật ngay **Mục 1**.
- Đổi route Web (`/app/router.tsx`) hoặc route API (`/internal/transport/http/router.go`) → cập nhật đồng thời trong cùng commit/PR.
