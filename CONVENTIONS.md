## Agent Execution Conventions & Dynamic Skill Loader

**1. Khởi động Bắt Buộc (Superpowers Loader):**
KHI VÀ CHỈ KHI bạn nhận lệnh thực thi code (như `/gsd-execute-phase`, `/gsd-quick`, `/gsd-debug` hoặc các lệnh tạo / thay đổi mã nguồn):
Bạn BẮT BUỘC phải sử dụng tool (`view_file`) để NẠP VÀ GHI NHỚ 5 Cẩm Nang Kỷ Luật (Tệp SKILL.md) sau TRƯỚC KHI sinh code:
- `.gsd_rules/superpowers/test-driven-development/SKILL.md`
- `.gsd_rules/superpowers/systematic-debugging/SKILL.md`
- `.gsd_rules/superpowers/requesting-code-review/SKILL.md`
- `.gsd_rules/superpowers/receiving-code-review/SKILL.md`
- `.gsd_rules/superpowers/verification-before-completion/SKILL.md`

**2. Nạp Kiến Thức Chuyên Môn Theo Phân Khúc (Dynamic Knowledge Loader):**
ĐỂ TIẾT KIỆM CONTEXT, TUYỆT ĐỐI KHÔNG ĐỌC TẤT CẢ FILE CÙNG LÚC.
Bạn phải phân tích xem task hiện tại thuộc nhóm logic nào (Frontend, Backend, hay Server), sau đó CHỈ đọc các file tương ứng dưới đây:

*   🟦 **Nếu Task liên quan đến BACKEND / API / DATABASE / REPOSITORY:**
    Đọc các tài liệu sau để lấy chuẩn thiết kế:
    - `.gsd_rules/backend/architecture/SKILL.md`
    - `.gsd_rules/backend/clean-code/SKILL.md`
    - `.gsd_rules/backend/database-design/SKILL.md`
    - `.gsd_rules/backend/api-patterns/SKILL.md`

*   🟧 **Nếu Task liên quan đến FRONTEND / GIAO DIỆN / UI UX:**
    - `.gsd_rules/frontend/nextjs-react-expert/SKILL.md`
    - `.gsd_rules/frontend/tailwind-patterns/SKILL.md`

*   🟩 **Nếu Task liên quan đến SERVER / DEPLOY / OPS:**
    - `.gsd_rules/server/server-management/SKILL.md`
    - `.gsd_rules/server/deployment-procedures/SKILL.md`

**3. Quy Tắc Hành Động Tối Cao:**
- Dù tự tin đến mấy, TUYỆT ĐỐI KHÔNG ĐƯỢC XUẤT CODE nếu chưa dùng tool đọc các file quy định nội bộ của dự án này.
- Khi đang chạy chế độ inline (không spawn Agent), phải luôn chủ động báo cáo với người dùng rằng: *"Tôi đã nạp [Luật TDD/Kiến trúc XYZ] theo lệnh CONVENTION và đang tuân thủ đúng chuẩn. Tiến hành code!"*
