# Goravel vs Blueprint Comparison

## Overview

This document provides a comprehensive comparison between **Goravel** (a Laravel-inspired Go framework) and **Blueprint** (a rapid application development (RAD) starter template built on the Dracory framework with specialized packages).

## Framework Philosophy

### Goravel
- **Inspiration**: Laravel-like syntax and conventions
- **Approach**: Convention over configuration
- **Target Audience**: Developers familiar with PHP/Laravel transitioning to Go
- **Design Philosophy**: Elegant, expressive syntax with comprehensive built-in features
- **Architecture**: Monolithic framework with integrated components

### Blueprint
- **Inspiration**: Modular MVC architecture with specialized packages
- **Approach**: Component-based architecture with reusable packages
- **Target Audience**: Go developers wanting a customizable, modular foundation
- **Design Philosophy**: Composable architecture with specialized packages (rtr, database, base, etc.)
- **Architecture**: Modular ecosystem with independent, reusable packages

## Architecture Comparison

### Goravel Architecture
```
├── app/
│   ├── http/
│   │   ├── controllers/
│   │   ├── middleware/
│   │   └── requests/
│   ├── models/
│   ├── jobs/
│   └── providers/
├── config/
├── database/
│   ├── migrations/
│   └── seeders/
├── resources/
│   └── views/
└── routes/
```

### Blueprint Architecture
```
├── cmd/
│   ├── server/          # Main application entry point
│   └── deploy/          # Deployment utilities
├── internal/
│   ├── app/             # Application bootstrap and interfaces
│   ├── authadapters/    # Auth provider adapters
│   ├── cache/           # Cache wiring
│   ├── cli/             # CLI command registration
│   ├── cmds/            # CLI command handlers
│   ├── cmsblocks/       # CMS block definitions
│   ├── config/          # Configuration management
│   ├── controllers/     # HTTP controllers (admin, auth, user, website, shared)
│   ├── emails/          # Email templates and senders
│   ├── ext/             # Extensions
│   ├── helpers/         # Shared helpers
│   ├── layouts/         # Page layouts
│   ├── links/           # URL/link helpers
│   ├── middlewares/     # Custom middlewares
│   ├── models/          # Data models
│   ├── resources/       # Embedded assets and templates
│   ├── routes/          # Route definitions using rtr
│   ├── rules/           # Validation rules
│   ├── schedules/       # Scheduled jobs
│   ├── tasks/           # Background tasks
│   └── widgets/         # CMS widgets
├── pkg/                 # Public libraries (e.g., testimonials)
├── e2e/                 # Browser e2e tests (chromedp, playwright, rod)
└── docs/                # Documentation
```

### Blueprint Package Ecosystem
Blueprint is built on a modular ecosystem of specialized packages:

- **github.com/dracory/rtr** - High-performance router with middleware chains, domain routing, route groups
- **github.com/dracory/database** - Database abstraction (transitive dep, consumed via store packages) with SQLite optimizations, connection pooling; Neat ORM (`dracory/neat`) adds multi-driver support: SQLite, MySQL, PostgreSQL, SQL Server, Turso, Oracle, Azure Table Storage, CSVDB/JSONDB/XMLDB/GODB
- **github.com/dracory/base** - Utilities (htmx, cfmt, files, http, url, types, etc.)
- **github.com/dracory/auth** - Authentication system
- **github.com/dracory/taskstore** - Task queue management
- **github.com/dracory/cachestore** - Caching layer
- **github.com/dracory/cmsstore** - CMS data management
- **github.com/dracory/blogstore** - Blog data management
- **github.com/dracory/api** - API layer and tooling
- **github.com/dracory/llm** - LLM integration
- **github.com/dracory/csrf** - CSRF protection
- **github.com/dracory/sessionstore** - Session management
- **github.com/dracory/auditstore** - Audit logging
- **github.com/dracory/blindindexstore** - Blind indexing for searchable encrypted fields
- **github.com/dracory/vaultstore** - Secrets/vault management
- **github.com/dracory/shopstore / shopadmin** - E-commerce data and admin panel
- **github.com/dracory/userstore / useradmin** - User management and admin panel
- **github.com/dracory/statsstore / statsadmin** - Analytics and admin panel
- **github.com/dracory/neat** - Neat ORM: Laravel Eloquent-inspired ORM with query builder, schema builder, migrations, seeders, factories, relationships, soft deletes, and multi-driver support. Powers Blueprint's `database/` layer (migrations, seeders, example models) and underpins the store packages
- **github.com/dracory/hb** - HTMX binding helpers
- **github.com/dracory/ui** - UI assets
- **And many more specialized *store packages**

## Core Features Comparison

| Feature | Goravel | Blueprint |
|---------|---------|-----------|
| **Routing** | Chi-based with Laravel-like syntax | `github.com/dracory/rtr` - High-performance router with middleware chains, domain routing, route groups, declarative config |
| **Database** | GORM integration with migrations | `github.com/dracory/database` (transitive) plus **Neat ORM** (`dracory/neat`) - Eloquent-inspired ORM with schema builder, migrations, seeders, factories, relationships, soft deletes; multi-driver: SQLite, MySQL, PostgreSQL, SQL Server, Turso, Oracle, Azure Table Storage, CSVDB/JSONDB/XMLDB/GODB |
| **ORM** | GORM models | Neat ORM models (`orm.StringID`, `db` tags) with query builder; `database/models/` for prototyping, store packages for production |
| **Authentication** | Built-in auth system | `github.com/dracory/auth` package - Dedicated authentication system |
| **Data Access** | ORM-based with models | Neat ORM + store-based architecture with specialized packages (blogstore, cmsstore, userstore, etc.) |
| **Queue System** | Built-in queue management | `github.com/dracory/taskstore` - Task queue management |
| **Scheduler** | Built-in task scheduler | `github.com/go-co-op/gocron` - Cron-like job scheduling |
| **Cache** | Multiple cache drivers | `github.com/dracory/cachestore` - Caching layer |
| **Validation** | Built-in validation | `github.com/dracory/form` and `github.com/dracory/rule` - form binding and validation rules |
| **Templating** | Built-in template engine | Go stdlib `html/template` for embedded assets and page fragments, plus HTMX-driven UI |
| **CLI Tools** | Artisan-like commands | Custom CLI with task runner using `github.com/dracory/base/cli` |
| **Middleware** | Built-in middleware | `github.com/dracory/rtr/middlewares` - Comprehensive middleware suite (CORS, rate limiting, security headers, jail bots, etc.) |
| **HTMX Support** | Not built-in | `github.com/dracory/base/htmx` - HTMX utilities and helpers |
| **Configuration** | Environment-based config | `github.com/dracory/base/config` with encrypted environment variable support |
| **Email** | Built-in email | `github.com/dracory/email` - Email package with SMTP support |
| **File Handling** | Built-in filesystem | `github.com/dracory/base/files` - File utilities |
| **Security** | Built-in CSRF/session | `github.com/dracory/csrf`, `sessionstore`, `auditstore`, `blindindexstore`, `vaultstore` |
| **Admin Panels** | Not built-in | `shopadmin`, `blogadmin`, `useradmin`, `statsadmin` packages |
| **API / LLM** | Not built-in | `github.com/dracory/api`, `github.com/dracory/llm` |
| **E2E Testing** | Not built-in | `/e2e` suite - chromedp, Playwright, and go-rod runners |

## Dependency Management

### Goravel Dependencies
- **Core**: `github.com/goravel/framework` (monolithic framework)
- **Database**: GORM with multiple drivers
- **Routing**: Chi router
- **Validation**: Built-in validation package
- **Authentication**: Built-in auth package
- **Queue**: Built-in queue system

### Blueprint Dependencies
- **Core**: Modular architecture with specialized packages
- **Routing**: `github.com/dracory/rtr` (standalone router package)
- **Database**: `github.com/dracory/database` (transitive, consumed via the store packages)
- **ORM**: `github.com/dracory/neat` - Eloquent-inspired ORM powering migrations, seeders, models, and the store packages
- **API / LLM**: `github.com/dracory/api`, `github.com/dracory/llm`
- **Security**: `github.com/dracory/csrf`, `github.com/dracory/auth`, `github.com/dracory/auditstore`, `github.com/dracory/blindindexstore`, `github.com/dracory/vaultstore`
- **Admin Panels**: `github.com/dracory/shopadmin`, `blogadmin`, `useradmin`, `cmsstore`, `statsadmin`
- **UI**: `github.com/dracory/ui`, `github.com/dracory/hb`, `github.com/dracory/base/htmx`
- **E2E Testing**: `/e2e` suite with chromedp, Playwright, and go-rod runners
- **Utilities**: `github.com/dracory/base` (utilities: htmx, cfmt, files, http, url, types, etc.)
- **Authentication**: `github.com/dracory/auth` (standalone auth package)
- **Queue**: `github.com/dracory/taskstore` (standalone task queue)
- **Data Stores**: Specialized packages (blogstore, cmsstore, userstore, cachestore, etc.)
- **CLI**: `github.com/dracory/base/cli` (generic CLI dispatcher)
- **Email**: `github.com/dracory/email` (standalone email package)

**Key Difference**: Blueprint uses a modular package ecosystem where each component is a standalone, reusable package that can be used independently or combined. Goravel is a monolithic framework with integrated components.

## Key Differences

### 1. **Modularity vs Convention**
- **Goravel**: Monolithic framework with Laravel conventions, less configuration needed
- **Blueprint**: Highly modular package ecosystem, requires more setup but offers greater flexibility and reusability

### 2. **Ecosystem**
- **Goravel**: Growing ecosystem with Laravel-like packages, framework-specific
- **Blueprint**: Modular ecosystem with standalone `dracory/*` packages that can be used independently in any Go project

### 3. **Learning Curve**
- **Goravel**: Easier for Laravel developers, steeper for pure Go developers due to framework-specific patterns
- **Blueprint**: More Go-idiomatic, easier for experienced Go developers, follows standard Go package patterns

### 4. **Database Architecture**
- **Goravel**: Traditional ORM approach with GORM, model-based
- **Blueprint**: Neat ORM (Eloquent-inspired: migrations, seeders, factories, relationships, soft deletes) with a store-based architecture - specialized packages for different data types, context-aware operations, transaction support

### 5. **CLI Experience**
- **Goravel**: Artisan-like commands familiar to Laravel developers
- **Blueprint**: Generic CLI dispatcher from `github.com/dracory/base/cli` with type-safe command registration

### 6. **Package Reusability**
- **Goravel**: Components are tightly coupled to the framework
- **Blueprint**: Each package (rtr, database, base, auth, etc.) is standalone and can be used in any Go project without the full Blueprint starter template

### 7. **Routing Capabilities**
- **Goravel**: Chi-based routing with Laravel-like syntax
- **Blueprint**: Advanced router (`github.com/dracory/rtr`) with middleware chains, domain-based routing, route groups, declarative configuration, multiple handler types

## Performance Considerations

### Goravel
- **Pros**: Optimized for common web patterns, good caching system, Chi router performance
- **Cons**: Additional abstraction layers may impact performance slightly, monolithic framework overhead

### Blueprint
- **Pros**: Lightweight core with modular packages, specialized stores for optimal performance, SQLite optimizations (WAL mode, connection pooling), high-performance router (rtr) with minimal allocations
- **Cons**: Performance depends on implementation quality of individual packages, but packages are independently optimized and tested

## Development Experience

### Goravel
```go
// Laravel-like syntax with framework-specific response types
func (r *UserController) Show(ctx context.Context, id string) response.Response {
    user, err := r.user.FindByID(id)
    if err != nil {
        return response.Json().Error(err)
    }
    return response.Json().Success(user)
}
```

### Blueprint
```go
// Go-idiomatic approach with rtr router
func (c *UserController) Show(w http.ResponseWriter, r *http.Request) {
    userID := rtr.MustGetParam(r, "id")
    user, err := c.userService.FindByID(userID)
    if err != nil {
        rtr.JSONResponse(w, r, `{"error": "User not found"}`)
        return
    }
    rtr.JSONResponse(w, r, user)
}

// Or using rtr's JSON handler
rtr.GetJSON("/users/:id", func(w http.ResponseWriter, r *http.Request) string {
    userID := rtr.MustGetParam(r, "id")
    user, err := userService.FindByID(userID)
    if err != nil {
        return `{"error": "User not found"}`
    }
    return userJSON
})
```

## Migration Considerations

### From Blueprint to Goravel
1. **Pros**: Standardized conventions, larger community, Laravel-like patterns
2. **Cons**: Significant refactoring required, loss of modular package architecture, loss of specialized stores, framework lock-in

### From Goravel to Blueprint
1. **Pros**: Greater flexibility with modular packages, ability to use packages independently, custom store architecture, no framework lock-in
2. **Cons**: More initial setup required, learning curve for package ecosystem, smaller community

## Recommendations

### Choose Goravel if:
- You're coming from a Laravel background and want familiar patterns
- You prefer convention over configuration with minimal setup
- You want a monolithic framework that "just works" out of the box
- You value Laravel-like ecosystem and don't mind framework lock-in
- You're building a typical web application and don't need custom components

### Choose Blueprint if:
- You want maximum flexibility with a modular package ecosystem
- You prefer a component-based architecture with reusable packages
- You need specialized data stores for different use cases
- You want a Laravel-style ORM experience (Neat ORM: migrations, seeders, relationships, soft deletes) without framework lock-in
- You want to maintain full control over the architecture
- You want to use packages independently in other Go projects
- You value Go-idiomatic patterns over framework-specific conventions
- You need advanced routing features (domain-based routing, middleware chains, declarative config)
- You want HTMX support built-in
- You need encrypted environment variable support

## Conclusion

Both frameworks have their strengths:

- **Goravel** excels at developer productivity and convention-based development with a monolithic framework approach
- **Blueprint** offers superior flexibility through a modular package ecosystem with standalone, reusable components

The choice depends on your team's background, project requirements, and long-term architectural goals. Blueprint's modular design with specialized packages (rtr, database, base, auth, etc.) provides unique advantages for complex applications with diverse data management needs and allows for package reuse across multiple projects. Goravel offers a more standardized, familiar experience for developers transitioning from Laravel but comes with framework lock-in.

**Key Takeaway**: Blueprint is not just a framework—it's a modular ecosystem of standalone packages that can be used independently or combined. This gives you the flexibility to use only what you need, mix and match packages, and avoid framework lock-in. Goravel provides a more traditional monolithic framework experience with less setup but less flexibility.

## Next Steps

Consider creating a proof-of-concept application using both frameworks to evaluate:
1. Development velocity
2. Performance characteristics
3. Team productivity
4. Maintenance overhead

This hands-on comparison will provide the most accurate assessment for your specific use case.
