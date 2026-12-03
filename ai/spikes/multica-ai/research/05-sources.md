# Sources

Research performed on 2026-12-03 using public documentation and a shallow clone of the public repository.

## Official documentation

- Multica documentation home — https://multica.ai/docs
- Core concepts — https://www.multica.ai/docs/concepts
- How Multica works — https://www.multica.ai/docs/how-multica-works
- Agents — https://www.multica.ai/docs/agents
- Daemon and runtimes — https://www.multica.ai/docs/daemon-runtimes
- Runs — https://www.multica.ai/docs/tasks
- Skills — https://www.multica.ai/docs/skills
- Squads — https://www.multica.ai/docs/squads
- Autopilots — https://www.multica.ai/docs/autopilots
- Security model — https://www.multica.ai/docs/security-model
- CLI — https://www.multica.ai/docs/cli
- Comparison with OpenHands, Devin, and Factory — https://www.multica.ai/docs/compare/openhands-devin-factory

## Repository files

- GitHub repository — https://github.com/multica-ai/multica
- README — https://raw.githubusercontent.com/multica-ai/multica/main/README.md
- Vision — https://raw.githubusercontent.com/multica-ai/multica/main/VISION.md
- Self-hosting guide — https://raw.githubusercontent.com/multica-ai/multica/main/SELF_HOSTING.md
- License — https://raw.githubusercontent.com/multica-ai/multica/main/LICENSE

## Inspected implementation paths

A temporary shallow clone was inspected at `tmp/multica-ai-multica` and is not part of the application.

Relevant paths inspected:

- `server/pkg/agent/agent.go` — provider-neutral backend interface and execution options
- `server/pkg/agent/devin.go`, `claude.go`, `codex.go`, and neighbouring files — provider adapter breadth
- `server/internal/daemon/client.go` — daemon/server control-plane client patterns
- `server/migrations/001_init.up.sql` — initial workspace/agent/issue/task model
- `server/migrations/004_agent_runtime_loop.up.sql` — runtime separation
- `server/migrations/008_structured_skills.up.sql` — skill/skill-file/agent-skill model
- `server/migrations/042_autopilot.up.sql` — autopilot/trigger/run model
- `server/migrations/084_squad.up.sql` — squad/member model
- `server/go.mod` — Go backend dependency stack

## Version/context notes

- Search results showed Multica v0.14.0 in the changelog on 2026-12-02.
- The GitHub repository displayed approximately 58.9k stars and 7.8k forks at research time.
- The inspected repository was cloned at shallow depth from `main` on 2026-12-03.
