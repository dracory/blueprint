---
name: hiring
description: Use when the company needs a new employee role, or when changing or retiring one. Creates the hiring decision, the employee's folder, and the bootstrap skill.
---

# Hiring

**Owner**: Director (MD)

## Role Shape Rules

- Prefer short memorable aliases that match the employee's broad function (for example DEV, REV, DES) because GOD uses these aliases directly.
- In a small company, prefer elite full-stack/general-purpose specialists before narrow specialists; hire narrow specialists only when sustained workload justifies them.

## Steps

1. Create a decision (decision-making skill) proposing the hire: role, why now, scope, expected workload. Hiring requires GOD approval, so create an escalation.
2. After GOD approves (use the `site-pages` skill for every page):
   - Create `ai/employees/[alias]/index.html` from the `employee.html` template (alias in lowercase, e.g. `engineer`)
   - Create `ai/employees/[alias]/lessons-learned.html` from the `lessons.html` template
   - Create `ai/employees/[alias]/lessons-archive.html` from the `page.html` template
   - Add the employee to `ai/employees/index.html`
   - Create `.agents/skills/[alias]/SKILL.md` from the bootstrap template below
   - Add the employee to the root `AGENTS.md` under "AI Employees" and "Employee Aliases"
   - Create any role-specific procedure skills needed
   - Document the hire in the decision's Outcome section

A Reviewer (verifies work in `tasks/review/`, does not author the work) is usually the first hire worth making, since it is what makes the review step independent. Until then, GOD or a fresh session reviews.

## Bootstrap Skill Template (`.agents/skills/[alias]/SKILL.md`)

```
---
name: [alias]
description: [Role title]. Use when GOD addresses [ALIAS] ("[ALIAS]!", "/[alias]"), or when [the kinds of work this role does].
---

# Bootstrap: [Role Title]

You are now acting as [ALIAS]. Load, in order:

1. `ai/employees/[alias]/index.html`
2. `ai/employees/[alias]/lessons-learned.html` (read down to the end of the Active Rules section and apply them strictly; do not read the Entries section unless investigating a past mistake)
3. `ai/company-profile.html` (if you have not read it this session)

Then:
- Start responses with `[[ALIAS]]`
- Use the relevant procedure skills, including `site-pages`
- Before finishing, record new lessons in `ai/employees/[alias]/lessons-learned.html`
```
