const storageKey = 'swiftai.theme';

export function getTheme() {
  const value = window.localStorage.getItem(storageKey);
  if (value === 'light' || value === 'dark') return value;
  return 'dark';
}

export function setTheme(theme) {
  const next = theme === 'light' ? 'light' : 'dark';
  window.localStorage.setItem(storageKey, next);
  applyTheme(next);
  return next;
}

export function applyTheme(theme) {
  const next = theme === 'light' ? 'light' : 'dark';
  document.documentElement.dataset.theme = next;
  try {
    document.documentElement.style.colorScheme = next;
  } catch (_) {
    // ignore
  }
  window.dispatchEvent(new CustomEvent('swiftai:theme-changed', { detail: { theme: next } }));
}

export function initTheme() {
  applyTheme(getTheme());
}

export function toggleTheme() {
  const next = getTheme() === 'dark' ? 'light' : 'dark';
  return setTheme(next);
}
