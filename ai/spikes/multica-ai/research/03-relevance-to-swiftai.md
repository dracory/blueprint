# Relevance to SwiftAI/Blueprint

## Current project context

The repository already has the beginning of an agent/AI-company layer:

- `/ai` — intended filesystem-based AI company structure: employees, decisions, SOPs, tasks, memory
- `pkg/agentstore` — empty scaffold
- `pkg/agentadmin/{chats,models,personas,prompts,providers,mcps}` — empty admin scaffolds
- `internal/mcpclient` — empty scaffold
- `docs/proposals/agent-harness-loop.md` — proposal for a provider-agnostic tool-calling agent loop
- `dracory/llm` — provider access and tool-calling primitives
- `chatstore`, `taskstore`, `auditstore` — possible persistence/audit building blocks

The current proposal correctly identifies the missing low-level harness: model → tool call → tool result → model, with budgets, workspace fencing, and approvals.

Multica shows the missing higher-level operating model: durable work assignment, execution history, reusable agent identities, runtimes, skills, routing, scheduling, and human review.

## Concept mapping

| Multica concept | SwiftAI/Blueprint equivalent or candidate |
|---|---|
| Workspace | Application tenant/company context; possibly `/ai` root for now |
| Issue | `taskstore` task or a new agent-work record |
| Agent | `/ai/employees` employee definition + future `agentstore.Agent` |
| Runtime | Future `agentstore.Runtime` or worker registration |
| Run | Future `agentstore.Run` plus audit events |
| Skill | `/ai/sops` or `.agents/skills`-style package |
| Squad | Future manager/delegation concept; not needed yet |
| Autopilot | Existing cron/background workers could trigger agent tasks later |
| Inbox | Existing notification/task UI patterns; not core initially |
| Execution log | `auditstore` + dedicated run-event stream |

## What is directly useful now

### 1. Separate durable work from execution

Multica's most important distinction:

- an **issue/task** represents the goal and accumulated context
- a **run** represents one attempt/execution against that goal

This maps well to the current project. A task may need multiple agent runs because of retries, human feedback, or changing assignees. Do not overwrite execution history.

### 2. Treat agent identity as configuration, not a process

A Multica agent is not a daemon or long-running process. It is reusable configuration:

- name/identity
- instructions
- model/provider
- skills
- access
- runtime binding
- execution settings

This matches `/ai/employees`: an employee should be a durable definition that can be invoked for many runs.

### 3. Treat skills as reusable operational knowledge

Multica separates:

- instructions — who the agent is and what it is responsible for
- skills — reusable methods for kinds of work

That maps cleanly to the difference between an employee role prompt and an SOP. `/ai/sops` should be attachable to multiple employees rather than duplicated into every employee prompt.

### 4. Record run events as first-class audit data

Multica's execution log can replay messages, tool calls, errors, cost, timing, retries, and outcomes. For an AI company layer, this is not optional; it is the memory of what the company did.

`auditstore` can help, but a dedicated run-event stream is likely a better fit for high-volume append-only events.

### 5. Keep security boundaries explicit

Multica assumes agents are unsandboxed and recommends isolating the daemon user/container/VM. Our harness proposal already includes `WorkspaceRoot` and `ApprovalFunc`; keep those as hard design constraints.

## What should not be copied now

### 1. The full product surface

Multica includes web, desktop, mobile, docs collaboration, channels, Git host integrations, analytics, real-time coediting, many provider adapters, and a large migration history. None of that is needed for the next Blueprint iteration.

### 2. Deep multi-provider CLI adapters immediately

Multica supports 31 coding tools. That breadth is expensive. This project already has `dracory/llm`; the first implementation should be provider-agnostic at the LLM API level, not a process manager for many CLI tools.

### 3. Squads before reliable runs

Leader routing depends on reliable mention triggers, run state, history, and deduplication. Implementing squads before those primitives exist would create a fragile control loop.

### 4. Webhook filtering complexity

Autopilot webhook filters, payload conditions, and delivery semantics are useful but premature. Start with manual triggers and simple schedules.

## Implications for `agent-harness-loop.md`

The existing proposal remains valid, but Multica research suggests additions:

1. **Add a durable Run abstraction** around the loop rather than treating the loop as a one-off function only.
2. **Add run events** for model messages, tool calls, approvals, errors, and completion.
3. **Separate agent definition from execution options** so the same employee/agent can run repeatedly.
4. **Keep skills/SOPs outside the core loop** and inject them as context or tool resources.
5. **Design for future runtime separation** even if phase 1 executes in-process.

## Strategic fit

Multica validates the overall direction of the `/ai` company layer. The strongest overlap is conceptual:

- agents as teammates, not chat sessions
- work survives individual model sessions
- reusable operational knowledge compounds
- human review remains the gate for consequential action
- every action should be auditable

The difference is scope: Multica is building a full team workspace product. SwiftAI/Blueprint only needs the minimal operating layer necessary to support agent employees inside this application.
