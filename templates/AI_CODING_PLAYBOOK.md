# AI Coding Playbook — Bộ nguyên tắc & Quy trình áp dụng cho dự án mới

> Bóc tách từ [videos-summary.md](../docs/videos/videos-summary.md) để dùng chung cùng với [AGENTS.md](./AGENTS.md) và [FEATURE_MAP.md](./FEATURE_MAP.md) khi khởi tạo hoặc tái cấu trúc bất kỳ dự án nào có sự tham gia của AI coding agent.

---

## 1. Vấn đề cốt lõi cần tránh: "Organic Architecture"

- Khi giao toàn quyền cho AI mà không có rào chắn, AI luôn chọn **con đường ngắn nhất** cho từng prompt đơn lẻ.
- Kết quả sau một thời gian ngắn là **kiến trúc tự phát, chắp vá**: code rải rác, phụ thuộc chéo chằng chịt, sửa chỗ này hỏng chỗ khác, cả người lẫn AI đều không dám đụng vào.
- **Giải pháp:** Đầu tư thời gian và token ngay từ đầu để dựng **bản đồ**, **rào chắn cứng**, và **vòng lặp tự kiểm chứng** trước khi chạy đua tính năng.

---

## 2. Năm trụ cột triển khai

### Trụ cột 1: Cấu trúc thư mục cô lập ("Đường ngắn nhất = Đường đúng")
- Tổ chức mã nguồn theo **tính năng (feature-based)**, gom toàn bộ code liên quan của một tính năng vào **duy nhất một thư mục cô lập**.
- Thiết kế sao cho ngay cả khi AI "lười" hoặc chọn đường ngắn nhất, nó vẫn đặt file và viết logic đúng chỗ thay vì viết lan man sang các module khác.

### Trụ cột 2: Hệ thống kiểm soát 2 tầng (Mềm + Cứng)
- **Rào chắn mềm (`AGENTS.md`, prompt, style guide):** Giúp định hướng nhanh nhưng AI **có thể quên hoặc phớt lờ** khi ngữ cảnh dài ra.
- **Rào chắn cứng (Linter, Typecheck, Pre-commit, CI):** Chặn tự động ở cửa cuối — báo đỏ buộc AI tự sửa xong mới cho qua:
  - Cấm import chéo trái phép giữa các feature.
  - Cấm các hàm/pattern dễ gây lỗi ngầm (ví dụ: `useEffect` lạm dụng trong React) hoặc import thư viện nặng vào luồng giao diện chính (gây tụt FPS).
  - Kiểm soát comment do AI viết.
- **Quy tắc vàng:**
  > Nhắc AI **lần 1** → dùng prompt / sửa `AGENTS.md`.
  > Phải nhắc đến **lần 2** → biến ngay thành **luật chặn tự động** trong linter / script / CI.

### Trụ cột 3: Kiểm soát chặt Comment của AI
- Chặn thói quen AI tự viết comment tràn lan vì 2 rủi ro:
  1. **Nhiễu vô giá trị:** 99% comment do AI sinh ra chỉ lặp lại điều code đã viết.
  2. **Suy diễn ngớ ngẩn (lây nhiễm ngữ cảnh):** Khi bạn góp ý một đoạn code trong 1 PR cụ thể, AI có thể hiểu nhầm thành lệnh cấm vĩnh viễn và tự ghi chú *"không bao giờ được làm thế này"* vào source code, khiến mọi agent đọc sau đó bị lệch theo.

### Trụ cột 4: Bản đồ tính năng (`FEATURE_MAP.md`)
- Duy trì một file bản đồ ghi rõ: **tên màn hình/tính năng ↔ vị trí trong code ↔ route / phím tắt / thẻ DOM**.
- Khi người dùng gửi báo lỗi (thậm chí chỉ là ảnh chụp màn hình kèm mô tả ngắn), agent tra `FEATURE_MAP.md` để định vị đúng thư mục, tự tái hiện lỗi và sửa chính xác mà không cần con người chỉ tay từng file.

### Trụ cột 5: Tự kiểm chứng (Verification) & Kiểm thử ẩn danh (Blind Eval)
- **Khép kín vòng lặp tự kiểm chứng:** Kết nối agent với công cụ chạy app thật (trình duyệt qua Chrome DevTools Protocol, bộ mô phỏng, hoặc E2E/API test runner) để AI tự bật app, tự bấm thao tác, tự đo hiệu năng và tự đọc log lỗi như người dùng thật.
- **Đánh giá ẩn danh (Blind Eval):** Khi test chất lượng của agent/skill, đặt tên thư mục và bối cảnh thật tự nhiên để model không nhận ra đang bị chấm điểm rồi "diễn" chỉn chu hơn bình thường; kết hợp chạy lặp kiểm tra đến khi đạt chuẩn ổn định.

---

## 3. Checklist áp dụng bộ 3 file cho dự án mới

Khi bắt đầu một dự án mới, thực hiện lần lượt:

1. **Copy bộ khung:**
   - Copy `templates/AGENTS.md` → gốc dự án mới (`AGENTS.md`), điền tech stack và các lệnh `typecheck / lint / test / build`.
   - Copy `templates/FEATURE_MAP.md` → gốc dự án mới (`FEATURE_MAP.md`), cập nhật ngay khi có tính năng đầu tiên.
   - Giữ `AI_CODING_PLAYBOOK.md` làm tài liệu tham chiếu quy trình cho team/agent.
2. **Dựng cấu trúc thư mục cô lập:** Tạo `src/features/` và `src/shared/` ngay từ commit đầu tiên.
3. **Cài rào chắn cứng trước khi code tính năng:**
   - Cấu hình formatter + linter + typecheck (strict mode).
   - Thêm rule chặn import chéo giữa các feature và rule chặn pattern nguy hiểm của stack.
   - Gắn tất cả vào pre-commit hook / CI.
4. **Thiết lập Verification Skill / Script:** Đảm bảo agent có ít nhất 1 lệnh chạy test/app và đọc được log lỗi thực tế.
5. **Vận hành theo Quy tắc vàng:** Mỗi khi bắt gặp AI mắc lại một lỗi cũ lần thứ 2, dừng lại 5 phút để thêm rule linter/CI thay vì chỉ sửa tay.
