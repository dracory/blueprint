import '/dashboard/shared/components/dashboard-layout.js';
import { apiPost } from '/dashboard/shared/api.js';
import { createApiErrorHandlers } from '/dashboard/shared/alerts.js';

function copyIconSvg() {
return '<svg viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg"><path d="M8 8V6a2 2 0 0 1 2-2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2h-2" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"/><path d="M6 8h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2v-8a2 2 0 0 1 2-2Z" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"/></svg>';
}

function regenerateIconSvg() {
return '<svg viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg"><path d="M21 12a9 9 0 0 1-15.3 6.4" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"/><path d="M3 12a9 9 0 0 1 15.3-6.4" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"/><path d="M3 18v-5h5" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"/><path d="M21 6v5h-5" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"/></svg>';
}

(function () {
  const apiErrorEl = document.getElementById('apiError');
  const createPanel = document.getElementById('createPanel');
  const chatPanel = document.getElementById('chatPanel');
  const chatTitleEl = document.getElementById('chatTitle');
  const messagesList = document.getElementById('messagesList');
  const emptyMessages = document.getElementById('messagesEmpty');
  const sendForm = document.getElementById('sendForm');
  const btnRefresh = document.getElementById('btnRefresh');
  const btnSend = document.getElementById('btnSend');
  const sendStatus = document.getElementById('sendStatus');
  const userMessageInput = document.getElementById('userMessage');
  const modelOverrideSelect = document.getElementById('modelOverrideSelect');
  const createChatForm = document.getElementById('createChatForm');

  if (userMessageInput && sendForm) {
    userMessageInput.addEventListener('keydown', function (e) {
      if (e.key !== 'Enter') return;
      if (e.ctrlKey || e.metaKey) {
        e.preventDefault();
        sendForm.requestSubmit();
      }
    });
  }

  const { showApiError, clearApiError } = createApiErrorHandlers(apiErrorEl);

  function escapeHtml(str) {
    return String(str)
      .replaceAll('&', '&amp;')
      .replaceAll('<', '&lt;')
      .replaceAll('>', '&gt;')
      .replaceAll('"', '&quot;')
      .replaceAll("'", '&#039;');
  }

  function parseQuery() {
    const u = new URL(window.location.href);
    return {
      id: u.searchParams.get('id') || '',
    };
  }

  function mapApiChatToUi(c) {
    if (!c || typeof c !== 'object') return null;
    return {
      id: String(c.id || ''),
      agentId: String(c.agent_id || ''),
      title: String(c.title || ''),
      status: String(c.status || ''),
      createdAt: String(c.created_at || ''),
      updatedAt: String(c.updated_at || ''),
    };
  }

  function mapApiMessageToUi(m) {
    if (!m || typeof m !== 'object') return null;
    return {
      id: String(m.id || ''),
      chatId: String(m.chat_id || ''),
      role: String(m.role || ''),
      content: String(m.content || ''),
      status: String(m.status || ''),
      createdAt: String(m.created_at || ''),
      isSoftDeleted: Boolean(m.is_soft_deleted),
    };
  }

  let chat = null;
  let messages = [];
  let isSending = false;
  let availableModels = [];

  function modelOverrideStorageKey() {
    const agentId = String(chat?.agentId || '').trim();
    if (agentId === '') return 'swiftai.chat.modelOverride';
    return 'swiftai.chat.modelOverride.' + agentId;
  }

  function getSelectedModelId() {
    if (!modelOverrideSelect) return '';
    return String(modelOverrideSelect.value || '').trim();
  }

  function applyModelOverrideToCompletionPayload(payload) {
    const modelId = getSelectedModelId();
    if (modelId !== '') {
      payload.modelId = modelId;
    }
    return payload;
  }

  function restoreModelOverrideSelection() {
    if (!modelOverrideSelect) return;
    const key = modelOverrideStorageKey();
    const saved = String(window.localStorage.getItem(key) || '').trim();
    if (saved === '') {
      modelOverrideSelect.value = '';
      return;
    }
    const exists = Array.from(modelOverrideSelect.options).some((o) => String(o.value) === saved);
    modelOverrideSelect.value = exists ? saved : '';
  }

  function persistModelOverrideSelection() {
    if (!modelOverrideSelect) return;
    const key = modelOverrideStorageKey();
    const value = getSelectedModelId();
    if (value === '') {
      window.localStorage.removeItem(key);
      return;
    }
    window.localStorage.setItem(key, value);
  }

  function renderModelOverrideSelect() {
    if (!modelOverrideSelect) return;
    const current = getSelectedModelId();
    modelOverrideSelect.innerHTML = '';

    const optDefault = document.createElement('option');
    optDefault.value = '';
    optDefault.textContent = 'Model: Persona default';
    modelOverrideSelect.appendChild(optDefault);

    for (const m of availableModels) {
      const id = String(m?.id || '').trim();
      if (id === '') continue;
      const name = String(m?.name || m?.provider_model_key || id).trim();
      const providerKey = String(m?.provider_model_key || '').trim();
      
      let priceInfo = '';
      const outputPrice = Number(m?.output_price || 0);
      
      if (outputPrice > 0) {
        priceInfo = ` (${(outputPrice * 1000000).toFixed(2)}¢/M)`;
      }
      
      const opt = document.createElement('option');
      opt.value = id;
      
      let displayText = name;
      if (providerKey && providerKey !== name) {
        displayText += ' (' + providerKey + ')';
      }
      displayText += priceInfo;
      
      opt.textContent = displayText;
      modelOverrideSelect.appendChild(opt);
    }

    modelOverrideSelect.value = current;
    restoreModelOverrideSelection();
  }

  async function loadModels() {
    if (!modelOverrideSelect) return;
    modelOverrideSelect.disabled = true;
    try {
      const json = await apiPost('/api/model-list', {}, { clearError: clearApiError });
      availableModels = Array.isArray(json?.data?.items) ? json.data.items : [];
    } catch (_) {
      availableModels = [];
    }
    renderModelOverrideSelect();
    modelOverrideSelect.disabled = false;
  }

  function setSending(state, text) {
    isSending = !!state;
    btnSend.disabled = state;
    if (userMessageInput) userMessageInput.disabled = state;
    if (modelOverrideSelect) modelOverrideSelect.disabled = state;
    const label = String(text || '').trim();
    if (!state || label === '') {
      sendStatus.innerHTML = '';
      return;
    }
    sendStatus.innerHTML = '<span class="spinner-border spinner-border-sm me-2" role="status" aria-hidden="true"></span>' + escapeHtml(label);
  }

  async function loadAgents() {
    const select = document.getElementById('createAgentId');
    select.innerHTML = '<option value="">Loading personas...</option>';

    let items = [];
    try {
      const json = await apiPost('/api/persona-list', {}, { clearError: clearApiError });
      items = Array.isArray(json?.data?.items) ? json.data.items : [];
    } catch (err) {
      items = [];
    }

    select.innerHTML = '';
    if (items.length === 0) {
      const opt = document.createElement('option');
      opt.value = '';
      opt.textContent = 'No personas found. Create a persona first.';
      select.appendChild(opt);
      select.disabled = true;
      return;
    }

    select.disabled = false;
    const placeholder = document.createElement('option');
    placeholder.value = '';
    placeholder.textContent = 'Select persona...';
    placeholder.disabled = true;
    placeholder.selected = true;
    select.appendChild(placeholder);

    for (const a of items) {
      const opt = document.createElement('option');
      opt.value = String(a.id || '');
      opt.textContent = String(a.name || a.id || '');
      select.appendChild(opt);
    }
  }

  async function loadChat(chatId) {
    const json = await apiPost('/api/chat-find-by-id', { id: chatId }, { clearError: clearApiError });
    chat = mapApiChatToUi(json?.data?.chat);
    if (!chat) {
      throw new Error('Chat not found');
    }

    document.getElementById('pageTitle').textContent = chat.title || 'Chat';
    document.getElementById('pageSubtitle').textContent = 'Chat with your persona.';
    document.getElementById('chatTitle').textContent = chat.title || 'Chat';
    document.getElementById('chatMeta').textContent = (chat.agentId ? 'persona: ' + chat.agentId + ' · ' : '') + 'id: ' + chat.id;
  }

  async function refreshMessages() {
    if (!chat || !chat.id) return;
    const json = await apiPost('/api/chat-message-list', { 
      chat_id: chat.id,
      include_soft_deleted: true,
    }, { clearError: clearApiError });
    const items = Array.isArray(json?.data?.items) ? json.data.items : [];
    // Soft-deleted messages (e.g. regeneration originals superseded by
    // their replacement) are fetched for completeness but never rendered:
    // showing them alongside their replacements is indistinguishable from
    // duplicate assistant messages, and this page has no undelete UI.
    messages = items.map(mapApiMessageToUi).filter((m) => m && !m.isSoftDeleted);
    renderMessages();
  }

  function renderMarkdownToSafeHtml(markdown) {
    const md = String(markdown || '');
    if (md.trim() === '') return '';
    const rawHtml = typeof marked?.parse === 'function' ? marked.parse(md) : escapeHtml(md);
    if (typeof DOMPurify?.sanitize === 'function') {
      return DOMPurify.sanitize(rawHtml, {
        USE_PROFILES: { html: true },
      });
    }
    return rawHtml;
  }

  function renderMessages() {
    const list = document.getElementById('messagesList');
    const empty = document.getElementById('messagesEmpty');
    list.innerHTML = '';

    if (!messages || messages.length === 0) {
      empty.style.display = 'block';
      return;
    }

    empty.style.display = 'none';

    let lastAssistantIndex = -1;
    for (let i = 0; i < messages.length; i++) {
      const role = String(messages[i]?.role || '').toLowerCase();
      if (role === 'assistant') {
        lastAssistantIndex = i;
      }
    }

    for (let i = 0; i < messages.length; i++) {
      const m = messages[i];
      const div = document.createElement('div');
      div.className = 'message-item rounded-4 p-3';
      const role = (m.role || '').toLowerCase();
      const badge = role ? '<span class="badge rounded-pill badge-soft">' + escapeHtml(role) + '</span>' : '';

      const isAssistant = role === 'assistant';
      const canRegenerate = isAssistant && i === lastAssistantIndex;
      const actions = isAssistant ? `
        <div class="message-actions gap-2 mt-3">
          <button type="button" class="btn btn-sm btn-outline-light rounded-pill px-3" data-action="copy-reply" data-index="${i}">
            <span class="btn-icon" aria-hidden="true">${copyIconSvg()}</span>
            <span>Copy</span>
          </button>
          ${canRegenerate ? `
            <button type="button" class="btn btn-sm btn-outline-light rounded-pill px-3" data-action="regenerate-response" data-message-id="${m.id}">
              <span class="btn-icon" aria-hidden="true">${regenerateIconSvg()}</span>
              <span>Regenerate</span>
            </button>
          ` : ''}
        </div>
      ` : '';

      div.innerHTML = `
        <div class="d-flex align-items-start justify-content-between gap-2">
          <div class="flex-grow-1">
            <div class="d-flex align-items-center gap-2 mb-1">${badge}<span class="muted small">${escapeHtml(m.createdAt || '')}</span></div>
            <div class="message-content">${renderMarkdownToSafeHtml(m.content || '')}</div>
            ${actions}
          </div>
        </div>
      `;
      list.appendChild(div);
    }

    try {
      list.scrollTop = list.scrollHeight;
    } catch (_) {
      // ignore
    }
  }

  function messagesForCompletion() {
    return (messages || [])
      .filter((m) => (m.role || '').trim() !== '' && (m.content || '').trim() !== '')
      .map((m) => ({ role: m.role, content: m.content }));
  }

  function messagesForCompletionUntilIndex(exclusiveEndIndex) {
    const end = Math.max(0, Math.min(Number(exclusiveEndIndex) || 0, messages.length));
    return (messages || [])
      .slice(0, end)
      .filter((m) => (m.role || '').trim() !== '' && (m.content || '').trim() !== '')
      .map((m) => ({ role: m.role, content: m.content }));
  }

  async function copyToClipboard(text) {
    const value = String(text || '');
    if (value.trim() === '') return;
    if (navigator.clipboard && typeof navigator.clipboard.writeText === 'function') {
      await navigator.clipboard.writeText(value);
      return;
    }
    const ta = document.createElement('textarea');
    ta.value = value;
    ta.style.position = 'fixed';
    ta.style.left = '-9999px';
    ta.style.top = '0';
    document.body.appendChild(ta);
    ta.focus();
    ta.select();
    document.execCommand('copy');
    document.body.removeChild(ta);
  }

  async function regenerateMessage(messageId) {
    if (!chat || !chat.id) {
      throw new Error('Chat is not initialized');
    }

    if (isSending) return;

    if (!messageId) return;

    setSending(true, 'Regenerating...');

    const result = await apiPost('/api/chat-message-regenerate', {
      message_id: messageId,
    }, { clearError: clearApiError });

    await refreshMessages();
    setSending(false, '');
  }

  async function sendMessage(content) {
    if (!chat || !chat.id) {
      throw new Error('Chat is not initialized');
    }

    if (isSending) {
      return;
    }

    setSending(true, 'Sending...');

    await apiPost('/api/chat-message-create', {
      chat_id: chat.id,
      message: {
        role: 'user',
        content,
        status: 'active',
      },
    }, { clearError: clearApiError });

    await refreshMessages();

    setSending(true, 'Thinking...');

    try {
      await apiPost('/api/chat-completion', applyModelOverrideToCompletionPayload({
        chatId: chat.id,
        agent: { id: chat.agentId },
        messages: messagesForCompletion(),
      }), { clearError: clearApiError });
    } catch (err) {
      const detail = err instanceof Error ? err.message : String(err);
      throw new Error('Your message was saved, but the assistant response could not be generated: ' + detail);
    }

    // The server-side completion endpoint (T09) persists both the trailing
    // user message (deduplicated against the pre-persisted copy above) and
    // the assistant response. The dashboard must NOT post-persist the
    // assistant content through /api/chat-message-create here: doing so
    // writes a duplicate assistant row for every successful completion.
    // A refresh is enough because the persisted rows are the single source
    // of truth.
    await refreshMessages();
    setSending(false, '');
  }

  function generateDefaultTitle() {
    const now = new Date();
    const date = now.toLocaleDateString('en-US', { 
      month: 'short', 
      day: 'numeric', 
      year: 'numeric' 
    });
    const time = now.toLocaleTimeString('en-US', { 
      hour: '2-digit', 
      minute: '2-digit',
      hour12: false 
    });
    return `Chat (${date}, ${time})`;
  }

  createChatForm.addEventListener('submit', async function (e) {
    e.preventDefault();
    const fd = new FormData(createChatForm);

    let title = String(fd.get('title') || '').trim();
    const agentId = String(fd.get('agentId') || '').trim();
    if (!agentId) return;

    if (!title) {
      title = generateDefaultTitle();
      document.getElementById('createTitle').value = title;
    }

    let newChatId = '';
    try {
      const json = await apiPost('/api/chat-create', { title, agentId, status: 'active' }, { clearError: clearApiError });
      newChatId = String(json?.data?.chat?.id || '').trim();
    } catch (err) {
      showApiError(err instanceof Error ? err.message : String(err));
      return;
    }

    if (!newChatId) {
      showApiError('Chat creation failed');
      return;
    }

    window.location.replace('/dashboard/chat?id=' + encodeURIComponent(newChatId));
  });

  btnRefresh.addEventListener('click', function () {
    refreshMessages();
  });

  if (modelOverrideSelect) {
    modelOverrideSelect.addEventListener('change', function () {
      persistModelOverrideSelection();
    });
  }

  messagesList.addEventListener('click', async function (e) {
    const btn = e.target.closest('button');
    if (!btn) return;
    const action = btn.getAttribute('data-action');
    if (!action) return;

    if (action === 'copy-reply') {
      const index = btn.getAttribute('data-index');
      const idx = Number(index);
      if (!Number.isFinite(idx) || idx < 0 || idx >= messages.length) return;

      try {
        await copyToClipboard(messages[idx]?.content || '');
      } catch (err) {
        showApiError(err instanceof Error ? err.message : String(err));
      }
      return;
    }

    if (action === 'regenerate-response') {
      try {
        const messageId = btn.getAttribute('data-message-id');
        await regenerateMessage(messageId);
      } catch (err) {
        showApiError(err instanceof Error ? err.message : String(err));
        setSending(false, '');
      }
    }
  });

  sendForm.addEventListener('submit', async function (e) {
    e.preventDefault();
		if (isSending) {
			return;
		}
    const input = document.getElementById('userMessage');
    const text = String(input.value || '').trim();
    if (text === '') return;
    input.value = '';

    try {
      await sendMessage(text);
    } catch (err) {
      showApiError(err instanceof Error ? err.message : String(err));
      setSending(false, '');
    }
  });

  (async function init() {
    const q = parseQuery();
    if (!q.id) {
      createPanel.style.display = 'block';
      chatPanel.style.display = 'none';
      await loadAgents();
      const titleInput = document.getElementById('createTitle');
      const defaultTitle = generateDefaultTitle();
      if (titleInput) {
        titleInput.value = defaultTitle;
        titleInput.focus();
      }
      return;
    }

    createPanel.style.display = 'none';
    chatPanel.style.display = 'block';

    try {
      await loadChat(q.id);
      await loadModels();
      await refreshMessages();
      document.getElementById('userMessage').focus();
    } catch (err) {
      showApiError(err instanceof Error ? err.message : String(err));
    }
  })();
})();
