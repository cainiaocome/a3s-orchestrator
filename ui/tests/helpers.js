const { test, expect } = require('@playwright/test');

const iso = (offsetSeconds = 0) => new Date(Date.now() + offsetSeconds * 1000).toISOString();

function makeDefaultProjects() {
  return [
    {
      id: 'prj_core',
      name: 'A3S Core',
      description: 'Core agent swarm for building a3s.',
      createdAt: iso(-10000),
      updatedAt: iso(-10000),
    },
    {
      id: 'prj_lab',
      name: 'Research Lab',
      description: 'Experiments and prototypes.',
      createdAt: iso(-9000),
      updatedAt: iso(-9000),
    },
  ];
}

function makeDefaultAgents() {
  return [
    {
      id: 'agt_adam',
      projectId: 'prj_core',
      name: 'Adam',
      role: 'Builder',
      description: 'Builds things in its sandbox.',
      systemPrompt: 'You are Adam, a careful builder.',
      image: 'ghcr.io/cainiaocome/a3s-agent/adam:latest',
      runtime: ['/opt/a3s/agent/run'],
      status: 'running',
      sandboxId: 'sb-adam-1',
      env: { EDITOR: 'nano', GIT_AUTHOR_NAME: 'Adam', CORALBRICKS_API_KEY: '********' },
      files: [
        { path: '/root/.pi/agent/settings.json', content: '{"defaultProvider":"coralbricks"}\n', mode: '0600' },
        { path: '/workspace/README.a3s.md', content: 'hello from adam\n', mode: '0644' },
      ],
      resourceLimits: { cpu: '1', memory: '1Gi' },
      createdAt: iso(-3600),
      lastActiveAt: iso(-30),
    },
    {
      id: 'agt_atlas',
      projectId: 'prj_core',
      name: 'Atlas',
      role: 'Reviewer',
      description: 'Reviews code and catches regressions.',
      systemPrompt: 'You are Atlas, a strict reviewer.',
      image: 'ghcr.io/cainiaocome/a3s-agent/atlas:latest',
      runtime: [],
      status: 'stopped',
      sandboxId: '',
      env: {},
      files: [],
      resourceLimits: { cpu: '2', memory: '2Gi' },
      createdAt: iso(-7200),
      lastActiveAt: iso(-300),
    },
  ];
}

function makeDefaultSessions() {
  return [
    {
      id: 'ses_run',
      title: 'Running session',
      agentId: 'agt_adam',
      agentName: 'Adam',
      status: 'running',
      createdAt: iso(-120),
      updatedAt: iso(-30),
      lastActiveAt: iso(-30),
      sandboxId: 'sb-adam-1',
      messages: [
        {
          id: 'msg_run',
          prompt: 'Run a long build and report back.',
          status: 'running',
          createdAt: iso(-120),
          startedAt: iso(-115),
          usage: { input: 100, output: 50, cacheRead: 10, cacheWrite: 0, totalTokens: 160, cost: 0.0123 },
        },
      ],
      events: [
        { seq: 1, messageId: 'msg_run', type: 'user', text: 'Run a long build and report back.', timestamp: iso(-120) },
        { seq: 2, messageId: 'msg_run', type: 'status', text: 'Starting turn on Adam', timestamp: iso(-115) },
        { seq: 3, messageId: 'msg_run', type: 'assistant', text: 'Working **hard** on it.', timestamp: iso(-110) },
        { seq: 4, messageId: 'msg_run', type: 'tool_start', toolCallId: 'call_1', toolName: 'bash', args: { command: 'sleep 60' }, timestamp: iso(-109) },
      ],
      usage: { input: 100, output: 50, cacheRead: 10, cacheWrite: 0, totalTokens: 160, cost: 0.0123 },
    },
    {
      id: 'ses_done',
      title: 'Completed session',
      agentId: 'agt_adam',
      agentName: 'Adam',
      status: 'idle',
      createdAt: iso(-600),
      updatedAt: iso(-570),
      lastActiveAt: iso(-570),
      sandboxId: 'sb-adam-1',
      messages: [
        {
          id: 'msg_done_1',
          prompt: 'Say hello using a code block.',
          status: 'completed',
          createdAt: iso(-600),
          startedAt: iso(-595),
          finishedAt: iso(-590),
          exitCode: 0,
          usage: { input: 200, output: 80, cacheRead: 20, cacheWrite: 5, totalTokens: 305, cost: 0.0456 },
          attachments: [{ name: 'notes.txt', path: '/workspace/.a3s/attachments/msg_done_1/notes.txt', size: 12, mimeType: 'text/plain' }],
        },
        {
          id: 'msg_done_2',
          prompt: 'Now summarize it.',
          status: 'completed',
          createdAt: iso(-590),
          startedAt: iso(-589),
          finishedAt: iso(-570),
          exitCode: 0,
          usage: { input: 0, output: 0, cacheRead: 0, cacheWrite: 0, totalTokens: 0, cost: 0 },
        },
      ],
      events: [
        { seq: 1, messageId: 'msg_done_1', type: 'user', text: 'Say hello using a code block.', timestamp: iso(-600), attachments: [{ name: 'notes.txt', path: '/workspace/.a3s/attachments/msg_done_1/notes.txt', size: 12, mimeType: 'text/plain' }] },
        { seq: 2, messageId: 'msg_done_1', type: 'assistant', text: 'Sure — `hello` from **Adam**.\n\n```js\nconsole.log("hello");\n```', timestamp: iso(-590) },
        { seq: 3, messageId: 'msg_done_1', type: 'thinking', text: 'The user wants a greeting.', timestamp: iso(-589) },
        { seq: 4, messageId: 'msg_done_1', type: 'tool_start', toolCallId: 'call_2', toolName: 'bash', args: { command: 'echo hi' }, timestamp: iso(-585) },
        { seq: 5, messageId: 'msg_done_1', type: 'tool_result', toolCallId: 'call_2', toolName: 'bash', result: 'hi\n', isError: false, durationMs: 12, timestamp: iso(-584) },
        { seq: 6, messageId: 'msg_done_1', type: 'status', text: 'Finishing turn', timestamp: iso(-583) },
        { seq: 7, messageId: 'msg_done_1', type: 'log', text: 'session saved', timestamp: iso(-582) },
        { seq: 8, messageId: 'msg_done_1', type: 'complete', text: 'Turn completed', timestamp: iso(-580) },
        { seq: 9, messageId: 'msg_done_2', type: 'user', text: 'Now summarize it.', timestamp: iso(-590) },
        { seq: 10, messageId: 'msg_done_2', type: 'assistant', text: 'Summary: hello printed from **Adam**.', timestamp: iso(-570) },
        { seq: 11, messageId: 'msg_done_2', type: 'complete', text: 'Turn completed', timestamp: iso(-570) },
      ],
      usage: { input: 200, output: 80, cacheRead: 20, cacheWrite: 5, totalTokens: 305, cost: 0.0456 },
    },
    {
      id: 'ses_fail',
      title: 'Failed session',
      agentId: 'agt_atlas',
      agentName: 'Atlas',
      status: 'error',
      createdAt: iso(-900),
      updatedAt: iso(-890),
      lastActiveAt: iso(-890),
      lastError: 'provider returned 500',
      sandboxId: 'sb-atlas-1',
      messages: [
        {
          id: 'msg_fail',
          prompt: 'Trigger a failure.',
          status: 'failed',
          createdAt: iso(-900),
          startedAt: iso(-895),
          finishedAt: iso(-890),
          exitCode: 1,
          error: 'provider returned 500',
          usage: { input: 10, output: 0, cacheRead: 0, cacheWrite: 0, totalTokens: 10, cost: 0 },
        },
      ],
      events: [
        { seq: 1, messageId: 'msg_fail', type: 'user', text: 'Trigger a failure.', timestamp: iso(-900) },
        { seq: 2, messageId: 'msg_fail', type: 'tool_start', toolCallId: 'call_3', toolName: 'bash', args: { command: 'false' }, timestamp: iso(-894) },
        { seq: 3, messageId: 'msg_fail', type: 'tool_result', toolCallId: 'call_3', toolName: 'bash', result: 'exit status 1', isError: true, durationMs: 4, timestamp: iso(-893) },
        { seq: 4, messageId: 'msg_fail', type: 'error', text: 'provider returned 500', timestamp: iso(-890) },
      ],
      usage: { input: 10, output: 0, cacheRead: 0, cacheWrite: 0, totalTokens: 10, cost: 0 },
    },
    {
      id: 'ses_queue',
      title: 'Queued session',
      agentId: 'agt_atlas',
      agentName: 'Atlas',
      status: 'queued',
      createdAt: iso(-300),
      updatedAt: iso(-300),
      messages: [
        { id: 'msg_queue', prompt: 'Wait in the queue.', status: 'queued', createdAt: iso(-300), usage: { input: 0, output: 0, cacheRead: 0, cacheWrite: 0, totalTokens: 0, cost: 0 } },
      ],
      events: [
        { seq: 1, messageId: 'msg_queue', type: 'user', text: 'Wait in the queue.', timestamp: iso(-300) },
      ],
      usage: { input: 0, output: 0, cacheRead: 0, cacheWrite: 0, totalTokens: 0, cost: 0 },
    },
    {
      id: 'ses_idle',
      title: 'Idle session',
      agentId: 'agt_adam',
      agentName: 'Adam',
      status: 'idle',
      createdAt: iso(-1500),
      updatedAt: iso(-1490),
      messages: [
        { id: 'msg_idle', prompt: 'Planning notes.', status: 'completed', createdAt: iso(-1500), startedAt: iso(-1499), finishedAt: iso(-1490), usage: { input: 0, output: 0, cacheRead: 0, cacheWrite: 0, totalTokens: 0, cost: 0 } },
      ],
      events: [
        { seq: 1, messageId: 'msg_idle', type: 'user', text: 'Planning notes.', timestamp: iso(-1500) },
        { seq: 2, messageId: 'msg_idle', type: 'complete', text: 'Turn completed', timestamp: iso(-1490) },
      ],
      usage: { input: 0, output: 0, cacheRead: 0, cacheWrite: 0, totalTokens: 0, cost: 0 },
    },
  ];
}

function clone(value) {
  return JSON.parse(JSON.stringify(value));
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
    usage: session.usage || { input: 0, output: 0, cacheRead: 0, cacheWrite: 0, totalTokens: 0, cost: 0 },
    messageCount: (session.messages || []).length,
    eventCount: (session.events || []).length,
  };
}

function statsFor(agents, sessions, projects = []) {
  const stats = {
    projectsTotal: projects.length,
    agentsTotal: agents.length, agentsRunning: 0, agentsError: 0,
    sessionsTotal: sessions.length, sessionsActive: 0, sessionsQueued: 0,
    sessionsRunning: 0, sessionsIdle: 0, sessionsError: 0,
    totalTokens: 0, totalCost: 0,
  };
  for (const a of agents) {
    if (a.status === 'running') stats.agentsRunning++;
    if (a.status === 'error') stats.agentsError++;
  }
  for (const s of sessions) {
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

function refreshSessionStatus(session) {
  const running = session.messages.some(m => m.status === 'running');
  const queued = session.messages.some(m => m.status === 'queued');
  const last = session.messages[session.messages.length - 1];
  if (running) session.status = 'running';
  else if (queued) session.status = 'queued';
  else if (last && last.status === 'failed') {
    session.status = 'error';
    session.lastError = last.error || '';
  } else {
    session.status = 'idle';
    session.lastError = '';
  }
  session.updatedAt = iso();
}

function nextEventSeq(session) {
  return (session.events || []).reduce((max, ev) => Math.max(max, ev.seq || 0), 0) + 1;
}

async function mockApp(page, options = {}) {
  const state = {
    apiKey: options.apiKey || 'test-key',
    projects: clone(options.projects ?? makeDefaultProjects()),
    agents: clone(options.agents ?? makeDefaultAgents()),
    sessions: clone(options.sessions ?? makeDefaultSessions()),
    maxParallel: options.maxParallel || 4,
    requests: [],
    failNext: {},
    sse: options.sse || [],
    sseDelayMs: options.sseDelayMs || 0,
    nextSession: 1,
    nextMessage: 100,
    nextAgent: 1,
    nextProject: 1,
    attachmentData: new Map(),
    _sseServed: 0,
  };

  state.attachmentData.set('ses_done/msg_done_1/notes.txt', { mimeType: 'text/plain', data: Buffer.from('hello notes!') });

  const json = (route, status, body) => route.fulfill({
    status,
    contentType: 'application/json',
    body: JSON.stringify(body),
  });
  const error = (route, status, code, message) => json(route, status, { code, message });
  const record = (route, url, body) => {
    state.requests.push({
      method: route.request().method(),
      path: url.pathname,
      url: url.pathname + url.search,
      query: Object.fromEntries(url.searchParams.entries()),
      body,
      headers: route.request().headers(),
    });
  };
  const lastRequest = (method, path) => [...state.requests].reverse().find(r => r.method === method && r.path === path);
  const agentView = (a) => a;
  const findSession = (id) => state.sessions.find(s => s.id === id);

  await page.route('**/api/v1/**', async (route) => {
    const req = route.request();
    const method = req.method();
    const url = new URL(req.url());
    let body = null;
    if (method !== 'GET' && method !== 'HEAD' && req.postData()) {
      try { body = req.postDataJSON(); } catch (_) { body = req.postData(); }
    }
    record(route, url, body);

    const failKey = `${method} ${url.pathname}`;
    if (state.failNext[failKey]) {
      const failure = state.failNext[failKey];
      delete state.failNext[failKey];
      return json(route, failure.status || 500, failure.body || { code: failure.code || 'ERROR', message: failure.message || 'Server error' });
    }

    if (url.pathname === '/api/v1/events') {
      if (url.searchParams.get('api_key') !== state.apiKey) {
        return route.fulfill({ status: 401, contentType: 'text/plain', body: 'Unauthorized' });
      }
      state._sseServed++;
      if (state.sseDelayMs) await new Promise(resolve => setTimeout(resolve, state.sseDelayMs));
      const frames = [': connected\n\n'];
      if (state._sseServed === 1) {
        for (const msg of state.sse) {
          if (msg.type === 'session.updated') {
            const session = findSession(msg.data?.id);
            if (session) Object.assign(session, msg.data);
          }
          if (msg.type === 'project.updated') {
            const idx = state.projects.findIndex(p => p.id === msg.data?.id);
            if (idx >= 0) state.projects[idx] = msg.data; else state.projects.push(msg.data);
          }
          if (msg.type === 'project.deleted') {
            state.projects = state.projects.filter(p => p.id !== msg.data?.projectId);
          }
          frames.push(`data: ${JSON.stringify(msg)}\n\n`);
        }
      }
      return route.fulfill({
        status: 200,
        headers: { 'Content-Type': 'text/event-stream', 'Cache-Control': 'no-cache' },
        body: frames.join(''),
      });
    }

    if (req.headers()['x-api-key'] !== state.apiKey) {
      return error(route, 401, 'UNAUTHORIZED', 'Invalid API key');
    }

    if (method === 'GET' && url.pathname === '/api/v1/overview') {
      return json(route, 200, {
        version: '0.5.0',
        stats: statsFor(state.agents, state.sessions, state.projects),
        projects: state.projects,
        agents: state.agents.map(agentView),
        recentSessions: state.sessions.slice(0, 8).map(sessionSummary),
        maxParallel: state.maxParallel,
      });
    }
    if (method === 'GET' && url.pathname === '/api/v1/projects') {
      return json(route, 200, { items: state.projects });
    }
    if (method === 'POST' && url.pathname === '/api/v1/projects') {
      const data = body || {};
      const name = String(data.name || '').trim();
      if (!name) return error(route, 400, 'VALIDATION_ERROR', 'name is required');
      if (state.projects.some(p => p.name.toLowerCase() === name.toLowerCase())) {
        return error(route, 400, 'VALIDATION_ERROR', 'a project with this name already exists');
      }
      const project = {
        id: `prj_new_${state.nextProject++}`,
        name,
        description: String(data.description || '').trim(),
        createdAt: iso(),
        updatedAt: iso(),
      };
      state.projects.push(project);
      return json(route, 201, project);
    }
    const projectMatch = url.pathname.match(/^\/api\/v1\/projects\/([^/]+)$/);
    if (projectMatch) {
      const id = decodeURIComponent(projectMatch[1]);
      const idx = state.projects.findIndex(p => p.id === id);
      if (idx < 0) return error(route, 404, 'PROJECT_NOT_FOUND', 'Project not found');
      const project = state.projects[idx];
      if (method === 'GET') return json(route, 200, project);
      if (method === 'PATCH') {
        const data = body || {};
        if (data.name !== undefined) {
          const name = String(data.name).trim();
          if (!name) return error(route, 400, 'VALIDATION_ERROR', 'name cannot be empty');
          if (state.projects.some(p => p.id !== id && p.name.toLowerCase() === name.toLowerCase())) {
            return error(route, 400, 'VALIDATION_ERROR', 'a project with this name already exists');
          }
          project.name = name;
        }
        if (data.description !== undefined) project.description = String(data.description).trim();
        project.updatedAt = iso();
        return json(route, 200, project);
      }
      if (method === 'DELETE') {
        if (state.agents.some(a => a.projectId === id)) {
          return error(route, 409, 'PROJECT_NOT_EMPTY', "Move or delete the project's agents before deleting the project");
        }
        state.projects.splice(idx, 1);
        return json(route, 200, { ok: true });
      }
    }
    if (method === 'GET' && url.pathname === '/api/v1/agents') {
      const projectId = url.searchParams.get('projectId');
      const items = state.agents.filter(a => !projectId || a.projectId === projectId);
      return json(route, 200, { items: items.map(agentView) });
    }
    if (method === 'GET' && url.pathname === '/api/v1/sessions') {
      const projectId = url.searchParams.get('projectId');
      const agentId = url.searchParams.get('agentId');
      const status = url.searchParams.get('status');
      const q = String(url.searchParams.get('q') || '').trim().toLowerCase();
      const sort = url.searchParams.get('sort') || '';
      const projectAgentIds = new Set(state.agents.filter(a => !projectId || a.projectId === projectId).map(a => a.id));
      let items = state.sessions
        .filter(s => (!projectId || projectAgentIds.has(s.agentId)) && (!agentId || s.agentId === agentId) && (!status || s.status === status))
        .filter(s => !q || [s.title, s.id, s.agentName, s.lastError].some(v => String(v || '').toLowerCase().includes(q)))
        .map(sessionSummary);
      if (sort === 'created_asc') items.sort((a, b) => new Date(a.createdAt) - new Date(b.createdAt));
      else if (sort === 'created_desc') items.sort((a, b) => new Date(b.createdAt) - new Date(a.createdAt));
      else if (sort === 'tokens_desc') items.sort((a, b) => (b.usage?.totalTokens || 0) - (a.usage?.totalTokens || 0));
      else items.sort((a, b) => new Date(b.updatedAt || b.createdAt) - new Date(a.updatedAt || a.createdAt));
      const total = items.length;
      const limit = Math.max(1, Math.min(500, Number(url.searchParams.get('limit') || 100)));
      const offset = Math.max(0, Number(url.searchParams.get('cursor') || 0));
      const end = Math.min(total, offset + limit);
      const page = items.slice(offset, end);
      const nextCursor = end < total ? String(end) : '';
      return json(route, 200, { items: page, total, limit, nextCursor, hasMore: Boolean(nextCursor) });
    }
    if (method === 'POST' && url.pathname === '/api/v1/sessions') {
      if (!body || !String(body.agentId || '').trim()) return error(route, 400, 'VALIDATION_ERROR', 'agentId is required');
      const agent = state.agents.find(a => a.id === body.agentId);
      if (!agent) return error(route, 404, 'AGENT_NOT_FOUND', 'Agent not found');
      const message = String(body.message || '').trim();
      const title = String(body.title || '').trim() || (message ? message.split(/\r?\n/)[0].slice(0, 80) : '');
      const session = {
        id: `ses_new_${state.nextSession++}`,
        title,
        agentId: agent.id,
        agentName: agent.name,
        status: 'idle',
        createdAt: iso(),
        updatedAt: iso(),
        messages: [],
        events: [],
        usage: { input: 0, output: 0, cacheRead: 0, cacheWrite: 0, totalTokens: 0, cost: 0 },
      };
      if (message) {
        const msgId = `msg_new_${state.nextMessage++}`;
        session.messages.push({
          id: msgId,
          prompt: message,
          status: 'queued',
          createdAt: iso(),
          usage: { input: 0, output: 0, cacheRead: 0, cacheWrite: 0, totalTokens: 0, cost: 0 },
        });
        session.events.push({ seq: 1, messageId: msgId, type: 'user', text: message, timestamp: iso() });
      }
      refreshSessionStatus(session);
      state.sessions.unshift(session);
      return json(route, 201, session);
    }
    const attachmentMatch = url.pathname.match(/^\/api\/v1\/sessions\/([^/]+)\/attachments\/([^/]+)\/([^/]+)$/);
    if (method === 'GET' && attachmentMatch) {
      const sessionId = decodeURIComponent(attachmentMatch[1]);
      const messageId = decodeURIComponent(attachmentMatch[2]);
      const name = decodeURIComponent(attachmentMatch[3]);
      const item = state.attachmentData.get(`${sessionId}/${messageId}/${name}`);
      if (!item) return error(route, 404, 'ATTACHMENT_NOT_FOUND', 'Attachment not found');
      return route.fulfill({
        status: 200,
        headers: { 'Content-Type': item.mimeType, 'Content-Disposition': `attachment; filename="${name}"` },
        body: item.data,
      });
    }
    const sessionMatch = url.pathname.match(/^\/api\/v1\/sessions\/([^/]+)$/);
    if (sessionMatch) {
      const id = decodeURIComponent(sessionMatch[1]);
      const session = findSession(id);
      if (!session) return error(route, 404, 'SESSION_NOT_FOUND', 'Session not found');
      if (method === 'GET') {
        const events = session.events || [];
        const limit = Math.max(1, Math.min(500, Number(url.searchParams.get('eventsLimit') || 200)));
        const before = Number(url.searchParams.get('beforeSeq') || 0);
        let end = events.length;
        if (before > 0) {
          const idx = events.findIndex(e => (e.seq || 0) >= before);
          end = idx >= 0 ? idx : events.length;
        }
        const start = Math.max(0, end - limit);
        const windowed = events.slice(start, end);
        return json(route, 200, {
          ...session,
          events: windowed,
          eventsTotal: events.length,
          hasMoreEvents: start > 0,
          oldestEventSeq: windowed[0]?.seq,
          newestEventSeq: windowed[windowed.length - 1]?.seq,
        });
      }
      if (method === 'PATCH') {
        if (body && body.title !== undefined) session.title = String(body.title).trim();
        session.updatedAt = iso();
        return json(route, 200, session);
      }
      if (method === 'DELETE') {
        state.sessions.splice(state.sessions.indexOf(session), 1);
        return json(route, 200, { ok: true });
      }
    }
    const msgMatch = url.pathname.match(/^\/api\/v1\/sessions\/([^/]+)\/messages$/);
    if (method === 'POST' && msgMatch) {
      const session = findSession(decodeURIComponent(msgMatch[1]));
      if (!session) return error(route, 404, 'SESSION_NOT_FOUND', 'Session not found');
      const message = String(body?.message || '').trim();
      if (!message) return error(route, 400, 'VALIDATION_ERROR', 'message is required');
      const mode = String(body?.mode || 'auto').toLowerCase();
      if (!['auto', 'queue', 'steer', 'follow_up'].includes(mode)) {
        return error(route, 400, 'VALIDATION_ERROR', 'mode must be auto, queue, steer or follow_up');
      }
      const running = session.messages.find(m => m.status === 'running');
      let steerOf = '';
      if (running && (mode === 'auto' || mode === 'steer')) {
        const now = iso();
        running.status = 'cancelled';
        running.error = 'cancelled';
        running.finishedAt = now;
        steerOf = running.id;
        session.events.push({ seq: nextEventSeq(session), messageId: running.id, type: 'status', text: 'Turn cancelled', timestamp: now });
      }
      const msgId = `msg_new_${state.nextMessage++}`;
      const now = iso();
      const attachments = (Array.isArray(body?.attachments) ? body.attachments : []).map((att) => {
        const data = Buffer.from(String(att.dataBase64 || ''), 'base64');
        const name = String(att.name || 'attachment');
        state.attachmentData.set(`${session.id}/${msgId}/${name}`, { mimeType: att.mimeType || 'application/octet-stream', data });
        return {
          name,
          path: `/workspace/.a3s/attachments/${msgId}/${name}`,
          size: data.length,
          mimeType: att.mimeType || 'application/octet-stream',
        };
      });
      session.messages.push({
        id: msgId,
        prompt: message,
        status: 'queued',
        steerOf,
        createdAt: now,
        usage: { input: 0, output: 0, cacheRead: 0, cacheWrite: 0, totalTokens: 0, cost: 0 },
        ...(attachments.length ? { attachments } : {}),
      });
      if (!String(session.title || '').trim()) session.title = message.split(/\r?\n/)[0].slice(0, 80);
      session.events.push({ seq: nextEventSeq(session), messageId: msgId, type: 'user', text: message, timestamp: now, ...(attachments.length ? { attachments } : {}) });
      refreshSessionStatus(session);
      return json(route, 201, session);
    }
    const cancelMatch = url.pathname.match(/^\/api\/v1\/sessions\/([^/]+)\/cancel$/);
    if (method === 'POST' && cancelMatch) {
      const session = findSession(decodeURIComponent(cancelMatch[1]));
      if (!session) return error(route, 404, 'SESSION_NOT_FOUND', 'Session not found');
      let cancelledAny = false;
      for (const msg of session.messages) {
        if (msg.status === 'running' || msg.status === 'queued') {
          const wasRunning = msg.status === 'running';
          msg.status = 'cancelled';
          msg.error = 'cancelled';
          msg.finishedAt = iso();
          session.events.push({
            seq: nextEventSeq(session),
            messageId: msg.id,
            type: 'status',
            text: wasRunning ? 'Turn cancelled' : 'Message cancelled before start',
            timestamp: iso(),
          });
          cancelledAny = true;
        }
      }
      if (!cancelledAny) return error(route, 400, 'CANCEL_FAILED', 'session is idle');
      refreshSessionStatus(session);
      return json(route, 200, session);
    }
    const eventsMatch = url.pathname.match(/^\/api\/v1\/sessions\/([^/]+)\/events$/);
    if (method === 'GET' && eventsMatch) {
      const session = findSession(decodeURIComponent(eventsMatch[1]));
      if (!session) return error(route, 404, 'SESSION_NOT_FOUND', 'Session not found');
      const all = session.events || [];
      const limit = Math.max(1, Math.min(500, Number(url.searchParams.get('limit') || 200)));
      const before = Number(url.searchParams.get('beforeSeq') || 0);
      const after = Number(url.searchParams.get('afterSeq') || 0);
      let items;
      let hasMore = false;
      if (after > 0) {
        const start = all.findIndex(e => (e.seq || 0) > after);
        const s = start >= 0 ? start : all.length;
        items = all.slice(s, s + limit);
        hasMore = s + limit < all.length;
      } else if (before > 0) {
        const idx = all.findIndex(e => (e.seq || 0) >= before);
        const end = idx >= 0 ? idx : all.length;
        const start = Math.max(0, end - limit);
        items = all.slice(start, end);
        hasMore = start > 0;
      } else {
        const start = Math.max(0, all.length - limit);
        items = all.slice(start);
        hasMore = start > 0;
      }
      return json(route, 200, {
        items,
        total: all.length,
        limit,
        hasMore,
        oldestSeq: items[0]?.seq,
        newestSeq: items[items.length - 1]?.seq,
      });
    }
    if (method === 'POST' && url.pathname === '/api/v1/agents') {
      const data = body || {};
      const projectId = String(data.projectId || '').trim();
      if (!projectId) return error(route, 400, 'VALIDATION_ERROR', 'projectId is required');
      if (!state.projects.some(p => p.id === projectId)) return error(route, 404, 'PROJECT_NOT_FOUND', 'Project not found');
      if (!String(data.name || '').trim()) return error(route, 400, 'VALIDATION_ERROR', 'name is required');
      if (!String(data.image || '').trim()) return error(route, 400, 'VALIDATION_ERROR', 'image is required');
      const agent = {
        id: `agt_new_${state.nextAgent++}`,
        projectId,
        name: String(data.name).trim(),
        role: String(data.role || '').trim(),
        description: String(data.description || '').trim(),
        systemPrompt: String(data.systemPrompt || '').trim(),
        image: String(data.image).trim(),
        runtime: data.runtime || [],
        status: 'stopped',
        sandboxId: '',
        env: data.env || {},
        files: data.files || [],
        resourceLimits: data.resourceLimits || {},
        createdAt: iso(),
        lastActiveAt: iso(),
      };
      state.agents.push(agent);
      return json(route, 201, agentView(agent));
    }
    const agentMatch = url.pathname.match(/^\/api\/v1\/agents\/([^/]+)$/);
    if (agentMatch) {
      const id = decodeURIComponent(agentMatch[1]);
      const idx = state.agents.findIndex(a => a.id === id);
      if (idx < 0) return error(route, 404, 'AGENT_NOT_FOUND', 'Agent not found');
      if (method === 'GET') return json(route, 200, agentView(state.agents[idx]));
      if (method === 'PATCH') {
        const data = body || {};
        if (data.projectId !== undefined) {
          const projectId = String(data.projectId || '').trim();
          if (!projectId) return error(route, 400, 'VALIDATION_ERROR', 'projectId cannot be empty');
          if (!state.projects.some(p => p.id === projectId)) return error(route, 404, 'PROJECT_NOT_FOUND', 'Project not found');
        }
        const next = { ...state.agents[idx], ...data, id: state.agents[idx].id };
        for (const key of ['projectId', 'name', 'role', 'description', 'systemPrompt', 'image']) {
          if (data[key] !== undefined) next[key] = String(data[key]).trim();
        }
        state.agents[idx] = next;
        return json(route, 200, agentView(next));
      }
      if (method === 'DELETE') {
        state.agents.splice(idx, 1);
        return json(route, 200, { ok: true });
      }
    }
    const startMatch = url.pathname.match(/^\/api\/v1\/agents\/([^/]+)\/(start|stop)$/);
    if (method === 'POST' && startMatch) {
      const id = decodeURIComponent(startMatch[1]);
      const action = startMatch[2];
      const agent = state.agents.find(a => a.id === id);
      if (!agent) return error(route, 404, 'AGENT_NOT_FOUND', 'Agent not found');
      agent.status = action === 'start' ? 'running' : 'stopped';
      if (action === 'start' && !agent.sandboxId) agent.sandboxId = `sb-${id}`;
      return json(route, 200, agentView(agent));
    }
    const shellMatch = url.pathname.match(/^\/api\/v1\/agents\/([^/]+)\/shell$/);
    if (method === 'GET' && shellMatch) {
      const id = decodeURIComponent(shellMatch[1]);
      const agent = state.agents.find(a => a.id === id);
      if (!agent) return error(route, 404, 'AGENT_NOT_FOUND', 'Agent not found');
      const container = `sandbox-${agent.sandboxId || id}`;
      return json(route, 200, { container, command: `docker exec -it ${container} /bin/bash` });
    }
    const terminalExecMatch = url.pathname.match(/^\/api\/v1\/agents\/([^/]+)\/terminal\/exec$/);
    if (method === 'POST' && terminalExecMatch) {
      const id = decodeURIComponent(terminalExecMatch[1]);
      const agent = state.agents.find(a => a.id === id);
      if (!agent) return error(route, 404, 'AGENT_NOT_FOUND', 'Agent not found');
      if (agent.status !== 'running' || !agent.sandboxId) return error(route, 409, 'AGENT_NOT_RUNNING', 'Start the agent sandbox before opening a terminal');
      const data = body || {};
      if (!String(data.terminalId || '').trim()) return error(route, 400, 'VALIDATION_ERROR', 'terminalId is required');
      if (!String(data.command || '').trim()) return error(route, 400, 'VALIDATION_ERROR', 'command is required');
      return json(route, 202, { accepted: true, agentId: id, terminalId: String(data.terminalId) });
    }
    const execMatch = url.pathname.match(/^\/api\/v1\/agents\/([^/]+)\/exec$/);
    if (method === 'POST' && execMatch) {
      return json(route, 200, { exitCode: 0, stdout: '', stderr: '', error: '' });
    }
    return error(route, 404, 'NOT_FOUND', `No mock for ${method} ${url.pathname}`);
  });

  const seedAuth = async () => {
    await page.addInitScript((key) => {
      window.localStorage.setItem('a3s-api-key', key);
    }, state.apiKey);
  };
  const gotoAuthed = async (pathname = '/') => {
    await seedAuth();
    await page.goto(pathname);
    await expect(page.locator('.topbar h1')).toBeVisible({ timeout: 10_000 });
  };
  const login = async () => {
    await page.goto('/');
    await expect(page.getByRole('heading', { name: 'Connect to your swarm' })).toBeVisible();
    await page.locator('input[name="apiKey"]').fill(state.apiKey);
    await page.getByRole('button', { name: 'Unlock cockpit' }).click();
    await expect(page.locator('.topbar h1')).toBeVisible();
  };

  return { state, page, seedAuth, gotoAuthed, login, lastRequest };
}

function collectPageErrors(page) {
  const errors = [];
  page.on('pageerror', (err) => errors.push(err.message));
  return errors;
}

module.exports = {
  test,
  expect,
  mockApp,
  makeDefaultProjects,
  makeDefaultAgents,
  makeDefaultSessions,
  collectPageErrors,
  iso,
};
