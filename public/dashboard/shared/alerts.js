export function createApiErrorHandlers(apiErrorEl, options) {
  const opts = options || {};
  const timerMs = Number.isFinite(opts.timerMs) ? opts.timerMs : 5000;
  const position = String(opts.position || 'top-end');

  function showToastError(message) {
    const msg = String(message || 'Request failed');
    if (typeof window.Swal === 'undefined') {
      return false;
    }

    const Toast = window.Swal.mixin({
      toast: true,
      position,
      showConfirmButton: false,
      timer: timerMs,
      timerProgressBar: true,
      didOpen: (toast) => {
        toast.addEventListener('mouseenter', window.Swal.stopTimer);
        toast.addEventListener('mouseleave', window.Swal.resumeTimer);
      },
    });

    Toast.fire({
      icon: 'error',
      title: msg,
    });

    return true;
  }

  function showApiError(message) {
    const msg = String(message || 'Request failed');

    if (apiErrorEl) {
      apiErrorEl.textContent = msg;
      apiErrorEl.style.display = 'block';
      apiErrorEl.setAttribute('role', 'alert');
      return;
    }

    showToastError(msg);
  }

  function clearApiError() {
    if (!apiErrorEl) {
      return;
    }

    apiErrorEl.textContent = '';
    apiErrorEl.style.display = 'none';
  }

  return {
    showApiError,
    clearApiError,
  };
}
