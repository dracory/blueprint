---
name: spikes
description: Use when running a research spike — investigating a question, comparing options, or evaluating a technology before deciding or implementing. Creates a dated folder in ai/spikes/ with resources/ pages and a conclusion.html.
---

# Spikes

**Owner**: any employee; registered by Director (MD)

## Purpose

A spike is time-boxed research that answers one question and ends in a
recommendation. Spikes produce knowledge, not production code; the
conclusion feeds a decision page or task.

## Layout

```
ai/spikes/
  index.html                    — list of all spikes
  YYYY-MM-DD-slug/              — one folder per spike
    index.html                  — the spike's cover page (question, status, links)
    conclusion.html             — the result: TL;DR, findings, recommendation
    resources/                  — one HTML page per resource investigated
      resource_a.html
      resource_b.html
```

- Name the folder `YYYY-MM-DD-slug` (check the current date; do not guess).
- Every page is built from `ai/assets/templates/page.html` via the
  `site-pages` skill. Script path: `../../assets/site.js` for pages in
  the spike folder, `../../../assets/site.js` inside `resources/`.

## Pages

### index.html (spike cover)
- Title: `Spike: <topic>`
- Header block: **Date**, **Status** (In progress / Complete),
  **Question** — the single question the spike answers
- Links to `conclusion.html` and to each page in `resources/`
- While work is ongoing, notes may live here; they move to
  `conclusion.html` when the spike closes

### resources/*.html
- One page per source investigated (a repo, a library, a doc, a product).
- Contents: what it is, what it does that is relevant, what goflow can
  borrow or must avoid.

### conclusion.html
- TL;DR first — the recommendation in one paragraph
- Key findings, organized by theme
- Comparison tables where options were weighed
- **Recommendation** and the concrete next step (decision page, task, or
  "do nothing")
- Status on the cover flips to Complete when this page exists

## Registration

Add the spike to `ai/spikes/index.html`: a list item linking to the
spike's `index.html`, titled `Spike: <topic>`, newest first.

## Rules

- Time-box it: a spike answers its stated question and stops.
- No production code changes from a spike itself — implementation goes
  through a task created from the conclusion.
- If the conclusion needs GOD approval, follow the `decision-making`
  skill and escalate if required.
