# Telegram AI Expense Bot 💰🤖

Một hệ thống quản lý thu chi cá nhân/nhóm ngay trên Telegram, siêu tiện lợi và tốc độ cao. Sử dụng AI (NLP) để phân tích ngôn ngữ tự nhiên từ tin nhắn và tự động phân loại, trích xuất dữ liệu lưu trữ vào cơ sở dữ liệu PostgreSQL.

## 🌟 Tính năng Cốt lõi
- **Trí tuệ nhân tạo (NLP):** Sức mạnh từ LLM (gpt4free) cho phép hiểu các câu thoại không có cấu trúc. "Hôm qua đi siêu thị mua rau hết 55k" -> Bot tự động bóc tách số tiền, hạng mục, ngày tháng.
- **Reporting Siêu tốc (Keyword Interceptor):** Thiết kế Clean Architecture, chặn các truy vấn "Báo cáo hôm nay", "Tổng kết tháng này" hoặc ngày cụ thể ("Báo cáo mùng 6/4") và lấy trực tiếp từ Database với độ trễ cực thấp **(< 0.1 giây)**. Đi tắt qua AI để tiết kiệm tối đa thời gian.
- **Microservice/Containerized:** Đóng gói hoàn chỉnh bằng Docker. Database (PostgreSQL), API Gateway, Bot Logic (Golang) và AI server vận hành cô lập nhưng đồng bộ.
- **Undo / Chấp nhận Sửa đổi:** Cho phép người dùng linh hoạt thu hồi ID hoặc cập nhật một giao dịch sai số tiền mà không cần nhập lệnh.

---

## 🛠 Tech Stack
- **Ngôn ngữ:** Golang (telebot.v3, Gin)
- **Database:** PostgreSQL (truy vấn với ORM-less `sqlc` sạch sẽ)
- **AI Backend:** `gpt4free` (Bypass Proxy)
- **Deployment:** Docker & Docker Compose

---

## 🚀 Hướng dẫn Cài đặt & Khởi chạy (Local/Server)

Yêu cầu duy nhất để chạy hệ thống này là bạn phải cài đặt **Docker** và **Docker Compose**.

### Bước 1: Chuẩn bị mã nguồn
Clone Repository về máy của mình:
```bash
git clone https://github.com/lemanh583/tg-expense-bot.git
cd tg-expense-bot
```

### Bước 2: Thiết lập Biến môi trường
Cấu hình các token bảo mật. Bạn cần tạo 1 con bot trên Telegram (qua [BotFather](https://t.me/BotFather)) để lấy ID.

```bash
# Copy file cài đặt mẫu
cp .env.example .env
```
Mở file `.env` lên và điền thông tin vào:
```ini
# ĐIỀN TOKEN CỦA BẠN VÀO ĐÂY
TELEGRAM_BOT_TOKEN="123456789:AAH..."

# KHÔNG CẦN SỬA NẾU CHẠY NỘI BỘ TRÊN DOCKER COMPOSE
APP_ENV=local
DB_URL=postgres://demo_user:demo_pwd@db:5432/tg_expense_db?sslmode=disable
AI_URL=http://gpt4free:1337/v1/chat/completions
AI_MODEL=gpt-3.5-turbo
```

### Bước 3: Khởi chạy Database
Hệ thống sử dụng cơ chế `migrations` tự động để khởi tạo SQL Schema cho lần đầu tiên.
Bật toàn bộ hệ thống bằng 1 lệnh duy nhất:
```bash
docker compose up -d --build
```
> Vui lòng đợi từ 3-5 phút trong lần chạy đầu để Docker tiến hành build image tải các dependencies của hệ thống.

### Bước 4: Kiểm tra trạng thái
Bạn có thể xem logs hiện tại để đảm bảo Bot đã chạy:
```bash
docker logs -f tg-expense-api
```
Khi thấy dòng log `Connected to PostgreSQL database successfully` và `Starting bot in local polling mode` nghĩa là bạn đã thành công! 

Ngay bây giờ hãy truy cập vào Bot Telegram của bạn, bấm Start và thử gõ: 
- *"Hôm nay ăn phở ngập mồm hết 50k nhé"*
- *"Thêm cái trà đá 5k"*
- *"Báo cáo hôm nay"*
