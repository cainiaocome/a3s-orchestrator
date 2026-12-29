const { test, expect } = require('@playwright/test');

const iso = (offsetSeconds = 0) => new Date(Date.now() + offsetSeconds * 1000).toISOString();

function makeDefaultAgents() {
  return [
    {
      id: 'agt_adam',
      name: 'Adam',
      role: 'Builder',
      description: 'Builds things in its sandbox.',
      systemPrompt: 'You are Adam, a careful builder.',
      image: 'ghcr.io/cainiaocome/a3s-agent/adam:latest',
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
      name: 'Atlas',
      role: 'Reviewer',
      description: 'Reviews code and catches regressions.',
      systemPrompt: 'You are Atlas, a strict reviewer.',
      image: 'ghcr.io/cainiaocome/a3s-agent/atlas:latest',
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

function makeDefaultTasks() {
  return [
    {
      id: 'tsk_run',
      title: 'Running task',
      prompt: 'Run a long build and report back.',
      agentId: 'agt_adam',
      agentName: 'Adam',
      status: 'running',
      createdAt: iso(-120),
      startedAt: iso(-115),
      sandboxId: 'sb-adam-1',
      steerOf: '',
      events: [
        { seq: 1, type: 'status', text: 'Starting task on Adam', timestamp: iso(-115) },
        { seq: 2, type: 'assistant', text: 'Working **hard** on it.', timestamp: iso(-110) },
        { seq: 3, type: 'tool_start', toolCallId: 'call_1', toolName: 'bash', args: { command: 'sleep 60' }, timestamp: iso(-109) },
      ],
      usage: { input: 100, output: 50, cacheRead: 10, cacheWrite: 0, totalTokens: 160, cost: 0.0123 },
    },
    {
      id: 'tsk_done',
      title: 'Completed task',
      prompt: 'Say hello using a code block.',
      agentId: 'agt_adam',
      agentName: 'Adam',
      status: 'completed',
      createdAt: iso(-600),
      startedAt: iso(-590),
      finishedAt: iso(-580),
      exitCode: 0,
      sandboxId: 'sb-adam-1',
      events: [
        { seq: 1, type: 'assistant', text: 'Sure — `hello` from **Adam**.\n\n```js\nconsole.log("hello");\n```', timestamp: iso(-590) },
        { seq: 2, type: 'thinking', text: 'The user wants a greeting.', timestamp: iso(-589) },
        { seq: 3, type: 'tool_start', toolCallId: 'call_2', toolName: 'bash', args: { command: 'echo hi' }, timestamp: iso(-585) },
        { seq: 4, type: 'tool_result', toolCallId: 'call_2', toolName: 'bash', result: 'hi\n', isError: false, durationMs: 12, timestamp: iso(-584) },
        { seq: 5, type: 'status', text: 'Finishing task', timestamp: iso(-583) },
        { seq: 6, type: 'log', text: 'session saved', timestamp: iso(-582) },
        { seq: 7, type: 'complete', text: 'Task completed', timestamp: iso(-580) },
      ],
      usage: { input: 200, output: 80, cacheRead: 20, cacheWrite: 5, totalTokens: 305, cost: 0.0456 },
    },
    {
      id: 'tsk_fail',
      title: 'Failed task',
      prompt: 'Trigger a failure.',
      agentId: 'agt_atlas',
      agentName: 'Atlas',
      status: 'failed',
      createdAt: iso(-900),
      startedAt: iso(-895),
      finishedAt: iso(-890),
      exitCode: 1,
      error: 'provider returned 500',
      sandboxId: 'sb-atlas-1',
      events: [
        { seq: 1, type: 'tool_start', toolCallId: 'call_3', toolName: 'bash', args: { command: 'false' }, timestamp: iso(-894) },
        { seq: 2, type: 'tool_result', toolCallId: 'call_3', toolName: 'bash', result: 'exit status 1', isError: true, durationMs: 4, timestamp: iso(-893) },
        { seq: 3, type: 'error', text: 'provider returned 500', timestamp: iso(-890) },
      ],
      usage: { input: 10, output: 0, cacheRead: 0, cacheWrite: 0, totalTokens: 10, cost: 0 },
    },
    {
      id: 'tsk_queue',
      title: 'Queued task',
      prompt: 'Wait in the queue.',
      agentId: 'agt_atlas',
      agentName: 'Atlas',
      status: 'queued',
      createdAt: iso(-300),
      events: [],
      usage: { input: 0, output: 0, cacheRead: 0, cacheWrite: 0, totalTokens: 0, cost: 0 },
    },
    {
      id: 'tsk_cancel',
      title: 'Cancelled task',
      prompt: 'Cancelled earlier.',
      agentId: 'agt_adam',
      agentName: 'Adam',
      status: 'cancelled',
      createdAt: iso(-1500),
      events: [{ seq: 1, type: 'status', text: 'Cancelled', timestamp: iso(-1490) }],
      usage: { input: 0, output: 0, cacheRead: 0, cacheWrite: 0, totalTokens: 0, cost: 0 },
    },
  ];
}

function clone(value) {
  return JSON.parse(JSON.stringify(value));
}

function statsFor(agents, tasks) {
  const stats = {
    agentsTotal: agents.length, agentsRunning: 0, agentsError: 0,
    tasksTotal: tasks.length, tasksActive: 0, tasksQueued: 0, tasksRunning: 0,
    tasksCompleted: 0, tasksFailed: 0, totalTokens: 0, totalCost: 0,
  };
  for (const a of agents) {
    if (a.status === 'running') stats.agentsRunning++;
    if (a.status === 'error') stats.agentsError++;
  }
  for (const t of tasks) {
    if (t.status === 'queued') stats.tasksQueued++;
    if (t.status === 'running') stats.tasksRunning++;
    if (t.status === 'completed') stats.tasksCompleted++;
    if (t.status === 'failed') stats.tasksFailed++;
    stats.totalTokens += Number(t.usage?.totalTokens || 0);
    stats.totalCost += Number(t.usage?.cost || 0);
  }
  stats.tasksActive = stats.tasksQueued + stats.tasksRunning;
  return stats;
}

async function mockApp(page, options = {}) {
  const state = {
    apiKey: options.apiKey || 'test-key',
    agents: clone(options.agents ?? makeDefaultAgents()),
    tasks: clone(options.tasks ?? makeDefaultTasks()),
    maxParallel: options.maxParallel || 4,
    requests: [],
    failNext: {},
    sse: options.sse || [],
    sseDelayMs: options.sseDelayMs || 0,
    nextTask: 1,
    nextAgent: 1,
    _sseServed: 0,
  };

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
  const taskSummary = (t) => ({ ...t });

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
        for (const msg of state.sse) frames.push(`data: ${JSON.stringify(msg)}\n\n`);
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
        version: '0.1.0',
        stats: statsFor(state.agents, state.tasks),
        agents: state.agents.map(agentView),
        recentTasks: state.tasks.slice(0, 8).map(taskSummary),
        maxParallel: state.maxParallel,
      });
    }
    if (method === 'GET' && url.pathname === '/api/v1/agents') {
      return json(route, 200, { items: state.agents.map(agentView) });
    }
    if (method === 'GET' && url.pathname === '/api/v1/tasks') {
      const agentId = url.searchParams.get('agentId');
      const status = url.searchParams.get('status');
      const items = state.tasks.filter(t => (!agentId || t.agentId === agentId) && (!status || t.status === status)).map(taskSummary);
      return json(route, 200, { items });
    }
    if (method === 'POST' && url.pathname === '/api/v1/tasks') {
      if (!body || !String(body.prompt || '').trim()) return error(route, 400, 'VALIDATION_ERROR', 'prompt is required');
      const agent = state.agents.find(a => a.id === body.agentId) || state.agents[0];
      if (!agent) return error(route, 400, 'NO_AGENT', 'Create an agent before starting a task');
      if (body.agentId && !state.agents.some(a => a.id === body.agentId)) return error(route, 404, 'AGENT_NOT_FOUND', 'Agent not found');
      const prompt = String(body.prompt).trim();
      const title = String(body.title || '').trim() || prompt.split(/\r?\n/)[0].slice(0, 80);
      const task = {
        id: `tsk_new_${state.nextTask++}`,
        title,
        prompt,
        agentId: agent.id,
        agentName: agent.name,
        status: 'queued',
        createdAt: iso(),
        steerOf: '',
        events: [],
        usage: { input: 0, output: 0, cacheRead: 0, cacheWrite: 0, totalTokens: 0, cost: 0 },
      };
      state.tasks.unshift(task);
      return json(route, 201, taskSummary(task));
    }
    const taskMatch = url.pathname.match(/^\/api\/v1\/tasks\/([^/]+)$/);
    if (taskMatch) {
      const id = decodeURIComponent(taskMatch[1]);
      const idx = state.tasks.findIndex(t => t.id === id);
      if (method === 'GET') {
        if (idx < 0) return error(route, 404, 'TASK_NOT_FOUND', 'Task not found');
        return json(route, 200, state.tasks[idx]);
      }
      if (method === 'DELETE') {
        if (idx < 0) return error(route, 404, 'TASK_NOT_FOUND', 'Task not found');
        state.tasks.splice(idx, 1);
        return json(route, 200, { ok: true });
      }
    }
    const cancelMatch = url.pathname.match(/^\/api\/v1\/tasks\/([^/]+)\/cancel$/);
    if (method === 'POST' && cancelMatch) {
      const id = decodeURIComponent(cancelMatch[1]);
      const task = state.tasks.find(t => t.id === id);
      if (!task) return error(route, 404, 'TASK_NOT_FOUND', 'Task not found');
      task.status = 'cancelled';
      task.finishedAt = iso();
      return json(route, 200, taskSummary(task));
    }
    const eventsMatch = url.pathname.match(/^\/api\/v1\/tasks\/([^/]+)\/events$/);
    if (method === 'GET' && eventsMatch) {
      const task = state.tasks.find(t => t.id === decodeURIComponent(eventsMatch[1]));
      if (!task) return error(route, 404, 'TASK_NOT_FOUND', 'Task not found');
      return json(route, 200, { items: task.events || [] });
    }
    if (method === 'POST' && url.pathname === '/api/v1/agents') {
      const data = body || {};
      if (!String(data.name || '').trim()) return error(route, 400, 'VALIDATION_ERROR', 'name is required');
      if (!String(data.image || '').trim()) return error(route, 400, 'VALIDATION_ERROR', 'image is required');
      const agent = {
        id: `agt_new_${state.nextAgent++}`,
        name: String(data.name).trim(),
        role: String(data.role || '').trim(),
        description: String(data.description || '').trim(),
        systemPrompt: String(data.systemPrompt || '').trim(),
        image: String(data.image).trim(),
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
        const next = { ...state.agents[idx], ...data, id: state.agents[idx].id };
        for (const key of ['name', 'role', 'description', 'systemPrompt', 'image']) {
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
    const msgMatch = url.pathname.match(/^\/api\/v1\/agents\/([^/]+)\/messages$/);
    if (method === 'POST' && msgMatch) {
      const id = decodeURIComponent(msgMatch[1]);
      const agent = state.agents.find(a => a.id === id);
      if (!agent) return error(route, 404, 'AGENT_NOT_FOUND', 'Agent not found');
      const message = String(body?.message || '').trim();
      if (!message) return error(route, 400, 'VALIDATION_ERROR', 'message is required');
      const running = state.tasks.find(t => t.agentId === id && t.status === 'running');
      const steer = body?.mode === 'steer' || (body?.mode === 'auto' && running);
      const task = {
        id: `tsk_steer_${state.nextTask++}`,
        title: String(body?.title || '').trim() || message.split(/\r?\n/)[0].slice(0, 80),
        prompt: message,
        agentId: agent.id,
        agentName: agent.name,
        status: 'queued',
        createdAt: iso(),
        steerOf: steer && running ? running.id : '',
        events: [],
        usage: { input: 0, output: 0, cacheRead: 0, cacheWrite: 0, totalTokens: 0, cost: 0 },
      };
      state.tasks.unshift(task);
      return json(route, 201, taskSummary(task));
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
  makeDefaultAgents,
  makeDefaultTasks,
  collectPageErrors,
  iso,
};
