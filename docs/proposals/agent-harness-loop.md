# Proposal: Agent Harness — Tool-Calling Agent Loop on top of `dracory/llm`

## Status

Proposed

## Context

Blueprint already has the LLM access layer (`dracory/llm` — OpenRouter, Gemini,
Anthropic, mock) wired into the admin adapters, and `dracory/llm` v1.10.0
already ships tool-calling primitives (`RoleTool`, `ToolChoiceAuto/None/Required`).
What is missing is the **agent harness**: the loop that sends conversation
history to the model, executes the tool the model requests, appends the result,
and repeats until the model answers — plus the guardrails that make that loop
safe to run.

Jeff Bailey's *Agent Harness Tutorial* (2026-11-17) distils this anatomy well:
everything except the model is harness — history management, a tool registry,
the loop, budgets, workspace fencing, and confirmation before risky actions.

The project has empty scaffolds waiting for exactly this:

- `pkg/agentstore`, `pkg/agentadmin/{chats,models,personas,prompts,providers,mcps}` — empty
- `internal/mcpclient` — empty
- `llm.AgentInterface` (`SetRole`/`SetTask`/`Execute`) exists but is trivial — no tools, no loop

## Goal

Implement a small, testable agent-loop package that fills these scaffolds,
adapted from the CLI-centric article to Blueprint's server-side, multi-provider,
approval-workflow context.

## Key Design Decisions

1. **Loop sits on top of `llm.LlmInterface`, not beside it** — the harness is
   provider-agnostic; whatever `dracory/llm` can reach (hosted or local
   Ollama-compatible endpoint) the harness can use unchanged.
2. **Tools are a narrow interface**, registered explicitly per agent run — no
   global mutable registry:

   ```go
   type Tool interface {
       Name() string
       Description() string
       Schema() map[string]any              // JSON schema for arguments
       Execute(ctx context.Context, args json.RawMessage) (string, error)
       RequiresApproval() bool
   }
   ```

3. **Guardrails are first-class options, not afterthoughts**:
   - `MaxRounds` — hard budget on tool-call rounds; runaway loops cost real
     money on OpenRouter, so the default is low (~10–25) and an error is
     returned when exhausted rather than a silent stop.
   - `WorkspaceRoot` — file/shell tools reject paths escaping the root
     (`filepath.Abs` + prefix check); same containment philosophy as the
     `cmd/ai-browser` disposable-sandbox pattern.
   - `ApprovalFunc` — unlike the article's terminal prompt, approval here is a
     callback; the web implementation persists a pending row (fits existing
     `taskstore`) and the CLI/tests can auto-approve. Tools with side effects
     (write, exec) default to requiring approval.
4. **Testing without a model** — verify the loop against `llm.ProviderMock`
   (already in the library) scripted to emit canned tool calls; supplement with
   an `httptest.Server` fake only for the wire-level provider tests. Table-driven
   tests per AGENTS.md.
5. **History is the caller's problem, the loop's input/output** — the loop
   accepts and returns the full message slice so callers can persist it
   (`chatstore` exists for exactly this) without the harness owning storage.
6. **MCP integration is out of scope for phase 1** — `internal/mcpclient` stays
   empty; once the loop exists, an MCP server can be adapted into the `Tool`
   interface as a follow-up.

## Proposed Implementation

### Phase 1 — `pkg/agentstore` core loop

- `Tool` interface + a few built-in safe tools: `read_file`, `list_files`,
  `write_file`, `run_shell` (write/exec gated behind `RequiresApproval`).
- `Run(ctx, llm, history, tools, Options) (finalHistory, error)`:
  append user message → call model → if tool calls, approve/execute/append
  results → repeat → stop when the model answers or `MaxRounds` hit.
- Workspace-fenced path resolution helper shared by file tools.
- Table-driven tests with `ProviderMock` covering: no-tool answer, single tool
  round, multi-round, round exhaustion, approval denied, path escape rejected.

### Phase 2 — Persistence + `/ai` employees

- Store agent runs and tool-call audit trail (leverage `chatstore` /
  `auditstore`; record every tool call, args, result, approval decision).
- Wire the `/ai` filesystem-company employees (currently empty) as agents with
  role/task prompts and a restricted tool set per employee.

### Phase 3 — Admin UI (`pkg/agentadmin` scaffolds)

- Fill `pkg/agentadmin/{chats,models,providers,prompts,personas}` following the
  established thin-controller + `adapters` bridge pattern used by
  blogadmin/shopadmin.
- Approval UI: pending tool calls rendered as actionable rows for an admin.

### Phase 4 (optional) — MCP tools

- Implement `internal/mcpclient` to expose MCP server tools through the `Tool`
  interface, so external tool ecosystems plug in without harness changes.

## What the article does NOT give us

- HTTP/provider plumbing — already better in `dracory/llm` (multi-provider).
- Terminal approval prompts — replaced by the `ApprovalFunc` callback.
- Single-binary distribution — irrelevant for a web application.

## Risks

- `llm.AgentInterface` may need extension (or bypass) — its `Execute()` returns
  only a string; the loop needs structured tool calls. Prefer composing
  `LlmInterface` directly rather than stretching `AgentInterface`.
- Token cost of full-history resend per round — mitigate with `MaxRounds` and,
  later, history compaction/summarisation.

## References

- Jeff Bailey, *Agent Harness Tutorial: Build a Coding Agent in Go*,
  2026-11-17 — https://jeffbailey.us/blog/2026/11/17/how-do-i-build-an-agent-harness/
- Anthropic, *Building Effective Agents* — "agents are typically just LLMs
  using tools based on environmental feedback in a loop"
