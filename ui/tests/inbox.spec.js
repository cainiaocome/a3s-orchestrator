const { test, expect, mockApp, collectPageErrors, makeDefaultAgents } = require('./helpers');

test.describe('Inbox and attention view', () => {
  test('shows failed, queued and running sessions and retries a failed session', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/');
    await expect(page.locator('.sidebar .nav-item').filter({ hasText: 'Inbox' }).locator('.nav-count')).toHaveText('1');
    await page.locator('.sidebar .nav-item').filter({ hasText: 'Inbox' }).click();
    await expect(page).toHaveURL(/\/inbox$/);
    await expect(page.locator('.topbar h1')).toHaveText('Inbox');
    const failed = page.locator('.inbox-item.failed').filter({ hasText: 'Failed session' });
    await expect(failed).toContainText('provider returned 500');
    await expect(failed).toContainText('A3S Core');
    await expect(page.locator('.inbox-item.waiting')).toContainText('Queued session');
    await expect(page.locator('.inbox-item.running')).toContainText('Running session');

    await failed.getByRole('button', { name: 'Retry' }).click();
    await expect(page.locator('.toast')).toContainText('Retry queued');
    const req = app.lastRequest('POST', '/api/v1/sessions/ses_fail/messages');
    expect(req).toBeTruthy();
    expect(req.body).toEqual({ message: 'Trigger a failure.', mode: 'auto' });
    await expect(page).toHaveURL(/\/sessions\/ses_fail$/);
    expect(errors).toEqual([]);
  });

  test('shows agent sandbox errors and opens the project', async ({ page }) => {
    const errors = collectPageErrors(page);
    const agents = makeDefaultAgents();
    agents[1].status = 'error';
    agents[1].lastError = 'sandbox start failed';
    const app = await mockApp(page, { agents, sessions: [] });
    await app.gotoAuthed('/inbox');
    const item = page.locator('.inbox-item.failed').filter({ hasText: 'Atlas sandbox error' });
    await expect(item).toContainText('sandbox start failed');
    await expect(item).toContainText('A3S Core');
    await expect(page.locator('.sidebar .nav-item').filter({ hasText: 'Inbox' }).locator('.nav-count')).toHaveText('1');
    await item.getByRole('link', { name: 'Open project' }).click();
    await expect(page).toHaveURL(/\/projects\/prj_core$/);
    expect(errors).toEqual([]);
  });

  test('shows Inbox zero when there is nothing needing attention', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page, { projects: [], agents: [], sessions: [] });
    await app.gotoAuthed('/inbox');
    await expect(page.getByRole('heading', { name: 'Inbox zero' })).toBeVisible();
    expect(errors).toEqual([]);
  });
});
