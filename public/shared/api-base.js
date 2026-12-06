// Resolves API paths against an optional cross-origin base URL.
//
// When the static app is served by the Go binary, SWIFTAI_API_BASE is unset
// and paths stay root-relative (same-origin). When the static app is hosted
// separately, set window.SWIFTAI_API_BASE to the API origin before the
// module scripts run, e.g.:
//
//   <script>window.SWIFTAI_API_BASE = 'https://api.example.com';</script>
//
// The Go API must also allow the static origin via CORS_ALLOWED_ORIGINS.
export function apiUrl(path) {
  const base = (typeof window !== 'undefined' && window.SWIFTAI_API_BASE) || '';
  const p = String(path || '');
  const suffix = p.startsWith('/') ? p : '/' + p;
  return String(base).replace(/\/+$/, '') + suffix;
}
