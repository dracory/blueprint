# Multica Overview

## What it is

Multica is a shared task board where people and AI coding agents work as teammates. It is source-available and self-hostable. The product does not primarily provide its own coding agent; instead, it coordinates existing agent CLIs such as Claude Code, Codex, Cursor Agent, Copilot CLI, Devin CLI, Factory Droid, OpenCode, and others.

The core product promise is:

> Assign work to an agent the way you would assign it to a teammate; the agent picks it up, reports progress, raises blockers, and hands the result back for review.

## Core objects

| Object | Meaning | Relevance to this project |
|---|---|---|
| Workspace | Container for a team, its work, configuration, agents, and history | Similar to a company/workspace boundary for `/ai` |
| Issue | Durable unit of work with description, discussion, status, assignee, and history | Comparable to a task, but richer and conversation-aware |
| Project | Groups related issues and binds resources such as repositories/directories | Useful later for scoping agents to initiatives |
| Agent | Reusable identity/configuration: instructions, model, skills, access, runtime | Maps closely to `/ai/employees` |
| Runtime | Execution environment: one computer plus one coding tool/runtime profile | Missing concept in the current project |
| Run | One execution record produced by a trigger | Missing durable execution/audit concept |
| Skill | Reusable method package centered on `SKILL.md` plus supporting files | Similar to `.agents/skills` and `/ai/sops` |
| Squad | A leader agent plus members; leader routes work | Maps to manager/delegation patterns in an AI company |
| Chat | Non-issue conversation; each message can trigger one run | Comparable to direct employee interaction |
| Inbox | Human notification center for assignments, mentions, and subscriptions | Useful for human-in-the-loop review |
| Autopilot | Schedule/webhook-triggered recurring agent work | Maps to recurring SOP execution |

## Execution model

The documented path of a run is:

1. An issue holds the work description, discussion, assignee, and context.
2. Assigning an issue, mentioning an agent, chatting, or firing an autopilot creates a run.
3. The run enters a queue.
4. A runtime on a connected computer claims the run.
5. The runtime invokes the configured local AI coding tool.
6. The tool reads the working directory, executes commands, and produces results.
7. Progress, comments, results, and tool activity are written back to the issue/run record.

Important distinction: finishing a run does not necessarily mean the issue is done. A single issue may produce many runs over time.

## Product architecture

Multica's self-hosting documentation describes this stack:

| Component | Technology |
|---|---|
| Backend | Go single binary, REST API + WebSocket |
| Frontend | Next.js |
| Database | PostgreSQL 17 with `pgcrypto` and `pg_trgm` |
| Optional docs collaboration | Node.js, Hocuspocus, Yjs |
| Local execution | `multica` CLI daemon running on user-controlled machines |

The server repository uses Chi, sqlc, PostgreSQL, WebSocket, Redis in some paths, Prometheus metrics, and a Cobra CLI.

## Execution/data boundary

Multica intentionally separates coordination from execution:

| Multica server stores | Connected computer owns/executes |
|---|---|
| Workspaces, issues, comments, statuses | AI coding tools and their credentials |
| Agent configuration and skills | Code directories and local files |
| Run status, records, results | File changes and command execution |

This boundary is important: the control plane can be hosted or self-hosted while execution remains on operator-controlled machines. However, agent custom environment variables and MCP configuration are stored server-side and sent to the runtime at execution time, so they are not purely local secrets.

## Supported-agent strategy

Multica does not bet on one agent vendor. Its backend contains a large adapter layer under `server/pkg/agent`, with provider-specific files for Claude, Codex, Cursor, Devin, OpenCode, Copilot, Droid, Kimi, Qwen, and many others.

The central interface is small:

```go
type Backend interface {
    Execute(ctx context.Context, prompt string, opts ExecOptions) (*Session, error)
}
```

The complexity lives in `ExecOptions` and provider-specific process/protocol handling. This validates an adapter approach, but also shows the cost of trying to support many agent CLIs deeply.

## Key product insight

Multica is not “an agent”. It is a **system of record and action for human-agent work**.

That is the main lesson for SwiftAI/Blueprint: the durable value is not only the agent loop, but the surrounding memory, accountability, audit, review, delegation, and repeatability.
