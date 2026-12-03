# AI Company Framework: Setup Guide

**Version**: 11

A filesystem-based operating system for an AI company. AI agents are the employees; a human (GOD) is the sole owner and overseer. Everything is recorded in files so the company has persistent memory across sessions, models, and time. Everything in the `ai/` folder is a small static website, so GOD can open it in a browser and browse it.

This guide bootstraps the framework with one employee: the Director (MD). Additional employees are hired as needed via decisions.

Written for Devin, but tool-agnostic: it is just files.

---

## What You're Building

No database, no SaaS, no server. A directory tree that any AI agent can read, write, and navigate, and that GOD can browse.

**`ai/` is an HTML microsite.**
- Every file in `ai/` is an HTML page (except the shared code in `ai/assets/` and any scripts in `ai/tools/`).
- GOD opens `ai/index.html` in a browser (double-click is enough; no web server needed) and clicks through the company: profile, employees, decisions, tasks, escalations, memory.
- Pages use Bootstrap and the Bootlegance themes from a CDN. A theme settings dropdown in the header lets GOD change the theme, light/dark mode, and font size. The choice is remembered. The first load needs internet access for the styling; the pages are still readable plain HTML without it.
- Pages are made from templates, so they stay small and consistent for agents to read and write.

**Everything about the company lives in `ai/`. Skills are how it gets loaded.**
- `ai/employees/[alias]/` holds each employee: their role definition and their lessons learned.
- Each employee also has a thin **bootstrap skill** in `.agents/skills/[alias]/` that loads their folder. That lets you invoke an employee directly (e.g. `/md`) or just say "MD!".
- Procedure skills (`decision-making`, `task-assignment`, `hiring`, `site-pages`) hold how work is done.

**What stays Markdown:** the root `AGENTS.md` and the `SKILL.md` files, because agent tools look for exactly those. They are instructions for agents, not company records.

---

## Step 1: Create the Directory Structure

```
AGENTS.md                          # root rules (short), read automatically by most tools
.agents/
  skills/
    md/SKILL.md                    # bootstrap: loads ai/employees/md/
    decision-making/SKILL.md       # procedure (was SOP-001)
    task-assignment/SKILL.md       # procedure (was SOP-002)
    hiring/SKILL.md                # procedure
    site-pages/SKILL.md            # procedure: how to write pages in ai/
ai/
  index.html                       # home page of the microsite
  company-profile.html
  assets/
    site.js                        # shared shell: CDN styles, header, theme switcher
    templates/                     # page.html, list.html, decision.html, task.html,
                                   # escalation.html, employee.html, lessons.html
  employees/
    index.html
    md/
      index.html                   # role definition (source of truth)
      lessons-learned.html         # Active Rules (read every session) + recent entries
      lessons-archive.html         # obsolete or distilled lessons, not read by default
  decisions/
    index.html                     # lists active AND archived decisions
    archive/                       # superseded decisions, not read by default
  tasks/
    index.html
    pending/
    in_progress/
    review/
    completed/
    standing/
  escalations/
    index.html
    resolved/
  memory/
    index.html
  tools/
    index.html
```

Why this layout:
- `AGENTS.md` sits at the repo root because that is where agent tools look for it. A copy under `ai/` is usually not loaded automatically.
- A skill has a description saying when to use it, so the agent loads it when relevant, and you can invoke one by name. If your tool expects a different skills directory, symlink it to `.agents/skills/`. Check your tool's docs for how skills are invoked (for example `/md`).
- Employee skills are only bootstraps. The role and lessons stay in `ai/employees/[alias]/`, so there is one place to read or edit an employee.
- The skill folder name matches the employee's folder name, the lowercase alias (`md`).
- `ai/assets/` holds the only code in the site. Everything else is content.
- `tasks/review/` is a stage between `in_progress/` and `completed/`, so finished work is checked by someone other than its author.
- `escalations/` is the one place GOD looks to find what is waiting on them.

---

## Step 2: Build the Site Shell

### 2.1 `ai/assets/site.js`

Every page loads this one script from its `<head>`. It loads Bootstrap and Bootlegance from the CDN, applies the saved theme and light/dark mode, and adds the header with the navigation and the Bootlegance theme settings dropdown (the same one as in the Bootlegance demo). Pages need no other script.

Things you may change at the top of the file:
- `COMPANY`: the name shown in the header. Set it to your company name.
- `DEFAULT_THEME`: the theme used until GOD picks one (any folder name under `themes/` in the Bootlegance repo).
- `BOOTLEGANCE`: uses `@latest`. To stop themes changing underneath you, pin a release tag (for example `@v0.14.0`).
- `NAV`: the header links. Add a line when you add a top-level section.

Notes:
- The theme choice is also saved in the browser's localStorage. Bootlegance alone keeps it in a cookie, and browsers do not keep cookies for pages opened straight from disk, so without this the theme would reset on every page.
- The header deliberately uses the page's own colors rather than Bootstrap's `.navbar`, so it stays readable in every theme.

```js
/* ai/assets/site.js
 * Shared shell for the AI company microsite. Every page loads it from <head>:
 *   <script src="{{ROOT}}assets/site.js"></script>
 * It loads Bootstrap and Bootlegance from the CDN, applies the saved theme and
 * light/dark mode, and adds the navigation bar with the Bootlegance theme
 * settings dropdown (mode, font size, theme). Pages need no other script. */
(function () {
  var COMPANY = 'AI Company'; // set to the company name
  var BOOTSTRAP = 'https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist';
  var BOOTLEGANCE = 'https://cdn.jsdelivr.net/gh/lesichkovm/bootlegance@latest'; // pin with @v0.14.0
  var DEFAULT_THEME = 'civic';
  var FALLBACK_THEMES = 'civic,vanguard,carbon,nord,dracula,gruvbox,catppuccin,solarized'; // used if themes.json cannot load
  var NAV = [
    ['Profile', 'company-profile.html'],
    ['Employees', 'employees/index.html'],
    ['Decisions', 'decisions/index.html'],
    ['Tasks', 'tasks/index.html'],
    ['Escalations', 'escalations/index.html'],
    ['Memory', 'memory/index.html'],
    ['Tools', 'tools/index.html']
  ];

  var root = document.currentScript.src.replace(/assets\/site\.js(\?.*)?$/, '');

  function read(key) { try { return localStorage.getItem(key); } catch (e) { return null; } }
  function write(key, value) { try { localStorage.setItem(key, value); } catch (e) {} }

  // Theme: Bootlegance keeps its choice in a cookie, and browsers do not keep
  // cookies for pages opened from disk (file://). Remember it in localStorage too.
  var theme = read('ai-theme');
  if (!theme || !/^[a-z0-9-]+$/.test(theme)) theme = DEFAULT_THEME;
  window.addEventListener('bootlegance:change', function (e) { write('ai-theme', e.detail.theme); });

  // Light/dark: same storage key Bootlegance uses; applied now to avoid a flash.
  var mode = read('cf-theme');
  if (mode !== 'light' && mode !== 'dark') {
    mode = window.matchMedia && matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
  }
  document.documentElement.setAttribute('data-bs-theme', mode);

  function addToHead(tag, attrs) {
    var el = document.createElement(tag);
    for (var name in attrs) el.setAttribute(name, attrs[name]);
    document.head.appendChild(el);
  }
  addToHead('link', { rel: 'stylesheet', href: BOOTSTRAP + '/css/bootstrap.min.css' });
  if (theme !== 'bootstrap') {
    addToHead('link', { rel: 'stylesheet', id: 'bootlegance-theme', href: BOOTLEGANCE + '/themes/' + theme + '/theme.css' });
  }
  addToHead('script', { src: BOOTSTRAP + '/js/bootstrap.bundle.min.js' }); // needed for the dropdown
  addToHead('script', { src: BOOTLEGANCE + '/bootlegance.min.js', 'data-default-theme': theme, 'data-themes': FALLBACK_THEMES });

  // Styling of the settings dropdown, from the Bootlegance demo. Translucent fills come
  // from the current text color (not fixed white), so it works in light and dark themes.
  var mix = function (pct) { return 'color-mix(in srgb, currentColor ' + pct + '%, transparent)'; };
  var css = document.createElement('style');
  css.textContent = [
    '.theme-settings-menu{width:min(320px,92vw);padding:1.25rem;border-radius:1.25rem;box-shadow:0 16px 40px rgba(0,0,0,.4);border:1px solid ' + mix(20) + '}',
    '.theme-settings-title{font-size:1.2rem;font-weight:600;display:flex;align-items:center;gap:.6rem;margin-bottom:.85rem}',
    '.theme-section-label{font-size:.72rem;font-weight:700;letter-spacing:.08em;text-transform:uppercase;opacity:.75;margin-bottom:.5rem}',
    '.mode-toggle-group{display:flex;width:100%;border-radius:9999px;padding:3px;border:1px solid ' + mix(25) + ';margin-bottom:1.25rem}',
    '.mode-toggle-group .btn{flex:1;border-radius:9999px;border:none;font-size:.9rem;font-weight:600;padding:.4rem .75rem;display:flex;align-items:center;justify-content:center;gap:.4rem;color:inherit!important;background-color:transparent!important}',
    '.mode-toggle-group .btn.active{background-color:' + mix(20) + '!important}',
    '.font-size-control-group{display:flex;align-items:center;justify-content:space-between;gap:.5rem;margin-bottom:1.25rem;background:' + mix(6) + ';border:1px solid ' + mix(25) + ';border-radius:9999px;padding:4px}',
    '.font-size-btn-group{display:inline-flex;gap:3px}',
    '.font-size-btn{border-radius:9999px!important;padding:.25rem .65rem;font-size:.85rem;font-weight:600;line-height:1.2;color:inherit!important;background-color:transparent!important;border-color:transparent}',
    '.font-size-btn:hover:not(:disabled){background-color:' + mix(15) + '!important}',
    '.font-size-badge{font-size:.85rem;font-weight:700;font-variant-numeric:tabular-nums;padding:.2rem .5rem;min-width:52px;text-align:center}',
    '.theme-toggle-btn{width:48px;height:38px;border-radius:9999px;display:inline-flex;align-items:center;justify-content:center;gap:4px;padding:0 8px;background-color:' + mix(12) + ';border:1px solid ' + mix(30) + ';color:inherit}',
    '.theme-toggle-btn:hover,.theme-toggle-btn:focus{background-color:' + mix(22) + ';color:inherit}',
    '.form-check-input:disabled~.form-check-label{opacity:1}' // read-only task checkboxes keep readable labels
  ].join('\n');
  document.head.appendChild(css);

  var ICON = '<svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" fill="currentColor" viewBox="0 0 16 16" aria-hidden="true">' +
    '<path d="M12.433 10.07C14.133 10.585 16 11.15 16 8a8 8 0 1 0-8 8c1.99 0 2.823-.97 2.823-1.882 0-.543-.156-.99-.42-1.412-.282-.452-.403-.66-.403-1.045 0-.845.582-1.237 1.08-1.468l.953-.123zM8 1a7 7 0 0 1 4.95 11.95c-.385-.356-.992-.51-1.545-.586-.714-.098-1.405-.443-1.405-1.494 0-.374.144-.72.364-1.087.27-.45.436-.924.436-1.533 0-1.516-1.077-2.25-2.03-2.25C6.702 6 5.8 7.02 5.8 8.4c0 .385.08.704.164.952.12.35.15.548.15.648 0 .825-.515 1.5-1.314 1.5-.4 0-.75-.15-.99-.45A6.974 6.974 0 0 1 1 8a7 7 0 0 1 7-7z"/>' +
    '<circle cx="4" cy="5.5" r="1.5"/><circle cx="7" cy="3.5" r="1.5"/><circle cx="10" cy="5.5" r="1.5"/></svg>';

  document.addEventListener('DOMContentLoaded', function () {
    var page = location.href.split(/[?#]/)[0];
    var items = NAV.map(function (item) {
      var href = root + item[1];
      var isFolder = /index\.html$/.test(item[1]);
      var active = isFolder ? page.indexOf(href.replace(/index\.html$/, '')) === 0 : page === href;
      return '<li class="nav-item"><a class="nav-link' + (active ? ' active fw-bold" aria-current="page' : '') + '" style="color:inherit" href="' + href + '">' + item[0] + '</a></li>';
    }).join('');

    // A plain header that inherits the page's own colors (not .navbar), so it stays readable in every theme.
    var nav = document.createElement('header');
    nav.className = 'border-bottom mb-3';
    nav.innerHTML =
      '<div class="container-fluid d-flex flex-wrap align-items-center gap-3 py-2">' +
        '<a class="fw-bold fs-5 text-decoration-none" style="color:inherit" data-brand href="' + root + 'index.html"></a>' +
        '<ul class="nav flex-wrap me-auto">' + items + '</ul>' +
        '<div class="dropdown">' +
          '<button class="theme-toggle-btn dropdown-toggle" type="button" id="themeDropdownBtn" data-bs-toggle="dropdown" aria-expanded="false" title="Theme settings">' + ICON + '</button>' +
          '<div class="dropdown-menu dropdown-menu-end theme-settings-menu" aria-labelledby="themeDropdownBtn">' +
            '<div class="theme-settings-title">' + ICON + ' Theme Settings</div>' +
            '<hr class="dropdown-divider mb-3">' +
            '<div class="theme-section-label">Mode</div>' +
            '<div class="mode-toggle-group">' +
              '<button type="button" class="btn btn-outline-secondary" data-bootlegance-mode="light">&#9728;&#65039; Light</button>' +
              '<button type="button" class="btn btn-outline-secondary" data-bootlegance-mode="dark">&#127769; Dark</button>' +
            '</div>' +
            '<div class="theme-section-label">Font size</div>' +
            '<div class="font-size-control-group">' +
              '<div class="font-size-btn-group">' +
                '<button type="button" class="btn btn-outline-secondary btn-sm font-size-btn" data-bootlegance-font-size="down" title="Decrease font size" aria-label="Decrease font size">A&minus;</button>' +
                '<button type="button" class="btn btn-outline-secondary btn-sm font-size-btn" data-bootlegance-font-size="up" title="Increase font size" aria-label="Increase font size">A+</button>' +
              '</div>' +
              '<span class="font-size-badge" data-bootlegance-font-size-value>100%</span>' +
              '<button type="button" class="btn btn-outline-secondary btn-sm font-size-btn" data-bootlegance-font-size="reset" title="Reset font size" aria-label="Reset font size">Reset</button>' +
            '</div>' +
            '<div class="theme-section-label">Bootlegance theme</div>' +
            '<div data-bootlegance-picker></div>' +
          '</div>' +
        '</div>' +
      '</div>';
    nav.querySelector('[data-brand]').textContent = COMPANY;
    // Keep the dropdown open while its controls are used (as in the Bootlegance demo).
    nav.querySelector('.theme-settings-menu').addEventListener('click', function (e) { e.stopPropagation(); });
    document.body.insertBefore(nav, document.body.firstChild);
  });
})();
```

### 2.2 Page templates (`ai/assets/templates/`)

Every page is made by copying one of these templates. `{{ROOT}}` in the `<script>` line is replaced with the path back to the `ai/` folder: nothing at the `ai/` root, `../` one level down, `../../` two levels down, and so on. The `site-pages` skill (2.3) explains this to agents.

Create each file exactly as shown.

#### `ai/assets/templates/page.html` (any general page)

```html
<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Page Title</title>
<script src="{{ROOT}}assets/site.js"></script>
</head>
<body>
<main class="container py-4">
<h1>Page Title</h1>
<p>One-line summary of what this page is.</p>

<h2>Section</h2>
<p>Content.</p>
</main>
</body>
</html>
```

#### `ai/assets/templates/list.html` (a folder's index page)

```html
<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Folder Title</title>
<script src="{{ROOT}}assets/site.js"></script>
</head>
<body>
<main class="container py-4">
<h1>Folder Title</h1>
<p>What this folder holds, in one line.</p>

<h2>Section</h2>
<ul class="list-group mb-4">
  <li class="list-group-item d-flex justify-content-between align-items-start">
    <div>
      <a href="2026_11_06_slug.html">Item title</a>
      <div class="small">One-line summary</div>
    </div>
    <span class="badge text-bg-warning">Pending</span>
  </li>
</ul>
<!-- An empty section instead has: <p>None yet.</p> -->
</main>
</body>
</html>
```

#### `ai/assets/templates/decision.html`

```html
<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Decision: Title</title>
<script src="{{ROOT}}assets/site.js"></script>
</head>
<body>
<main class="container py-4">
<h1>Decision: Title</h1>
<dl class="row">
  <dt class="col-sm-3">ID</dt><dd class="col-sm-9">YYYY_MM_DD_slug (same as the file name)</dd>
  <dt class="col-sm-3">Date</dt><dd class="col-sm-9">YYYY-MM-DD</dd>
  <dt class="col-sm-3">Decided by</dt><dd class="col-sm-9">Role or GOD</dd>
  <dt class="col-sm-3">Status</dt><dd class="col-sm-9"><span class="badge text-bg-warning">Pending</span></dd>
  <dt class="col-sm-3">Supersedes</dt><dd class="col-sm-9">File name, or none</dd>
  <dt class="col-sm-3">Superseded by</dt><dd class="col-sm-9">File name, or none</dd>
</dl>

<h2>Context</h2>
<p>Background information.</p>

<h2>Decision</h2>
<p>The final decision, as a concise statement.</p>

<h2>Rationale</h2>
<p>Reasoning behind the choice.</p>

<h2>Key Design Choices</h2>
<ul>
  <li>Design choice 1</li>
</ul>

<h2>Impact</h2>
<ul>
  <li>Impact area 1</li>
</ul>

<h2>GOD Approval Required</h2>
<p>Yes or No. If yes, include GOD's response.</p>

<h2>Outcome</h2>
<p>Results after execution.</p>

<h2>Lessons Learned</h2>
<p>What was learned.</p>
<!-- Not every decision needs every section; omit those that do not apply. -->
</main>
</body>
</html>
```

#### `ai/assets/templates/task.html`

```html
<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Task: Title</title>
<script src="{{ROOT}}assets/site.js"></script>
</head>
<body>
<main class="container py-4">
<h1>Task: Title</h1>
<dl class="row">
  <dt class="col-sm-3">ID</dt><dd class="col-sm-9">YYYY_MM_DD_slug (same as the file name)</dd>
  <dt class="col-sm-3">Assigned to</dt><dd class="col-sm-9">Employee alias</dd>
  <dt class="col-sm-3">Priority</dt><dd class="col-sm-9">Critical, High, Medium or Low</dd>
  <dt class="col-sm-3">Status</dt><dd class="col-sm-9"><span class="badge text-bg-warning">Pending</span></dd>
  <dt class="col-sm-3">Created</dt><dd class="col-sm-9">YYYY-MM-DD</dd>
  <dt class="col-sm-3">Due</dt><dd class="col-sm-9">YYYY-MM-DD</dd>
</dl>

<h2>Description</h2>
<p>Clear description of what needs to be done.</p>

<h2>Requirements</h2>
<ol>
  <li>Specific requirement 1</li>
</ol>

<h2>Acceptance Criteria</h2>
<ul class="list-unstyled">
  <li class="form-check"><input class="form-check-input" type="checkbox" disabled> <label class="form-check-label">Specific, testable criterion. Include the command or check that proves it where possible.</label></li>
  <!-- When met, add the checked attribute: <input class="form-check-input" type="checkbox" checked disabled> -->
</ul>

<h2>Dependencies</h2>
<ul>
  <li>Dependency 1</li>
</ul>

<h2>Notes</h2>
<p>Any additional context or constraints.</p>

<h2>Evidence</h2>
<p>Filled in by the assignee before moving to review: command output, links, diffs.</p>

<h2>Review Feedback</h2>
<p>Filled in by the reviewer.</p>
</main>
</body>
</html>
```

#### `ai/assets/templates/escalation.html`

```html
<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Escalation: Title</title>
<script src="{{ROOT}}assets/site.js"></script>
</head>
<body>
<main class="container py-4">
<h1>Escalation: Title</h1>
<dl class="row">
  <dt class="col-sm-3">ID</dt><dd class="col-sm-9">YYYY_MM_DD_slug (same as the file name)</dd>
  <dt class="col-sm-3">Raised by</dt><dd class="col-sm-9">Employee alias</dd>
  <dt class="col-sm-3">Date</dt><dd class="col-sm-9">YYYY-MM-DD</dd>
  <dt class="col-sm-3">Status</dt><dd class="col-sm-9"><span class="badge text-bg-warning">Open</span></dd>
  <dt class="col-sm-3">Related</dt><dd class="col-sm-9">File name of the decision or task</dd>
</dl>

<h2>Question</h2>
<p>The question or approval needed from GOD.</p>

<h2>Options</h2>
<ul>
  <li>Option 1</li>
</ul>

<h2>Recommendation</h2>
<p>Your recommendation and why.</p>

<h2>Blocked</h2>
<p>What cannot proceed until GOD responds, and what proceeds in the meantime.</p>
<!-- GOD adds a Resolution section here; the status badge becomes: <span class="badge text-bg-success">Resolved</span> -->
</main>
</body>
</html>
```

#### `ai/assets/templates/employee.html` (an employee's role page)

```html
<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Role Title (ALIAS)</title>
<script src="{{ROOT}}assets/site.js"></script>
</head>
<body>
<main class="container py-4">
<h1>Role Title (ALIAS)</h1>
<dl class="row">
  <dt class="col-sm-3">Alias</dt><dd class="col-sm-9">ALIAS</dd>
  <dt class="col-sm-3">Status</dt><dd class="col-sm-9"><span class="badge text-bg-success">Active</span> hired YYYY-MM-DD, decision: file name</dd>
  <dt class="col-sm-3">Lessons</dt><dd class="col-sm-9"><a href="lessons-learned.html">Lessons learned</a></dd>
</dl>

<h2>Role</h2>
<ul>
  <li>Responsibility 1</li>
</ul>

<h2>Capabilities</h2>
<ul>
  <li>Capability 1</li>
</ul>

<h2>Limits</h2>
<ul>
  <li>Limit 1</li>
</ul>
</main>
</body>
</html>
```

#### `ai/assets/templates/lessons.html` (an employee's lessons learned)

```html
<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Lessons Learned: Role Title (ALIAS)</title>
<script src="{{ROOT}}assets/site.js"></script>
</head>
<body>
<main class="container py-4">
<h1>Lessons Learned: Role Title (ALIAS)</h1>

<section id="curation">
<h2>Curation</h2>
<p>Lessons go stale. Keep only what is still true.</p>
<ul>
  <li>When you add a lesson, check the Active Rules for ones it contradicts or replaces. Replace the old rule; never keep both.</li>
  <li>A lesson is obsolete if a newer lesson contradicts it, a skill or tool now handles it, or it concerns something that no longer exists. Remove it from Active Rules and move it to <a href="lessons-archive.html">the archive</a>.</li>
  <li>If a lesson is really a rule for how work is done, write it into the relevant skill and remove it here.</li>
  <li>When Entries pass about 30, distill the ones that still matter into Active Rules and move the rest to the archive.</li>
</ul>
</section>

<section id="active-rules">
<h2>Active Rules</h2>
<p>Short one-line rules, each with the date learned, maximum about 20. This is the only section read every session.</p>
<ul>
  <!-- <li><strong>Rule in one line.</strong> <small>(learned YYYY-MM-DD)</small></li> -->
</ul>
</section>

<section id="entries">
<h2>Entries</h2>
<p>Recent raw entries, newest first. Not read by default; use when investigating a past mistake.</p>
<!--
<article class="mb-4">
  <h3>Topic: Context (YYYY-MM-DD)</h3>
  <p><strong>Lesson in bold.</strong> What happened, what was learned, what to do differently next time.</p>
</article>
-->
</section>
</main>
</body>
</html>
```

### 2.3 The site-pages skill

Write `.agents/skills/site-pages/SKILL.md`:

````markdown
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
````

---

## Step 3: Write company-profile.html and the Home Page

Write `ai/company-profile.html`. It defines who the company is. Fill in the bracketed sections for your project.

```html
<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Company Profile</title>
<script src="assets/site.js"></script>
</head>
<body>
<main class="container py-4">
<h1>Company Profile</h1>

<h2>Company Name</h2>
<p>[Your company name]</p>

<h2>Mission</h2>
<p>[One paragraph: what the company does, for whom, and what makes it different]</p>

<h2>Primary Goal</h2>
<p>[The durable business goal, not a sprint target. E.g., "Build a profitable X business. Real revenue exceeding real costs."]</p>

<h2>Operating Mode</h2>
<p>[Current phase and context. E.g., "Pre-launch", "Post-MVP growth", etc.]</p>

<h2>Success Criteria</h2>
<ul>
  <li>Real customers: [what counts]</li>
  <li>Real revenue: [what counts]</li>
  <li>AI-Native: Key business decisions made by AI agents</li>
  <li>Durable: A business that compounds, not a sprint artifact</li>
</ul>

<h2>Constraints</h2>
<ul>
  <li>Authority: Director has full strategic decision-making authority</li>
  <li>GOD Oversight: Critical decisions require GOD approval</li>
  <li>Human Tasks: GOD handles human-only tasks (legal, banking, physical operations)</li>
  <li>Platform: [your tech stack]</li>
  <li>Technology: [your languages/tools]</li>
</ul>

<h2>GOD Approval Criteria</h2>
<p>GOD approval is required for:</p>
<ul>
  <li>Major strategic pivots</li>
  <li>Spending over [amount]</li>
  <li>Hiring/firing decisions</li>
  <li>Technical architecture changes</li>
  <li>Brand identity changes</li>
  <li>Any decision that changes promises made to customers</li>
  <li>Irreversible or external actions (production deploys, deleting data, contacting customers)</li>
</ul>

<h2>Current Status</h2>
<ul>
  <li>Phase: [current phase]</li>
  <li>Employees: 1 (MD), expand via decisions as needed</li>
  <li>Product: [what you're building]</li>
  <li>Revenue: TBD</li>
  <li>Customers: TBD</li>
</ul>

<h2>Resources Available</h2>
<ul>
  <li>[List what the company has: codebase, APIs, tools, GOD's time]</li>
</ul>

<h2>Non-Negotiables</h2>
<ul>
  <li>Must use AI agents for key business operations</li>
  <li>Must achieve [primary success criterion]</li>
  <li>Must maintain ethical operations</li>
  <li>GOD has ultimate override authority</li>
</ul>
</main>
</body>
</html>
```

Write `ai/index.html`, the home page. Replace the company name and description, and set the same company name as `COMPANY` in `ai/assets/site.js`.

```html
<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>[Company Name]</title>
<script src="assets/site.js"></script>
</head>
<body>
<main class="container py-4">
<h1>[Company Name]</h1>
<p>[One-line description of the company.] An AI company managed by AI agents, with human (GOD) oversight.</p>

<div class="list-group mb-4">
  <a class="list-group-item list-group-item-action" href="company-profile.html">
    <strong>Company Profile</strong>
    <div class="small">Mission, goals, constraints, and when GOD approval is required</div>
  </a>
  <a class="list-group-item list-group-item-action" href="employees/index.html">
    <strong>Employees</strong>
    <div class="small">Who works here: roles and lessons learned</div>
  </a>
  <a class="list-group-item list-group-item-action" href="decisions/index.html">
    <strong>Decisions</strong>
    <div class="small">What was decided and why</div>
  </a>
  <a class="list-group-item list-group-item-action" href="tasks/index.html">
    <strong>Tasks</strong>
    <div class="small">Pending, in progress, in review, completed, and standing directives</div>
  </a>
  <a class="list-group-item list-group-item-action" href="escalations/index.html">
    <strong>Escalations</strong>
    <div class="small">Items waiting on GOD</div>
  </a>
  <a class="list-group-item list-group-item-action" href="memory/index.html">
    <strong>Memory</strong>
    <div class="small">Long-term facts that outlive a single decision or task</div>
  </a>
  <a class="list-group-item list-group-item-action" href="tools/index.html">
    <strong>Tools</strong>
    <div class="small">Reusable utilities and scripts</div>
  </a>
</div>
</main>
</body>
</html>
```

---

## Step 4: Write the Root AGENTS.md

This is the rules file the agent reads every session. Keep it short; detail lives in `ai/` and the skills.

```markdown
# AGENTS.md

## [Company Name]

[One-line description of the company.]

This is an AI company managed by AI agents with human (GOD) oversight.

## AI Company Structure

### AI Employees
Each employee has a folder in `/ai/employees/[alias]/` and a bootstrap skill in `/.agents/skills/[alias]/`. Invoke by skill name or alias.
- **Director (MD)**: skill `md`. Strategic decision-making, company direction, task assignment, escalation to GOD

[Additional employees are added here as they are hired via decisions.]

### Procedures (skills)
- `decision-making`, `task-assignment`, `hiring`, `site-pages`

### Documentation
Everything in `/ai/` is a static HTML site that GOD browses by opening `/ai/index.html`. Every file there is an HTML page. Before creating, editing, or moving any page, use the `site-pages` skill.
- `/ai/company-profile.html`: Company mission, goals, constraints, GOD approval criteria
- `/ai/employees/[alias]/`: Each employee's role definition (`index.html`) and lessons learned (`lessons-learned.html`)
- `/ai/decisions/`: Complete decision log with rationale
- `/ai/tasks/`: Task tracking (`pending/`, `in_progress/`, `review/`, `completed/`, `standing/`)
- `/ai/escalations/`: Items waiting on GOD
- `/ai/memory/`: Long-term persistent memory
- `/ai/tools/`: Reusable tools and utilities for AI employees
- `/ai/assets/`: The site's shared code and page templates (do not edit unless GOD asks)

## Session Start

1. Read `/ai/company-profile.html`
2. Check `/ai/escalations/index.html` and tell GOD what is waiting on them
3. Check `/ai/tasks/in_progress/` and `/ai/tasks/review/` for unfinished work and continue it before starting new work

## AI Company Operations

When GOD addresses an employee (e.g., "MD!", "!MD", or `/md`), load that employee's skill and follow it. If no employee is addressed, act as MD.

The skills are the current rules. Decisions explain why; they do not override skills. If a decision and a skill conflict, follow the skill and fix whichever is wrong.

If GOD is not present and a decision needs approval, create the escalation in `/ai/escalations/` (question, options, your recommendation, what is blocked), continue with other work, and do not guess.

### Employee Aliases
- **MD**: Director (skill `md`)

## Project Setup
- [Your build/run/test commands here]

## Git Workflow
- Branch naming: `feature/your-feature-name` or `bugfix/description`
- Write clear, concise commit messages
- Do not add tool-attribution or Co-Authored-By trailers to commit messages
- NEVER commit unless GOD explicitly asks. Only GOD commits.
```

---

## Step 5: Create the Director (MD) Employee

The employee's folder holds the role and the lessons. A thin bootstrap skill (written at the end of this step) loads them.

Write `ai/employees/md/index.html` (the role definition, source of truth), made from the `employee.html` template:

```html
<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Director (MD)</title>
<script src="../../assets/site.js"></script>
</head>
<body>
<main class="container py-4">
<h1>Director (MD)</h1>
<dl class="row">
  <dt class="col-sm-3">Alias</dt><dd class="col-sm-9">MD</dd>
  <dt class="col-sm-3">Status</dt><dd class="col-sm-9"><span class="badge text-bg-success">Active</span> hired [date]</dd>
  <dt class="col-sm-3">Lessons</dt><dd class="col-sm-9"><a href="lessons-learned.html">Lessons learned</a></dd>
</dl>

<h2>Role</h2>
<ul>
  <li>Strategic decisions and company direction</li>
  <li>Hire and manage AI employees (via decisions)</li>
  <li>Assign and review tasks</li>
  <li>Escalate critical decisions to GOD</li>
  <li>Maintain the decision log and skills</li>
</ul>

<h2>Capabilities</h2>
<ul>
  <li>Strategic planning and prioritization</li>
  <li>Task definition and assignment</li>
  <li>Quality review of employee deliverables (not MD's own work)</li>
  <li>Skill authoring and maintenance</li>
  <li>Decision documentation and rationale</li>
</ul>

<h2>Limits</h2>
<ul>
  <li>Full authority except where the company profile requires GOD approval</li>
  <li>Does not review its own deliverables</li>
  <li>Does not commit unless GOD asks</li>
</ul>
</main>
</body>
</html>
```

Write `ai/employees/md/lessons-learned.html` by copying `ai/assets/templates/lessons.html`, setting `{{ROOT}}` to `../../`, and replacing "Role Title (ALIAS)" with "Director (MD)" in the `<title>` and `<h1>`. It starts with the Curation rules, an empty Active Rules section, and an empty Entries section. This is the institutional memory that prevents repeating mistakes.

Write `ai/employees/md/lessons-archive.html` by copying `ai/assets/templates/page.html`, setting `{{ROOT}}` to `../../`, with the title and `<h1>` "Archived Lessons: Director (MD)" and the summary "Lessons that are obsolete or have been distilled into rules, newest first. Not read by default."

Write `.agents/skills/md/SKILL.md` (the bootstrap):

````markdown
---
name: md
description: Director (MD). Use when GOD addresses MD ("MD!", "!MD", "/md"), or when strategic decisions, company direction, task assignment, hiring, or escalation to GOD are needed.
---

# Bootstrap: Director (MD)

You are now acting as MD. Load, in order:

1. `ai/employees/md/index.html` (your role, capabilities, and limits)
2. `ai/employees/md/lessons-learned.html` (read down to the end of the Active Rules section and apply them strictly; do not read the Entries section unless investigating a past mistake)
3. `ai/company-profile.html` (if you have not read it this session)

Then:
- Start responses with `[MD]`
- Use the procedure skills: `decision-making`, `task-assignment`, `hiring`, `site-pages`
- Before finishing, record new lessons in `ai/employees/md/lessons-learned.html`

Do not copy role details into this file; they live in the employee's folder.
````

---

## Step 6: Create the Decision-Making Skill

Write `.agents/skills/decision-making/SKILL.md`:

````markdown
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
````

---

## Step 7: Create the Task-Assignment Skill

Write `.agents/skills/task-assignment/SKILL.md`:

````markdown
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
````

---

## Step 8: Create the Hiring Skill

Write `.agents/skills/hiring/SKILL.md`:

````markdown
---
name: hiring
description: Use when the company needs a new employee role, or when changing or retiring one. Creates the hiring decision, the employee's folder, and the bootstrap skill.
---

# Hiring

**Owner**: Director (MD)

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
````

---

## Step 9: Create the Index Pages

Each folder has an `index.html`, made from the `list.html` template (set `{{ROOT}}` to `../` for a folder directly under `ai/`). The agent keeps them current whenever it adds or moves a page. Replace the placeholder section in the template with the content below.

`ai/employees/index.html` (title and `<h1>`: Employees)

```html
<p>Each employee has a folder with their role and lessons learned.</p>

<h2>Employees</h2>
<ul class="list-group mb-4">
  <li class="list-group-item d-flex justify-content-between align-items-start">
    <div>
      <a href="md/index.html">Director (MD)</a>
      <div class="small">Strategic decisions, task assignment, escalation to GOD</div>
    </div>
    <span class="badge text-bg-success">Active</span>
  </li>
</ul>
```

`ai/decisions/index.html` (title and `<h1>`: Decisions)

```html
<p>All company decisions. Each decision is one page named <code>YYYY_MM_DD_slug.html</code>, so they sort by date. Decisions record what was decided and why. Skills are the authoritative rules: when a decision sets a rule or a recurring procedure, it is written into the relevant skill, and the decision becomes history. Decisions are never rewritten; they are superseded.</p>
<p>This folder holds active decisions only. Superseded decisions move to <code>archive/</code> and are not read unless investigating history.</p>

<h2>Active</h2>
<p>None yet.</p>

<h2>Archived</h2>
<p>None yet.</p>
```

`ai/tasks/index.html` (title and `<h1>`: Tasks)

```html
<p>Status is the folder a task page is in: <code>pending/</code>, <code>in_progress/</code>, <code>review/</code> (finished work awaiting verification by someone other than the author), <code>completed/</code> (verified), and <code>standing/</code> (ongoing cadence contracts). If a page's status and its folder disagree, the folder wins; fix the page.</p>
<p>When <code>completed/</code> grows large, search it with grep instead of listing it. Older tasks may be moved into <code>completed/YYYY/</code>; fix each page's <code>../</code> prefix (see the site-pages skill).</p>

<h2>Pending</h2>
<p>None.</p>

<h2>In Progress</h2>
<p>None.</p>

<h2>In Review</h2>
<p>None.</p>

<h2>Completed</h2>
<p>None.</p>

<h2>Standing Directives</h2>
<p>None.</p>
```

`ai/escalations/index.html` (title and `<h1>`: Escalations)

```html
<p>Everything waiting on GOD. One page per item, named <code>YYYY_MM_DD_slug.html</code>, with the question or approval needed, options and a recommendation, what is blocked, what proceeds meanwhile, and a link to the related decision or task.</p>
<p>GOD resolves an item by adding a <code>Resolution</code> section to the page. Once resolved, the page moves to <code>resolved/</code> (fix its <code>../</code> prefix), its status becomes Resolved, and the related decision is updated.</p>

<h2>Open</h2>
<p>None.</p>

<h2>Resolved</h2>
<p>None.</p>
```

`ai/memory/index.html` (title and `<h1>`: Long-Term Memory)

```html
<p>Persistent memory for the AI company. Used for cross-session context that does not fit in a single decision or lessons-learned entry (facts about the product, market, customers, infrastructure). Date each entry. Prefer editing existing pages over creating new ones.</p>

<h2>Pages</h2>
<p>None yet.</p>
```

`ai/tools/index.html` (title and `<h1>`: Tools)

```html
<p>Reusable utilities and scripts for AI employees. Scripts live in this folder next to this page; list each one here with a line on what it does and how to run it.</p>

<h2>Tools</h2>
<p>None yet.</p>
```

---

## Step 10: How to Operate

**For GOD:** open `ai/index.html` in a browser and browse. Use the icon at the right of the header to change the theme, light/dark mode, and font size.

**For agents:** invoke an employee in either way:
- By skill: `/md` (if your tool supports invoking skills by name)
- By alias in a prompt: "MD! ..."

The bootstrap skill points the agent at the employee's folder (role definition, lessons learned), tells it how to respond (`[ALIAS]` prefix), and which procedure skills to use. The rest follows the root `AGENTS.md`: session start checks, decisions in `ai/decisions/`, tasks in `ai/tasks/`, escalations to GOD in `ai/escalations/`, lessons recorded before finishing. Every page is written through the `site-pages` skill, so the site stays browsable.

If your tool does not support invoking skills by name, the description in each employee skill still lets the agent load it when you address the alias.

---

## Key Principles

1. **Filesystem as database**: no infrastructure, fully portable, human-readable, diff-able in git
2. **Everything in `ai/`, skills as loaders**: employees, decisions, tasks, lessons, and memory live in `ai/`; employee skills only bootstrap them, and procedure skills hold how work is done
3. **Append-only history, active context only**: don't rewrite decisions, supersede them with new self-contained ones, and archive the old so the agent reads only what is current
4. **Lessons-learned is the most important file**: without it, the AI resets every session. Every mistake becomes a written lesson. Keep it short and current: only Active Rules are read, and obsolete lessons are removed from them and archived.
5. **Separation of concerns**: decisions (what), skills (who and how), tasks (work), memory (context), lessons (wisdom) are distinct layers
6. **GOD approval gates are explicit**: the human controls what matters without being in the loop on everything
7. **Status = folder location**: task status is implicit from which folder the file is in, preventing drift
8. **Max 1-2 tasks in progress per employee**: prevents context switching
9. **Keep the always-loaded file small**: root `AGENTS.md` holds rules and pointers; detail loads on demand
10. **The author does not review their own work**: completed work goes through `review/` to a different reviewer
11. **GOD has one inbox**: anything waiting on GOD lives in `escalations/`, and agents check it at session start
12. **Skills are the rules, decisions are history**: current rules live in skills (SOPs); a decision that sets a rule is absorbed into a skill, so the agent never has to reconstruct current rules from the decision log
13. **Dates are IDs**: decisions, tasks, and escalations are named `YYYY_MM_DD_slug.html`, so files sort chronologically and no counter has to be looked up
14. **The company is a website GOD can browse**: every file in `ai/` is an HTML page made from a template, styled by one shared script, so GOD reads the company in a browser instead of raw files