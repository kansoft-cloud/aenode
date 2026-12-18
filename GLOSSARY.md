# Automation Engine Node - Bảng thuật ngữ (Glossary)

Bảng thuật ngữ chuẩn hóa (Ubiquitous Language) cho dự án **Automation Engine Node** (`aenode`).

---

## 1. Hạ tầng biên & Mạng (Edge Node & Infrastructure)

**Edge Node (Node)**:
Máy chủ biên cục bộ vận hành độc lập 100% trong mạng LAN (Local-first), trực tiếp quản trị và điều phối các bộ điều khiển, thiết bị và tự động hóa.
_Avoid_: Worker, Slave, Hub, Client, Server Trung tâm

**Khóa chính UUIDv7 (UUIDv7)**:
Định dạng định danh duy nhất có tính sắp xếp theo thời gian được dùng làm khóa chính cho toàn bộ bảng CSDL SQLite tại Edge Node.
_Avoid_: Auto-increment ID, UUIDv4, Sequential ID

**mTLS nội bộ (Pure Go mTLS)**:
Cơ chế bảo mật xác thực hai chiều bằng chứng chỉ số PKI thuần Go giữa Edge Node và các Controller trong mạng nội bộ.
_Avoid_: TLS một chiều, Plain HTTP, Shared Secret Key

**RAM Cache (IO Points & Device Cache)**:
Vùng nhớ RAM lưu trữ trạng thái tức thời của các điểm IO và thiết bị trên Node nhằm tối ưu tốc độ đọc/ghi và giảm tải truy vấn SQLite.
_Avoid_: Redis, Memcached, Disk Cache

---

## 2. Phần cứng, Điểm đo & Phân vùng (Hardware, IO & Zones)

**Bộ điều khiển (Controller)**:
Thiết bị phần cứng nhúng (ESP32, STM32, PLC...) giao tiếp trực tiếp với Edge Node qua Modbus RTU/TCP, CAN Bus, GPIO hoặc MQTT.
_Avoid_: Gateway, Terminal, Hub

**Khu vực (Zone)**:
Không gian logic hoặc phân vùng vật lý (nhà màng, phòng điều khiển, phân xưởng, tầng...) dùng để gom nhóm bộ điều khiển và thiết bị.
_Avoid_: Room, Area, Location

**Điểm vào/ra (IO Point)**:
Điểm dữ liệu vật lý hoặc ảo (Digital Input/Output, Analog Input/Output, Virtual Point) đại diện cho tín hiệu đo từ cảm biến hoặc tín hiệu điều khiển cơ cấu chấp hành.
_Avoid_: Pin, Channel, Signal, Port

**Thiết bị logic (Device)**:
Thực thể thiết bị mức người dùng (máy bơm, quạt thông gió, van tưới, hệ thống đèn...) được cấu hình từ một hoặc nhiều IO Point và gắn vào một Khu vực (Zone).
_Avoid_: Cảm biến rời, Sensor đơn lẻ, Actuator đơn lẻ

---

## 3. Động cơ tự động hóa (Automation Engine)

**Quy tắc tự động (Rule)**:
Đơn vị logic tự động hóa phản ứng theo sự kiện hoặc lịch trình thời gian (`cron`, `interval`, `once`), bao gồm các Điều kiện (Conditions) kết hợp theo `AND`/`OR` và các Hành động (Actions) tương ứng.
_Avoid_: Automation Logic, Trigger, Workflow

**Kịch bản (Scene)**:
Tập hợp các hành động được định nghĩa sẵn để thực thi đồng thời hoặc tuần tự chỉ bằng một lệnh kích hoạt từ người dùng hoặc từ Rule.
_Avoid_: Routine, Macro, Program, Preset

**Điều kiện (Condition)**:
Biểu thức logic so sánh trạng thái hoặc giá trị của IO Point (bằng, lớn hơn, nhỏ hơn, trong khoảng...) để quyết định kích hoạt Rule.
_Avoid_: If statement, Filter, Check

**Hành động (Action)**:
Thao tác thực thi cụ thể trong Rule hoặc Scene (ghi giá trị điểm `point_write`, kích hoạt kịch bản `scene_execute`, gửi thông báo cảnh báo).
_Avoid_: Command, Step, Operation

**Thực thể khả dụng (Available Entities)**:
Tập hợp các tài nguyên hợp lệ được lọc sẵn qua endpoint `GET .../options/<name>` nhằm ngăn ngừa vòng lặp vô hạn hoặc xung đột gán đè.
_Avoid_: Raw Entity List, Unfiltered Items

---

## 4. Kết nối Cloud, Sao lưu & Nhật ký (Cloud Sync, Backup & Logs)

**Node Token**:
Mã định danh bảo mật bắt đầu bằng tiền tố `ae-` do Cloud cấp khi khởi tạo Node, dùng để Edge Node xác thực và gia nhập vào một Tổ chức.
_Avoid_: API Key, App Token, Node Password

**Cloud Tunnel**:
Đường hầm kết nối hai chiều bảo mật sử dụng WebSocket và Yamux multiplexing giữa Edge Node và Cloud, cho phép truy cập Node từ xa mà không cần mở cổng NAT/Firewall.
_Avoid_: VPN, Direct IP, P2P Socket

**Telemetry**:
Luồng dữ liệu chỉ số tài nguyên và sức khỏe phần cứng (CPU, RAM, ổ đĩa, nhiệt độ, thời gian hoạt động) được Node thu thập và đẩy lên Cloud theo thời gian thực.
_Avoid_: Healthcheck Ping, System Monitor Log

**Bản sao lưu (Backup)**:
Gói nén toàn vẹn dữ liệu cấu hình, kịch bản và thiết bị của Edge Node, được đồng bộ lên Cloud để lưu trữ dự phòng và khôi phục khi gặp sự cố.
_Avoid_: SQLite Dump, Raw DB File

**Nhật ký kiểm toán (Audit Log)**:
Bản ghi lịch sử các thao tác thay đổi cấu hình, phân quyền và can thiệp hệ thống của người dùng hoặc Cloud.
_Avoid_: Debug Log, App Log, System Event

**Nhật ký hoạt động (Activity Log)**:
Bản ghi dòng sự kiện vận hành thiết bị, chuyển trạng thái điểm IO và kích hoạt kịch bản tự động theo thời gian thực.
_Avoid_: Console Log, Event Log
