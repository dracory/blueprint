---
name: site-pages
description: Use whenever creating, editing, moving, or archiving any page under ai/ (every file there is an HTML page), or when a folder's index.html needs updating.
---

# Site Pages

Everything in `ai/` is a static HTML site that GOD browses by opening `ai/index.html`. Follow these rules for every page.

## Create a page

1. Copy the matching template from `ai/assets/templates/`:

| Page | Template |
|---|---|
| Any general page (memory, standing directive, profile, archive pages) | `page.html` |
| A folder's index | `list.html` |
| Decision | `decision.html` |
| Task | `task.html` |
| Escalation | `escalation.html` |
| Employee role | `employee.html` |
| Employee lessons learned | `lessons.html` |

2. Name it. Decisions, tasks, and escalations are named `YYYY_MM_DD_slug.html` (see their skills). Any other page gets a short lowercase name with underscores, such as `facts.html`.
3. In the `<script>` line, replace `{{ROOT}}` with `../` once per folder level below `ai/` (nothing at the `ai/` root). Examples:
   - `ai/company-profile.html`: `assets/site.js`
   - `ai/decisions/2026_11_06_use_postgres.html`: `../assets/site.js`
   - `ai/tasks/pending/2026_11_06_write_landing_page.html`: `../../assets/site.js`
4. Replace the placeholder content. Keep `<title>` and the `<h1>` the same text.
5. Add the page to its folder's `index.html`: a list item with a link, a one-line summary, and a status badge if the page has a status.

## Page rules

- Plain semantic HTML. Use only the Bootstrap classes the templates already use.
- No inline styles. No `<script>` other than the one in the template. The header, navigation, and theme switcher are added by `assets/site.js`; never copy them into a page.
- Link to other pages with relative links ending in `.html`.
- One `<h1>` per page. Write dates as `YYYY-MM-DD`.
- Do not edit `ai/assets/` unless GOD asks.

## Status badges

The status is shown as `<span class="badge text-bg-...">Status</span>`. Use the class for the status, and change both the text and the class when the status changes:

| Status | Class |
|---|---|
| Pending, Open | `text-bg-warning` |
| In progress | `text-bg-primary` |
| Review | `text-bg-info` |
| Approved, Completed, Resolved, Active | `text-bg-success` |
| Superseded | `text-bg-secondary` |

## Moving a page

When a page moves to another folder (a decision to `archive/`, an escalation to `resolved/`, a task between stages):
1. Move the file.
2. If the folder is at a different depth, fix the `../` count in its `<script>` line. Moves between folders at the same depth (for example `pending/` to `in_progress/`) need no change.
3. Move its entry to the right section of the index page, and fix the link.
4. Update the status text and badge on the page and in the index.

## Check

- `{{ROOT}}` must not remain in any page. `grep -rn "{{ROOT}}" ai --include=*.html` should only match files in `ai/assets/templates/`.
- From the page's folder, the path in its `<script>` line must reach `ai/assets/site.js`.
