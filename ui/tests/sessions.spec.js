const { test, expect, mockApp, collectPageErrors } = require('./helpers');

test.describe('Session launch modal and session list', () => {
  test('starts a session from an agent page and navigates to it', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/agents/agt_adam');
    await expect(page.locator('.detail-title h2')).toHaveText('Adam');
    await expect(page.locator('.breadcrumbs')).toContainText('A3S Core');
    await page.locator('.project-detail-head').getByRole('button', { name: 'New session' }).click();
    await expect(page.getByRole('dialog')).toBeVisible();
    await expect(page.getByRole('heading', { name: 'Start a session' })).toBeVisible();
    await expect(page.locator('#session-agent-summary')).toContainText('Adam');
    await expect(page.locator('#session-agent')).toHaveValue('agt_adam');
    await page.locator('#session-title').fill('Ship the release');
    await page.locator('#session-message').fill('Run the smoke tests and report back.');
    await page.getByRole('button', { name: 'Start session' }).click();

    await expect(page.getByRole('dialog')).toHaveCount(0, { timeout: 5000 });
    await expect(page.locator('.toast')).toContainText('Session started');
    await expect(page).toHaveURL(/\/sessions\/ses_new_1$/);
    await expect(page.locator('.topbar h1')).toHaveText('Session');
    await expect(page.getByRole('heading', { name: 'Ship the release' })).toBeVisible();
    await expect(page.locator('.prompt-bubble')).toContainText('Run the smoke tests and report back.');

    const req = app.lastRequest('POST', '/api/v1/sessions');
    expect(req).toBeTruthy();
    expect(req.headers['x-api-key']).toBe('test-key');
    expect(req.body).toEqual({
      agentId: 'agt_adam',
      title: 'Ship the release',
      message: 'Run the smoke tests and report back.',
    });
    expect(errors).toEqual([]);
  });

  test('drills down project -> agent -> session and locks the agent in the modal', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/projects/prj_core');
    const atlas = page.locator('.agent-card').filter({ hasText: 'Atlas' });
    await expect(atlas.getByRole('button', { name: 'New session' })).toHaveCount(0);
    await atlas.getByRole('link', { name: /Open agent/ }).click();
    await expect(page).toHaveURL(/\/agents\/agt_atlas$/);
    await expect(page.locator('.detail-title h2')).toHaveText('Atlas');
    await expect(page.locator('.project-section table tbody tr')).toHaveCount(2);
    await page.locator('.project-detail-head').getByRole('button', { name: 'New session' }).click();
    await expect(page.getByRole('dialog')).toBeVisible();
    await expect(page.locator('#session-agent-summary')).toContainText('Atlas');
    await expect(page.locator('#session-agent')).toHaveValue('agt_atlas');
    await page.locator('#session-message').fill('Review this pull request.');
    await page.getByRole('button', { name: 'Start session' }).click();
    await expect(page).toHaveURL(/\/sessions\/ses_new_1$/);
    const req = app.lastRequest('POST', '/api/v1/sessions');
    expect(req.body.agentId).toBe('agt_atlas');
    expect(req.body.title).toBe('');
    await expect(page.locator('.session-side')).toContainText('Atlas');
    expect(errors).toEqual([]);
  });

  test('creates an idle session when the opening message is empty', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/sessions');
    await expect(page.getByRole('button', { name: 'New session' })).toHaveCount(0);
    await page.goto('/agents/agt_adam');
    await page.locator('.project-detail-head').getByRole('button', { name: 'New session' }).click();
    await page.locator('#session-title').fill('Empty session');
    await page.getByRole('button', { name: 'Start session' }).click();
    await expect(page.getByRole('dialog')).toHaveCount(0);
    await expect(page.locator('.toast')).toContainText('Session created');
    await expect(page).toHaveURL(/\/sessions\/ses_new_1$/);
    await expect(page.getByRole('heading', { name: 'Empty session' })).toBeVisible();
    const req = app.lastRequest('POST', '/api/v1/sessions');
    expect(req.body).toEqual({ agentId: 'agt_adam', title: 'Empty session', message: '' });
    expect(errors).toEqual([]);
  });

  test('keeps the session modal open on API errors and preserves drafts', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/agents/agt_adam');
    app.state.failNext['POST /api/v1/sessions'] = { status: 500, body: { code: 'STORE_ERROR', message: 'store unavailable' } };
    await page.locator('.project-detail-head').getByRole('button', { name: 'New session' }).click();
    await expect(page.getByRole('dialog')).toBeVisible();
    await page.locator('#session-title').fill('Will fail');
    await page.locator('#session-message').fill('Will fail on the server.');
    await page.getByRole('button', { name: 'Start session' }).click();
    await expect(page.locator('.form-error')).toHaveText('store unavailable');
    await expect(page.getByRole('dialog')).toBeVisible();
    await expect(page.locator('#session-message')).toHaveValue('Will fail on the server.');
    await expect(page.locator('#session-agent')).toHaveValue('agt_adam');
    await expect(page.getByRole('button', { name: 'Start session' })).toBeEnabled();
    expect(errors).toEqual([]);
  });

  test('session modal closes via backdrop but not when clicking inside it', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/agents/agt_adam');
    await page.locator('.project-detail-head').getByRole('button', { name: 'New session' }).click();
    await expect(page.getByRole('dialog')).toBeVisible();
    await page.locator('#session-title').click();
    await expect(page.getByRole('dialog')).toBeVisible();
    await page.locator('.modal-backdrop').click({ position: { x: 4, y: 4 } });
    await expect(page.getByRole('dialog')).toHaveCount(0);
    expect(errors).toEqual([]);
  });

  test('session modal remains usable when the viewport is short', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await page.setViewportSize({ width: 390, height: 380 });
    await app.gotoAuthed('/agents/agt_adam');
    await page.locator('.project-detail-head').getByRole('button', { name: 'New session' }).click();
    await expect(page.getByRole('dialog')).toBeVisible();
    const metrics = await page.evaluate(() => {
      const body = document.querySelector('.modal-body');
      const foot = document.querySelector('.modal-foot');
      return {
        scrollable: body.scrollHeight > body.clientHeight,
        footVisible: foot.getBoundingClientRect().bottom <= innerHeight + 1,
        modalVisible: document.querySelector('.modal').getBoundingClientRect().bottom <= innerHeight + 1,
      };
    });
    expect(metrics.scrollable).toBeTruthy();
    expect(metrics.footVisible).toBeTruthy();
    expect(metrics.modalVisible).toBeTruthy();
    await page.locator('#session-message').scrollIntoViewIfNeeded();
    await page.locator('#session-message').fill('Usable on a short viewport.');
    await page.getByRole('button', { name: 'Start session' }).click();
    await expect(page).toHaveURL(/\/sessions\/ses_new_1$/);
    expect(errors).toEqual([]);
  });

  test('filters sessions by status and opens a session from the table', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/sessions');
    await expect(page.locator('table tbody tr')).toHaveCount(5);
    const filter = (name) => page.locator('.status-filter-row .filter-btn').filter({ hasText: name });
    const rows = page.locator('table tbody tr');

    await filter('Running').click();
    await expect(rows).toHaveCount(1);
    await expect(rows.first()).toContainText('Running session');
    await filter('Queued').click();
    await expect(rows).toHaveCount(1);
    await expect(rows.first()).toContainText('Queued session');
    await filter('Error').click();
    await expect(rows).toHaveCount(1);
    await expect(rows.first()).toContainText('Failed session');
    await filter('Idle').click();
    await expect(rows).toHaveCount(2);
    await expect(rows.first()).toContainText('Completed session');
    await filter('All').click();
    await expect(rows).toHaveCount(5);

    await page.locator('table tbody tr').filter({ hasText: 'Completed session' }).click();
    await expect(page).toHaveURL(/\/sessions\/ses_done$/);
    await expect(page.getByRole('heading', { name: 'Completed session' })).toBeVisible();
    expect(errors).toEqual([]);
  });

  test('filtered empty view allows switching back to all sessions', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page, {
      sessions: [{
        id: 'ses_only',
        title: 'Only idle',
        agentId: 'agt_adam',
        agentName: 'Adam',
        status: 'idle',
        createdAt: new Date().toISOString(),
        updatedAt: new Date().toISOString(),
        messages: [],
        events: [],
        usage: {},
      }],
    });
    await app.gotoAuthed('/sessions');
    await page.locator('.status-filter-row .filter-btn').filter({ hasText: 'Error' }).click();
    await expect(page.getByRole('heading', { name: 'No sessions in this view' })).toBeVisible();
    await page.locator('.status-filter-row .filter-btn').filter({ hasText: 'All' }).click();
    await expect(page.locator('table tbody tr')).toHaveCount(1);
    expect(errors).toEqual([]);
  });
});
