# SwiftAI UI Prototype v2

Chat-first prototype in the style of ChatGPT / DuckDuckGo AI / Claude: the app opens
directly on a new chat. Provider, model, persona, prompt, and MCP management are
secondary "configuration" screens.

Serve the folder with any static file server (or open `index.html`) — no backend,
no build.

## Stack

- Multiple HTML pages (no SPA)
- CDN only — no build steps
- Bootstrap 5.3 + Bootstrap Icons via jsDelivr
- Vue 3 (global build) per page for dynamic content
- Light/dark theme switch persisted to `localStorage` (`data-bs-theme`)

## Pages

| Page | File | Purpose |
|------|------|---------|
| Chat (home) | `index.html` | Sidebar with chat history + new chat, persona picker, message thread, composer. The primary screen. |
| Sign in | `login.html` | Prototype login — any credentials |
| Providers | `providers.html` | `provider-*` API endpoints |
| Models | `models.html` | `model-*` endpoints, pricing, context |
| Personas | `personas.html` | `agent-*` endpoints, model/prompt/MCP binding |
| Prompts | `prompts.html` | Prompt library cards |
| MCP servers | `mcps.html` | `mcp-*` endpoints + tool preview |

Configuration pages share a top nav injected by `assets/js/layout.js`
(`renderNav`), with a "Configure" dropdown linking all settings sections and a
"Chat" link back to the main screen.

## Structure

- `assets/css/app.css` — shared styles incl. chat shell/sidebar, theme-aware via `data-bs-theme`
- `assets/js/data.js` — `window.MockDB` with sample entities matching the API shape
- `assets/js/layout.js` — navbar injection (`renderNav`) and `toggleTheme`

All CRUD and chat actions operate on in-memory mock data only.
