# Laravel for Go vs Blueprint Comparison

## Overview

This document compares **Laravel for Go** — Laravel's official Go web application framework (currently in beta, version 0.x) — with **Blueprint**, the modular RAD starter template built on the Dracory package ecosystem.

## Framework Philosophy

### Laravel for Go
- **Inspiration**: Direct port of Laravel's (PHP) conventions and developer experience to Go
- **Approach**: Convention over configuration, full-stack framework
- **Target Audience**: Laravel developers and teams who want the Laravel experience in Go
- **Design Philosophy**: Batteries included — routing, middleware, sessions, database tools, queues, mail, notifications, broadcasting, and testing helpers in one framework
- **Architecture**: Monolithic framework; applications are `http.Handler`s built on Go's standard `net/http`
- **Frontend**: Inertia.js with React/Vue/Svelte, TypeScript, Tailwind, and Vite Plus by default
- **Status**: Beta (0.x) — releases before 1.0 may include breaking changes

### Blueprint
- **Inspiration**: Modular MVC architecture with specialized packages
- **Approach**: Component-based architecture with reusable packages
- **Target Audience**: Go developers wanting a customizable, modular foundation
- **Design Philosophy**: Composable architecture with specialized packages (rtr, neat, database, base, auth, stores, etc.)
- **Architecture**: Modular ecosystem with independent, reusable packages
- **Frontend**: Server-rendered HTML fragments with HTMX (`dracory/base/htmx`, `dracory/hb`)
- **Status**: Production-ready starter template

## Architecture Comparison

### Laravel for Go (typical application)
```
├── app/                  # Application code (module always named "app")
│   ├── models/           # Eloquent-style models
│   ├── controllers/      # Controllers
│   └── ...
├── bootstrap/            # Application bootstrap (app.go wires drivers)
├── config/               # Configuration
├── database/             # Migrations and seeders
├── resources/
│   └── views/            # Server-side views (hot-reloaded by `laravel dev`)
├── routes/               # Route definitions
├── .env                  # Environment configuration (DATABASE_URL, APP_KEY, ...)
└── go.mod                # Go module named "app"
```

### Blueprint Architecture
```
├── cmd/
│   ├── server/          # Main application entry point
│   └── deploy/          # Deployment utilities
├── internal/
│   ├── app/             # Application bootstrap and interfaces
│   ├── authadapters/    # Auth provider adapters
│   ├── controllers/     # HTTP controllers (admin, auth, user, website, shared)
│   ├── routes/          # Route definitions using rtr
│   ├── tasks/           # Background tasks
│   ├── schedules/       # Scheduled jobs
│   ├── config/          # Configuration management
│   ├── resources/       # Embedded assets and templates
│   └── ...
├── database/            # Migrations, seeders, example models (Neat ORM)
├── pkg/                 # Public libraries
├── e2e/                 # Browser e2e tests (chromedp, playwright, rod)
└── docs/                # Documentation
```

## Core Features Comparison

| Feature | Laravel for Go | Blueprint |
|---------|---------------|-----------|
| **Status** | Beta (0.x), may have breaking changes | Production-ready |
| **Routing** | Built-in router on `net/http` | `github.com/dracory/rtr` - middleware chains, domain routing, route groups, declarative config |
| **Frontend** | Inertia + React/Vue/Svelte, TypeScript, Tailwind, Vite Plus | HTMX server-rendered fragments (`base/htmx`, `hb`, `ui`, `neat` UI helpers) |
| **ORM** | Built-in Eloquent-style models, relationships, factories | `dracory/neat` ORM (Eloquent-inspired: migrations, seeders, factories, relationships, soft deletes) with broad driver support - SQLite, MySQL, PostgreSQL, SQL Server, Turso, Oracle, Azure Table Storage, plus CSVDB/JSONDB/XMLDB/GODB embedded sources |
| **Migrations** | `laravel migrate` with schema builder | `neat/database/migrator` - schema changes run on every boot, signature-tracked |
| **Authentication** | Built-in auth, email verification, social login, password resets | `dracory/auth` + `sessionstore` + `authadapters` |
| **Authorization** | Built-in policies/gates | Store-level permissions + `dracory/rule` validation rules |
| **Validation** | Built-in validation | `dracory/form` + `dracory/rule` |
| **Sessions/Cookies** | Built-in | `dracory/sessionstore` |
| **CSRF** | Built-in | `dracory/csrf` |
| **Queue** | Built-in queues, `laravel dev` runs worker alongside app | `dracory/taskstore` task queue |
| **Scheduling** | Built-in task scheduling | `go-co-op/gocron` cron-like scheduling |
| **Cache** | Built-in multi-driver cache | `dracory/cachestore` |
| **Mail** | Built-in mail, notifications, Slack, SMS | `dracory/email` (SMTP) |
| **Broadcasting/WebSockets** | Built-in broadcasting and WebSockets | Not built-in (liveflux deprecated) |
| **File Storage** | Built-in filesystem abstraction | `dracory/filesystem`, `dracory/base/files` |
| **Encryption/Hashing** | Built-in encryption and hashing | `dracory/envenc` (encrypted env vars), `dracory/crypto`, `dracory/vaultstore` |
| **Rate Limiting** | Built-in | `rtr/middlewares` rate limit, throttle, jail bots |
| **Events/Workflows** | Built-in events and workflows | Not built-in |
| **Feature Flags** | Built-in | Not built-in |
| **Admin Panels** | Not built-in | `shopadmin`, `blogadmin`, `useradmin`, `statsadmin`, `cmsstore` |
| **E-commerce/CMS** | Not built-in | `shopstore`, `cmsstore`, `blogstore`, `feedstore` |
| **Search** | Built-in model search | Not built-in |
| **API / LLM** | HTTP client | `dracory/api`, `dracory/llm`, `dracory/chatstore` |
| **CLI** | `laravel` CLI (dev server, migrate, route:list, commands) | `dracory/base/cli` dispatcher (task, job, routes, maintenance) + Taskfile (`task dev` air hot reload, `task test`, `task cover`, `task loadtest*`, `task e2e:*`, lint/vuln tasks) |
| **Testing** | Built-in testing helpers | `dracory/test`, Go tests, `/e2e` browser suite (chromedp, playwright, rod) |
| **Databases** | PostgreSQL (default), MySQL, MariaDB, SQLite drivers (`go.laravel.com/db/*`) | Neat ORM multi-driver: SQLite, MySQL, PostgreSQL, SQL Server, Turso/libsql, Oracle, plus file/embedded sources (CSVDB, JSONDB, XMLDB, GODB, Azure Table Storage); SQLite optimized with WAL mode and pooling |
| **Deployment** | Single binary build, Laravel Cloud, health checks | Multi-stage `Dockerfile` (Alpine, single binary), `task deploy-live` Dokploy webhook deploy (Hetzner), Cloud Run via gcloud (taskfile template), `cmd/deploy` for VMs/SSH, standard Go deployment anywhere |

## Key Differences

### 1. **Maturity vs Momentum**
- **Laravel for Go**: Official Laravel project backing, but beta — APIs and configuration may break before 1.0
- **Blueprint**: Production-ready today, but a smaller ecosystem

### 2. **Monolith vs Modules**
- **Laravel for Go**: Everything in one framework — auth, queues, mail, broadcasting, workflows — tightly integrated
- **Blueprint**: Standalone `dracory/*` packages you can adopt independently; more wiring, more control, no lock-in

### 3. **Frontend Paradigm**
- **Laravel for Go**: Inertia SPA (React/Vue/Svelte) with Vite — app-like UX, larger JS toolchain
- **Blueprint**: HTMX-driven server-rendered HTML — minimal JS, fast iteration, smaller bundle

### 4. **Database Layer**
- **Laravel for Go**: Built-in ORM + migrations, PostgreSQL-first
- **Blueprint**: Neat ORM (also Eloquent-inspired) + specialized store packages per domain; multi-driver support (SQLite, MySQL, PostgreSQL, SQL Server, Turso, Oracle, plus CSV/JSON/XML/GODB embedded sources) with SQLite-optimized WAL mode and pooling

### 5. **Feature Breadth**
- **Laravel for Go**: Broader out-of-the-box surface — broadcasting, WebSockets, events, workflows, feature flags, social login, Slack/SMS notifications
- **Blueprint**: Deeper in specific domains — CMS, blog, shop, stats, audit, blind indexing, vault — plus admin panels for each

### 6. **Developer Experience**
- **Laravel for Go**: `laravel new` scaffolds a complete app; `laravel dev` runs app + queue worker + Vite with hot reload
- **Blueprint**: Copy the starter template; Go-native tooling (`task dev` with air hot reload, `go run`, `go test`, Taskfile with deploy/e2e/loadtest/lint tasks, `cmd/ai-browser` sandbox); deploys to Dokploy (webhook), Cloud Run, VMs, or any container host via the Alpine Dockerfile

## When to Choose Which

### Choose Laravel for Go if:
- Your team knows Laravel (PHP) and wants the same conventions in Go
- You want a batteries-included framework with broadcasting, workflows, and social login out of the box
- You prefer an Inertia/React SPA frontend over HTMX
- You can tolerate beta churn before 1.0
- You want official backing and long-term ecosystem investment from Laravel

### Choose Blueprint if:
- You need production stability today (Laravel for Go is beta)
- You want HTMX server-rendered pages with minimal JavaScript
- You need domain-specific packages: CMS, blog, shop, stats, audit logging, blind indexing, vault
- You want standalone reusable packages without framework lock-in
- You're already invested in the `dracory/*` ecosystem or SQLite-first deployments
- You need the built-in admin panels (`shopadmin`, `blogadmin`, `useradmin`, `statsadmin`)

## Conclusion

Laravel for Go is the most significant new entrant in the Go web space: it brings Laravel's convention-over-configuration philosophy and massive feature surface to Go, backed by the Laravel team. Its beta status and Inertia-first frontend are the main trade-offs.

Blueprint offers a different kind of completeness: a production-ready modular ecosystem where each concern (routing, ORM, auth, stores, admin panels) is a standalone package, with HTMX for frontend interactivity. It trades Laravel's breadth (broadcasting, workflows, social login) for depth in content/e-commerce domains and package reusability.

For teams evaluating both: Laravel for Go is the safer long-term bet if you can wait for 1.0 and want the Laravel DX; Blueprint is the pragmatic choice today if HTMX and modular Go packages fit your architecture.

## Next Steps

Consider building a proof-of-concept with both:
1. Scaffold `laravel new` with `--go` and compare the out-of-box experience
2. Port a representative Blueprint feature (e.g., a CMS page or shop flow) to Laravel for Go
3. Evaluate HTMX vs Inertia for your team's frontend skills
4. Revisit when Laravel for Go reaches 1.0
