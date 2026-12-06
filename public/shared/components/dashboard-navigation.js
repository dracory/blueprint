import { getTheme, initTheme, toggleTheme } from '../../../shared/theme.js';
import { getSession } from '../../../auth/shared/auth.js';

const USER_ITEMS = [
  { href: '/user', label: 'Home' },
  { href: '/user/personas', label: 'Personas' },
  { href: '/user/chats', label: 'Chats' },
  { href: '/user/prompts', label: 'Prompts' },
];

const ADMIN_ITEMS = [
  { href: '/admin/home', label: 'Admin Home' },
  { href: '/admin/providers', label: 'Providers' },
  { href: '/admin/models', label: 'Models' },
  { href: '/admin/mcps', label: 'MCPs' },
];

function isAdmin() {
  const session = getSession();
  return !!(session && session.is_admin === true);
}

export class DashboardNavigation extends HTMLElement {
  connectedCallback() {
    if (this._isInitialized) return;
    this._isInitialized = true;

    initTheme();

    this._onThemeChanged = () => {
      this.render();
    };
    window.addEventListener('swiftai:theme-changed', this._onThemeChanged);

    this.render();
  }

  disconnectedCallback() {
    if (this._onThemeChanged) {
      window.removeEventListener('swiftai:theme-changed', this._onThemeChanged);
    }
  }

  render() {
    const path = window.location.pathname;
    const theme = getTheme();

    const adminArea = path === '/admin' || path.startsWith('/admin/');
    const items = adminArea ? ADMIN_ITEMS.slice() : USER_ITEMS.slice();

    // Cross-area links: admins reach the user area from admin pages, and the
    // admin area from user pages only when the server marked them admin.
    if (adminArea) {
      items.push({ href: '/user', label: 'User Area' });
    } else if (isAdmin()) {
      items.push({ href: '/admin/home', label: 'Admin' });
    }

    const linksHtml = items
      .map((i) => {
        const isCurrent = path === i.href || (i.href === '/user/chats' && path === '/user/chat');
        const style = isCurrent
          ? 'border: 1px solid rgba(255, 255, 255, 0.12); background: rgba(255, 255, 255, 0.05);'
          : 'border: 1px solid rgba(255, 255, 255, 0.08); background: rgba(255, 255, 255, 0.03);';
        const ariaCurrent = isCurrent ? ' aria-current="page"' : '';
        return `<a class="nav-link px-3 py-2 rounded-pill" style="${style}" href="${i.href}"${ariaCurrent}>${i.label}</a>`;
      })
      .join('');

    const themeLabel = theme === 'dark' ? 'Switch to light theme' : 'Switch to dark theme';
    const themeIcon =
      theme === 'dark'
        ? '<svg width="18" height="18" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg" aria-hidden="true"><path d="M12 18a6 6 0 1 0 0-12 6 6 0 0 0 0 12Z" stroke="currentColor" stroke-width="1.7" /><path d="M12 2v2M12 20v2M4 12H2M22 12h-2M5 5l1.4 1.4M17.6 17.6 19 19M19 5l-1.4 1.4M6.4 17.6 5 19" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" /></svg>'
        : '<svg width="18" height="18" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg" aria-hidden="true"><path d="M21 13.2A8.2 8.2 0 0 1 10.8 3a6.9 6.9 0 1 0 10.2 10.2Z" stroke="currentColor" stroke-width="1.7" stroke-linejoin="round" /></svg>';

    const brandHref = adminArea ? '/admin/home' : '/user';

    this.innerHTML = `
      <nav class="navbar navbar-expand-lg navbar-dark py-3" aria-label="Primary navigation" style="background: rgba(11, 16, 32, 0.35); backdrop-filter: blur(12px); border-bottom: 1px solid rgba(255, 255, 255, 0.06);">
        <div class="container">
          <a class="navbar-brand fw-semibold" href="${brandHref}">SwiftAI</a>

          <button
            class="navbar-toggler"
            type="button"
            data-bs-toggle="collapse"
            data-bs-target="#dashboardNavbar"
            aria-controls="dashboardNavbar"
            aria-expanded="false"
            aria-label="Toggle navigation"
          >
            <span class="navbar-toggler-icon"></span>
          </button>

          <div class="collapse navbar-collapse" id="dashboardNavbar">
            <div class="navbar-nav ms-auto align-items-lg-center gap-2">
              ${linksHtml}
              <button
                id="dashboardThemeToggle"
                type="button"
                class="nav-link px-3 py-2 rounded-pill"
                style="border: 1px solid rgba(255, 255, 255, 0.08); background: rgba(255, 255, 255, 0.03); color: inherit;"
                aria-label="${themeLabel}"
                title="${themeLabel}"
              >
                ${themeIcon}
              </button>
              <a class="nav-link px-3 py-2 rounded-pill" style="border: 1px solid rgba(255, 255, 255, 0.14); background: rgba(255, 255, 255, 0.03);" href="/auth/authknight/logout">Logout</a>
            </div>
          </div>
        </div>
      </nav>
    `;

    const btn = this.querySelector('#dashboardThemeToggle');
    if (btn) {
      btn.addEventListener('click', () => {
        toggleTheme();
      });
    }
  }
}

customElements.define('dashboard-navigation', DashboardNavigation);
