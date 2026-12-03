# Spike: Multica AI

## Status

Completed — 2026-12-03

## Spike question

What can Multica AI teach us about coordinating AI coding agents as first-class teammates, and should SwiftAI/Blueprint adopt Multica itself, copy its architecture, or implement selected concepts natively?

## Executive summary

Multica is a source-available, self-hostable workspace where humans and AI coding agents collaborate on issues. Its central idea is not a better model or agent loop; it is the **operating layer around agents**: issues, agents, runtimes, runs, skills, squads, autopilots, review gates, notifications, and audit trails.

The most important architectural lesson is the separation of:

- **Agent** — reusable identity, instructions, model, access, and runtime binding.
- **Runtime** — a machine plus an installed coding tool that can execute work.
- **Run** — one concrete execution record with state, logs, cost, retries, and results.
- **Issue** — durable work context that survives individual sessions and runs.
- **Skill** — reusable working method packaged as `SKILL.md` plus supporting files.
- **Squad** — leader-mediated routing across multiple agents/members.
- **Autopilot** — schedule/webhook-triggered recurring work.

## Verdict

**Adapt the concepts natively; do not embed Multica or copy it wholesale.**

Reasons:

1. Multica is close conceptually to the `/ai` company layer, but it is a full product with a large backend, frontend, desktop/mobile surface, migration history, and operational complexity.
2. Its license is source-available, not OSI open source. Internal use is allowed, but hosted third-party use and commercial embedding require a commercial license. That makes copying or embedding strategically risky.
3. The useful ideas for this project are narrow and can be implemented in existing Blueprint style around `pkg/agentstore`, `pkg/agentadmin`, `internal/mcpclient`, `dracory/llm`, `chatstore`, `taskstore`, and `auditstore`.
4. Multica's security model confirms that unattended agents must be treated as unsandboxed processes; our agent harness should keep workspace fencing and approvals as first-class guardrails.

## Recommended direction

Use Multica as a reference architecture for the next iteration of the agent system:

1. Build the small agent harness proposed in `docs/proposals/agent-harness-loop.md`.
2. Model agent executions as durable **runs**, separate from tasks/issues.
3. Introduce reusable agent identities and skills before attempting squads or autopilots.
4. Add scheduling/webhooks only after the core run/audit model is stable.

Detailed research and recommendations are in [`research/`](research/):

1. [Multica overview](research/01-multica-overview.md)
2. [Implementation patterns](research/02-implementation-patterns.md)
3. [Relevance to SwiftAI/Blueprint](research/03-relevance-to-swiftai.md)
4. [Recommendation](research/04-recommendation.md)
5. [Sources](research/05-sources.md)
