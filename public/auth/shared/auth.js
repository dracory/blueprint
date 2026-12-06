const storageKey = 'swiftai.session.v1';

export function isLocalhost() {
  return window.location.hostname === 'localhost' || window.location.hostname === '127.0.0.1';
}

export class Session {
  constructor(data = {}) {
    this._data = { ...data };
    this._normalize();
  }

  _normalize() {
    const authToken =
      typeof this._data.auth_token === 'string' && this._data.auth_token.trim() !== ''
        ? this._data.auth_token
        : typeof this._data.token === 'string'
          ? this._data.token
          : '';

    delete this._data.token;
    this._data.auth_token = authToken;
  }

  static load() {
    try {
      const raw = localStorage.getItem(storageKey);
      if (!raw) return null;
      const obj = JSON.parse(raw);
      if (!obj || typeof obj !== 'object') return null;
      return new Session(obj);
    } catch (_) {
      return null;
    }
  }

  save() {
    this._normalize();
    localStorage.setItem(storageKey, JSON.stringify(this.toJSON()));
  }

  static clear() {
    localStorage.removeItem(storageKey);
  }

  toJSON() {
    return { ...this._data };
  }

  get auth_token() {
    return this._data.auth_token;
  }

  set auth_token(value) {
    this._data.auth_token = String(value || '').trim();
  }

  get email() {
    return this._data.email;
  }

  set email(value) {
    this._data.email = String(value || '').trim();
  }

  get createdAt() {
    return this._data.createdAt;
  }

  set createdAt(value) {
    this._data.createdAt = String(value || '').trim();
  }

  get needs_registration() {
    return this._data.needs_registration === true;
  }

  set needs_registration(value) {
    this._data.needs_registration = value === true;
  }

  get is_admin() {
    return this._data.is_admin === true;
  }

  set is_admin(value) {
    this._data.is_admin = value === true;
  }

  setAuthToken(value) {
    this.auth_token = value;
    return this;
  }

  setEmail(value) {
    this.email = value;
    return this;
  }

  setCreatedAt(value) {
    this.createdAt = value;
    return this;
  }

  setNeedsRegistration(value) {
    this.needs_registration = value;
    return this;
  }

  setIsAdmin(value) {
    this.is_admin = value;
    return this;
  }
}

export function getSession() {
  return Session.load();
}

export function setSession(session) {
  const s = session instanceof Session ? session : new Session(session);
  s.save();
}

export function clearSession() {
  Session.clear();
}

export function redirectTo(url) {
  window.location.replace(url);
}

export function logoutAndRedirectToLogin() {
  clearSession();
  const returnTo = window.location.pathname + window.location.search;
  const u = new URL('/auth/authknight/login', window.location.origin);
  if (returnTo && returnTo !== '/') {
    u.searchParams.set('return_to', returnTo);
  }
  redirectTo(u.pathname + u.search);
}
