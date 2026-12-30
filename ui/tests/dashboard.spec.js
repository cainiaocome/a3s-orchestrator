const { test, expect, mockApp, collectPageErrors } = require('./helpers');

test.describe('Dashboard, navigation, theme and empty states', () => {
  test('renders summary stats, projects, agents and recent sessions from the API', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/');
    await expect(page.locator('.stat-card').filter({ hasText: 'Agents online' })).toContainText('1 / 2');
    await expect(page.locator('.stat-card').filter({ hasText: 'Active sessions' }).locator('.stat-value')).toHaveText('2');
    await expect(page.locator('.stat-card').filter({ hasText: 'Total sessions' }).locator('.stat-value')).toHaveText('5');
    await expect(page.locator('.stat-card').filter({ hasText: 'Tokens used' })).toContainText('475');
    await expect(page.locator('.project-card')).toHaveCount(2);
    const core = page.locator('.project-card').filter({ hasText: 'A3S Core' });
    await expect(core).toBeVisible();
    await expect(core).toContainText('Adam');
    await expect(core).toContainText('Atlas');
    await expect(core).toContainText('1/2 agents online');
    await expect(page.locator('.project-card').filter({ hasText: 'Research Lab' })).toContainText('No agents in this project yet.');
    await expect(page.getByText('Recent sessions')).toBeVisible();
    await expect(page.locator('table tbody tr')).toHaveCount(5);
    await expect(page.locator('.kv-row').filter({ hasText: 'Parallel cap' })).toContainText('4 runs');
    await expect(page.locator('.kv-row').filter({ hasText: 'Projects' })).toContainText('2 configured');
    expect(errors).toEqual([]);
  });

  test('navigates between dashboard, projects, project detail, sessions and settings', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/');

    await page.getByRole('link', { name: 'View projects' }).click();
    await expect(page).toHaveURL(/\/projects$/);
    await expect(page.locator('.topbar h1')).toHaveText('Projects');
    await expect(page.locator('.page-toolbar')).toContainText('2 projects grouping 2 agents');
    await expect(page.locator('.project-card')).toHaveCount(2);

    await page.locator('.project-card').filter({ hasText: 'A3S Core' }).getByRole('link', { name: /Open project/ }).click();
    await expect(page).toHaveURL(/\/projects\/prj_core$/);
    await expect(page.locator('.topbar h1')).toHaveText('Project');
    await expect(page.getByRole('heading', { name: 'A3S Core', level: 2 })).toBeVisible();
    await expect(page.getByRole('heading', { name: 'Agents', level: 2 })).toBeVisible();
    await expect(page.locator('.agent-card').filter({ hasText: 'Adam' })).toContainText('sb-adam-1');
    await expect(page.locator('.agent-card').filter({ hasText: 'Adam' })).toContainText('3 env · 2 files');
    await expect(page.locator('.agent-card').filter({ hasText: 'Adam' })).toContainText('/opt/a3s/agent/run');
    await expect(page.locator('.agent-card').filter({ hasText: 'Adam' })).toContainText('3 owned');
    await expect(page.locator('.project-section table')).toHaveCount(0);
    await expect(page.getByRole('button', { name: 'New session' })).toHaveCount(0);
    await expect(page.locator('.project-detail-head').getByRole('button', { name: 'Add agent' })).toBeVisible();

    await page.getByRole('link', { name: /^Sessions/ }).click();
    await expect(page).toHaveURL(/\/sessions$/);
    await expect(page.locator('.topbar h1')).toHaveText('Sessions');
    await expect(page.locator('.page-toolbar')).toContainText('Sessions are owned by agents');
    await expect(page.locator('table tbody tr')).toHaveCount(5);
    await expect(page.locator('.project-filter-row')).toContainText('A3S Core');

    await page.getByRole('link', { name: 'Settings' }).click();
    await expect(page).toHaveURL(/\/settings$/);
    await expect(page.locator('.topbar h1')).toHaveText('Settings');
    await expect(page.getByRole('heading', { name: 'Connection' })).toBeVisible();
    await expect(page.locator('.code-snippet')).toContainText('ORCHESTRATOR_API_KEY');
    await expect(page.locator('.code-snippet')).toContainText('/api/v1/projects');
    await expect(page.locator('.code-snippet')).toContainText('/api/v1/sessions');

    await page.getByRole('link', { name: 'Dashboard' }).click();
    await expect(page).toHaveURL(/\/$/);
    await expect(page.locator('.topbar h1')).toHaveText('Command center');
    expect(errors).toEqual([]);
  });

  test('supports deep links and browser back/forward', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/sessions/ses_done');
    await expect(page.locator('.topbar h1')).toHaveText('Session');
    await expect(page.getByRole('heading', { name: 'Completed session' })).toBeVisible();
    await expect(page.locator('.breadcrumbs')).toContainText('A3S Core');
    await expect(page.locator('.breadcrumbs')).toContainText('Adam');
    await page.locator('.sidebar .nav-item').filter({ hasText: 'Sessions' }).click();
    await expect(page).toHaveURL(/\/sessions$/);
    await page.goBack();
    await expect(page).toHaveURL(/\/sessions\/ses_done$/);
    await expect(page.getByRole('heading', { name: 'Completed session' })).toBeVisible();
    expect(errors).toEqual([]);
  });

  test('renders empty states with hierarchy-preserving actions', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page, { projects: [], agents: [], sessions: [] });
    await app.gotoAuthed('/');
    await expect(page.getByRole('heading', { name: 'Create your first project' })).toBeVisible();
    await expect(page.getByRole('heading', { name: 'No sessions yet' })).toBeVisible();
    await expect(page.locator('.hero').getByRole('button', { name: 'New project' })).toBeVisible();
    await expect(page.getByRole('button', { name: 'New session' })).toHaveCount(0);
    await expect(page.getByRole('button', { name: 'Add agent' })).toHaveCount(0);
    await expect(page.locator('.sidebar')).toContainText('No projects yet');
    await expect(page.locator('.sidebar').getByRole('button', { name: 'Add agent' })).toHaveCount(0);

    await page.getByRole('link', { name: /^Projects/ }).click();
    await expect(page.getByRole('heading', { name: 'No projects yet' })).toBeVisible();
    await expect(page.getByRole('button', { name: 'Add agent' })).toHaveCount(0);
    await page.getByRole('link', { name: /^Sessions/ }).click();
    await expect(page.getByRole('heading', { name: 'No sessions yet' })).toBeVisible();
    await expect(page.getByRole('button', { name: 'New session' })).toHaveCount(0);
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

  test('refresh reloads agents and sessions and shows a toast', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/');
    const before = app.state.requests.filter(r => r.method === 'GET' && (r.path === '/api/v1/overview' || r.path === '/api/v1/sessions')).length;
    app.state.agents[1].status = 'running';
    await page.getByRole('button', { name: 'Refresh' }).click();
    await expect(page.locator('.toast')).toContainText('Refreshed');
    await expect(page.locator('.stat-card').filter({ hasText: 'Agents online' })).toContainText('2 / 2');
    const after = app.state.requests.filter(r => r.method === 'GET' && (r.path === '/api/v1/overview' || r.path === '/api/v1/sessions')).length;
    expect(after).toBeGreaterThanOrEqual(before + 2);
    expect(errors).toEqual([]);
  });
});
