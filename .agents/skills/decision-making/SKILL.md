---
name: decision-making
description: Use when a strategic, operational, or tactical decision must be made and documented, or when an earlier decision is being replaced. Creates a dated page in ai/decisions/.
---

# Decision Making Process

**Owner**: Director (MD)

## Purpose

Define the standard process for making and documenting company decisions.

## Steps

1. **Identify Decision Need**
   - Recognize a decision is required
   - Determine if within role authority
   - Check the GOD Approval Criteria in `ai/company-profile.html`

2. **Gather Context**
   - Read related decisions in `ai/decisions/` (active ones only; do not read `archive/` unless investigating history)
   - Collect relevant information
   - Identify constraints and requirements

3. **Evaluate Options**
   - List 2-3 alternative approaches
   - Assess pros/cons of each
   - Consider impact on company goals

4. **Make Decision**
   - Select best option
   - Document rationale clearly
   - Note any risks or trade-offs

5. **Document Decision**
   - Create the page from `ai/assets/templates/decision.html` (use the `site-pages` skill) as `ai/decisions/YYYY_MM_DD_slug.html` (e.g. `2026_11_06_use_postgres.html`)
   - The ID is today's date plus a short lowercase slug with underscores. Check the current date; do not guess it. There is no counter to look up. If the name already exists, make the slug more specific.
   - Add it to the Active section of `ai/decisions/index.html`

6. **Execute Decision**
   - If GOD approval is required, stop here: set status Pending, create an escalation in `ai/escalations/`, and wait for GOD's response
   - Otherwise take action to implement
   - Monitor outcomes
   - Record results in the decision page

7. **Review and Learn**
   - Assess decision effectiveness
   - Document lessons learned
   - If the decision sets a rule or a recurring procedure, write it into the relevant skill (SOP) in the same step, creating a skill if none fits. Add a one-line "why" next to the rule. The skill is what agents follow; the decision is only the record of why. Once absorbed, the decision can be archived.

## Superseding a Decision

Decisions are never rewritten, but superseded ones must not clutter the agent's context.

1. Create the new decision. It must be self-contained: carry over any context from the old one that still matters, and state in one line what it replaces and why (`Supersedes: [old file name]`). Nobody should need to read the old one.
2. On the old decision, set the status to Superseded (badge `text-bg-secondary`) with `Superseded by: [new file name]`, and move it to `ai/decisions/archive/`. This is one level deeper, so add one `../` to the `<script>` line (see the `site-pages` skill).
3. In `ai/decisions/index.html`, move the old decision's entry from Active to Archived and fix its link.
4. Only active decisions stay in `ai/decisions/`. Do not read `archive/` unless investigating history. Git history keeps everything as well.

Not every decision needs every section of the template; omit what does not apply.
