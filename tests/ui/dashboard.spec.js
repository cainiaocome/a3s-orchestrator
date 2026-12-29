const { test, expect, mockApp, collectPageErrors } = require('./helpers');

test.describe('Dashboard, navigation, theme and empty states', () => {
  test('renders summary stats, agents and recent activity from the API', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/');
    await expect(page.locator('.stat-card').filter({ hasText: 'Agents online' })).toContainText('1 / 2');
    await expect(page.locator('.stat-card').filter({ hasText: 'Active tasks' }).locator('.stat-value')).toHaveText('2');
    await expect(page.locator('.stat-card').filter({ hasText: 'Completed' }).locator('.stat-value')).toHaveText('1');
    await expect(page.locator('.stat-card').filter({ hasText: 'Tokens used' })).toContainText('475');
    await expect(page.locator('.agent-card').filter({ hasText: 'Adam' })).toBeVisible();
    await expect(page.locator('.agent-card').filter({ hasText: 'Atlas' })).toBeVisible();
    await expect(page.getByText('Recent activity')).toBeVisible();
    await expect(page.locator('table tbody tr')).toHaveCount(5);
    await expect(page.locator('.kv-row').filter({ hasText: 'Parallel cap' })).toContainText('4 tasks');
    expect(errors).toEqual([]);
  });

  test('navigates between dashboard, swarm, tasks and settings', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/');

    await page.getByRole('link', { name: 'View swarm' }).click();
    await expect(page).toHaveURL(/\/swarm$/);
    await expect(page.locator('.topbar h1')).toHaveText('Swarm');
    await expect(page.getByRole('heading', { name: 'Agents' })).toBeVisible();
    await expect(page.locator('.agent-card').filter({ hasText: 'Adam' })).toContainText('sb-adam-1');
    await expect(page.locator('.agent-card').filter({ hasText: 'Adam' })).toContainText('3 env · 2 files');

    await page.getByRole('link', { name: /^Tasks/ }).click();
    await expect(page).toHaveURL(/\/tasks$/);
    await expect(page.locator('.topbar h1')).toHaveText('Tasks');
    await expect(page.getByRole('heading', { name: 'Task queue' })).toBeVisible();
    await expect(page.locator('table tbody tr')).toHaveCount(5);

    await page.getByRole('link', { name: 'Settings' }).click();
    await expect(page).toHaveURL(/\/settings$/);
    await expect(page.locator('.topbar h1')).toHaveText('Settings');
    await expect(page.getByRole('heading', { name: 'Connection' })).toBeVisible();
    await expect(page.locator('.code-snippet')).toContainText('ORCHESTRATOR_API_KEY');
    await expect(page.locator('.code-snippet')).toContainText('/api/v1/agents');

    await page.getByRole('link', { name: 'Dashboard' }).click();
    await expect(page).toHaveURL(/\/$/);
    await expect(page.locator('.topbar h1')).toHaveText('Command center');
    expect(errors).toEqual([]);
  });

  test('supports deep links and browser back/forward', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/tasks/tsk_done');
    await expect(page.locator('.topbar h1')).toHaveText('Task');
    await expect(page.getByRole('heading', { name: 'Completed task' })).toBeVisible();
    await page.getByRole('link', { name: 'All tasks' }).click();
    await expect(page).toHaveURL(/\/tasks$/);
    await page.goBack();
    await expect(page).toHaveURL(/\/tasks\/tsk_done$/);
    await expect(page.getByRole('heading', { name: 'Completed task' })).toBeVisible();
    expect(errors).toEqual([]);
  });

  test('renders empty states and disables task creation without agents', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page, { agents: [], tasks: [] });
    await app.gotoAuthed('/');
    await expect(page.getByRole('heading', { name: 'Build your swarm' })).toBeVisible();
    await expect(page.getByRole('heading', { name: 'No tasks yet' })).toBeVisible();
    await expect(page.locator('.topbar').getByRole('button', { name: 'New task' })).toBeDisabled();
    await expect(page.getByRole('button', { name: 'Launch a task' })).toBeDisabled();
    await expect(page.locator('.sidebar')).toContainText('No agents yet');

    await page.getByRole('link', { name: /^Swarm/ }).click();
    await expect(page.getByRole('heading', { name: 'No agents configured' })).toBeVisible();
    await page.getByRole('link', { name: /^Tasks/ }).click();
    await expect(page.getByRole('heading', { name: 'No tasks yet' })).toBeVisible();
    await expect(page.locator('.topbar').getByRole('button', { name: 'New task' })).toBeDisabled();
    expect(errors).toEqual([]);
  });

  test('toggles theme and persists the choice across reload', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/');
    await expect(page.locator('html')).not.toHaveClass(/light/);
    await page.getByRole('button', { name: 'Light' }).click();
    await expect(page.locator('html')).toHaveClass(/light/);
    expect(await page.evaluate(() => localStorage.getItem('a3s-theme'))).toBe('light');
    await page.reload();
    await expect(page.locator('html')).toHaveClass(/light/);
    await page.getByRole('button', { name: 'Dark' }).click();
    await expect(page.locator('html')).not.toHaveClass(/light/);
    expect(await page.evaluate(() => localStorage.getItem('a3s-theme'))).toBe('dark');
    expect(errors).toEqual([]);
  });

  test('refresh reloads agents and tasks and shows a toast', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/');
    const before = app.state.requests.filter(r => r.method === 'GET' && (r.path === '/api/v1/overview' || r.path === '/api/v1/tasks')).length;
    app.state.agents[1].status = 'running';
    await page.getByRole('button', { name: 'Refresh' }).click();
    await expect(page.locator('.toast')).toContainText('Refreshed');
    await expect(page.locator('.stat-card').filter({ hasText: 'Agents online' })).toContainText('2 / 2');
    const after = app.state.requests.filter(r => r.method === 'GET' && (r.path === '/api/v1/overview' || r.path === '/api/v1/tasks')).length;
    expect(after).toBeGreaterThanOrEqual(before + 2);
    expect(errors).toEqual([]);
  });
});
