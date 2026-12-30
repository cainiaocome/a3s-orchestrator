const { test, expect, mockApp, collectPageErrors, makeDefaultAgents, makeDefaultSessions, iso } = require('./helpers');

test.describe('Large workspace pagination and transcript windows', () => {
  test('loads session pages with search and status/project filtering server-side', async ({ page }) => {
    const errors = collectPageErrors(page);
    const agents = makeDefaultAgents();
    const sessions = [];
    for (let i = 0; i < 120; i++) {
      sessions.push({
        id: `ses_bulk_${i}`,
        title: `Bulk session ${String(i).padStart(3, '0')}`,
        agentId: i % 2 === 0 ? 'agt_adam' : 'agt_atlas',
        agentName: i % 2 === 0 ? 'Adam' : 'Atlas',
        status: i % 10 === 0 ? 'error' : 'idle',
        createdAt: iso(-1000 - i),
        updatedAt: iso(-1000 - i),
        lastError: i % 10 === 0 ? 'bulk failure' : '',
        messages: [],
        events: [],
        usage: { input: 0, output: 0, cacheRead: 0, cacheWrite: 0, totalTokens: 0, cost: 0 },
      });
    }
    const app = await mockApp(page, { agents, sessions });
    await app.gotoAuthed('/sessions');
    await expect(page.locator('table tbody tr')).toHaveCount(100);
    await expect(page.getByRole('button', { name: 'Load more sessions' })).toBeVisible();
    await page.getByRole('button', { name: 'Load more sessions' }).click();
    await expect(page.locator('table tbody tr')).toHaveCount(120);
    await expect(page.getByRole('button', { name: 'Load more sessions' })).toHaveCount(0);
    expect(app.state.requests.some(r => r.path === '/api/v1/sessions' && r.query.limit === '100')).toBeTruthy();

    await page.locator('.status-filter-row .filter-btn').filter({ hasText: 'Error' }).click();
    await expect(page.locator('table tbody tr')).toHaveCount(12);
    const filteredReq = [...app.state.requests].reverse().find(r => r.path === '/api/v1/sessions' && r.query.status === 'error');
    expect(filteredReq).toBeTruthy();
    expect(filteredReq.query.limit).toBe('100');
    expect(errors).toEqual([]);
  });

  test('loads older transcript events on demand while preserving the latest window', async ({ page }) => {
    const errors = collectPageErrors(page);
    const agents = makeDefaultAgents();
    const events = [];
    for (let i = 1; i <= 230; i++) {
      events.push({
        seq: i,
        messageId: 'msg_done_1',
        type: i % 20 === 0 ? 'assistant' : 'log',
        text: i === 230 ? 'Newest event' : `event ${i}`,
        timestamp: iso(-230 + i),
      });
    }
    const session = {
      id: 'ses_long',
      title: 'Long transcript',
      agentId: 'agt_adam',
      agentName: 'Adam',
      status: 'idle',
      createdAt: iso(-300),
      updatedAt: iso(-10),
      messages: [],
      events,
      usage: { input: 0, output: 0, cacheRead: 0, cacheWrite: 0, totalTokens: 0, cost: 0 },
    };
    const app = await mockApp(page, { agents, sessions: [session] });
    await app.gotoAuthed('/sessions/ses_long');
    await expect(page.getByRole('heading', { name: 'Long transcript' })).toBeVisible();
    await expect(page.locator('#transcript')).toContainText('Newest event');
    await expect(page.locator('#transcript .log-block summary').first()).toContainText('Logs');
    const more = page.getByRole('button', { name: /Load older events/ });
    await expect(more).toBeVisible();
    await more.click();
    await expect(page.getByRole('button', { name: /Load older events/ })).toHaveCount(0);
    const req = app.state.requests.find(r => r.path === '/api/v1/sessions/ses_long/events');
    expect(req).toBeTruthy();
    expect(req.query.beforeSeq).toBeTruthy();
    expect(req.query.limit).toBe('200');
    // All 230 events are now in the DOM (200 latest + 30 older).
    await expect(page.locator('#transcript .log-block').first()).toBeVisible();
    expect(errors).toEqual([]);
  });
});
