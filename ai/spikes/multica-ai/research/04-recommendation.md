# Recommendation

## Decision

**Adapt Multica's concepts natively. Do not adopt Multica as a dependency, embed it, or copy substantial implementation code.**

Multica is best treated as a reference implementation and product benchmark.

## Why not adopt Multica directly?

- It is a full product, not a library.
- It introduces PostgreSQL, a large Go server, a Next.js frontend, daemon/CLI operations, and many integrations.
- Its license is source-available with commercial-use restrictions.
- Our immediate need is much narrower: a safe, testable agent execution layer for Blueprint.
- Much of Multica's value comes from polish and operational completeness, not concepts we need on day one.

## What to implement natively

### Phase 1 — Core harness and run model

Build the agent harness proposed in `docs/proposals/agent-harness-loop.md`, but persist execution as a run.

Minimum concepts:

```text
Agent
- id
- name
- instructions
- provider/model config
- skill bindings
- created/updated metadata

Run
- id
- agent_id
- task/issue/reference ID (optional initially)
- trigger type
- status
- input/prompt reference
- result summary
- error/failure reason
- started/finished timestamps

RunEvent
- run_id
- sequence
- type: message, tool_call, tool_result, approval_request, approval_decision, error, status
- payload JSON
- created_at
```

Phase 1 can execute in-process. A separate runtime/daemon is not required yet.

### Phase 2 — Employees and skills

Connect `/ai/employees` to agent definitions.

- Employee instructions define responsibilities and boundaries.
- `/ai/sops` become reusable skills/SOP packages.
- Skills can be attached to multiple employees.
- Runs record which instructions/skills were used.

Use the existing skill style already present in the repository (`.agents/skills`) rather than inventing a completely different package format.

### Phase 3 — Review and audit UI

Fill `pkg/agentadmin` incrementally:

- agents/employees list and detail pages
- runs list and run transcript view
- approval queue for side-effecting tool calls
- provider/model configuration pages
- prompts/personas/skills management

Follow the established shopadmin/blogadmin thin-controller pattern rather than Multica's Next.js architecture.

### Phase 4 — Runtime separation

Only add runtimes when there is a real need to execute outside the web process.

A future runtime model should separate:

- control plane: creates runs, owns state, stores audit
- worker/runtime: claims runs and executes tools
- heartbeat/claim protocol
- run-scoped credentials

Do not start with a daemon. The first implementation can be synchronous/background-worker based.

### Phase 5 — Automation

After stable runs exist:

- manual trigger
- simple recurring schedule
- webhook trigger
- issue wakeups
- leader/squad routing

This order avoids building complex routing on top of unreliable execution primitives.

## Design principles to copy

These are conceptual patterns, not copied code:

1. **Agent is configuration; run is execution.**
2. **Run history is append-only.** Never overwrite prior attempts.
3. **Human review is explicit.** Work lands in review; it does not silently ship.
4. **Skills/SOPs are reusable packages.**
5. **Access and credentials are scoped.** Agent actions should not use broad user credentials by default.
6. **The agent is not the security boundary.** Use workspace fencing, approvals, scoped credentials, and OS/container isolation where needed.
7. **Retries create new attempts.** Preserve failure evidence.
8. **Every trigger is explicit.** Agents do not start work without assignment, mention, schedule, webhook, or manual action.

## Suggested first experiment

Implement a narrow proof of concept:

1. Define one agent/employee: `researcher`.
2. Attach one SOP/skill: `web-research`.
3. Run one task through the harness.
4. Persist the run and events.
5. Display the transcript in admin.
6. Require approval before any write/exec tool call.

Success criteria:

- transcript can be replayed
- failure creates inspectable evidence
- retry creates a new run
- tool calls are attributable to the agent
- no path outside workspace root is accessible
- no secrets are written to run events

## Open questions

1. Should `Run` live in `pkg/agentstore`, or should task orchestration remain in `taskstore` with agent events in `agentstore`?
2. Should employees be database rows, filesystem definitions under `/ai/employees`, or filesystem definitions synchronized into DB records?
3. How should SOP/skills be versioned so a run can reference the exact instructions used?
4. What is the minimum approval UI that fits existing admin patterns?
5. Should run transcripts use `auditstore`, `chatstore`, or a dedicated append-only event table?
6. Do we need webhook-triggered agents in the product, or only scheduled/internal triggers?

## Practical next step

Update `docs/proposals/agent-harness-loop.md` with a second proposal or amendment covering:

- `Agent` / `Run` / `RunEvent` model
- persistence boundaries
- approval workflow
- transcript redaction rules
- relationship to `/ai/employees` and `/ai/sops`

Then implement the smallest vertical slice described above.
