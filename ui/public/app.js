/* a3s cockpit — dependency-free SPA for the a3s orchestrator. */
(() => {
  'use strict';

  const ICONS = {
    dashboard: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="3" width="7" height="9" rx="1.5"/><rect x="14" y="3" width="7" height="5" rx="1.5"/><rect x="14" y="12" width="7" height="9" rx="1.5"/><rect x="3" y="16" width="7" height="5" rx="1.5"/></svg>',
    swarm: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="5" r="2.5"/><circle cx="5" cy="18" r="2.5"/><circle cx="19" cy="18" r="2.5"/><path d="M12 7.5v4m0 0-5 4.5m5-4.5 5 4.5"/></svg>',
    project: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M3 7a2 2 0 0 1 2-2h5l2 2h7a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2Z"/></svg>',
    sessions: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12a8 8 0 0 1-8 8H7l-4 3V12a8 8 0 0 1 8-8h2a8 8 0 0 1 8 8Z"/><path d="M8 10h8M8 14h5"/></svg>',
    settings: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.7 1.7 0 0 0 .34 1.87l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.7 1.7 0 0 0-1.87-.34 1.7 1.7 0 0 0-1 1.55V21a2 2 0 1 1-4 0v-.09a1.7 1.7 0 0 0-1-1.55 1.7 1.7 0 0 0-1.87.34l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06A1.7 1.7 0 0 0 4.6 15a1.7 1.7 0 0 0-1.55-1H3a2 2 0 1 1 0-4h.09A1.7 1.7 0 0 0 4.6 9a1.7 1.7 0 0 0-.34-1.87l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06A1.7 1.7 0 0 0 9 4.6h.09A1.7 1.7 0 0 0 10 3.05V3a2 2 0 1 1 4 0v.09A1.7 1.7 0 0 0 15 4.6a1.7 1.7 0 0 0 1.87-.34l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06A1.7 1.7 0 0 0 19.4 9v.09a1.7 1.7 0 0 0 1.55 1H21a2 2 0 1 1 0 4h-.09a1.7 1.7 0 0 0-1.51 1Z"/></svg>',
    plus: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M12 5v14M5 12h14"/></svg>',
    play: '<svg viewBox="0 0 24 24" fill="currentColor"><path d="M8 5.5v13l11-6.5-11-6.5Z"/></svg>',
    stop: '<svg viewBox="0 0 24 24" fill="currentColor"><rect x="6" y="6" width="12" height="12" rx="1.5"/></svg>',
    edit: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M12 20h9"/><path d="M16.5 3.5a2.1 2.1 0 0 1 3 3L7 19l-4 1 1-4Z"/></svg>',
    trash: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M3 6h18M8 6V4h8v2M19 6l-1 14H6L5 6M10 11v5M14 11v5"/></svg>',
    terminal: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="m4 17 6-6-6-6M12 19h8"/></svg>',
    chevronLeft: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m15 18-6-6 6-6"/></svg>',
    arrowRight: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12h14m-6-6 6 6-6 6"/></svg>',
    server: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="4" width="18" height="7" rx="2"/><rect x="3" y="13" width="18" height="7" rx="2"/><path d="M7 7.5h.01M7 16.5h.01"/></svg>',
    key: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="8" cy="15" r="4"/><path d="m11 12 8-8m-3 3 3 3m-7 1 2 2"/></svg>',
    moon: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12.8A8.5 8.5 0 1 1 11.2 3a6.5 6.5 0 0 0 9.8 9.8Z"/></svg>',
    sun: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="4"/><path d="M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4"/></svg>',
    logout: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4M16 17l5-5-5-5M21 12H9"/></svg>',
    check: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m5 12 4 4L19 6"/></svg>',
    x: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M6 6l12 12M18 6 6 18"/></svg>',
    alert: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M12 3 2 20h20L12 3Z"/><path d="M12 9v5M12 17h.01"/></svg>',
    message: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2Z"/></svg>',
    send: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="m22 2-7 20-4-9-9-4Z"/><path d="M22 2 11 13"/></svg>',
    brain: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M9.5 4A3.5 3.5 0 0 0 6 7.5 3.5 3.5 0 0 0 4.5 14 3.5 3.5 0 0 0 8 18.5 3 3 0 0 0 12 20V4a2 2 0 0 0-2.5 0ZM14.5 4A3.5 3.5 0 0 1 18 7.5a3.5 3.5 0 0 1 1.5 6.5 3.5 3.5 0 0 1-3.5 4.5 3 3 0 0 1-4 1.5V4a2 2 0 0 1 2.5 0Z"/></svg>',
    tool: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M14.7 6.3a4 4 0 0 0-5.4 5.4L3 18l3 3 6.3-6.3a4 4 0 0 0 5.4-5.4l-2.6 2.6-2.4-2.4 2.6-2.6Z"/></svg>',
    refresh: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M20 11a8 8 0 0 0-14.7-3L3 11M4 13a8 8 0 0 0 14.7 3L21 13"/><path d="M3 5v6h6M21 19v-6h-6"/></svg>',
  };

  const state = {
    key: localStorage.getItem('a3s-api-key') || '',
    authed: false,
    authError: '',
    route: parseRoute(),
    projects: [],
    agents: [],
    sessions: [],
    maxParallel: 4,
    version: '0.3.0',
    activeSessionId: null,
    activeSession: null,
    sessionLoading: false,
    sessionError: '',
    sessionFilter: 'all',
    projectFilter: 'all',
    live: {},
    busy: new Set(),
    modal: null,
    sse: null,
    theme: localStorage.getItem('a3s-theme') || 'dark',
    renderPending: false,
    stickBottom: false,
  };

  const root = document.getElementById('root');
  const modalRoot = document.getElementById('modal-root');
  const toastRoot = document.getElementById('toast-root');

  function applyTheme() {
    document.documentElement.classList.toggle('light', state.theme === 'light');
  }

  function parseRoute() {
    const path = (location.pathname || '/').replace(/\/+$/, '') || '/';
    if (path === '/swarm' || path === '/projects') return { name: 'projects' };
    if (path.startsWith('/projects/')) return { name: 'project', id: decodeURIComponent(path.slice('/projects/'.length)) };
    if (path === '/sessions') return { name: 'sessions' };
    if (path.startsWith('/sessions/')) return { name: 'session', id: decodeURIComponent(path.slice('/sessions/'.length)) };
    if (path === '/settings') return { name: 'settings' };
    return { name: 'dashboard' };
  }

  function esc(value) {
    return String(value ?? '')
      .replaceAll('&', '&amp;')
      .replaceAll('<', '&lt;')
      .replaceAll('>', '&gt;')
      .replaceAll('"', '&quot;')
      .replaceAll("'", '&#39;');
  }

  function escAttr(value) {
    return esc(value).replaceAll('\n', ' ');
  }

  function inlineMd(text) {
    let s = esc(text);
    s = s.replace(/`([^`]+)`/g, '<code>$1</code>');
    s = s.replace(/\*\*([^*]+)\*\*/g, '<strong>$1</strong>');
    s = s.replace(/(^|[\s(])\*([^*\n]+)\*/g, '$1<em>$2</em>');
    s = s.replace(/\[([^\]]+)\]\((https?:\/\/[^)\s]+)\)/g, '<a href="$2" target="_blank" rel="noreferrer">$1</a>');
    return s;
  }

  function mdToHtml(text) {
    const raw = String(text ?? '');
    if (!raw.trim()) return '';
    const parts = raw.split(/```/);
    return parts.map((part, idx) => {
      if (idx % 2 === 1) {
        let code = part;
        const nl = code.indexOf('\n');
        if (nl >= 0 && /^[a-zA-Z0-9_+\-]*\s*$/.test(code.slice(0, nl))) code = code.slice(nl + 1);
        return '<pre><code>' + esc(code.replace(/\n$/, '')) + '</code></pre>';
      }
      const lines = part.split(/\r?\n/);
      let html = '';
      let list = null;
      const closeList = () => {
        if (list) { html += '</' + list + '>'; list = null; }
      };
      for (const line of lines) {
        const trimmed = line.trim();
        if (!trimmed) { closeList(); continue; }
        const heading = trimmed.match(/^(#{1,3})\s+(.+)$/);
        if (heading) {
          closeList();
          const level = heading[1].length;
          html += `<h${level}>${inlineMd(heading[2])}</h${level}>`;
          continue;
        }
        if (/^[-*]\s+/.test(trimmed)) {
          if (list !== 'ul') { closeList(); html += '<ul>'; list = 'ul'; }
          html += `<li>${inlineMd(trimmed.replace(/^[-*]\s+/, ''))}</li>`;
          continue;
        }
        if (/^\d+[.)]\s+/.test(trimmed)) {
          if (list !== 'ol') { closeList(); html += '<ol>'; list = 'ol'; }
          html += `<li>${inlineMd(trimmed.replace(/^\d+[.)]\s+/, ''))}</li>`;
          continue;
        }
        if (/^&gt;\s?/.test(trimmed) || /^>\s?/.test(trimmed)) {
          closeList();
          html += `<blockquote>${inlineMd(trimmed.replace(/^>\s?/, ''))}</blockquote>`;
          continue;
        }
        closeList();
        html += `<p>${inlineMd(trimmed)}</p>`;
      }
      closeList();
      return html;
    }).join('');
  }

  function formatNumber(n) {
    const num = Number(n || 0);
    if (num >= 1_000_000) return (num / 1_000_000).toFixed(1) + 'M';
    if (num >= 1_000) return (num / 1_000).toFixed(1) + 'k';
    return String(num);
  }

  function formatCost(n) {
    const num = Number(n || 0);
    if (!num) return '$0.00';
    if (num < 0.01) return '$' + num.toFixed(4);
    return '$' + num.toFixed(2);
  }

  function timeAgo(value) {
    if (!value) return '—';
    const d = new Date(value);
    if (Number.isNaN(d.getTime())) return '—';
    const diff = Date.now() - d.getTime();
    if (diff < 45_000) return 'just now';
    if (diff < 3_600_000) return Math.round(diff / 60_000) + 'm ago';
    if (diff < 86_400_000) return Math.round(diff / 3_600_000) + 'h ago';
    if (diff < 7 * 86_400_000) return Math.round(diff / 86_400_000) + 'd ago';
    return d.toLocaleDateString(undefined, { month: 'short', day: 'numeric' });
  }

  function formatDate(value) {
    if (!value) return '—';
    const d = new Date(value);
    if (Number.isNaN(d.getTime())) return '—';
    return d.toLocaleString(undefined, { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' });
  }

  function duration(start, end) {
    if (!start) return '—';
    const a = new Date(start).getTime();
    const b = end ? new Date(end).getTime() : Date.now();
    if (!Number.isFinite(a) || !Number.isFinite(b)) return '—';
    const sec = Math.max(0, Math.round((b - a) / 1000));
    if (sec < 60) return sec + 's';
    if (sec < 3600) return Math.floor(sec / 60) + 'm ' + (sec % 60) + 's';
    return Math.floor(sec / 3600) + 'h ' + Math.floor((sec % 3600) / 60) + 'm';
  }

  function initials(name) {
    const parts = String(name || '?').trim().split(/\s+/).filter(Boolean);
    if (!parts.length) return '?';
    if (parts.length === 1) return parts[0].slice(0, 2).toUpperCase();
    return (parts[0][0] + parts[1][0]).toUpperCase();
  }

  function avatarIndex(id) {
    let h = 0;
    for (const ch of String(id || '')) h = (h * 31 + ch.charCodeAt(0)) >>> 0;
    return h % 6;
  }

  function avatarHtml(agent, extraClass = '') {
    const name = agent?.name || 'Agent';
    const idx = avatarIndex(agent?.id || name);
    return `<span class="avatar avatar-${idx} ${extraClass}">${esc(initials(name))}</span>`;
  }

  function statusMeta(status) {
    switch (status) {
      case 'running': return { dot: 'success', label: 'running', pulse: true };
      case 'starting': return { dot: 'pending', label: 'starting', pulse: true };
      case 'error': return { dot: 'danger', label: 'error', pulse: false };
      case 'queued': return { dot: 'pending', label: 'queued', pulse: true };
      case 'idle': return { dot: '', label: 'idle', pulse: false };
      case 'completed': return { dot: 'success', label: 'completed', pulse: false };
      case 'failed': return { dot: 'danger', label: 'failed', pulse: false };
      case 'cancelled': return { dot: '', label: 'cancelled', pulse: false };
      default: return { dot: '', label: status || 'stopped', pulse: false };
    }
  }

  function agentStatusPill(status) {
    const m = statusMeta(status);
    return `<span class="agent-status"><span class="dot ${m.dot} ${m.pulse ? 'is-pulsing' : ''}"></span>${esc(m.label)}</span>`;
  }

  function sessionStatusPill(status) {
    const m = statusMeta(status);
    return `<span class="status-pill ${esc(status || '')}"><span class="dot ${m.dot} ${m.pulse ? 'is-pulsing' : ''}"></span>${esc(m.label)}</span>`;
  }

  function projectById(id) {
    return state.projects.find(p => p.id === id) || null;
  }

  function agentById(id) {
    return state.agents.find(a => a.id === id) || null;
  }

  function sessionById(id) {
    return state.sessions.find(s => s.id === id) || null;
  }

  function projectAgents(projectId) {
    return state.agents.filter(a => a.projectId === projectId);
  }

  function projectSessions(projectId) {
    const agentIDs = new Set(projectAgents(projectId).map(a => a.id));
    return state.sessions.filter(s => agentIDs.has(s.agentId));
  }

  function projectNameForAgentId(agentId) {
    const agent = agentById(agentId);
    const project = agent ? projectById(agent.projectId) : null;
    return project ? project.name : 'Unassigned';
  }

  function projectNameForSession(session) {
    const agent = agentById(session.agentId);
    const project = agent ? projectById(agent.projectId) : null;
    return project ? project.name : 'Unassigned';
  }

  function agentOptionsHTML(selectedId) {
    const groups = [];
    const seen = new Set();
    for (const project of state.projects) {
      const agents = state.agents.filter(a => a.projectId === project.id);
      if (!agents.length) continue;
      agents.forEach(a => seen.add(a.id));
      groups.push(`<optgroup label="${escAttr(project.name)}">${agents.map(a => `<option value="${escAttr(a.id)}" ${a.id === selectedId ? 'selected' : ''}>${esc(a.name)} — ${esc(a.role)} (${esc(a.status)})</option>`).join('')}</optgroup>`);
    }
    const orphans = state.agents.filter(a => !seen.has(a.id));
    if (orphans.length) {
      groups.push(`<optgroup label="Unassigned">${orphans.map(a => `<option value="${escAttr(a.id)}" ${a.id === selectedId ? 'selected' : ''}>${esc(a.name)} — ${esc(a.role)} (${esc(a.status)})</option>`).join('')}</optgroup>`);
    }
    return groups.join('');
  }

  function projectOptionsHTML(selectedId) {
    if (!state.projects.length) return '<option value="">No projects yet — create a project first</option>';
    return state.projects.map(p => `<option value="${escAttr(p.id)}" ${p.id === selectedId ? 'selected' : ''}>${esc(p.name)}</option>`).join('');
  }

  function sessionSummary(session) {
    return {
      id: session.id,
      title: session.title || '',
      agentId: session.agentId,
      agentName: session.agentName || '',
      status: session.status,
      createdAt: session.createdAt,
      updatedAt: session.updatedAt,
      lastActiveAt: session.lastActiveAt,
      lastError: session.lastError || '',
      usage: session.usage || {},
      messageCount: session.messageCount !== undefined ? session.messageCount : (session.messages || []).length,
      eventCount: session.eventCount !== undefined ? session.eventCount : (session.events || []).length,
    };
  }

  function computeStats() {
    const stats = {
      projectsTotal: state.projects.length,
      agentsTotal: state.agents.length,
      agentsRunning: 0,
      agentsError: 0,
      sessionsTotal: state.sessions.length,
      sessionsQueued: 0,
      sessionsRunning: 0,
      sessionsIdle: 0,
      sessionsError: 0,
      sessionsActive: 0,
      totalTokens: 0,
      totalCost: 0,
    };
    for (const a of state.agents) {
      if (a.status === 'running') stats.agentsRunning++;
      if (a.status === 'error') stats.agentsError++;
    }
    for (const s of state.sessions) {
      if (s.status === 'queued') stats.sessionsQueued++;
      if (s.status === 'running') stats.sessionsRunning++;
      if (s.status === 'idle') stats.sessionsIdle++;
      if (s.status === 'error') stats.sessionsError++;
      stats.totalTokens += Number(s.usage?.totalTokens || 0);
      stats.totalCost += Number(s.usage?.cost || 0);
    }
    stats.sessionsActive = stats.sessionsQueued + stats.sessionsRunning;
    return stats;
  }

  class APIError extends Error {
    constructor(status, code, message) {
      super(message);
      this.status = status;
      this.code = code;
    }
  }

  async function api(path, options = {}) {
    const op = { ...options, method: options.method || 'GET', headers: { Accept: 'application/json', ...(options.headers || {}) } };
    if (state.key) op.headers['X-API-Key'] = state.key;
    if (options.body !== undefined) {
      op.headers['Content-Type'] = 'application/json';
      op.body = JSON.stringify(options.body);
    }
    let res;
    try {
      res = await fetch(path, op);
    } catch (err) {
      throw new APIError(0, 'NETWORK_ERROR', 'Cannot reach orchestrator: ' + err.message);
    }
    const text = await res.text();
    let data = null;
    try { data = text ? JSON.parse(text) : null; } catch (_) { data = null; }
    if (!res.ok) {
      throw new APIError(res.status, data?.code || 'REQUEST_FAILED', data?.message || text || `Request failed (${res.status})`);
    }
    return data;
  }

  function toast(message, kind = '') {
    const el = document.createElement('div');
    el.className = 'toast ' + kind;
    el.textContent = message;
    toastRoot.appendChild(el);
    setTimeout(() => { el.style.opacity = '0'; el.style.transition = 'opacity .25s'; }, 3200);
    setTimeout(() => el.remove(), 3600);
  }

  function openModal(modal) {
    state.modal = modal;
    renderModal();
    const first = modalRoot.querySelector('input, textarea, select');
    if (first) setTimeout(() => first.focus(), 30);
  }

  function closeModal() {
    state.modal = null;
    modalRoot.innerHTML = '';
  }

  function renderModal() {
    if (!state.modal) { modalRoot.innerHTML = ''; return; }
    const m = state.modal;
    if (m.type === 'session') {
      const draft = m.draft || {};
      const sessionAgentId = draft.agentId !== undefined ? draft.agentId : m.agentId;
      modalRoot.innerHTML = `
        <div class="modal-backdrop" data-action="modal-backdrop">
          <div class="modal" role="dialog" aria-modal="true" aria-labelledby="modal-title">
            <div class="modal-head">
              <div>
                <h2 id="modal-title">Start a session</h2>
                <p>Open a persistent conversation with an agent in its OpenSandbox.</p>
              </div>
              <button class="btn btn-ghost btn-icon btn-sm close" data-action="close-modal" aria-label="Close">${ICONS.x}</button>
            </div>
            <form id="session-form">
              <div class="modal-body">
                <div class="form-grid">
                  <div class="form-field full">
                    <label for="session-agent">Agent</label>
                    <select class="select" id="session-agent" name="agentId" required>
                      ${agentOptionsHTML(sessionAgentId)}
                    </select>
                  </div>
                  <div class="form-field full">
                    <label for="session-title">Title <span class="hint">optional</span></label>
                    <input class="input" id="session-title" name="title" value="${escAttr(draft.title || '')}" placeholder="e.g. Build a CLI to summarize CSV files" autocomplete="off" />
                  </div>
                  <div class="form-field full">
                    <label for="session-message">Opening message <span class="hint">optional</span></label>
                    <textarea class="textarea" id="session-message" name="message" rows="6" placeholder="Write a message to start the conversation, or leave empty to open an idle session…">${esc(draft.message || '')}</textarea>
                  </div>
                </div>
                ${m.error ? `<div class="form-error">${esc(m.error)}</div>` : ''}
              </div>
              <div class="modal-foot">
                <button type="button" class="btn btn-ghost" data-action="close-modal">Cancel</button>
                <button type="submit" class="btn btn-primary" ${m.busy ? 'disabled' : ''}>${m.busy ? '<span class="spinner"></span>Starting…' : `${ICONS.message} Start session`}</button>
              </div>
            </form>
          </div>
        </div>`;
      return;
    }
    if (m.type === 'agent') {
      const editing = m.agentId ? agentById(m.agentId) : null;
      const a = editing || {};
      const limits = a.resourceLimits || {};
      const draft = m.draft || {};
      const dv = (key, fallback = '') => draft[key] !== undefined ? draft[key] : fallback;
      const envText = dv('env', Object.entries(a.env || {}).map(([k, v]) => `${k}=${v}`).join('\n'));
      const filesText = dv('files', JSON.stringify(a.files || [], null, 2));
      modalRoot.innerHTML = `
        <div class="modal-backdrop" data-action="modal-backdrop">
          <div class="modal" role="dialog" aria-modal="true" aria-labelledby="modal-title">
            <div class="modal-head">
              <div>
                <h2 id="modal-title">${editing ? 'Configure agent' : 'Add an agent'}</h2>
                <p>${editing ? 'System prompt changes apply to new turns; sandbox env/files changes recreate the sandbox.' : 'Create an agent with its own OpenSandbox image, runtime environment, config files and role.'}</p>
              </div>
              <button class="btn btn-ghost btn-icon btn-sm close" data-action="close-modal" aria-label="Close">${ICONS.x}</button>
            </div>
            <form id="agent-form">
              <div class="modal-body">
                <div class="form-grid">
                  <div class="form-field full">
                    <label for="agent-project">Project <span class="hint">each agent belongs to one project</span></label>
                    <select class="select" id="agent-project" name="projectId">
                      ${projectOptionsHTML(dv('projectId', m.projectId || a.projectId || (state.projects[0]?.id || '')))}
                    </select>
                  </div>
                  <div class="form-field">
                    <label for="agent-name">Name</label>
                    <input class="input" id="agent-name" name="name" value="${escAttr(dv('name', a.name || ''))}" placeholder="Atlas" required autocomplete="off" />
                  </div>
                  <div class="form-field">
                    <label for="agent-role">Role</label>
                    <input class="input" id="agent-role" name="role" value="${escAttr(dv('role', a.role || 'Builder'))}" placeholder="Builder" autocomplete="off" />
                  </div>
                  <div class="form-field full">
                    <label for="agent-desc">Description</label>
                    <input class="input" id="agent-desc" name="description" value="${escAttr(dv('description', a.description || ''))}" placeholder="What this agent is best at" autocomplete="off" />
                  </div>
                  <div class="form-field full">
                    <div class="hint">The agent image owns its runtime code (custom code or Pi via RPC/SDK) and exposes <span class="mono">/opt/a3s/agent/run</span> by default. Provider, model, thinking and credentials are configured through the environment variables and files below (for example <span class="mono">/root/.pi/agent/settings.json</span> and <span class="mono">CORALBRICKS_API_KEY</span>).</div>
                  </div>
                  <div class="form-field">
                    <label for="agent-cpu">CPU limit</label>
                    <input class="input" id="agent-cpu" name="cpu" value="${escAttr(dv('cpu', limits.cpu || ''))}" placeholder="e.g. 1" autocomplete="off" />
                  </div>
                  <div class="form-field">
                    <label for="agent-memory">Memory limit</label>
                    <input class="input" id="agent-memory" name="memory" value="${escAttr(dv('memory', limits.memory || ''))}" placeholder="e.g. 1Gi" autocomplete="off" />
                  </div>
                  <div class="form-field full">
                    <label for="agent-image">Sandbox image <span class="hint">required</span></label>
                    <input class="input mono" id="agent-image" name="image" value="${escAttr(dv('image', a.image || ''))}" placeholder="ghcr.io/cainiaocome/a3s-agent/adam:latest" autocomplete="off" required />
                  </div>
                  <div class="form-field full">
                    <label for="agent-system">System prompt / role instructions</label>
                    <textarea class="textarea" id="agent-system" name="systemPrompt" rows="4" placeholder="You are …">${esc(dv('systemPrompt', a.systemPrompt || ''))}</textarea>
                  </div>
                  <div class="form-field">
                    <label for="agent-env">Environment variables <span class="hint">KEY=VALUE per line</span></label>
                    <textarea class="textarea mono" id="agent-env" name="env" rows="3" placeholder="EDITOR=nano&#10;GIT_AUTHOR_NAME=Adam">${esc(envText)}</textarea>
                  </div>
                  <div class="form-field">
                    <label for="agent-files">Sandbox files <span class="hint">JSON array</span></label>
                    <textarea class="textarea mono" id="agent-files" name="files" rows="3" placeholder='[{"path":"/workspace/notes.md","content":"hello","mode":"0644"}]'>${esc(filesText)}</textarea>
                  </div>
                </div>
                ${m.error ? `<div class="form-error">${esc(m.error)}</div>` : ''}
              </div>
              <div class="modal-foot">
                <button type="button" class="btn btn-ghost" data-action="close-modal">Cancel</button>
                <button type="submit" class="btn btn-primary" ${m.busy ? 'disabled' : ''}>${m.busy ? '<span class="spinner"></span>Saving…' : (editing ? 'Save changes' : 'Create agent')}</button>
              </div>
            </form>
          </div>
        </div>`;
      return;
    }
    if (m.type === 'project') {
      const editing = m.projectId ? projectById(m.projectId) : null;
      const p = editing || {};
      const draft = m.draft || {};
      const dv = (key, fallback = '') => draft[key] !== undefined ? draft[key] : fallback;
      modalRoot.innerHTML = `
        <div class="modal-backdrop" data-action="modal-backdrop">
          <div class="modal modal-sm" role="dialog" aria-modal="true" aria-labelledby="modal-title">
            <div class="modal-head">
              <div>
                <h2 id="modal-title">${editing ? 'Edit project' : 'New project'}</h2>
                <p>A project groups a swarm of agents. Agents belong to one project and keep independent sessions.</p>
              </div>
              <button class="btn btn-ghost btn-icon btn-sm close" data-action="close-modal" aria-label="Close">${ICONS.x}</button>
            </div>
            <form id="project-form">
              <div class="modal-body">
                <div class="form-grid">
                  <div class="form-field full">
                    <label for="project-name">Project name</label>
                    <input class="input" id="project-name" name="name" value="${escAttr(dv('name', p.name || ''))}" placeholder="a3s core" required autocomplete="off" />
                  </div>
                  <div class="form-field full">
                    <label for="project-desc">Description <span class="hint">optional</span></label>
                    <textarea class="textarea" id="project-desc" name="description" rows="3" placeholder="What this swarm works on…">${esc(dv('description', p.description || ''))}</textarea>
                  </div>
                </div>
                ${m.error ? `<div class="form-error">${esc(m.error)}</div>` : ''}
              </div>
              <div class="modal-foot">
                <button type="button" class="btn btn-ghost" data-action="close-modal">Cancel</button>
                <button type="submit" class="btn btn-primary" ${m.busy ? 'disabled' : ''}>${m.busy ? '<span class="spinner"></span>Saving…' : (editing ? 'Save changes' : 'Create project')}</button>
              </div>
            </form>
          </div>
        </div>`;
    }
  }

  function brandMarkSvg() {
    return `<svg viewBox="0 0 64 64" aria-hidden="true"><defs><linearGradient id="bmg" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#a8f372"/><stop offset="0.55" stop-color="#8f86e8"/><stop offset="1" stop-color="#6457e8"/></linearGradient></defs><path d="M32 10 53 22v20L32 54 11 42V22L32 10Z" fill="none" stroke="url(#bmg)" stroke-width="3.5"/><circle cx="32" cy="23" r="4.5" fill="url(#bmg)"/><circle cx="21" cy="39" r="4.5" fill="url(#bmg)"/><circle cx="43" cy="39" r="4.5" fill="url(#bmg)"/><path d="M32 27v6m0 0-8 3m8-3 8 3" stroke="url(#bmg)" stroke-width="2.5" stroke-linecap="round"/></svg>`;
  }

  function renderLogin() {
    applyTheme();
    const err = state.authError ? `<div class="form-error">${esc(state.authError)}</div>` : '';
    root.innerHTML = `
      <div class="login-shell">
        <div class="login-card">
          <div class="login-brand">
            <span class="brand-mark">${brandMarkSvg()}</span>
            <div>
              <div class="brand-name">a3s</div>
              <div class="brand-sub">agent-k3s control plane</div>
            </div>
          </div>
          <h1>Connect to your swarm</h1>
          <p>Enter the orchestrator API key to open the control plane. It is stored only in this browser.</p>
          <form id="login-form">
            <div class="form-field">
              <label for="login-key">API key</label>
              <input class="input" id="login-key" name="apiKey" type="password" placeholder="ORCHESTRATOR_API_KEY" autocomplete="current-password" required />
            </div>
            ${err}
            <button class="btn btn-primary" type="submit">${ICONS.key} Unlock cockpit</button>
          </form>
          <div class="login-note">The key is configured as <span class="mono">ORCHESTRATOR_API_KEY</span> in <span class="mono">env/dev.env</span>. API clients can send it as <span class="mono">X-API-Key</span> or <span class="mono">Authorization: Bearer</span>.</div>
        </div>
      </div>`;
  }

  function sidebarHTML() {
    const stats = computeStats();
    const route = state.route;
    const navItem = (target, label, icon, count) => {
      const active = route.name === target || (target === 'sessions' && route.name === 'session') || (target === 'projects' && route.name === 'project');
      return `<a class="nav-item ${active ? 'active' : ''}" data-link href="${target === 'dashboard' ? '/' : '/' + target}">
        <span class="nav-icon">${icons(icon)}</span><span>${label}</span>
        ${count !== undefined && count !== null ? `<span class="nav-count">${esc(count)}</span>` : ''}
      </a>`;
    };
    function icons(name) { return ICONS[name] || ''; }
    return `
      <aside class="sidebar">
        <div class="sidebar-brand">
          <span class="brand-mark">${brandMarkSvg()}</span>
          <div>
            <div class="brand-name">a3s</div>
            <div class="brand-sub">agent-k3s</div>
          </div>
        </div>
        <div class="sidebar-scroll">
          <div class="nav-group-label">Workspace</div>
          ${navItem('dashboard', 'Dashboard', 'dashboard')}
          ${navItem('projects', 'Projects', 'project', state.projects.length)}
          ${navItem('sessions', 'Sessions', 'sessions', stats.sessionsActive || state.sessions.length)}
          ${navItem('settings', 'Settings', 'settings')}
          <div class="nav-group-label">Your projects</div>
          <div class="swarm-list">
            ${state.projects.map(p => {
              const agents = projectAgents(p.id);
              const running = agents.filter(a => a.status === 'running').length;
              const active = route.name === 'project' && route.id === p.id;
              return `<a class="swarm-item ${active ? 'active' : ''}" data-link href="/projects/${encodeURIComponent(p.id)}">
                <span class="dot ${running ? 'success' : ''}"></span>
                <span class="name">${esc(p.name)}</span>
                <span class="meta">${agents.length} agent${agents.length === 1 ? '' : 's'}</span>
              </a>`;
            }).join('') || '<div class="soft" style="padding:6px 10px;font-size:11px">No projects yet</div>'}
          </div>
          <button class="add-agent-btn" data-action="new-project">${ICONS.plus} New project</button>
          <button class="add-agent-btn" data-action="new-agent">${ICONS.plus} Add agent</button>
        </div>
        <div class="sidebar-footer">
          <div class="health-row">
            <span class="dot success"></span><span>Sandbox online</span>
            <span class="version">v${esc(state.version)}</span>
          </div>
          <div class="sidebar-footer-actions">
            <button class="btn btn-outline btn-sm" style="flex:1" data-action="theme-toggle">${state.theme === 'light' ? ICONS.moon : ICONS.sun} ${state.theme === 'light' ? 'Dark' : 'Light'}</button>
            <button class="btn btn-ghost btn-sm btn-icon" data-action="logout" title="Lock cockpit" aria-label="Lock cockpit">${ICONS.logout}</button>
          </div>
        </div>
      </aside>`;
  }

  function topbarHTML() {
    let title = 'Command center';
    let subtitle = 'Run sessions with your project swarms in isolated OpenSandbox environments.';
    if (state.route.name === 'projects') { title = 'Projects'; subtitle = 'Group your swarm into projects. Every agent belongs to exactly one project.'; }
    if (state.route.name === 'project') { title = 'Project'; subtitle = 'Project swarm, agent sandboxes and their sessions.'; }
    if (state.route.name === 'sessions') { title = 'Sessions'; subtitle = 'Persistent conversations with your agents.'; }
    if (state.route.name === 'session') { title = 'Session'; subtitle = 'Conversation transcript, live output and token usage.'; }
    if (state.route.name === 'settings') { title = 'Settings'; subtitle = 'Connection, runtime and API reference.'; }
    const newSessionDisabled = state.agents.length === 0 ? 'disabled' : '';
    return `
      <header class="topbar">
        <div class="topbar-title">
          <h1>${esc(title)}</h1>
          <p>${esc(subtitle)}</p>
        </div>
        <div class="topbar-actions">
          <button class="btn btn-outline btn-sm btn-icon" data-action="refresh" title="Refresh" aria-label="Refresh">${ICONS.refresh}</button>
          <button class="btn btn-primary" data-action="new-session" ${newSessionDisabled}>${ICONS.plus} New session</button>
        </div>
      </header>`;
  }

  function projectCardHTML(project, options = {}) {
    const agents = projectAgents(project.id);
    const sessions = projectSessions(project.id);
    const running = agents.filter(a => a.status === 'running').length;
    const activeSessions = sessions.filter(s => s.status === 'running' || s.status === 'queued').length;
    const tokens = sessions.reduce((sum, s) => sum + Number(s.usage?.totalTokens || 0), 0);
    const showAgentCards = options.showAgentCards === true;
    return `
      <div class="project-card" data-project-id="${escAttr(project.id)}">
        <div class="project-card-head">
          <span class="project-icon">${ICONS.project}</span>
          <div class="project-title">
            <h3>${esc(project.name)}</h3>
            <p>${esc(project.description || 'No description yet.')}</p>
          </div>
          <button class="btn btn-ghost btn-sm btn-icon" data-action="project-edit" data-id="${escAttr(project.id)}" title="Edit project" aria-label="Edit project">${ICONS.edit}</button>
          <button class="btn btn-danger-ghost btn-sm btn-icon" data-action="project-delete" data-id="${escAttr(project.id)}" title="Delete project" aria-label="Delete project">${ICONS.trash}</button>
        </div>
        <div class="project-meta-row">
          <span class="chip"><span class="dot ${running ? 'success' : ''}"></span>${running}/${agents.length} agent${agents.length === 1 ? '' : 's'} online</span>
          <span class="chip"><span class="dot ${activeSessions ? 'pending' : ''}"></span>${activeSessions} active · ${sessions.length} session${sessions.length === 1 ? '' : 's'}</span>
          <span class="chip">${formatNumber(tokens)} tokens</span>
        </div>
        ${agents.length ? `<div class="project-agents-preview">${agents.map(a => {
          const m = statusMeta(a.status);
          return `<span class="agent-mini"><span class="dot ${m.dot} ${m.pulse ? 'is-pulsing' : ''}"></span>${avatarHtml(a)}<span>${esc(a.name)}</span></span>`;
        }).join('')}</div>` : `<div class="project-empty-hint">No agents in this project yet.</div>`}
        ${showAgentCards && agents.length ? `<div class="agent-grid project-agent-grid">${agents.map(a => agentCardHTML(a, true)).join('')}</div>` : ''}
        <div class="project-card-footer">
          <a class="btn btn-outline btn-sm" data-link href="/projects/${encodeURIComponent(project.id)}">Open project ${ICONS.arrowRight}</a>
          <button class="btn btn-ghost btn-sm" data-action="new-agent" data-project-id="${escAttr(project.id)}">${ICONS.plus} Add agent</button>
        </div>
      </div>`;
  }

  function agentCardHTML(agent, detailed = false) {
    const limits = agent.resourceLimits || {};
    const busyStart = state.busy.has('agent:' + agent.id);
    const running = agent.status === 'running' || agent.status === 'starting';
    return `
      <div class="agent-card">
        <div class="agent-card-top">
          ${avatarHtml(agent)}
          <div class="name-row">
            <h3>${esc(agent.name)}</h3>
            <div class="role">${esc(agent.role || 'Agent')}</div>
          </div>
          ${agentStatusPill(agent.status)}
        </div>
        <p class="desc">${esc(agent.description || 'No description yet. Configure this agent to give it a role.')}</p>
        <div class="agent-model">${ICONS.server} <span>${esc(agent.image || 'No sandbox image configured')}</span></div>
        ${detailed ? `
          <div class="kv-list" style="gap:6px">
            <div class="kv-row"><span class="k">Sandbox</span><span class="v mono">${esc(agent.sandboxId || 'not started')}</span></div>
            <div class="kv-row"><span class="k">Runtime</span><span class="v mono">${esc((agent.runtime && agent.runtime.length) ? agent.runtime.join(' ') : '/opt/a3s/agent/run')}</span></div>
            <div class="kv-row"><span class="k">Limits</span><span class="v mono">${esc(limits.cpu || 'default')} CPU · ${esc(limits.memory || 'default')} RAM</span></div>
            ${(Object.keys(agent.env || {}).length || (agent.files || []).length) ? `<div class="kv-row"><span class="k">Sandbox config</span><span class="v mono">${Object.keys(agent.env || {}).length} env · ${(agent.files || []).length} files</span></div>` : ''}
            <div class="kv-row"><span class="k">Last active</span><span class="v">${esc(timeAgo(agent.lastActiveAt))}</span></div>
          </div>` : ''}
        ${agent.lastError ? `<div class="form-error" style="margin-top:0">${esc(agent.lastError)}</div>` : ''}
        <div class="agent-card-footer">
          <button class="btn btn-outline btn-sm" data-action="agent-session" data-id="${escAttr(agent.id)}">${ICONS.message} New session</button>
          ${running
            ? `<button class="btn btn-outline btn-sm" data-action="agent-stop" data-id="${escAttr(agent.id)}" ${busyStart ? 'disabled' : ''}>${busyStart ? '<span class="spinner"></span>' : ICONS.stop} Stop</button>`
            : `<button class="btn btn-outline btn-sm" data-action="agent-start" data-id="${escAttr(agent.id)}" ${busyStart ? 'disabled' : ''}>${busyStart ? '<span class="spinner"></span>' : ICONS.play} Start</button>`}
          ${running ? `<button class="btn btn-outline btn-sm btn-icon" data-action="agent-shell" data-id="${escAttr(agent.id)}" title="Copy container shell command" aria-label="Copy container shell command">${ICONS.terminal}</button>` : ''}
          <span class="spacer"></span>
          <button class="btn btn-ghost btn-sm btn-icon" data-action="agent-edit" data-id="${escAttr(agent.id)}" title="Configure" aria-label="Configure">${ICONS.edit}</button>
          <button class="btn btn-danger-ghost btn-sm btn-icon" data-action="agent-delete" data-id="${escAttr(agent.id)}" title="Delete" aria-label="Delete">${ICONS.trash}</button>
        </div>
      </div>`;
  }

  function sessionRowHTML(session) {
    const agent = agentById(session.agentId);
    const agentName = session.agentName || agent?.name || 'Unknown';
    return `
      <tr class="clickable" data-action="open-session" data-id="${escAttr(session.id)}">
        <td class="session-title-cell">
          <div class="title">${esc(session.title || 'Untitled session')}</div>
          <div class="sub">${esc(session.id)}</div>
        </td>
        <td><span class="project-chip">${esc(projectNameForSession(session))}</span></td>
        <td><span class="agent-mini">${agent ? avatarHtml(agent) : `<span class="avatar avatar-0">${esc(initials(agentName))}</span>`}<span>${esc(agentName)}</span></span></td>
        <td>${sessionStatusPill(session.status)}</td>
        <td class="muted">${esc(timeAgo(session.updatedAt || session.lastActiveAt || session.createdAt))}</td>
        <td class="muted">${esc(session.messageCount || 0)}</td>
        <td class="muted">${session.usage?.totalTokens ? formatNumber(session.usage.totalTokens) : '—'}</td>
      </tr>`;
  }

  function recentSessionsHTML(sessions, limit = 5) {
    if (!sessions.length) {
      return `<div class="empty-state"><div class="icon">${ICONS.sessions}</div><h3>No sessions yet</h3><p>Start a session and it will show up here with its live transcript.</p>${state.agents.length ? `<button class="btn btn-primary btn-sm" data-action="new-session">${ICONS.plus} Start a session</button>` : ''}</div>`;
    }
    return `<div class="table-wrap"><table>
      <thead><tr><th>Session</th><th>Agent</th><th>Project</th><th>Status</th><th>Updated</th></tr></thead>
      <tbody>${sessions.slice(0, limit).map(s => {
        const agent = agentById(s.agentId);
        const agentName = s.agentName || agent?.name || 'Unknown';
        return `<tr class="clickable" data-action="open-session" data-id="${escAttr(s.id)}">
          <td class="session-title-cell"><div class="title">${esc(s.title || 'Untitled session')}</div><div class="sub">${esc(timeAgo(s.updatedAt || s.createdAt))}</div></td>
          <td><span class="agent-mini">${agent ? avatarHtml(agent) : `<span class="avatar avatar-0">${esc(initials(agentName))}</span>`}<span>${esc(agentName)}</span></span></td>
          <td><span class="project-chip">${esc(projectNameForSession(s))}</span></td>
          <td>${sessionStatusPill(s.status)}</td>
          <td class="muted">${esc(s.messageCount || 0)} msg</td>
        </tr>`;
      }).join('')}</tbody>
    </table></div>`;
  }

  function dashboardHTML() {
    const stats = computeStats();
    const recent = state.sessions.slice().sort((a, b) => new Date(b.updatedAt || b.createdAt) - new Date(a.updatedAt || a.createdAt));
    return `
      <div class="hero">
        <div class="hero-badges">
          <span class="chip violet">${ICONS.swarm} OpenSandbox runtime</span>
          <span class="chip success"><span class="dot success"></span>${stats.agentsRunning} agent${stats.agentsRunning === 1 ? '' : 's'} online</span>
          <span class="chip">${stats.projectsTotal} project${stats.projectsTotal === 1 ? '' : 's'}</span>
          <span class="chip">Agent config via API</span>
        </div>
        <h2>Projects, swarms, many sessions.</h2>
        <p>Group your agents into projects. Every agent lives in one project, runs in its own OpenSandbox container, and keeps independent persistent sessions with live thoughts, tool calls and token usage.</p>
        <div class="hero-actions">
          <button class="btn btn-primary" data-action="new-session" ${state.agents.length === 0 ? 'disabled' : ''}>${ICONS.message} Start a session</button>
          <button class="btn btn-outline" data-action="new-project">${ICONS.plus} New project</button>
          <button class="btn btn-ghost" data-action="new-agent">${ICONS.plus} Add an agent</button>
          <a class="btn btn-ghost" data-link href="/projects">View projects ${ICONS.arrowRight}</a>
        </div>
      </div>
      <div class="stats-grid">
        <div class="stat-card">
          <div class="stat-label">Agents online</div>
          <div class="stat-value">${stats.agentsRunning}<span style="font-size:16px;color:var(--soft-foreground);font-weight:500"> / ${stats.agentsTotal}</span></div>
          <div class="stat-sub"><span class="dot success"></span>${stats.agentsError ? `${stats.agentsError} need attention` : 'Sandboxes healthy'}</div>
        </div>
        <div class="stat-card">
          <div class="stat-label">Active sessions</div>
          <div class="stat-value">${stats.sessionsActive}</div>
          <div class="stat-sub"><span class="dot pending"></span>${stats.sessionsRunning} running · ${stats.sessionsQueued} queued</div>
        </div>
        <div class="stat-card">
          <div class="stat-label">Total sessions</div>
          <div class="stat-value">${stats.sessionsTotal}</div>
          <div class="stat-sub"><span class="dot ${stats.sessionsError ? 'danger' : ''}"></span>${stats.sessionsIdle} idle · ${stats.sessionsError} error</div>
        </div>
        <div class="stat-card">
          <div class="stat-label">Tokens used</div>
          <div class="stat-value">${formatNumber(stats.totalTokens)}</div>
          <div class="stat-sub"><span class="dot violet"></span>${esc(formatCost(stats.totalCost))} reported</div>
        </div>
      </div>
      <div class="dashboard-grid">
        <section>
          <div class="section-head">
            <div><h2>Projects</h2><p>Your swarm grouped by project and sandbox state.</p></div>
            <span class="spacer"></span>
            <a class="btn btn-ghost btn-sm" data-link href="/projects">Manage projects ${ICONS.arrowRight}</a>
          </div>
          ${state.projects.length ? `<div class="project-grid">${state.projects.map(p => projectCardHTML(p)).join('')}</div>` : `
            <div class="card"><div class="empty-state"><div class="icon">${ICONS.project}</div><h3>Create your first project</h3><p>A project groups a swarm of agents. Every agent belongs to one project and keeps its own sessions.</p><button class="btn btn-primary btn-sm" data-action="new-project">${ICONS.plus} New project</button></div></div>`}
        </section>
        <aside style="display:flex;flex-direction:column;gap:16px">
          <section class="card">
            <div class="card-header"><div><h2>Recent sessions</h2><div class="sub">Latest conversations across your projects</div></div><span class="spacer"></span><a class="btn btn-ghost btn-sm" data-link href="/sessions">All sessions</a></div>
            <div class="card-body" style="padding:10px 12px 12px">${recentSessionsHTML(recent, 6)}</div>
          </section>
          <section class="card">
            <div class="card-header"><div><h2>Runtime</h2><div class="sub">Managed by the orchestrator</div></div></div>
            <div class="card-body">
              <div class="kv-list">
                <div class="kv-row"><span class="k">Sandbox</span><span class="v mono">OpenSandbox Docker</span></div>
                <div class="kv-row"><span class="k">Projects</span><span class="v">${stats.projectsTotal} configured</span></div>
                <div class="kv-row"><span class="k">Agent config</span><span class="v">Supplied per API request</span></div>
                <div class="kv-row"><span class="k">Parallel cap</span><span class="v">${esc(state.maxParallel || 4)} runs</span></div>
              </div>
            </div>
          </section>
        </aside>
      </div>`;
  }

  function projectsHTML() {
    return `
      <div class="section-head">
        <div><h2>Projects</h2><p>${state.projects.length} project${state.projects.length === 1 ? '' : 's'} grouping ${state.agents.length} agent${state.agents.length === 1 ? '' : 's'}. Each agent belongs to exactly one project.</p></div>
        <span class="spacer"></span>
        <button class="btn btn-primary" data-action="new-project">${ICONS.plus} New project</button>
      </div>
      ${state.projects.length ? `<div class="project-grid">${state.projects.map(p => projectCardHTML(p)).join('')}</div>` : `
        <div class="card"><div class="empty-state"><div class="icon">${ICONS.project}</div><h3>No projects yet</h3><p>Create a project to group agents into a swarm. Every agent belongs to one project.</p><button class="btn btn-primary btn-sm" data-action="new-project">${ICONS.plus} New project</button></div></div>`}`;
  }

  function projectDetailHTML() {
    const project = projectById(state.route.id);
    if (!project) {
      return `<div class="card"><div class="empty-state"><div class="icon">${ICONS.project}</div><h3>Project not found</h3><p>It may have been deleted or the link is outdated.</p><a class="btn btn-outline btn-sm" data-link href="/projects">${ICONS.chevronLeft} All projects</a></div></div>`;
    }
    const agents = projectAgents(project.id);
    const sessions = projectSessions(project.id);
    const running = agents.filter(a => a.status === 'running').length;
    const active = sessions.filter(s => s.status === 'running' || s.status === 'queued').length;
    const tokens = sessions.reduce((sum, s) => sum + Number(s.usage?.totalTokens || 0), 0);
    const sortedSessions = sessions.slice().sort((a, b) => new Date(b.updatedAt || b.createdAt) - new Date(a.updatedAt || a.createdAt));
    return `
      <div style="margin-bottom:12px"><a class="btn btn-ghost btn-sm" data-link href="/projects" style="padding-left:0">${ICONS.chevronLeft} All projects</a></div>
      <div class="project-detail-head">
        <div class="project-detail-title">
          <span class="project-icon project-icon-lg">${ICONS.project}</span>
          <div>
            <h2>${esc(project.name)}</h2>
            <p>${esc(project.description || 'No description yet.')}</p>
          </div>
        </div>
        <div class="actions">
          <button class="btn btn-outline btn-sm" data-action="new-agent" data-project-id="${escAttr(project.id)}">${ICONS.plus} Add agent</button>
          <button class="btn btn-outline btn-sm" data-action="project-edit" data-id="${escAttr(project.id)}">${ICONS.edit} Edit</button>
          <button class="btn btn-danger-ghost btn-sm" data-action="project-delete" data-id="${escAttr(project.id)}">${ICONS.trash} Delete</button>
        </div>
      </div>
      <div class="stats-grid">
        <div class="stat-card">
          <div class="stat-label">Agents online</div>
          <div class="stat-value">${running}<span style="font-size:16px;color:var(--soft-foreground);font-weight:500"> / ${agents.length}</span></div>
          <div class="stat-sub"><span class="dot success"></span>Project swarm</div>
        </div>
        <div class="stat-card">
          <div class="stat-label">Active sessions</div>
          <div class="stat-value">${active}</div>
          <div class="stat-sub"><span class="dot pending"></span>${sessions.filter(s => s.status === 'running').length} running · ${sessions.filter(s => s.status === 'queued').length} queued</div>
        </div>
        <div class="stat-card">
          <div class="stat-label">Total sessions</div>
          <div class="stat-value">${sessions.length}</div>
          <div class="stat-sub"><span class="dot"></span>Across all project agents</div>
        </div>
        <div class="stat-card">
          <div class="stat-label">Tokens used</div>
          <div class="stat-value">${formatNumber(tokens)}</div>
          <div class="stat-sub"><span class="dot violet"></span>${esc(formatCost(sessions.reduce((sum, s) => sum + Number(s.usage?.cost || 0), 0)))} reported</div>
        </div>
      </div>
      <section class="project-section">
        <div class="section-head">
          <div><h2>Swarm</h2><p>${agents.length} agent${agents.length === 1 ? '' : 's'} in this project. Each runs its runtime in its own sandbox with independent sessions.</p></div>
          <span class="spacer"></span>
          <button class="btn btn-primary btn-sm" data-action="new-agent" data-project-id="${escAttr(project.id)}">${ICONS.plus} Add agent</button>
        </div>
        ${agents.length ? `<div class="agent-grid">${agents.map(a => agentCardHTML(a, true)).join('')}</div>` : `
          <div class="card"><div class="empty-state"><div class="icon">${ICONS.swarm}</div><h3>No agents in this project</h3><p>Add an agent to this project to start a swarm.</p><button class="btn btn-primary btn-sm" data-action="new-agent" data-project-id="${escAttr(project.id)}">${ICONS.plus} Add agent</button></div></div>`}
      </section>
      <section class="project-section">
        <div class="section-head">
          <div><h2>Project sessions</h2><p>Persistent sessions owned by this project's agents.</p></div>
          <span class="spacer"></span>
          <button class="btn btn-outline btn-sm" data-action="new-session" data-project-id="${escAttr(project.id)}" ${agents.length === 0 ? 'disabled' : ''}>${ICONS.plus} New session</button>
        </div>
        <div class="card">
          ${sortedSessions.length ? `<div class="table-wrap"><table>
            <thead><tr><th>Session</th><th>Project</th><th>Agent</th><th>Status</th><th>Updated</th><th>Messages</th><th>Tokens</th></tr></thead>
            <tbody>${sortedSessions.map(sessionRowHTML).join('')}</tbody>
          </table></div>` : `<div class="empty-state"><div class="icon">${ICONS.sessions}</div><h3>No sessions in this project yet</h3><p>Start a session with one of the project's agents.</p>${agents.length ? `<button class="btn btn-primary btn-sm" data-action="new-session">${ICONS.plus} Start a session</button>` : ''}</div>`}
        </div>
      </section>`;
  }

  function sessionsHTML() {
    const filters = [
      ['all', 'All'], ['running', 'Running'], ['queued', 'Queued'], ['idle', 'Idle'], ['error', 'Error'],
    ];
    const projectScoped = state.projectFilter === 'all'
      ? state.sessions
      : state.sessions.filter(s => (agentById(s.agentId)?.projectId || '') === state.projectFilter);
    const counts = {};
    for (const s of projectScoped) counts[s.status] = (counts[s.status] || 0) + 1;
    const filtered = state.sessionFilter === 'all' ? projectScoped : projectScoped.filter(s => s.status === state.sessionFilter);
    const sorted = filtered.slice().sort((a, b) => new Date(b.updatedAt || b.createdAt) - new Date(a.updatedAt || a.createdAt));
    const projectFilters = state.projects.length ? `
      <div class="filter-row project-filter-row">
        <span class="filter-label">Project</span>
        <button class="filter-btn ${state.projectFilter === 'all' ? 'active' : ''}" data-action="filter-project" data-filter="all">All projects <span class="count">${state.sessions.length}</span></button>
        ${state.projects.map(p => {
          const count = state.sessions.filter(s => (agentById(s.agentId)?.projectId || '') === p.id).length;
          return `<button class="filter-btn ${state.projectFilter === p.id ? 'active' : ''}" data-action="filter-project" data-filter="${escAttr(p.id)}">${esc(p.name)} <span class="count">${count}</span></button>`;
        }).join('')}
      </div>` : '';
    return `
      <div class="section-head">
        <div><h2>Sessions</h2><p>Persistent conversations with agents across your projects. Each session keeps its own transcript, context and usage.</p></div>
        <span class="spacer"></span>
        <button class="btn btn-primary" data-action="new-session" ${state.agents.length === 0 ? 'disabled' : ''}>${ICONS.plus} New session</button>
      </div>
      ${projectFilters}
      <div class="filter-row status-filter-row">
        ${filters.map(([key, label]) => `<button class="filter-btn ${state.sessionFilter === key ? 'active' : ''}" data-action="filter-sessions" data-filter="${key}">${label}${key !== 'all' ? ` <span class="count">${counts[key] || 0}</span>` : ` <span class="count">${projectScoped.length}</span>`}</button>`).join('')}
      </div>
      <div class="card">
        ${sorted.length ? `<div class="table-wrap"><table>
          <thead><tr><th>Session</th><th>Project</th><th>Agent</th><th>Status</th><th>Updated</th><th>Messages</th><th>Tokens</th></tr></thead>
          <tbody>${sorted.map(sessionRowHTML).join('')}</tbody>
        </table></div>` : `<div class="empty-state"><div class="icon">${ICONS.sessions}</div><h3>${state.sessions.length ? 'No sessions in this view' : 'No sessions yet'}</h3><p>${state.sessions.length ? 'Try another filter or open a new session.' : 'Pick an agent, start a session, and watch the conversation unfold.'}</p>${state.agents.length ? `<button class="btn btn-primary btn-sm" data-action="new-session">${ICONS.plus} Start a session</button>` : ''}</div>`}
      </div>`;
  }

  function timelineItems(events) {
    const items = [];
    const toolMap = new Map();
    for (const ev of events || []) {
      if (ev.type === 'tool_start') {
        const item = { type: 'tool', toolName: ev.toolName || 'tool', toolId: ev.toolCallId || '', args: ev.args, result: undefined, isError: false, durationMs: undefined, messageId: ev.messageId };
        items.push(item);
        if (ev.toolCallId) toolMap.set(ev.toolCallId, item);
      } else if (ev.type === 'tool_result') {
        const item = ev.toolCallId ? toolMap.get(ev.toolCallId) : null;
        if (item) {
          item.result = ev.result || '';
          item.isError = !!ev.isError;
          item.durationMs = ev.durationMs;
        } else {
          items.push({ type: 'tool', toolName: ev.toolName || 'tool', toolId: ev.toolCallId || '', args: undefined, result: ev.result || '', isError: !!ev.isError, durationMs: ev.durationMs, messageId: ev.messageId });
        }
      } else {
        items.push(ev);
      }
    }
    return items;
  }

  function prettyArgs(args) {
    if (args === undefined || args === null) return '';
    if (typeof args === 'string') return args;
    try { return JSON.stringify(args, null, 2); } catch (_) { return String(args); }
  }

  function renderToolCard(item) {
    const failed = !!item.isError;
    const dur = item.durationMs !== undefined && item.durationMs !== null ? `${item.durationMs}ms` : '';
    return `
      <div class="tool-card ${failed ? 'error' : ''}">
        <div class="tool-card-head">
          <span class="tool-icon">${ICONS.tool}</span>
          <span class="tool-name">${esc(item.toolName || 'tool')}</span>
          ${failed ? '<span class="chip" style="color:#fca5a5;border-color:rgba(239,68,68,.3)">error</span>' : ''}
          <span class="duration">${esc(dur)}</span>
        </div>
        <div class="tool-card-body">
          ${item.args !== undefined && item.args !== null ? `<div><div class="tool-section-label">Input</div><pre class="tool-code">${esc(prettyArgs(item.args))}</pre></div>` : ''}
          ${item.result !== undefined && item.result !== null && item.result !== '' ? `<div><div class="tool-section-label">${failed ? 'Error' : 'Output'}</div><pre class="tool-code">${esc(item.result)}</pre></div>` : ''}
        </div>
      </div>`;
  }

  function renderTimeline(session, agent) {
    const items = timelineItems(session.events || []);
    const parts = [];
    const agentLabel = agent?.name || session.agentName || 'Agent';
    for (const item of items) {
      if (item.type === 'user') {
        parts.push(`
          <div class="prompt-bubble">
            <div class="bubble-label">${ICONS.message} You · ${esc(formatDate(item.timestamp))}</div>
            <div class="bubble-text">${esc(item.text || '')}</div>
          </div>`);
      } else if (item.type === 'tool') {
        parts.push(renderToolCard(item));
      } else if (item.type === 'assistant') {
        parts.push(`
          <div class="assistant-bubble">
            <div class="bubble-label">${avatarHtml(agent || { name: agentLabel, id: session.agentId })} ${esc(agentLabel)}</div>
            <div class="bubble-text markdown">${mdToHtml(item.text || '')}</div>
          </div>`);
      } else if (item.type === 'thinking') {
        if (!item.text) continue;
        parts.push(`
          <details class="thinking-block">
            <summary>${ICONS.brain} Thinking</summary>
            <div class="bubble-text">${esc(item.text)}</div>
          </details>`);
      } else if (item.type === 'status') {
        parts.push(`<div class="status-line">${esc(item.text)}</div>`);
      } else if (item.type === 'log') {
        parts.push(`<div class="log-line">${esc(item.text)}</div>`);
      } else if (item.type === 'error') {
        parts.push(`<div class="error-card">${esc(item.text || 'Agent error')}</div>`);
      } else if (item.type === 'complete') {
        parts.push(`<div class="status-line">${ICONS.check} ${esc(item.text || 'Turn completed')}</div>`);
      }
    }
    const live = state.live[session.id] || {};
    if (session.status === 'running') {
      if (live.text) {
        parts.push(`
          <div class="assistant-bubble">
            <div class="bubble-label">${avatarHtml(agent || { name: agentLabel, id: session.agentId })} ${esc(agentLabel)}</div>
            <div class="bubble-text markdown">${mdToHtml(live.text)}<span class="live-cursor"></span></div>
          </div>`);
      } else if (live.thinking) {
        parts.push(`
          <details class="thinking-block" open>
            <summary>${ICONS.brain} Thinking…</summary>
            <div class="bubble-text">${esc(live.thinking)}</div>
          </details>`);
      } else if (!items.some(i => i.type === 'tool' && i.result === undefined)) {
        parts.push(`<div class="status-line"><span class="spinner"></span> Agent is working…</div>`);
      }
    } else if (session.status === 'queued') {
      parts.push(`<div class="status-line"><span class="spinner"></span> Waiting for an agent to pick up this message…</div>`);
    }
    return parts.join('');
  }

  function sessionDetailHTML() {
    if (state.sessionLoading) {
      return `<div class="card"><div class="empty-state"><span class="spinner"></span><h3 style="margin-top:10px">Loading session…</h3></div></div>`;
    }
    if (state.sessionError) {
      return `<div class="card"><div class="empty-state"><div class="icon">${ICONS.alert}</div><h3>Could not load session</h3><p>${esc(state.sessionError)}</p><a class="btn btn-outline btn-sm" data-link href="/sessions">${ICONS.chevronLeft} Back to sessions</a></div></div>`;
    }
    const session = state.activeSession;
    if (!session) {
      return `<div class="card"><div class="empty-state"><div class="icon">${ICONS.sessions}</div><h3>Session not found</h3><p>It may have been deleted.</p><a class="btn btn-outline btn-sm" data-link href="/sessions">${ICONS.chevronLeft} Back to sessions</a></div></div>`;
    }
    const agent = agentById(session.agentId);
    const active = session.status === 'running' || session.status === 'queued';
    const usage = session.usage || {};
    const s = statusMeta(session.status);
    const messageCount = (session.messages || []).length;
    return `
      <div style="margin-bottom:12px"><a class="btn btn-ghost btn-sm" data-link href="/sessions" style="padding-left:0">${ICONS.chevronLeft} All sessions</a></div>
      <div class="session-detail-head">
        <div>
          <h2>${esc(session.title || 'Untitled session')}</h2>
          <div class="meta">
            ${sessionStatusPill(session.status)}
            <span class="agent-mini">${agent ? avatarHtml(agent) : `<span class="avatar avatar-0">${esc(initials(session.agentName || 'Agent'))}</span>`}<span>${esc(agent?.name || session.agentName || 'Unknown agent')}</span></span>
            <span class="project-chip">${esc(projectNameForSession(session))}</span>
            <span>${esc(formatDate(session.createdAt))}</span>
            <span>${esc(timeAgo(session.updatedAt || session.lastActiveAt))}</span>
          </div>
        </div>
        <div class="actions">
          ${active ? `<button class="btn btn-outline btn-sm" data-action="session-cancel" data-id="${escAttr(session.id)}">${ICONS.stop} Cancel</button>` : ''}
          <button class="btn btn-danger-ghost btn-sm" data-action="session-delete" data-id="${escAttr(session.id)}">${ICONS.trash} Delete</button>
        </div>
      </div>
      <div class="session-layout">
        <div class="session-conversation">
          <section class="card transcript" id="transcript">
            ${renderTimeline(session, agent)}
          </section>
          <form id="composer-form" class="card composer" data-session-id="${escAttr(session.id)}">
            <textarea class="textarea" name="message" rows="3" placeholder="Message ${escAttr(agent?.name || session.agentName || 'agent')}…" required></textarea>
            <div class="composer-actions">
              <span class="hint">${active ? 'Send queues a follow-up; Steer interrupts the current turn.' : 'Messages stay in this session and keep its conversation context.'}</span>
              <span class="spacer"></span>
              ${active ? `<button type="submit" class="btn btn-outline btn-sm" data-mode="steer">${ICONS.stop} Steer</button>` : ''}
              <button type="submit" class="btn btn-primary btn-sm" data-mode="auto">${ICONS.send} Send</button>
            </div>
          </form>
        </div>
        <aside class="session-side">
          <section class="card">
            <div class="card-header"><div><h2>Session details</h2><div class="sub">${esc(session.id)}</div></div></div>
            <div class="card-body">
              <div class="kv-list">
                <div class="kv-row"><span class="k">Project</span><span class="v">${esc(projectNameForSession(session))}</span></div>
                <div class="kv-row"><span class="k">Agent</span><span class="v">${esc(agent?.name || session.agentName || '—')}</span></div>
                <div class="kv-row"><span class="k">Role</span><span class="v">${esc(agent?.role || '—')}</span></div>
                <div class="kv-row"><span class="k">Status</span><span class="v">${esc(s.label)}</span></div>
                <div class="kv-row"><span class="k">Messages</span><span class="v">${esc(messageCount)}</span></div>
                <div class="kv-row"><span class="k">Sandbox</span><span class="v mono">${esc(session.sandboxId || '—')}</span></div>
                <div class="kv-row"><span class="k">Created</span><span class="v">${esc(formatDate(session.createdAt))}</span></div>
                <div class="kv-row"><span class="k">Updated</span><span class="v">${esc(formatDate(session.updatedAt))}</span></div>
              </div>
            </div>
          </section>
          <section class="card">
            <div class="card-header"><div><h2>Usage</h2><div class="sub">Reported by the agent runtime</div></div></div>
            <div class="card-body">
              <div class="kv-list">
                <div class="kv-row"><span class="k">Input</span><span class="v mono">${formatNumber(usage.input || 0)}</span></div>
                <div class="kv-row"><span class="k">Output</span><span class="v mono">${formatNumber(usage.output || 0)}</span></div>
                <div class="kv-row"><span class="k">Cache</span><span class="v mono">${formatNumber((usage.cacheRead || 0) + (usage.cacheWrite || 0))}</span></div>
                <div class="kv-row"><span class="k">Total</span><span class="v mono">${formatNumber(usage.totalTokens || 0)} tokens</span></div>
                <div class="kv-row"><span class="k">Cost</span><span class="v mono">${esc(formatCost(usage.cost || 0))}</span></div>
              </div>
            </div>
          </section>
          ${session.lastError ? `<div class="form-error" style="margin-top:0">${esc(session.lastError)}</div>` : ''}
        </aside>
      </div>`;
  }

  function settingsHTML() {
    const origin = location.origin;
    const curlSnippet = `# Create a project (agents belong to exactly one project)
curl -X POST '${origin}/api/v1/projects' \\
  -H 'X-API-Key: $ORCHESTRATOR_API_KEY' \\
  -H 'Content-Type: application/json' \\
  -d '{"name":"a3s core","description":"Core agent swarm"}'

# Create an agent in that project — sandbox, runtime, env and files are passed in the request
curl -X POST '${origin}/api/v1/agents' \\
  -H 'X-API-Key: $ORCHESTRATOR_API_KEY' \\
  -H 'Content-Type: application/json' \\
  -d '{
    "projectId":"<project-id>",
    "name":"Adam","role":"Builder",
    "image":"ghcr.io/cainiaocome/a3s-agent/adam:latest",
    "env":{"CORALBRICKS_API_KEY":"'"$PROVIDER_API_KEY"'","EDITOR":"nano"},
    "files":[
      {"path":"/root/.pi/agent/settings.json","content":"{\\"defaultProvider\\":\\"coralbricks\\",\\"defaultModel\\":\\"deepseek-v4.1-flash-fast\\",\\"defaultThinkingLevel\\":\\"high\\"}","mode":"0600"}
    ],
    "resourceLimits":{"cpu":"1","memory":"1Gi"}
  }'

# Start a session with an optional opening message
curl -X POST '${origin}/api/v1/sessions' \\
  -H 'X-API-Key: $ORCHESTRATOR_API_KEY' \\
  -H 'Content-Type: application/json' \\
  -d '{"agentId":"<agent-id>","title":"Build notes","message":"Create hello.py and run it."}'

# Send another message in the same session (mode=auto/queue/steer/follow_up)
curl -X POST '${origin}/api/v1/sessions/<session-id>/messages' \\
  -H 'X-API-Key: $ORCHESTRATOR_API_KEY' \\
  -H 'Content-Type: application/json' \\
  -d '{"message":"Now summarize what you changed.","mode":"auto"}'

# Execute a one-shot command or get a container shell command
curl -X POST '${origin}/api/v1/agents/<agent-id>/exec' \\
  -H 'X-API-Key: $ORCHESTRATOR_API_KEY' \\
  -H 'Content-Type: application/json' \\
  -d '{"command":"ls -la /workspace"}'

curl '${origin}/api/v1/agents/<agent-id>/shell' \\
  -H 'X-API-Key: $ORCHESTRATOR_API_KEY'

# Watch live session events (SSE)
curl -N '${origin}/api/v1/events?api_key=$ORCHESTRATOR_API_KEY'`;
    return `
      <div class="settings-grid">
        <section class="card">
          <div class="card-header"><div><h2>Connection</h2><div class="sub">How this control plane reaches OpenSandbox</div></div></div>
          <div class="card-body"><div class="kv-list">
            <div class="kv-row"><span class="k">API origin</span><span class="v mono">${esc(origin)}</span></div>
            <div class="kv-row"><span class="k">Sandbox API</span><span class="v mono">opensandbox-server:8080</span></div>
            <div class="kv-row"><span class="k">Projects</span><span class="v">${state.projects.length} configured</span></div>
            <div class="kv-row"><span class="k">Agent config</span><span class="v">Supplied per API request</span></div>
            <div class="kv-row"><span class="k">Parallel cap</span><span class="v">${esc(state.maxParallel || 4)} runs</span></div>
            <div class="kv-row"><span class="k">Orchestrator</span><span class="v mono">v${esc(state.version)}</span></div>
          </div></div>
        </section>
        <section class="card">
          <div class="card-header"><div><h2>Appearance</h2><div class="sub">Cockpit theme</div></div></div>
          <div class="card-body">
            <div class="toggle-row">
              <div class="text"><strong>Light theme</strong><span>Switch between the dark cockpit and a bright workspace.</span></div>
              <button class="switch ${state.theme === 'light' ? 'on' : ''}" data-action="theme-toggle" aria-label="Toggle theme"></button>
            </div>
            <div class="toggle-row" style="border-top:1px solid var(--border);margin-top:8px;padding-top:13px">
              <div class="text"><strong>Browser session</strong><span>API key is stored in localStorage for this browser only.</span></div>
              <button class="btn btn-outline btn-sm" data-action="logout">${ICONS.logout} Lock</button>
            </div>
          </div>
        </section>
        <section class="card" style="grid-column:1/-1">
          <div class="card-header"><div><h2>HTTP API</h2><div class="sub">Everything the cockpit does is available over the authenticated API.</div></div></div>
          <div class="card-body">
            <pre class="code-snippet">${esc(curlSnippet)}</pre>
          </div>
        </section>
        <section class="card" style="grid-column:1/-1">
          <div class="card-header"><div><h2>Security model</h2><div class="sub">Keys and sandbox configuration</div></div></div>
          <div class="card-body muted" style="font-size:12px;line-height:1.65">
            The orchestrator never exposes the OpenSandbox socket. It talks to the sandbox lifecycle server with <span class="mono">OPEN_SANDBOX_API_KEY</span>. Agent env vars and files are injected into the agent sandbox; sensitive env values (such as <span class="mono">*_API_KEY</span> or <span class="mono">*_TOKEN</span>) are masked as <span class="mono">********</span> in API responses. Files are returned verbatim, so keep credentials in env vars rather than files.
          </div>
        </section>
      </div>`;
  }

  function render() {
    applyTheme();
    if (!state.authed) { renderLogin(); return; }
    const pageHtml = state.route.name === 'projects' ? projectsHTML()
      : state.route.name === 'project' ? projectDetailHTML()
      : state.route.name === 'sessions' ? sessionsHTML()
      : state.route.name === 'session' ? sessionDetailHTML()
      : state.route.name === 'settings' ? settingsHTML()
      : dashboardHTML();
    root.innerHTML = `
      <div class="app-shell">
        ${sidebarHTML()}
        <div class="main-column">
          ${topbarHTML()}
          <div class="main-scroll"><div class="page">${pageHtml}</div></div>
        </div>
      </div>`;
    if (state.route.name === 'session' && state.stickBottom) {
      const transcript = document.getElementById('transcript');
      if (transcript) transcript.scrollTop = transcript.scrollHeight;
      state.stickBottom = false;
    }
  }

  function scheduleRender(stickBottom = false) {
    if (stickBottom) state.stickBottom = true;
    if (state.renderPending) return;
    state.renderPending = true;
    requestAnimationFrame(() => {
      state.renderPending = false;
      render();
    });
  }

  async function loadAll() {
    const [overview, sessionsRes] = await Promise.all([
      api('/api/v1/overview'),
      api('/api/v1/sessions'),
    ]);
    state.version = overview.version || '0.3.0';
    state.projects = overview.projects || [];
    state.agents = overview.agents || [];
    state.sessions = sessionsRes.items || [];
    state.maxParallel = overview.maxParallel || 4;
    if (state.projectFilter !== 'all' && !state.projects.some(p => p.id === state.projectFilter)) state.projectFilter = 'all';
    state.authed = true;
    state.authError = '';
  }

  async function loadSessionDetail(id, silent = false) {
    state.activeSessionId = id;
    if (!silent) {
      state.sessionLoading = true;
      state.sessionError = '';
      state.activeSession = null;
      scheduleRender();
    }
    try {
      const session = await api('/api/v1/sessions/' + encodeURIComponent(id));
      if (state.activeSessionId !== id) return;
      state.activeSession = session;
      state.sessionLoading = false;
      state.sessionError = '';
      if (!state.live[id]) state.live[id] = { text: '', thinking: '' };
      scheduleRender(true);
    } catch (err) {
      if (state.activeSessionId !== id) return;
      if (err.status === 401) { handleAuthLost(); return; }
      state.sessionLoading = false;
      state.sessionError = err.message;
      state.activeSession = null;
      scheduleRender();
    }
  }

  function onRouteChange(silent = false) {
    state.route = parseRoute();
    if (state.route.name === 'session') {
      if (state.activeSessionId !== state.route.id || !state.activeSession) {
        loadSessionDetail(state.route.id);
      } else {
        scheduleRender();
      }
    } else {
      state.activeSessionId = null;
      state.activeSession = null;
      if (!silent) scheduleRender();
    }
  }

  function navigate(path) {
    if (location.pathname === path) { onRouteChange(); return; }
    history.pushState({}, '', path);
    onRouteChange();
  }

  function handleAuthLost() {
    state.authed = false;
    state.authError = 'Session expired. Enter your API key again.';
    if (state.sse) { state.sse.close(); state.sse = null; }
    render();
  }

  function connectSSE() {
    if (state.sse) { state.sse.close(); state.sse = null; }
    if (!state.authed) return;
    const url = '/api/v1/events' + (state.key ? '?api_key=' + encodeURIComponent(state.key) : '');
    const es = new EventSource(url);
    state.sse = es;
    es.onmessage = (evt) => {
      let msg;
      try { msg = JSON.parse(evt.data); } catch (_) { return; }
      handleSSEMessage(msg);
    };
    es.onerror = () => {
      // EventSource reconnects automatically. If auth was rotated, the next request gets 401 and
      // the user can re-enter the key from Settings.
    };
  }

  function upsertProject(project) {
    const idx = state.projects.findIndex(p => p.id === project.id);
    if (idx >= 0) state.projects[idx] = project;
    else state.projects.push(project);
  }

  function upsertAgent(agent) {
    const idx = state.agents.findIndex(a => a.id === agent.id);
    if (idx >= 0) state.agents[idx] = agent;
    else state.agents.push(agent);
  }

  function upsertSessionSummary(session) {
    const idx = state.sessions.findIndex(s => s.id === session.id);
    if (idx >= 0) state.sessions[idx] = { ...state.sessions[idx], ...session };
    else state.sessions.unshift(session);
  }

  function handleSSEMessage(msg) {
    if (!msg || !msg.type) return;
    const payload = msg.data;
    if (msg.type === 'project.updated') {
      upsertProject(payload);
      scheduleRender();
      return;
    }
    if (msg.type === 'project.deleted') {
      state.projects = state.projects.filter(p => p.id !== payload.projectId);
      if (state.projectFilter === payload.projectId) state.projectFilter = 'all';
      if (state.route.name === 'project' && state.route.id === payload.projectId) {
        navigate('/projects');
      } else {
        scheduleRender();
      }
      return;
    }
    if (msg.type === 'agent.updated') {
      upsertAgent(payload);
      scheduleRender();
      return;
    }
    if (msg.type === 'agent.deleted') {
      state.agents = state.agents.filter(a => a.id !== payload.agentId);
      scheduleRender();
      return;
    }
    if (msg.type === 'session.updated') {
      const previous = sessionById(payload.id);
      upsertSessionSummary(payload);
      if (state.activeSessionId === payload.id && state.activeSession) {
        const prevStatus = state.activeSession.status;
        state.activeSession = {
          ...state.activeSession,
          title: payload.title !== undefined ? payload.title : state.activeSession.title,
          agentName: payload.agentName || state.activeSession.agentName,
          status: payload.status,
          updatedAt: payload.updatedAt || state.activeSession.updatedAt,
          lastActiveAt: payload.lastActiveAt || state.activeSession.lastActiveAt,
          lastError: payload.lastError || '',
          usage: payload.usage || state.activeSession.usage,
          messageCount: payload.messageCount,
        };
        if (prevStatus !== payload.status || (previous && previous.status !== payload.status)) {
          if (payload.status !== 'running') {
            const live = state.live[payload.id];
            if (live) { live.text = ''; live.thinking = ''; }
            loadSessionDetail(payload.id, true);
          }
        }
      } else if (state.route.name === 'session' && state.route.id === payload.id && !state.activeSession) {
        loadSessionDetail(payload.id, true);
      }
      scheduleRender(state.route.name === 'session' && state.route.id === payload.id);
      return;
    }
    if (msg.type === 'session.event') {
      const sessionId = payload.sessionId;
      const event = payload.event;
      if (state.activeSessionId === sessionId && state.activeSession) {
        if (!state.activeSession.events) state.activeSession.events = [];
        if (!state.activeSession.events.some(e => e.seq === event.seq)) {
          state.activeSession.events.push(event);
        }
        const live = state.live[sessionId];
        if (live && event.type === 'assistant') {
          live.text = '';
          live.thinking = '';
        }
        scheduleRender(true);
      }
      const summary = sessionById(sessionId);
      if (summary) summary.eventCount = (summary.eventCount || 0) + 1;
      return;
    }
    if (msg.type === 'session.delta') {
      const { sessionId, kind, text } = payload || {};
      if (!sessionId || state.activeSessionId !== sessionId) return;
      if (!state.live[sessionId]) state.live[sessionId] = { text: '', thinking: '' };
      if (kind === 'thinking') state.live[sessionId].thinking += text || '';
      else state.live[sessionId].text += text || '';
      scheduleRender(true);
      return;
    }
    if (msg.type === 'session.deleted') {
      state.sessions = state.sessions.filter(s => s.id !== payload.sessionId);
      if (state.activeSessionId === payload.sessionId) {
        state.activeSessionId = null;
        state.activeSession = null;
      }
      if (state.route.name === 'session' && state.route.id === payload.sessionId) {
        navigate('/sessions');
      } else {
        scheduleRender();
      }
    }
  }

  async function boot() {
    applyTheme();
    if (!state.key) {
      state.authed = false;
      render();
      return;
    }
    try {
      await loadAll();
      state.authed = true;
      state.authError = '';
      connectSSE();
      if (state.route.name === 'session') {
        loadSessionDetail(state.route.id);
      } else {
        render();
      }
    } catch (err) {
      if (err.status === 401) {
        state.authed = false;
        state.authError = 'That API key was not accepted. Check ORCHESTRATOR_API_KEY in env/dev.env.';
        render();
      } else {
        state.authed = false;
        state.authError = err.message;
        render();
      }
    }
  }

  function handleLoginSubmit(form) {
    const fd = new FormData(form);
    const key = String(fd.get('apiKey') || '').trim();
    if (!key) return;
    state.key = key;
    state.authError = '';
    api('/api/v1/overview').then(() => loadAll()).then(() => {
      localStorage.setItem('a3s-api-key', key);
      connectSSE();
      if (state.route.name === 'session') loadSessionDetail(state.route.id);
      else render();
    }).catch((err) => {
      state.key = localStorage.getItem('a3s-api-key') || '';
      state.authError = err.message;
      renderLogin();
    });
  }

  async function handleSessionSubmit(form) {
    const fd = new FormData(form);
    const draft = {
      agentId: String(fd.get('agentId') || ''),
      title: String(fd.get('title') || ''),
      message: String(fd.get('message') || ''),
    };
    const payload = {
      agentId: draft.agentId,
      title: draft.title.trim(),
      message: draft.message.trim(),
    };
    if (!payload.agentId) { state.modal = { ...state.modal, draft, error: 'Choose an agent first.' }; renderModal(); return; }
    state.modal = { ...state.modal, draft, busy: true, error: '' };
    renderModal();
    try {
      const session = await api('/api/v1/sessions', { method: 'POST', body: payload });
      closeModal();
      upsertSessionSummary(sessionSummary(session));
      toast(session.messages?.length ? 'Session started' : 'Session created', 'success');
      navigate('/sessions/' + encodeURIComponent(session.id));
    } catch (err) {
      if (err.status === 401) { handleAuthLost(); return; }
      state.modal = { ...state.modal, draft, busy: false, error: err.message };
      renderModal();
    }
  }

  async function handleAgentSubmit(form) {
    const fd = new FormData(form);
    const editing = state.modal?.agentId;
    const draft = {
      projectId: String(fd.get('projectId') || ''),
      name: String(fd.get('name') || ''),
      role: String(fd.get('role') || ''),
      description: String(fd.get('description') || ''),
      systemPrompt: String(fd.get('systemPrompt') || ''),
      image: String(fd.get('image') || ''),
      env: String(fd.get('env') || ''),
      files: String(fd.get('files') || ''),
      cpu: String(fd.get('cpu') || ''),
      memory: String(fd.get('memory') || ''),
    };
    const payload = {
      projectId: draft.projectId.trim(),
      name: draft.name.trim(),
      role: draft.role.trim(),
      description: draft.description.trim(),
      systemPrompt: draft.systemPrompt.trim(),
      image: draft.image.trim(),
      env: {},
      files: [],
      resourceLimits: {},
    };
    try {
      for (const line of draft.env.split(/\r?\n/)) {
        const trimmed = line.trim();
        if (!trimmed || trimmed.startsWith('#')) continue;
        const idx = trimmed.indexOf('=');
        if (idx < 1) throw new Error('Environment lines must use KEY=VALUE.');
        payload.env[trimmed.slice(0, idx).trim()] = trimmed.slice(idx + 1);
      }
      const filesRaw = draft.files.trim();
      if (filesRaw) {
        const parsed = JSON.parse(filesRaw);
        if (!Array.isArray(parsed)) throw new Error('Sandbox files must be a JSON array.');
        payload.files = parsed;
      }
    } catch (err) {
      state.modal = { ...state.modal, draft, error: err.message || 'Invalid sandbox env/files JSON.' };
      renderModal();
      return;
    }
    const cpu = draft.cpu.trim();
    const memory = draft.memory.trim();
    if (cpu) payload.resourceLimits.cpu = cpu;
    if (memory) payload.resourceLimits.memory = memory;
    if (!payload.projectId) { state.modal = { ...state.modal, draft, error: 'Choose a project first. Create one if there are no projects yet.' }; renderModal(); return; }
    if (!payload.name) { state.modal = { ...state.modal, draft, error: 'Name is required.' }; renderModal(); return; }
    if (!payload.image) { state.modal = { ...state.modal, draft, error: 'Sandbox image is required.' }; renderModal(); return; }
    state.modal = { ...state.modal, draft, busy: true, error: '' };
    renderModal();
    try {
      const saved = editing
        ? await api('/api/v1/agents/' + encodeURIComponent(editing), { method: 'PATCH', body: payload })
        : await api('/api/v1/agents', { method: 'POST', body: payload });
      closeModal();
      upsertAgent(saved);
      toast(editing ? 'Agent updated' : 'Agent created', 'success');
      scheduleRender();
    } catch (err) {
      if (err.status === 401) { handleAuthLost(); return; }
      state.modal = { ...state.modal, draft, busy: false, error: err.message };
      renderModal();
    }
  }

  async function handleProjectSubmit(form) {
    const fd = new FormData(form);
    const editing = state.modal?.projectId;
    const draft = {
      name: String(fd.get('name') || ''),
      description: String(fd.get('description') || ''),
    };
    const payload = {
      name: draft.name.trim(),
      description: draft.description.trim(),
    };
    if (!payload.name) {
      state.modal = { ...state.modal, draft, error: 'Project name is required.' };
      renderModal();
      return;
    }
    state.modal = { ...state.modal, draft, busy: true, error: '' };
    renderModal();
    try {
      const saved = editing
        ? await api('/api/v1/projects/' + encodeURIComponent(editing), { method: 'PATCH', body: payload })
        : await api('/api/v1/projects', { method: 'POST', body: payload });
      closeModal();
      upsertProject(saved);
      toast(editing ? 'Project updated' : 'Project created', 'success');
      if (!editing) navigate('/projects/' + encodeURIComponent(saved.id));
      else scheduleRender();
    } catch (err) {
      if (err.status === 401) { handleAuthLost(); return; }
      state.modal = { ...state.modal, draft, busy: false, error: err.message };
      renderModal();
    }
  }

  async function withBusy(key, fn) {
    state.busy.add(key);
    scheduleRender();
    try {
      return await fn();
    } finally {
      state.busy.delete(key);
      scheduleRender();
    }
  }

  async function handleComposerSubmit(form, mode) {
    const fd = new FormData(form);
    const sessionId = form.dataset.sessionId;
    const message = String(fd.get('message') || '').trim();
    if (!message) { toast('Write a message', 'error'); return; }
    try {
      const updated = await api('/api/v1/sessions/' + encodeURIComponent(sessionId) + '/messages', {
        method: 'POST',
        body: { message, mode: mode || 'auto' },
      });
      state.activeSession = updated;
      state.live[sessionId] = { text: '', thinking: '' };
      upsertSessionSummary(sessionSummary(updated));
      toast(mode === 'steer' ? 'Steering message queued' : 'Message sent', 'success');
      scheduleRender(true);
    } catch (err) {
      toast(err.message, 'error');
    }
  }

  async function handleAction(action, el) {
    switch (action) {
      case 'new-session': {
        if (!state.agents.length) { toast('Create an agent first', 'error'); return; }
        const projectId = el.dataset.projectId || '';
        const preferred = projectId
          ? state.agents.find(a => a.projectId === projectId)
          : null;
        openModal({ type: 'session', agentId: (preferred || state.agents[0]).id });
        return;
      }
      case 'agent-session':
        openModal({ type: 'session', agentId: el.dataset.id });
        return;
      case 'new-agent':
        openModal({ type: 'agent', agentId: null, projectId: el.dataset.projectId || (state.projects[0]?.id || '') });
        return;
      case 'new-project':
        openModal({ type: 'project', projectId: null });
        return;
      case 'project-edit':
        openModal({ type: 'project', projectId: el.dataset.id });
        return;
      case 'project-delete': {
        const project = projectById(el.dataset.id);
        if (!project) return;
        if (!window.confirm(`Delete project "${project.name}"? Projects with agents cannot be deleted.`)) return;
        withBusy('project:' + project.id, async () => {
          await api('/api/v1/projects/' + encodeURIComponent(project.id), { method: 'DELETE' });
          state.projects = state.projects.filter(p => p.id !== project.id);
          if (state.projectFilter === project.id) state.projectFilter = 'all';
          if (state.route.name === 'project' && state.route.id === project.id) navigate('/projects');
          else scheduleRender();
          toast('Project deleted');
        }).catch(err => toast(err.message, 'error'));
        return;
      }
      case 'agent-shell':
        withBusy('shell:' + el.dataset.id, async () => {
          const info = await api('/api/v1/agents/' + encodeURIComponent(el.dataset.id) + '/shell');
          try {
            await navigator.clipboard.writeText(info.command);
            toast('Copied shell command: ' + info.command, 'success');
          } catch (_) {
            window.prompt('Container shell command', info.command);
          }
        }).catch(err => toast(err.message, 'error'));
        return;
      case 'agent-edit':
        openModal({ type: 'agent', agentId: el.dataset.id });
        return;
      case 'close-modal':
      case 'modal-backdrop':
        closeModal();
        return;
      case 'theme-toggle':
        state.theme = state.theme === 'light' ? 'dark' : 'light';
        localStorage.setItem('a3s-theme', state.theme);
        render();
        return;
      case 'logout':
        state.key = '';
        state.authed = false;
        state.authError = '';
        localStorage.removeItem('a3s-api-key');
        if (state.sse) { state.sse.close(); state.sse = null; }
        closeModal();
        render();
        return;
      case 'refresh':
        withBusy('refresh', async () => {
          await loadAll();
          if (state.route.name === 'session') await loadSessionDetail(state.route.id, true);
          toast('Refreshed');
        }).catch(err => toast(err.message, 'error'));
        return;
      case 'filter-sessions':
        state.sessionFilter = el.dataset.filter || 'all';
        scheduleRender();
        return;
      case 'filter-project':
        state.projectFilter = el.dataset.filter || 'all';
        state.sessionFilter = 'all';
        scheduleRender();
        return;
      case 'open-session':
        navigate('/sessions/' + encodeURIComponent(el.dataset.id));
        return;
      case 'agent-start':
        withBusy('agent:' + el.dataset.id, async () => {
          const updated = await api('/api/v1/agents/' + encodeURIComponent(el.dataset.id) + '/start', { method: 'POST' });
          upsertAgent(updated);
          toast(`${updated.name} is running`, 'success');
        }).catch(err => toast(err.message, 'error'));
        return;
      case 'agent-stop':
        withBusy('agent:' + el.dataset.id, async () => {
          const updated = await api('/api/v1/agents/' + encodeURIComponent(el.dataset.id) + '/stop', { method: 'POST' });
          upsertAgent(updated);
          toast(`${updated.name} stopped`);
        }).catch(err => toast(err.message, 'error'));
        return;
      case 'agent-delete': {
        const agent = agentById(el.dataset.id);
        if (!agent) return;
        if (!window.confirm(`Delete agent "${agent.name}", its sessions and stop its sandbox?`)) return;
        withBusy('agent:' + agent.id, async () => {
          await api('/api/v1/agents/' + encodeURIComponent(agent.id), { method: 'DELETE' });
          state.agents = state.agents.filter(a => a.id !== agent.id);
          state.sessions = state.sessions.filter(s => s.agentId !== agent.id);
          if (state.activeSessionId && state.activeSession?.agentId === agent.id) {
            state.activeSessionId = null;
            state.activeSession = null;
            navigate('/sessions');
          }
          toast('Agent deleted');
        }).catch(err => toast(err.message, 'error'));
        return;
      }
      case 'session-cancel':
        withBusy('session:' + el.dataset.id, async () => {
          const updated = await api('/api/v1/sessions/' + encodeURIComponent(el.dataset.id) + '/cancel', { method: 'POST' });
          if (state.activeSessionId === updated.id) state.activeSession = updated;
          state.live[updated.id] = { text: '', thinking: '' };
          upsertSessionSummary(sessionSummary(updated));
          toast('Session cancelled');
        }).catch(err => toast(err.message, 'error'));
        return;
      case 'session-delete': {
        const id = el.dataset.id;
        if (!window.confirm('Delete this session and its transcript?')) return;
        withBusy('session:' + id, async () => {
          await api('/api/v1/sessions/' + encodeURIComponent(id), { method: 'DELETE' });
          state.sessions = state.sessions.filter(s => s.id !== id);
          if (state.activeSessionId === id) {
            state.activeSessionId = null;
            state.activeSession = null;
            navigate('/sessions');
          } else {
            scheduleRender();
          }
          toast('Session deleted');
        }).catch(err => toast(err.message, 'error'));
        return;
      }
      default:
        return;
    }
  }

  root.addEventListener('click', (evt) => {
    const link = evt.target.closest('[data-link]');
    if (link) {
      if (evt.metaKey || evt.ctrlKey || evt.shiftKey || evt.altKey || evt.button !== 0) return;
      evt.preventDefault();
      navigate(link.getAttribute('href') || '/');
      return;
    }
    const target = evt.target.closest('[data-action]');
    if (!target) return;
    handleAction(target.dataset.action, target);
  });

  root.addEventListener('submit', (evt) => {
    const form = evt.target;
    if (!(form instanceof HTMLFormElement)) return;
    evt.preventDefault();
    if (form.id === 'login-form') {
      handleLoginSubmit(form);
    } else if (form.id === 'session-form') {
      handleSessionSubmit(form);
    } else if (form.id === 'agent-form') {
      handleAgentSubmit(form);
    } else if (form.id === 'project-form') {
      handleProjectSubmit(form);
    } else if (form.id === 'composer-form') {
      handleComposerSubmit(form, evt.submitter?.dataset.mode || 'auto');
    }
  });

  modalRoot.addEventListener('click', (evt) => {
    const target = evt.target.closest('[data-action]');
    if (!target) return;
    if (target.dataset.action === 'modal-backdrop') {
      if (evt.target !== target) return;
      closeModal();
      return;
    }
    evt.preventDefault();
    handleAction(target.dataset.action, target);
  });

  modalRoot.addEventListener('submit', (evt) => {
    const form = evt.target;
    if (!(form instanceof HTMLFormElement)) return;
    evt.preventDefault();
    if (form.id === 'session-form') handleSessionSubmit(form);
    else if (form.id === 'agent-form') handleAgentSubmit(form);
    else if (form.id === 'project-form') handleProjectSubmit(form);
  });

  window.addEventListener('popstate', () => onRouteChange());
  window.addEventListener('keydown', (evt) => {
    if (evt.key === 'Escape' && state.modal) closeModal();
  });

  boot();
})();
