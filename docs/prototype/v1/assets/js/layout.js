/* SwiftAI prototype - shared layout: theme toggle + navbar injection */

(function () {
  // Apply stored theme before paint (script is loaded in <head>... actually loaded in body;
  // data-bs-theme is also set inline per page to avoid flash)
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

  const NAV_ITEMS = [
    { href: 'index.html', label: 'Home', icon: 'bi-house' },
    { href: 'providers.html', label: 'Providers', icon: 'bi-hdd-network' },
    { href: 'models.html', label: 'Models', icon: 'bi-cpu' },
    { href: 'personas.html', label: 'Personas', icon: 'bi-person-badge' },
    { href: 'prompts.html', label: 'Prompts', icon: 'bi-chat-square-text' },
    { href: 'mcps.html', label: 'MCP Servers', icon: 'bi-plug' },
    { href: 'chats.html', label: 'Chats', icon: 'bi-chat-dots' },
  ];

  window.renderNav = function (active) {
    const theme = document.documentElement.getAttribute('data-bs-theme');
    const links = NAV_ITEMS.map(function (item) {
      const cls = item.href === active ? 'nav-link active' : 'nav-link';
      return '<li class="nav-item"><a class="' + cls + '" href="' + item.href + '">' +
        '<i class="bi ' + item.icon + ' me-1"></i>' + item.label + '</a></li>';
    }).join('');

    const html =
      '<nav class="navbar navbar-expand-lg navbar-proto sticky-top">' +
      '  <div class="container">' +
      '    <a class="navbar-brand fw-bold" href="index.html">' +
      '      <i class="bi bi-lightning-charge-fill text-accent"></i> SwiftAI' +
      '      <span class="badge text-bg-secondary ms-1" style="font-size:.6rem">prototype</span>' +
      '    </a>' +
      '    <button class="navbar-toggler" type="button" data-bs-toggle="collapse" data-bs-target="#protoNav">' +
      '      <span class="navbar-toggler-icon"></span>' +
      '    </button>' +
      '    <div class="collapse navbar-collapse" id="protoNav">' +
      '      <ul class="navbar-nav ms-auto align-items-lg-center gap-lg-1">' + links +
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
