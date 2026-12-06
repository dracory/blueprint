/* SwiftAI prototype v2 - shared layout: theme toggle + top nav for config pages */

(function () {
  const stored = localStorage.getItem('swiftai-theme') || 'dark';
  document.documentElement.setAttribute('data-bs-theme', stored);

  window.toggleTheme = function () {
    const next = document.documentElement.getAttribute('data-bs-theme') === 'dark' ? 'light' : 'dark';
    document.documentElement.setAttribute('data-bs-theme', next);
    localStorage.setItem('swiftai-theme', next);
    updateThemeIcon(next);
  };

  function updateThemeIcon(theme) {
    document.querySelectorAll('.theme-toggle i').forEach(function (el) {
      el.className = theme === 'dark' ? 'bi bi-sun' : 'bi bi-moon-stars';
    });
  }

  const SETTINGS_ITEMS = [
    { href: 'providers.html', label: 'Providers', icon: 'bi-hdd-network' },
    { href: 'models.html', label: 'Models', icon: 'bi-cpu' },
    { href: 'personas.html', label: 'Personas', icon: 'bi-person-badge' },
    { href: 'prompts.html', label: 'Prompts', icon: 'bi-chat-square-text' },
    { href: 'mcps.html', label: 'MCP Servers', icon: 'bi-plug' },
  ];

  window.renderNav = function (active) {
    const theme = document.documentElement.getAttribute('data-bs-theme');
    const isSettings = SETTINGS_ITEMS.some(function (i) { return i.href === active; });

    const dropdown = SETTINGS_ITEMS.map(function (item) {
      const cls = item.href === active ? 'dropdown-item active' : 'dropdown-item';
      return '<li><a class="' + cls + '" href="' + item.href + '">' +
        '<i class="bi ' + item.icon + ' me-2"></i>' + item.label + '</a></li>';
    }).join('');

    const html =
      '<nav class="navbar navbar-expand-lg navbar-proto sticky-top">' +
      '  <div class="container">' +
      '    <a class="navbar-brand fw-bold" href="index.html">' +
      '      <i class="bi bi-lightning-charge-fill text-accent"></i> SwiftAI' +
      '      <span class="badge text-bg-secondary ms-1" style="font-size:.6rem">prototype v2</span>' +
      '    </a>' +
      '    <button class="navbar-toggler" type="button" data-bs-toggle="collapse" data-bs-target="#protoNav">' +
      '      <span class="navbar-toggler-icon"></span>' +
      '    </button>' +
      '    <div class="collapse navbar-collapse" id="protoNav">' +
      '      <ul class="navbar-nav ms-auto align-items-lg-center gap-lg-1">' +
      '        <li class="nav-item"><a class="nav-link' + (active === 'index.html' ? ' active' : '') + '" href="index.html"><i class="bi bi-chat-dots me-1"></i>Chat</a></li>' +
      '        <li class="nav-item dropdown">' +
      '          <a class="nav-link dropdown-toggle' + (isSettings ? ' active' : '') + '" href="#" role="button" data-bs-toggle="dropdown">' +
      '            <i class="bi bi-gear me-1"></i>Configure</a>' +
      '          <ul class="dropdown-menu dropdown-menu-end">' + dropdown + '</ul>' +
      '        </li>' +
      '        <li class="nav-item ms-lg-2">' +
      '          <button class="btn btn-sm btn-outline-secondary rounded-pill theme-toggle" onclick="toggleTheme()">' +
      '            <i class="bi ' + (theme === 'dark' ? 'bi-sun' : 'bi-moon-stars') + '"></i>' +
      '          </button>' +
      '        </li>' +
      '        <li class="nav-item ms-lg-2">' +
      '          <a class="btn btn-sm btn-outline-secondary rounded-pill" href="login.html"><i class="bi bi-box-arrow-right me-1"></i>Sign out</a>' +
      '        </li>' +
      '      </ul>' +
      '    </div>' +
      '  </div>' +
      '</nav>';

    document.getElementById('nav-root').innerHTML = html;
  };
})();
