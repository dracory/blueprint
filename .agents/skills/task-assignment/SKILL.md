---
name: task-assignment
description: Use when creating, assigning, starting, reviewing, or completing a task, or when defining a standing directive. Manages task pages in ai/tasks/.
---

# Task Assignment and Tracking

**Owner**: Director (MD)

## Purpose

Define the standard process for creating, assigning, and tracking tasks for AI employees.

## Steps

1. **Define Task**
   - Clear description of work required
   - Specific acceptance criteria
   - Identify dependencies
   - Set realistic deadline

2. **Assign to Employee**
   - Match task to employee capabilities
   - Consider current workload
   - Verify employee availability

3. **Document Task**
   - Create the page from `ai/assets/templates/task.html` (use the `site-pages` skill) in the appropriate `ai/tasks/` subfolder:
     - `pending/` for tasks not yet started
     - `in_progress/` for tasks currently being worked on
     - `review/` for finished work awaiting verification
     - `completed/` for verified tasks
     - `standing/` for standing directives (ongoing cadence contracts)
   - Name the file `YYYY_MM_DD_slug.html` using the date the task is created (e.g. `2026_11_06_write_landing_page.html`). Check the current date; do not guess it. If the name already exists, make the slug more specific.
   - Add it to the right section of `ai/tasks/index.html`

4. **Communicate Assignment**
   - Notify assigned employee
   - Explicitly instruct: "Move the task page from `pending/` to `in_progress/`, update the status, and update `ai/tasks/index.html` before beginning work"
   - Provide context and requirements

5. **Monitor Progress**
   - Track task status updates
   - Provide support as needed
   - Adjust deadlines if necessary

6. **Review Completion**
   - The assignee fills in the Evidence section (command output, links, diffs) and moves the task to `review/`
   - A different reviewer (another employee, a fresh session, or GOD) verifies each acceptance criterion against the evidence, re-running checks where possible
   - Approve: continue to step 7
   - Reject: write feedback under Review Feedback and move the task back to `in_progress/`

7. **Complete Task**
   - Move the task page from `review/` to `completed/`
   - Set the status to Completed (badge `text-bg-success`)
   - Tick the acceptance criteria that were met (add `checked` to the checkbox)
   - Document lessons learned if applicable

8. **Keep the Index Current**
   - Every time a task is created or moved, update `ai/tasks/index.html`: move its entry to the right section and update its status badge. Moving a task between stages follows the "Moving a page" rules in the `site-pages` skill.

## Task Priority Guidelines

- **Critical**: Blocks other work, MVP-critical, time-sensitive
- **High**: Important for near-term goals, user-facing
- **Medium**: Standard work, non-blocking
- **Low**: Nice-to-have, can be deferred

## Workload Management

**Rule**: Each employee should have maximum 1-2 tasks in progress at any time.

**Rationale**:
- Prevents task overload and context switching
- Ensures focus on high-priority work
- Maintains quality standards

## Subagent Orchestration

When MD uses subagents to execute employee tasks:
- Treat concurrent subagents as occupying the assigned employee's workload slots; do not exceed 1-2 in-progress tasks per employee.
- Give each concurrent subagent disjoint file ownership and explicit scope boundaries so parallel work cannot collide.
- MD centralizes task movement and `ai/tasks/index.html` updates; subagents may fill only their own task Evidence section unless MD explicitly delegates otherwise. This prevents concurrent index corruption.

## Standing Directives

### What is a Standing Directive?

A standing directive is a task type for ongoing cadence contracts: work that recurs on a fixed schedule (daily, weekly) over an extended period with no single completion event.

### How Standing Directives Work

1. **Standing directive page** lives in `ai/tasks/standing/` (made from `page.html`). It defines:
   - Purpose and scope
   - Cadence (frequency, batch size, active window)
   - Rules that apply to every child task
   - List of child tasks (updated as they are created)
2. **Child tasks** are created in `ai/tasks/pending/` (one per batch/delivery). Each child task:
   - References its parent standing directive
   - Has a hard due date and concrete deliverable
   - Moves to `completed/` (via `review/`) when the deliverable is done
3. The standing directive stays in `standing/` for the duration of its active window. It does NOT move to `completed/`.

### When to Use a Standing Directive vs. Regular Tasks

| Use a standing directive when... | Use regular tasks when... |
|---|---|
| Work recurs on a fixed cadence | Work is a one-off deliverable |
| Active window is >1 week | Work completes in a single session |
| Each delivery is a discrete batch | No recurring batches |
