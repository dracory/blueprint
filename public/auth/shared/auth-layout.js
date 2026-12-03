class AuthLayout extends HTMLElement {
  static get observedAttributes() {
    return ['max-width'];
  }

  constructor() {
    super();
    this._initialized = false;
    this._cardEl = null;
  }

  connectedCallback() {
    this.render();
  }

  attributeChangedCallback() {
    this.render();
  }

  render() {
    const maxWidth = this.getAttribute('max-width') || '860px';

    if (!this._initialized) {
      this._initialized = true;

      const styleEl = document.createElement('style');
      styleEl.textContent = `
        auth-layout {
          display: block;
          min-height: 100vh;
          color: var(--clr-text);
          background: radial-gradient(1200px 600px at 30% 0%, rgba(109, 94, 252, 0.22), transparent 50%),
            radial-gradient(900px 500px at 70% 20%, rgba(124, 58, 237, 0.18), transparent 55%),
            linear-gradient(180deg, var(--clr-bg-1), var(--clr-bg-0));
          font-family: ui-sans-serif, system-ui, -apple-system, Segoe UI, Roboto, Helvetica, Arial;
        }

        auth-layout .auth-layout-container {
          padding: 48px 16px;
        }

        auth-layout .auth-layout-card {
          margin: 0 auto;
          border-radius: 16px;
          padding: 24px;
          background: radial-gradient(120% 120% at 10% 0%, rgba(255, 255, 255, 0.06), transparent 40%),
            var(--clr-surface);
          border: 1px solid var(--clr-border);
          box-shadow: var(--shadow-md);
        }

        @media (min-width: 768px) {
          auth-layout .auth-layout-container {
            padding: 64px 16px;
          }
          auth-layout .auth-layout-card {
            padding: 40px;
            border-radius: 20px;
          }
        }
      `;

      const container = document.createElement('main');
      container.className = 'auth-layout-container';

      const card = document.createElement('div');
      card.className = 'auth-layout-card';
      card.style.maxWidth = maxWidth;

      const nodesToMove = Array.from(this.childNodes);
      for (const node of nodesToMove) {
        card.appendChild(node);
      }

      container.appendChild(card);
      this.appendChild(styleEl);
      this.appendChild(container);
      this._cardEl = card;
    }

    if (this._cardEl) {
      this._cardEl.style.maxWidth = maxWidth;
    }
  }
}

customElements.define('auth-layout', AuthLayout);
