(function () {
  var STORAGE_KEY = 'theme';
  var html = document.documentElement;

  function getPreferred() {
    var stored = localStorage.getItem(STORAGE_KEY);
    if (stored === 'dark' || stored === 'light') return stored;
    return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
  }

  function applyTheme(theme) {
    if (theme === 'dark') {
      html.classList.add('dark');
    } else {
      html.classList.remove('dark');
    }
  }

  function updateIcons(theme) {
    var sun = document.getElementById('theme-sun');
    var moon = document.getElementById('theme-moon');
    if (!sun || !moon) return;
    sun.style.display = theme === 'dark' ? '' : 'none';
    moon.style.display = theme === 'dark' ? 'none' : '';
  }

  function toggle() {
    var next = html.classList.contains('dark') ? 'light' : 'dark';
    localStorage.setItem(STORAGE_KEY, next);
    applyTheme(next);
    updateIcons(next);
  }

  function bindToggle() {
    var btn = document.getElementById('theme-toggle');
    if (btn) btn.addEventListener('click', toggle);
    updateIcons(html.classList.contains('dark') ? 'dark' : 'light');
  }

  // Apply theme immediately (FOSC prevention)
  applyTheme(getPreferred());

  // Bind button after DOM is ready
  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', bindToggle);
  } else {
    bindToggle();
  }

  // Re-bind after HTMX body swap (hx-boost)
  document.addEventListener('htmx:afterSettle', bindToggle);
})();
