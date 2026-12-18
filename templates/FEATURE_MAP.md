# FEATURE_MAP.md — Bản đồ tính năng dự án

> **Cách dùng:** Copy file này vào thư mục gốc của dự án mới (cùng với `AGENTS.md`).
> **Mục tiêu:** Giúp AI agent định vị chính xác nơi chứa code, giao diện, điểm vào (entrypoint), phím tắt hoặc thẻ DOM/selector của từng tính năng mà không phải đoán mò hay quét toàn bộ repo. Khi có lỗi (kèm ảnh chụp màn hình hoặc mô tả), agent tra bảng này để tái hiện và sửa đúng chỗ.

---

## 1. Bản đồ tổng quan theo Tính năng / Màn hình

| Tính năng / Màn hình | Đường dẫn thư mục (Code) | Route / Endpoint / CLI | Điểm nhận diện (DOM / TestID / Keybind / Log) | Ghi chú phụ thuộc |
| :--- | :--- | :--- | :--- | :--- |
| `[VD: Đăng nhập]` | `src/features/auth/` | `/login` · `POST /api/auth/login` | `[data-testid="login-form"]` | Dùng `shared/api-client` |
| `[VD: Bảng điều khiển]` | `src/features/dashboard/` | `/dashboard` | `[data-testid="dashboard-grid"]` · Phím `G + D` | Độc lập |
| `[Tên tính năng]` | `src/features/[tên]/` | `[route hoặc command]` | `[selector / shortcut / log tag]` | `[phụ thuộc nếu có]` |

---

## 2. Chi tiết từng Tính năng (Mở rộng khi cần)

> Chỉ ghi chi tiết cho các tính năng phức tạp hoặc dễ phát sinh bug khi tái hiện.

### `[Tên tính năng 1 — VD: Quản lý đơn hàng]`
- **Thư mục chính:** `src/features/[tên]/`
- **Các file trọng tâm:**
  - Giao diện / Presentation: `[đường dẫn]`
  - Logic / Service / State: `[đường dẫn]`
  - API / Data adapter: `[đường dẫn]`
  - Test / Verification: `[đường dẫn]`
- **Cách tái hiện nhanh (Repro steps):**
  1. `[Mở route / gọi endpoint / chạy lệnh]`
  2. `[Thao tác hoặc payload mẫu]`
  3. `[Kết quả kỳ vọng & nơi xem log lỗi]`

---

## 3. Luồng dùng chung (Shared / Cross-cutting)

| Thành phần dùng chung | Vị trí trong code | Phạm vi sử dụng |
| :--- | :--- | :--- |
| `[VD: Auth Guard / Middleware]` | `src/shared/auth/` | Bảo vệ các route yêu cầu đăng nhập |
| `[VD: Design System / UI Kit]` | `src/shared/ui/` | Component thuần giao diện, không chứa business logic |
| `[VD: Error Logger]` | `src/shared/logger/` | Ghi nhận và format lỗi runtime |

---

## 4. Quy tắc cập nhật bản đồ

- Thêm feature mới → thêm ngay 1 dòng vào **Mục 1** (và chi tiết ở **Mục 2** nếu luồng phức tạp).
- Đổi route, đổi tên thư mục, đổi `data-testid` hoặc phím tắt → cập nhật đồng thời trong cùng PR/commit.
