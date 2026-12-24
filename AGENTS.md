# AGENTS.md — Hướng dẫn làm việc cho Automation Engine Node (`aenode`)

> **Nguyên tắc:** File này là **rào chắn mềm** cho dự án `aenode`. Mọi quy tắc lặp lại từ lần thứ 2 trở đi phải được chuyển thành **rào chắn cứng** (linter, typecheck, test, CI).

---

## 1. Tổng quan dự án

- **Tên dự án:** Automation Engine Node (`aenode`)
- **Mục tiêu:** Edge server điều khiển và tự động hóa cục bộ (giao tiếp ESP32 qua MQTT/HTTP, lưu trữ SQLite, kết nối tunnel lên Cloud và phục vụ giao diện quản trị Web nhúng).
- **Tech stack:**
  - **Backend:** Go, Chi router, SQLite pure Go (`modernc.org/sqlite`, không CGO), Mochi MQTT broker nhúng, mTLS/PKI, UUIDv7.
  - **Frontend (`web/`):** Vite + React + TypeScript + Tailwind CSS v4 + shadcn/ui + `react-router`.
- **Package manager / Runtime:** `go`, `npm` (trong `web/`).

## 2. Lệnh kiểm tra bắt buộc (Verification Commands)

Trước khi báo hoàn thành bất kỳ thay đổi nào, agent **phải** tự chạy và đảm bảo tất cả lệnh tương ứng đều pass:

```bash
# Backend Go (bắt buộc với mọi thay đổi Go)
go vet ./... && go test ./... && go build ./cmd/server

# Frontend Web (bắt buộc khi sửa web/)
cd web && npm run lint && npm run typecheck && npm run build
```

> **Lưu ý embed:** Khi sửa `web/`, cần chạy `npm run build` trước khi `go build ./cmd/server` (hoặc chạy `make docker-build`) để `web/embed.go` nhúng bản build mới nhất vào binary Go.

## 3. Kiến trúc & Cấu trúc thư mục cô lập

### Backend (`internal/`)
- `internal/modules/<tên>/`: Mỗi domain nghiệp vụ là một module riêng (`activitylog`, `apikey`, `auditlog`, `auth`, `automation`, `controller`, `device`, `iopoint`, `operation`, `overview`, `role`, `system`, `user`, `zone`).
- `internal/transport/`: HTTP router/middleware (`http/`), MQTT broker (`mqtt/`), Cloud reverse proxy tunnel (`tunnel/`).
- `internal/database/`: Kết nối SQLite và migrations (`sql/`).
- `internal/middleware/`: HTTP middlewares (`auth.go`, `audit.go`, `logging.go`, `cors.go`).
- `internal/platform/`: Hạ tầng dùng chung (`daemon/`, `dbutil/`, `eventbus/`, `optional/`, `pki/`, `response/`).
- `internal/config/`, `internal/discovery/`, `internal/logger/`.

### Frontend (`web/src/`)
```text
web/src/
├── app/          # router.tsx và cấu hình provider gốc
├── layouts/      # app-shell.tsx (Sidebar desktop, Bottom Tab Bar mobile)
├── features/     # Mỗi màn hình là 1 module cô lập: auth, overview, operations, automations, system, settings
├── shared/       # api-client.ts, ws-client.ts, formatters, components/ui/* dùng chung
└── i18n/         # en.json, vi.json và useI18n() (mặc định theo trình duyệt: vi nếu bắt đầu bằng vi, fallback en)
```

### Quy tắc ranh giới (Boundary Rules)
1. **Cô lập feature/module:** Code trong `web/src/features/[A]` không được import trực tiếp file nội bộ của `web/src/features/[B]`. Trong Go, giao tiếp giữa các `internal/modules/*` đi qua interface/service công khai, không truy cập chéo repository nội bộ.
2. **Không viết lan man:** Thêm tính năng mới → tạo hoặc mở rộng đúng 1 module/feature tương ứng; không đặt business logic của feature vào `web/src/shared/`.
3. **Bản đồ tính năng:** Luôn tra [FEATURE_MAP.md](./FEATURE_MAP.md) trước khi tìm file hoặc sửa bug, và cập nhật lại nếu thêm/đổi màn hình, route, hoặc API endpoint.
4. **Tra cứu code:** Dùng MCP CodeGraph (`codegraph_explore` hoặc `codegraph explore`) trước khi đọc file hoặc tìm kiếm nếu có thư mục `.codegraph/`.

### Quy ước API & UI đặc thù của `aenode`
- **Chuẩn error response:** Trả về object chứa `code` để client tự dịch i18n:
  `{"success": false, "error": {"code": "...", "message": "..."}}`
- **Nested Relations trong API GET (`list` & `get`):** Nhúng object quan hệ thu gọn dạng `{id, name}` (ví dụ: User → `role`, Zone → `type`, Controller → `type`, `zone`, Rule conditions → `target`, Rule/Scene actions → `target` cho iopoint và `scene` cho `run_scene`) để client hiển thị trực tiếp mà không phải gọi thêm API phụ. Khi create/update, client truyền ID (`role_id`, `type_id`, `zone_id`, `target_id`).
- **Available / Options Entities (`GET .../options/<name>`):** Mọi luồng chọn/gán quan hệ (gán kịch bản vào quy tắc/kịch bản, gán IO Point vào thiết bị, chọn khu vực cha...) phải dùng endpoint dạng `GET .../options/<name>` kèm query filter để backend loại trừ trước các mục đã gán hoặc gây xung đột/vòng lặp (ví dụ: `GET /api/v1/automation/options/scenes` hỗ trợ `rule_id`, `scene_id` kèm loop-guard, `exclude_ids`; `GET /api/v1/zones/options/parents`). Không trả danh sách tổng chưa lọc để client tự lọc.
- **Phân trang Cursor (`cursor` + `limit=50`, không `COUNT(*)`):** Mọi API danh sách (`list` và `.../options/<name>`) mặc định `limit=50` (max `100`), dùng cursor theo `id` (UUIDv7), query `LIMIT limit + 1` để trả `meta: { limit, next_cursor, has_more }` và **không đếm `COUNT(*)`**. Trên `web/`: giao diện Nhật ký dùng phân trang Trước/Sau theo cursor (không hiển thị tổng); tất cả danh sách, grid và Combobox/Select gọi API khác đều dùng load-more khi scroll gần cuối.
- **Quyền truy cập chéo domain:** Không gọi trực tiếp API của domain khác (vd: màn hình `automation` không gọi `/api/v1/io-points` của `controller`; `devices`/`controllers` không gọi `/api/v1/zones` của `zone`). Mỗi domain phải có endpoint `GET .../options/<name>` riêng gắn đúng quyền của domain đó và chỉ trả DTO rút gọn (vd: `/api/v1/automation/options/io-points`, `/api/v1/devices/options/zones`, `/api/v1/controllers/options/zones`).
- **Xử lý `401` tập trung:** Thực hiện qua `web/src/shared/lib/api-client.ts` để điều hướng về `/login`.

## 4. Quy tắc viết code & Chú thích

- **Giới hạn độ dài file:** Dưới 500 dòng; tách file/component con khi vượt ngưỡng hoặc có nhiều hơn 2 phần logic độc lập.
- **Không viết comment thừa:** Chỉ comment *tại sao* khi có ràng buộc kỹ thuật đặc biệt; không viết comment mô tả lại điều code đã thể hiện.
- **Không tự suy diễn lệnh cấm vĩnh viễn:** Không tự ý ghi comment kiểu *"NEVER do X"* vào source code chỉ từ một góp ý đơn lẻ.
- **Giữ hiệu năng & tránh pattern lỗi ngầm:**
  - **Go:** Không dùng driver SQLite cần CGO (chỉ dùng `modernc.org/sqlite`); không ghép chuỗi SQL thủ công; không trả lỗi HTTP thô thiếu `code`.
- **Web (`web/`):**
  - Không lạm dụng `useEffect` cho derived state; không thêm thư viện chart/i18n nặng khi SVG/context thuần đáp ứng đủ; không hiển thị dữ liệu kỹ thuật thô (UUID, raw enum, boolean, raw JSON) lên UI chính.
  - **Tìm kiếm (Search & Combobox):** Mọi ô search và `Combobox` có tìm kiếm phải debounce (mặc định `300ms` qua `useDebouncedValue` ở `web/src/shared/hooks/use-debounced-value.ts`) và gọi API tìm kiếm phía server (`?search=...`), không lọc client-side trên danh sách chưa giới hạn. Mọi ô tìm kiếm thuần phải dùng `t.common.search` (`"Tìm kiếm"` / `"Search"`, không dấu `...`) thay vì tạo key placeholder riêng theo từng màn hình.
  - **Chuẩn `shadcn/ui` (`radix-luma`):** Mọi UI primitive (Card, Badge, Alert, Empty, Dialog, Drawer, AlertDialog, Table, Field, Input, Textarea, Select, Switch, Checkbox, ToggleGroup, Collapsible, Separator, Skeleton, Spinner) **bắt buộc** cài bằng CLI `cd web && npx shadcn@latest add <component> --yes`, không tự code lại component thô bằng HTML/div.
  - **Không sửa file sinh từ `shadcn`:** Không chỉnh sửa tay các file trong `web/src/components/ui/*`, `web/src/index.css`, và `web/src/lib/utils.ts` (trừ khi chạy lại CLI có chủ đích).
  - **Composition:** Dùng `FieldGroup`/`Field`/`FieldLabel` cho form, `Card`/`CardHeader`/`CardContent` cho card, `gap-*` thay cho `space-y-*`, `data-icon` cho icon trong `Button`, và màu semantic (`bg-primary`, `text-muted-foreground`, v.v.).

## 5. Quy trình tự kiểm chứng (Verification Loop)

1. Đọc [FEATURE_MAP.md](./FEATURE_MAP.md) để định vị chính xác module/feature cần sửa.
2. Viết/sửa code trong phạm vi module/feature mục tiêu.
3. Chạy toàn bộ **Lệnh kiểm tra bắt buộc** ở Mục 2.
4. Khi có thay đổi runtime, API hoặc UI: tự khởi chạy server (`go run ./cmd/server` hoặc `make docker-run`), tái hiện luồng người dùng thật (gọi endpoint / thao tác UI) và kiểm tra log lỗi tại `data/logs/` trước khi báo xong.
5. Cập nhật [FEATURE_MAP.md](./FEATURE_MAP.md) nếu cấu trúc tính năng, route hoặc endpoint thay đổi.

## 6. Những việc KHÔNG được làm

- Không bỏ qua lỗi lint/typecheck/test hoặc tắt rule bằng annotation ignore (`//nolint`, `@ts-ignore`, `eslint-disable`) khi chưa có lý do rõ ràng.
- Không sửa code ngoài phạm vi feature/module được giao khi chưa cần thiết.
- Không tự ý thêm dependency nặng khi chưa kiểm tra tác động tới binary/bundle.
