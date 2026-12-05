/* ai/assets/site.js
 * Shared shell for the AI company microsite. Every page loads it from <head>:
 *   <script src="{{ROOT}}assets/site.js"></script>
 * It loads Bootstrap and Bootlegance from the CDN, applies the saved theme and
 * light/dark mode, and adds the navigation bar with the Bootlegance theme
 * settings dropdown (mode, font size, theme). Pages need no other script. */
(function () {
  var COMPANY = 'SwiftAI'; // set to the company name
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
    ['Diagrams', 'diagrams/index.html'],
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
    '.form-check-input:disabled~.form-check-label{opacity:1}', // read-only task checkboxes keep readable labels
    'body{font-size:1.125rem;line-height:1.7}', // readability: body text was too small on long pages (spikes)
    '.container p,.container li{max-width:75ch}' // keep long-form lines readable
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
