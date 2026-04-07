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

Conventions not yet established. Will populate as patterns emerge during development.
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
