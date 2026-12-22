- Tối ưu lại table controller_states, về lâu dài dữ liệu sẽ bị phình
- Cơ chế an toàn khi mất điện / khởi động lại hệ thống:
  + Nguồn chân lý khi Node Server khởi động lại: Coi phần cứng là chân lý tuyệt đối, không gửi lệnh cũ trong DB đè xuống controller, chờ snapshot đầu tiên từ controller.
  + Grace period cho Automation Rule: Đặt thời gian chờ (ví dụ 30s) sau khi controller online để cảm biến ổn định rồi mới kích hoạt đánh giá luật.
  + Cấu hình nâng cao cho Fail-safe Relay (On / Off / Restore Last State). Nghiên cứu với mất kết nối thì sao, cúp điện thì sao.
  + Khôi phục Relay tuần tự (Staggered Power-On Delay): Giãn cách (mặc định 500ms - 1s, sau này hỗ trợ cấu hình) khi khôi phục các relay bật/giữ để chống sụt áp nguồn và sốc tải.
  + Xử lý Automation Schedule bị lỡ khi mất điện: Bỏ qua (Skip) các lịch trình đã quá giờ trong thời gian server sập nguồn, không chạy bù dồn dập.
  + Cơ chế giữ phiên và phục hồi kết nối trên Web PWA: Khi mất kết nối máy chủ/node server, không xoá token hay đá ra login; hiển thị Top Banner "Mất kết nối máy chủ - Đang thử lại...", khoá nút điều khiển và tự động Full Refresh khi kết nối lại thành công.
  + Feedback Mismatch Timeout: Đặt thời gian chờ phản hồi tiếp điểm phụ (mặc định 3s). Quá 3s chưa khớp lệnh thì báo lỗi / cảnh báo đỏ.
- Hệ thống Lối tắt điều khiển ngữ cảnh (Quick Action Shortcuts) trên màn hình Tổng quan: Thiết kế cơ chế cho phép người dùng tùy biến / ghim các thao tác nhanh theo đặc thù mô hình triển khai (Farm tưới tiêu, Nhà máy sản xuất, Kho lạnh, Tòa nhà) thay vì dùng các nút bấm cố định kiểu smarthome.
- Nâng cấp hạ tầng Cloud khi scale 10.000+ Edge Nodes (Chi tiết tại docs/roadmap.md):
  + Tách luồng telemetry khỏi PostgreSQL: Đưa snapshot telemetry vào Redis (TTL 10s–30s) thay vì ghi đè DB mỗi 3s gây nghẽn pool. PostgreSQL chỉ lưu lịch sử thay đổi trạng thái hoặc gom batch.
  + Scale ngang Cloud Server: Dùng Redis Pub/Sub và Session Affinity trên Load Balancer để phân tải kết nối Yamux tunnel giữa các Pod.
  + Tối ưu OS & Yamux: Nâng `ulimit -n 65535`, `sysctl fs.file-max` và tinh chỉnh `MaxStreamWindowSize`.
  + Tăng chu kỳ đẩy telemetry phía Node (10s–15s thay vì 3s cho trạng thái thường).





- Tính năng `While / Loop` (vòng lặp) cho Automation Vertical Workflow (giới hạn số lần lặp / điều kiện thoát an toàn).
