# AGENTS.md — Hướng dẫn làm việc cho AI Agent

> **Cách dùng:** Copy file này vào thư mục gốc của dự án mới, điền các phần `[...]` cho đúng với tech stack thực tế, và xóa các ghi chú hướng dẫn thừa.
> **Nguyên tắc:** File này là **rào chắn mềm** — giữ thật ngắn gọn, rõ ràng. Mọi quy tắc lặp lại từ lần thứ 2 trở đi phải được chuyển thành **rào chắn cứng** (linter, typecheck, test, CI).

---

## 1. Tổng quan dự án

- **Tên dự án:** `[Tên dự án]`
- **Mục tiêu:** `[Mô tả ngắn gọn trong 1-2 câu]`
- **Tech stack:** `[VD: Next.js + TypeScript / Python FastAPI / Go / ...]`
- **Package manager / Runtime:** `[VD: pnpm / uv / go]`

## 2. Lệnh kiểm tra bắt buộc (Verification Commands)

Trước khi báo hoàn thành bất kỳ thay đổi nào, agent **phải** tự chạy và đảm bảo tất cả lệnh sau đều pass:

```bash
# Cài đặt dependencies (nếu cần)
[lệnh install]

# Kiểm tra kiểu dữ liệu & lint (rào chắn cứng)
[lệnh typecheck]
[lệnh lint]

# Chạy test
[lệnh test]

# Build kiểm tra
[lệnh build]
```

## 3. Kiến trúc & Cấu trúc thư mục cô lập

Dự án tổ chức code theo **feature/domain cô lập** (mỗi tính năng nằm gọn trong một thư mục riêng để đường đi ngắn nhất cũng là kiến trúc đúng):

```text
src/
├── features/
│   ├── [feature-a]/        # Toàn bộ UI, logic, state, types, tests của feature-a
│   └── [feature-b]/        # Toàn bộ UI, logic, state, types, tests của feature-b
├── shared/                 # Chỉ chứa utility/UI dùng chung thực sự ổn định
└── app/ (hoặc entrypoints/)# Định tuyến và lắp ghép các feature
```

### Quy tắc ranh giới (Boundary Rules)
1. **Cô lập feature:** Code trong `features/[A]` không được import trực tiếp file nội bộ của `features/[B]` (chỉ giao tiếp qua public entrypoint hoặc `shared/` nếu thực sự cần).
2. **Không viết lan man:** Thêm tính năng mới → tạo hoặc mở rộng đúng 1 thư mục feature tương ứng; không rải logic nghiệp vụ vào `shared/` hay thư mục gốc.
3. **Bản đồ tính năng:** Luôn tra [FEATURE_MAP.md](./FEATURE_MAP.md) trước khi tìm file hoặc sửa bug, và cập nhật lại nếu thêm/đổi màn hình, route, hoặc entrypoint.

## 4. Quy tắc viết code & Chú thích

- **Không viết comment thừa:** Cấm viết comment giải thích những gì code đã tự thể hiện (lịch sử sửa đổi, mô tả từng dòng). Chỉ comment khi cần giải thích *tại sao* có một ràng buộc kỹ thuật đặc biệt.
- **Không tự suy diễn lệnh cấm vĩnh viễn:** Không tự ý ghi comment kiểu *"NEVER do X"* vào codebase chỉ từ một góp ý PR đơn lẻ.
- **Giữ hiệu năng & tránh pattern lỗi ngầm:** `[Điền các pattern bị cấm ở stack này — VD: cấm dùng useEffect cho derived state, cấm import thư viện nặng vào luồng UI chính...]`

## 5. Quy trình tự kiểm chứng (Verification Loop)

1. Đọc [FEATURE_MAP.md](./FEATURE_MAP.md) để định vị chính xác nơi cần sửa.
2. Viết/sửa code trong phạm vi thư mục feature mục tiêu.
3. Chạy toàn bộ **Lệnh kiểm tra bắt buộc** ở Mục 2.
4. Nếu có UI/API: tự khởi chạy app, tái hiện luồng người dùng thật (bấm thao tác / gọi endpoint / kiểm tra console & log lỗi) trước khi kết luận xong.
5. Cập nhật `FEATURE_MAP.md` nếu cấu trúc tính năng thay đổi.

## 6. Những việc KHÔNG được làm

- Không bỏ qua lỗi lint/typecheck hoặc tắt rule bằng comment ignore (`@ts-ignore`, `eslint-disable`, `# noqa`) nếu chưa có lý do rõ ràng.
- Không sửa code ngoài phạm vi feature được giao khi chưa cần thiết.
- Không tự ý thêm dependency nặng khi chưa kiểm tra tác động.
