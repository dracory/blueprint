# SwiftAI UI Prototype v1

Static, no-build prototype of the SwiftAI dashboard. Open `index.html` (or serve the
folder with any static file server) — no backend required.

## Stack

- Multiple HTML pages (no SPA)
- CDN only — no build steps
- Bootstrap 5.3 + Bootstrap Icons via jsDelivr
- Vue 3 (global build) per page for dynamic content
- Light/dark theme switch persisted to `localStorage` (`data-bs-theme`)

## Pages

| Page | File | Covers |
|------|------|--------|
| Sign in | `login.html` | Auth screen (prototype — any credentials) |
| Dashboard | `index.html` | Stats, recent chats, active personas |
| Providers | `providers.html` | `provider-*` API endpoints |
| Models | `models.html` | `model-*` endpoints, pricing, context |
| Personas | `personas.html` | `agent-*` endpoints, model/prompt/MCP binding |
| Prompts | `prompts.html` | Prompt library cards |
| MCP servers | `mcps.html` | `mcp-*` endpoints + tool preview |
| Chats | `chats.html` | `chat-*` endpoints |
| Chat | `chat.html` | `chat-message-*` + simulated `chat-completion` |

## Structure

- `assets/css/app.css` — shared styles, theme-aware via `data-bs-theme`
- `assets/js/data.js` — `window.MockDB` with sample entities matching the API shape
- `assets/js/layout.js` — navbar injection (`renderNav`) and `toggleTheme`

All CRUD actions operate on in-memory mock data only.
