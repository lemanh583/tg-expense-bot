<!-- GSD:project-start source:PROJECT.md -->
## Project

**Project Context**

A Telegram expense-tracking bot that uses AI to analyze natural language, helping users easily record, manage income and expenses, and automate daily/monthly reports. It is designed for individuals or groups wanting to manage finances directly on Telegram without complex commands.

**Core Value:** The single most important capability that must work flawlessly:
**Recording income and expenses via natural language.** The system must perfectly understand user context, classify, and extract exact amounts into the Database without the user ever typing structured commands (e.g., "Nay đi chợ mua rau hết 50k").
<!-- GSD:project-end -->

<!-- GSD:stack-start source:research/STACK.md -->
## Technology Stack

## Recommended Stack for Telegram AI Expense Bot
## Rationale
- Using `SQLC` instead of an ORM (like GORM) enforces raw SQL understanding and avoids magic, aligning directly with user constraints.
- `gpt4free` saves API costs and fulfills the requirement of not hitting real OpenAI endpoints.
- `Gin` serves webhook events from Telegram efficiently with minimal boilerplates.
## Anti-recommendations
- **Do NOT use an ORM** (GORM, ent, etc.) - Explicitly forbidden.
- **Do NOT use real OpenAI keys** - Stick to local proxy service `gpt4free`.
<!-- GSD:stack-end -->

<!-- GSD:conventions-start source:CONVENTIONS.md -->
## Conventions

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
<!-- GSD:conventions-end -->

<!-- GSD:architecture-start source:ARCHITECTURE.md -->
## Architecture

Architecture not yet mapped. Follow existing patterns found in the codebase.
<!-- GSD:architecture-end -->

<!-- GSD:workflow-start source:GSD defaults -->
## GSD Workflow Enforcement

Before using Edit, Write, or other file-changing tools, start work through a GSD command so planning artifacts and execution context stay in sync.

Use these entry points:
- `/gsd-quick` for small fixes, doc updates, and ad-hoc tasks
- `/gsd-debug` for investigation and bug fixing
- `/gsd-execute-phase` for planned phase work

Do not make direct repo edits outside a GSD workflow unless the user explicitly asks to bypass it.
<!-- GSD:workflow-end -->



<!-- GSD:profile-start -->
## Developer Profile

> Profile not yet configured. Run `/gsd-profile-user` to generate your developer profile.
> This section is managed by `generate-claude-profile` -- do not edit manually.
<!-- GSD:profile-end -->
