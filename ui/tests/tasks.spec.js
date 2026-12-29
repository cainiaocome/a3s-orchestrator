const { test, expect, mockApp, collectPageErrors } = require('./helpers');

test.describe('Task launch modal and task list', () => {
  test('launches a task from the Start task button and navigates to the new task', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/');
    await page.locator('.topbar').getByRole('button', { name: 'New task' }).click();
    await expect(page.getByRole('dialog')).toBeVisible();
    await expect(page.getByRole('heading', { name: 'Launch a task' })).toBeVisible();

    await expect(page.locator('#task-agent')).toHaveValue('agt_adam');
    await page.locator('#task-title').fill('Ship the release');
    await page.locator('#task-prompt').fill('Run the smoke tests and report back.');
    await page.getByRole('button', { name: 'Start task' }).click();

    await expect(page.getByRole('dialog')).toHaveCount(0, { timeout: 5000 });
    await expect(page.locator('.toast')).toContainText('Task queued');
    await expect(page).toHaveURL(/\/tasks\/tsk_new_1$/);
    await expect(page.locator('.topbar h1')).toHaveText('Task');
    await expect(page.getByRole('heading', { name: 'Ship the release' })).toBeVisible();
    await expect(page.locator('.prompt-bubble')).toContainText('Run the smoke tests and report back.');

    const req = app.lastRequest('POST', '/api/v1/tasks');
    expect(req).toBeTruthy();
    expect(req.headers['x-api-key']).toBe('test-key');
    expect(req.body).toEqual({
      agentId: 'agt_adam',
      title: 'Ship the release',
      prompt: 'Run the smoke tests and report back.',
    });
    expect(errors).toEqual([]);
  });

  test('Run task on an agent card selects that agent and submits it', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/swarm');
    const atlas = page.locator('.agent-card').filter({ hasText: 'Atlas' });
    await atlas.getByRole('button', { name: 'Run task' }).click();
    await expect(page.getByRole('dialog')).toBeVisible();
    await expect(page.locator('#task-agent')).toHaveValue('agt_atlas');
    await page.locator('#task-prompt').fill('Review this pull request.');
    await page.getByRole('button', { name: 'Start task' }).click();
    await expect(page).toHaveURL(/\/tasks\/tsk_new_1$/);
    const req = app.lastRequest('POST', '/api/v1/tasks');
    expect(req.body.agentId).toBe('agt_atlas');
    expect(req.body.title).toBe('');
    await expect(page.locator('.task-side')).toContainText('Atlas');
    expect(errors).toEqual([]);
  });

  test('validates empty prompt and keeps task modal open on API errors', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/');
    await page.getByRole('button', { name: 'Launch a task' }).click();
    await expect(page.getByRole('dialog')).toBeVisible();

    await page.locator('#task-prompt').fill('   ');
    await page.getByRole('button', { name: 'Start task' }).click();
    await expect(page.locator('.form-error')).toHaveText('Please write a prompt.');
    expect(app.state.requests.filter(r => r.method === 'POST' && r.path === '/api/v1/tasks')).toHaveLength(0);

    app.state.failNext['POST /api/v1/tasks'] = { status: 500, body: { code: 'STORE_ERROR', message: 'queue full' } };
    await page.locator('#task-prompt').fill('Will fail on the server.');
    await page.getByRole('button', { name: 'Start task' }).click();
    await expect(page.locator('.form-error')).toHaveText('queue full');
    await expect(page.getByRole('dialog')).toBeVisible();
    await expect(page.locator('#task-prompt')).toHaveValue('Will fail on the server.');
    await expect(page.locator('#task-agent')).toHaveValue('agt_adam');
    await expect(page.getByRole('button', { name: 'Start task' })).toBeEnabled();
    expect(errors).toEqual([]);
  });

  test('task modal closes via backdrop but not when clicking inside it', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/');
    await page.getByRole('button', { name: 'Launch a task' }).click();
    await expect(page.getByRole('dialog')).toBeVisible();
    await page.locator('#task-title').click();
    await expect(page.getByRole('dialog')).toBeVisible();
    await page.locator('.modal-backdrop').click({ position: { x: 4, y: 4 } });
    await expect(page.getByRole('dialog')).toHaveCount(0);
    expect(errors).toEqual([]);
  });

  test('task modal remains usable when the viewport is short', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await page.setViewportSize({ width: 390, height: 380 });
    await app.gotoAuthed('/');
    await page.getByRole('button', { name: 'Launch a task' }).click();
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
    await page.locator('#task-prompt').scrollIntoViewIfNeeded();
    await page.locator('#task-prompt').fill('Usable on a short viewport.');
    await page.getByRole('button', { name: 'Start task' }).click();
    await expect(page).toHaveURL(/\/tasks\/tsk_new_1$/);
    expect(errors).toEqual([]);
  });

  test('filters tasks by status and opens a task from the table', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/tasks');
    await expect(page.locator('table tbody tr')).toHaveCount(5);
    const filter = (name) => page.locator('.filter-btn').filter({ hasText: name });
    const rows = page.locator('table tbody tr');

    await filter('Running').click();
    await expect(rows).toHaveCount(1);
    await expect(rows.first()).toContainText('Running task');
    await filter('Queued').click();
    await expect(rows).toHaveCount(1);
    await expect(rows.first()).toContainText('Queued task');
    await filter('Completed').click();
    await expect(rows).toHaveCount(1);
    await expect(rows.first()).toContainText('Completed task');
    await filter('Failed').click();
    await expect(rows).toHaveCount(1);
    await expect(rows.first()).toContainText('Failed task');
    await filter('Cancelled').click();
    await expect(rows).toHaveCount(1);
    await expect(rows.first()).toContainText('Cancelled task');
    await filter('All').click();
    await expect(rows).toHaveCount(5);

    await page.locator('table tbody tr').filter({ hasText: 'Completed task' }).click();
    await expect(page).toHaveURL(/\/tasks\/tsk_done$/);
    await expect(page.getByRole('heading', { name: 'Completed task' })).toBeVisible();
    expect(errors).toEqual([]);
  });

  test('filtered empty view allows switching back to all tasks', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page, {
      tasks: [{
        id: 'tsk_only',
        title: 'Only completed',
        prompt: 'done',
        agentId: 'agt_adam',
        agentName: 'Adam',
        status: 'completed',
        createdAt: new Date().toISOString(),
        events: [],
        usage: {},
      }],
    });
    await app.gotoAuthed('/tasks');
    await page.locator('.filter-btn').filter({ hasText: 'Failed' }).click();
    await expect(page.getByRole('heading', { name: 'No tasks in this view' })).toBeVisible();
    await page.locator('.filter-btn').filter({ hasText: 'All' }).click();
    await expect(page.locator('table tbody tr')).toHaveCount(1);
    expect(errors).toEqual([]);
  });
});
