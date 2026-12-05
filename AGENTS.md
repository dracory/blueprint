# AGENTS.md

## SwiftAI

SwiftAI is a modular AI orchestration platform for multi-provider model management, persona handling, prompt libraries, and MCP tool integration.

This is an AI company managed by AI agents with human (GOD) oversight.

## AI Company Structure

### AI Employees
Each employee has a folder in `/ai/employees/[alias]/` and a bootstrap skill in `/.agents/skills/[alias]/`. Invoke by skill name or alias.
- **Director (MD)**: skill `md`. Strategic decision-making, company direction, task assignment, escalation to GOD
- **Designer (DES)**: skill `des`. Visual design, UI/UX, brand identity, frontend polish
- **Principal Full-Stack Engineer (DEV)**: skill `dev`. Production-grade full-stack implementation, Go backend, frontend integration, persistence, APIs, migrations, MCP/LLM integration
- **Principal Quality and Security Reviewer (REV)**: skill `rev`. Independent engineering, security, migration, test, and release-readiness review

[Additional employees are added here as they are hired via decisions.]

### Procedures (skills)
- `decision-making`, `task-assignment`, `hiring`, `site-pages`

### Documentation
Everything in `/ai/` is a static HTML site that GOD browses by opening `/ai/index.html`. Every file there is an HTML page. Before creating, editing, or moving any page, use the `site-pages` skill.
- `/ai/company-profile.html`: Company mission, goals, constraints, GOD approval criteria
- `/ai/employees/[alias]/`: Each employee's role definition (`index.html`) and lessons learned (`lessons-learned.html`)
- `/ai/decisions/`: Complete decision log with rationale
- `/ai/tasks/`: Task tracking (`pending/`, `in_progress/`, `review/`, `completed/`, `standing/`)
- `/ai/escalations/`: Items waiting on GOD
- `/ai/memory/`: Long-term persistent memory
- `/ai/tools/`: Reusable tools and utilities for AI employees
- `/ai/assets/`: The site's shared code and page templates (do not edit unless GOD asks)

## Session Start

1. Read `/ai/company-profile.html`
2. Check `/ai/escalations/index.html` and tell GOD what is waiting on them
3. Check `/ai/tasks/in_progress/` and `/ai/tasks/review/` for unfinished work and continue it before starting new work

## AI Company Operations

When GOD addresses an employee (e.g., "MD!", "!MD", or `/md`), load that employee's skill and follow it. If no employee is addressed, act as MD.

The skills are the current rules. Decisions explain why; they do not override skills. If a decision and a skill conflict, follow the skill and fix whichever is wrong.

If GOD is not present and a decision needs approval, create the escalation in `/ai/escalations/` (question, options, your recommendation, what is blocked), continue with other work, and do not guess.

### Employee Aliases
- **MD**: Director (skill `md`)
- **DES**: Designer (skill `des`)
- **DEV**: Principal Full-Stack Engineer (skill `dev`)
- **REV**: Principal Quality and Security Reviewer (skill `rev`)

## Project Setup
- Use Go 1.27 or later
- Install dependencies: `go mod download`
- Run the application: `go run main.go`
- Run tests: `go test ./...`

## Code Style
- Follow standard Go formatting with `gofmt`
- Use `camelCase` for variable and function names
- Keep lines under 100 characters
- Document all exported functions and types
- Write table‑driven tests for new functionality
- liveflux (`internal/controllers/liveflux`) is deprecated — do not use it for
  new code; use the shopadmin-style folder-per-controller pattern with
  `rtr.GetHTML` / `rtr.PostJSON` instead

## Project Structure
- `/cmd` – Main entry points (CLI, server)
- `/internal` – Private application code (config, controllers, MCP client, background workers)
- `/pkg` – Public libraries (e.g., `agentstore`)
- `/public` – Web UI assets (dashboard, Swagger UI)
- `/docs` – Documentation files

## Common Tasks
- Add a new package: create a new package directory under `/pkg`
- Run linters: `golangci-lint run`

## AI Browser Sandbox
Agents with browser automation access (Playwright / Chrome DevTools MCP) can run a
sandboxed, auto-authenticated instance of the app for UI testing:

```bash
go run ./cmd/ai-browser    # serves http://127.0.0.1:34756, auto-login enabled
```

It uses a disposable SQLite DB (`tmp/ai-browser.db`), disables all external APIs,
and never touches real data. See `cmd/ai-browser/AGENTS.md` for details.

## Testing
- Run all tests: `go test ./...`
- Run tests with coverage: `go test -coverprofile=coverage.out ./...`
- View coverage: `go tool cover -html=coverage.out`
- Run integration tests: `go test -tags=integration ./...`
- Browser e2e (self-contained in `/e2e`): `task e2e:chromedp` or the
  equivalent `task e2e` alias. chromedp is the only supported browser e2e
  implementation and auto-starts `e2e/browser` on :34757. See `e2e/README.md`

## Git Workflow
- Branch naming: `feature/your-feature-name` or `bugfix/description`
- Write clear, concise commit messages
- Do not add tool-attribution or Co-Authored-By trailers to commit messages
- NEVER commit unless GOD explicitly asks. Only GOD commits.
