Trong SQLite, cú pháp thêm và xóa cột được thực hiện bằng câu lệnh `ALTER TABLE`.

---

### 1. Thêm cột (`ADD COLUMN`)

SQLite hỗ trợ thêm cột trực tiếp trên mọi phiên bản.

**Cú pháp:**

```sql
ALTER TABLE ten_bang ADD COLUMN ten_cot kieu_du_lieu [rang_buoc];

```

**Ví dụ:**

```sql
-- Thêm cột đơn giản
ALTER TABLE users ADD COLUMN age INTEGER;

-- Thêm cột kèm giá trị mặc định
ALTER TABLE users ADD COLUMN status TEXT DEFAULT 'active';

-- Thêm cột NOT NULL (bắt buộc phải có DEFAULT)
ALTER TABLE users ADD COLUMN is_verified INTEGER NOT NULL DEFAULT 0;

```

**Lưu ý khi thêm cột:**

* Cột mới **không thể** khai báo là `PRIMARY KEY` hoặc `UNIQUE`.
* Nếu khai báo `NOT NULL`, bạn bắt buộc phải chỉ định giá trị mặc định (`DEFAULT`), trừ khi bảng đang hoàn toàn trống.

---

### 2. Xóa cột (`DROP COLUMN`)

#### Cách 1: Xóa trực tiếp (SQLite ≥ 3.35.0)

Từ phiên bản SQLite 3.35.0 (phát hành tháng 3/2021) trở đi, SQLite đã hỗ trợ lệnh `DROP COLUMN` trực tiếp:

**Cú pháp:**

```sql
ALTER TABLE ten_bang DROP COLUMN ten_cot;

```

**Ví dụ:**

```sql
ALTER TABLE users DROP COLUMN age;

```

**Điều kiện để xóa trực tiếp:**

* Cột không phải là `PRIMARY KEY` (hoặc một phần của composite primary key).
* Cột không tham gia vào ràng buộc `UNIQUE`.
* Cột không được tham chiếu bởi `FOREIGN KEY`.
* Cột không được sử dụng trong bất kỳ `INDEX` nào (nếu có, bạn cần `DROP INDEX` trước khi xóa cột).

---

#### Cách 2: Dùng bảng tạm (SQLite < 3.35.0 hoặc khi cột dính ràng buộc)

Nếu đang dùng phiên bản cũ hơn hoặc cột cần xóa dính các ràng buộc khóa/chỉ mục phức tạp, bạn phải tạo lại bảng mới theo quy trình:

```sql
BEGIN TRANSACTION;

-- 1. Tạo bảng mới với cấu trúc mong muốn (bỏ cột cần xóa)
CREATE TABLE users_new (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL
);

-- 2. Sao chép dữ liệu từ bảng cũ sang bảng mới
INSERT INTO users_new (id, name)
SELECT id, name FROM users;

-- 3. Xóa bảng cũ
DROP TABLE users;

-- 4. Đổi tên bảng mới thành tên bảng cũ
ALTER TABLE users_new RENAME TO users;

-- 5. Tạo lại các Index, Trigger hoặc Foreign Key (nếu có)
-- CREATE INDEX idx_users_name ON users(name);

COMMIT;

```

*Mẹo: Bạn có thể kiểm tra phiên bản SQLite đang chạy bằng lệnh:*

```sql
SELECT sqlite_version();

```