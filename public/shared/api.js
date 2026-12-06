import { getSession, logoutAndRedirectToLogin, redirectTo } from '../../auth/shared/auth.js';
import { apiUrl } from './api-base.js';

export function getAuthToken() {
  const session = getSession();
  const token = session && session.auth_token;
  return token ? String(token) : '';
}

export async function apiPost(path, payload, options = {}) {
  const clearError = options && typeof options.clearError === 'function' ? options.clearError : null;
  if (clearError) {
    clearError();
  }

  const token = getAuthToken();
  if (!token) {
    logoutAndRedirectToLogin();
    throw new Error('Missing session token. Please login again.');
  }

  const res = await fetch(apiUrl(path), {
    method: 'POST',
    headers: {
      Authorization: 'Bearer ' + token,
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(payload || {}),
  });

  const json = await res.json().catch(() => null);

  if (res.status === 401 || (json && json.status === 'unauthenticated')) {
    logoutAndRedirectToLogin();
    const msg = json && json.message ? json.message : 'Unauthenticated';
    throw new Error(msg);
  }

  if (json && json.data && json.data.code === 'registration_incomplete') {
    const returnTo = window.location.pathname + window.location.search;
    redirectTo('/auth/authknight/complete-registration?return_to=' + encodeURIComponent(returnTo));
    throw new Error('Registration incomplete');
  }

  if (!res.ok || !json || json.status !== 'success') {
    const msg = json && json.message ? json.message : 'Request failed';
    throw new Error(msg);
  }

  return json;
}
