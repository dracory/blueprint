# Implementation Patterns Observed in Multica

This file summarises implementation details found in the public documentation and a shallow clone of `github.com/multica-ai/multica` inspected on 2026-12-03.

## Repository layout

Relevant top-level structure:

- `server/` — Go backend, CLI, daemon, migrations, agent adapters
- `apps/web/` — Next.js web application
- `apps/desktop/` — Electron app
- `apps/mobile/` — Expo/React Native app
- `apps/docs/` — documentation site
- `packages/core/` — headless client logic, API client, query hooks, shared stores
- `packages/ui/` — UI primitives
- `packages/views/` — shared web/desktop business views
- `deploy/helm/multica/` — Helm deployment
- `docker/` — Docker assets

For this project, `server/` is the only directly relevant implementation reference. The frontend is large and not aligned with Blueprint's thin-controller/admin-package style.

## Initial domain model

The initial migration contains these core tables:

- `workspace`
- `member`
- `agent`
- `issue`
- `comment`
- `inbox_item`
- `agent_task_queue`
- `daemon_connection`
- `activity_log`

Notable design choices:

- `issue.assignee_type` + `assignee_id` is polymorphic (`member`, later `agent`/`squad`).
- `comment.author_type` + `author_id` is also polymorphic.
- `activity_log` records actor type, action, and JSON details.
- `agent_task_queue` stores execution status, timestamps, result JSON, and error.

This model is simple enough to adapt, although this project should avoid foreign-key-heavy design if that conflicts with its existing store conventions.

## Runtime separation

Migration `004_agent_runtime_loop` introduces `agent_runtime` as a separate table:

- workspace ID
- daemon ID
- name
- runtime mode
- provider
- status
- device info
- metadata
- last seen timestamp

Agents then reference a runtime. Task queue rows also carry `runtime_id` so queued work can be claimed by the correct machine/tool.

This is a key pattern: **agent identity must not be conflated with the machine that executes it**.

## Run lifecycle

Documented run states include:

- `deferred`
- `queued`
- `dispatched`
- `waiting_local_directory`
- `running`
- `completed`
- `failed`
- `cancelled`

Important lifecycle behaviours:

- Queued runs wait for offline runtimes instead of immediately failing.
- Infrastructure failures can retry automatically; agent-caused errors generally do not.
- Failed runs can be manually retried.
- Changing an issue assignee/status does not stop an already-running execution; cancellation is explicit.
- Run records are immutable history; retrying creates another run rather than overwriting the old one.

## Agent adapter interface

`server/pkg/agent/agent.go` defines a narrow interface:

```go
type Backend interface {
    Execute(ctx context.Context, prompt string, opts ExecOptions) (*Session, error)
}
```

`ExecOptions` carries provider-neutral execution concerns:

- working directory
- model
- system prompt / runtime brief
- max turns
- timeout and inactivity watchdogs
- resume session ID and continuity metadata
- task-scoped API token
- Multica server URL and workspace ID
- extra CLI arguments
- MCP config
- thinking/reasoning level
- provider-specific optional fields

Lesson: keep the interface narrow, but expect real-world provider support to become messy. Start with a small adapter surface and add providers only when needed.

## Task-scoped credentials

Multica mints a task-scoped token (`MULTICA_TOKEN`) at claim time. It is bound to that agent and run, preventing the run from acting as the human user or another agent through the Multica API.

This is a strong pattern for SwiftAI: agent tool calls should use scoped identities and be auditable as agent actions, not generic admin actions.

## Skills

Migration `008_structured_skills` introduces:

- `skill` — workspace-level skill metadata/content/config
- `skill_file` — supporting files with paths and content
- `agent_skill` — many-to-many binding

Multica uses `SKILL.md` as the main file and supports supporting references, templates, and scripts. Skills can be attached to multiple agents and enabled/disabled per agent.

Important security warning from the docs: imported skills may contain scripts/commands/unsafe instructions and are not sandboxed or reviewed by Multica. Trusted sources are required.

## Squads

Migration `084_squad` introduces:

- `squad` — leader agent, name, description, creator
- `squad_member` — polymorphic agent/member rows with role text

The important part is not the schema but the operating protocol:

1. Assigning an issue to a squad wakes the leader, not every member.
2. The leader receives a roster and routing instructions.
3. The leader delegates by mentioning members.
4. The leader stops after dispatching.
5. Follow-up comments re-trigger the leader or direct members depending on collaboration mode.
6. Guardrails prevent endless handoffs.

This is a useful later-phase model for manager/employee agents, but it depends on reliable runs, mentions, and audit history. It should not be the first implementation target.

## Autopilots

Migration `042_autopilot` introduces:

- `autopilot` — recurring work definition and assignee
- `autopilot_trigger` — schedule/webhook/API trigger
- `autopilot_run` — one autopilot execution, linked to issue/task

Execution modes:

- **Create issue** — creates durable collaborative work and then assigns it.
- **Run only** — creates a run with no issue; useful for low-value background work.

Webhook support includes event filters, payload conditions, idempotency keys, and delivery records. This is powerful but complex. A first implementation should support simple schedules before webhook filtering.

## Security model

Multica explicitly states that runs are not sandboxed by default. A run executes with the permissions of the OS user running the daemon. The real boundary must be outside the daemon:

1. dedicated Unix user
2. container
3. virtual machine

Multica does provide blast-radius conveniences:

- per-run working directories
- per-run agent state
- run-scoped API tokens

But these are not a strong filesystem sandbox.

For SwiftAI, this validates the agent-harness proposal's `WorkspaceRoot`, approval callbacks, and restricted tool design. We should not treat prompt instructions as a security boundary.

## License and reuse constraints

Multica uses the “Multica License”: Apache 2.0 plus additional conditions.

Important restrictions:

- Internal use within a single organization is free.
- Providing Multica as a hosted service to third parties requires a commercial license, even if free.
- Embedding Multica as a component of a commercially distributed product/service requires a commercial license.
- UI branding/copyright cannot be removed without a waiver.
- Backend/daemon/CLI use without the UI still requires attribution when redistributed or operated as a product.
- `server/ee/` and `packages/ee/` are separately commercially licensed.

Conclusion: use Multica as inspiration. Do not copy substantial code or embed it in a product without legal review. A clean-room implementation of the small concepts we need is safer.
