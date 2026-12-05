import './dashboard-navigation.js';
import './dashboard-footer.js';

export class DashboardLayout extends HTMLElement {
  connectedCallback() {
    if (this._isInitialized) return;
    this._isInitialized = true;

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
