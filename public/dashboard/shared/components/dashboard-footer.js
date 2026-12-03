export class DashboardFooter extends HTMLElement {
  connectedCallback() {
    const year = new Date().getFullYear();
    this.innerHTML = `
      <footer class="mt-auto border-top" style="border-color: rgba(255, 255, 255, 0.06) !important; background: rgba(11, 16, 32, 0.25); backdrop-filter: blur(10px);">
        <div class="container py-3 d-flex align-items-center justify-content-between gap-3" style="color: rgba(255, 255, 255, 0.58); font-size: 13px;">
          <div>© ${year} SwiftAI</div>
          <a class="btn btn-sm btn-outline-light rounded-pill px-3" href="/auth/authknight/logout" role="button">Logout</a>
        </div>
      </footer>
    `;
  }
}

customElements.define('dashboard-footer', DashboardFooter);
