# Lộ trình nâng cấp hệ thống (Roadmap)

Tài liệu ghi nhận các hạng mục tối ưu hóa và nâng cấp kiến trúc khi hệ thống mở rộng quy mô lớn (hướng tới mốc 10.000+ Edge Nodes). Giai đoạn MVP hiện tại ưu tiên tính tinh gọn, ổn định và chạy single-instance.

---

## 1. Tối ưu tầng Telemetry & CSDL Cloud (Ưu tiên cao khi scale)

- **Vấn đề**: Hiện tại Node bắn telemetry mỗi 3s ghi trực tiếp vào PostgreSQL ([cloud/server/internal/modules/tunnel/handler.go](cloud/server/internal/modules/tunnel/handler.go)). Khi đạt 10.000 Node (~3.330 writes/giây), pool 25 connection sẽ nghẽn và làm quá tải CSDL.
- **Giải pháp**:
  - Tách luồng telemetry khỏi CSDL quan hệ: Lưu trữ snapshot telemetry mới nhất vào **Redis (Key-Value với TTL 10s–30s)** thay vì ghi đè PostgreSQL liên tục.
  - PostgreSQL chỉ ghi nhận các sự kiện thay đổi trạng thái quan trọng (`online`, `offline`) hoặc gom batch cập nhật lịch sử định kỳ (1–5 phút/lần).
  - Tối ưu chu kỳ telemetry phía Edge Node: Cho phép cấu hình linh hoạt chu kỳ gửi từ Node (mặc định 10s–15s thay vì 3s đối với chế độ vận hành thông thường, chỉ đẩy tức thì khi có alert/sự kiện).

---

## 2. Scale ngang Cloud Server (Horizontal Scaling)

- **Vấn đề**: Module quản lý Yamux session ([cloud/server/internal/modules/tunnel/manager.go](cloud/server/internal/modules/tunnel/manager.go)) đang lưu connection trên `sync.Map` in-memory của 1 instance duy nhất.
- **Giải pháp**:
  - Áp dụng **Redis Pub/Sub** để đồng bộ hóa bản tin broadcast giữa các Cloud instances khi có nhiều dashboard kết nối vào các Pod khác nhau.
  - Định tuyến phiên kết nối (Session Routing): Triển khai Load Balancer (Nginx/HAProxy/Envoy) với cơ chế định tuyến phiên kết nối theo Node ID / Code hoặc dùng Redis Registry để route request reverse proxy tới đúng instance đang giữ kết nối Yamux với Node.

---

## 3. Tối ưu hạ tầng & Hệ điều hành máy chủ

- Cấu hình lại giới hạn file descriptor (`ulimit -n 65535`, `sysctl fs.file-max`) trên máy chủ Cloud để đáp ứng số lượng lớn kết nối TCP/WebSocket giữ liên tục 24/7.
- Tối ưu tham số bộ đệm Yamux (`MaxStreamWindowSize`) trên cả Node và Cloud Server để hạn chế chiếm dụng RAM khi số lượng stream đồng thời tăng cao.

---

## 4. Kiểm toán & Nâng cấp sao lưu (Backup & Snapshot)

- Giữ cơ chế đẩy snapshot `.tar.gz` lưu trữ S3/MinIO hiện tại.
- Bổ sung cơ chế giới hạn băng thông (rate limiting) cho endpoint upload backup [cloud/server/internal/modules/node/handler.go](cloud/server/internal/modules/node/handler.go) để tránh tình trạng nhiều Node cùng sao lưu định kỳ làm nghẽn mạng Cloud.
