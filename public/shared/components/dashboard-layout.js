import './dashboard-navigation.js';
import './dashboard-footer.js';
import { getSession, logoutAndRedirectToLogin, redirectTo } from '../../../auth/shared/auth.js';

export class DashboardLayout extends HTMLElement {
  connectedCallback() {
    if (this._isInitialized) return;
    this._isInitialized = true;

    // UX-only shell guard. Static files are intentionally public; real data
    // protection is enforced by the Bearer-token API. This keeps direct shell
    // visits coherent without pretending that client-side hiding is security.
    const session = getSession();
    if (!session || !session.auth_token) {
      logoutAndRedirectToLogin();
      return;
    }
    if (session.needs_registration) {
      const returnTo = window.location.pathname + window.location.search;
      redirectTo('/auth/authknight/complete-registration?return_to=' + encodeURIComponent(returnTo));
      return;
    }
    const adminArea = window.location.pathname === '/admin' || window.location.pathname.startsWith('/admin/');
    if (adminArea && !session.is_admin) {
      redirectTo('/user');
      return;
    }

    const existingChildren = Array.from(this.childNodes);

    this.innerHTML = `
      <div class="d-flex flex-column min-vh-100">
        <a class="skip-link" href="#dashboardLayoutMain">Skip to main content</a>
        <dashboard-navigation></dashboard-navigation>
        <main class="flex-grow-1" id="dashboardLayoutMain" tabindex="-1"></main>
        <dashboard-footer></dashboard-footer>
      </div>
    `;

    const mainEl = this.querySelector('#dashboardLayoutMain');
    if (!mainEl) return;

    for (const node of existingChildren) {
      mainEl.appendChild(node);
    }
  }
}

customElements.define('dashboard-layout', DashboardLayout);
