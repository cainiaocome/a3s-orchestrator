const { test, expect, mockApp, collectPageErrors } = require('./helpers');

test.describe('Projects, project swarms and agent grouping', () => {
  test('creates a project from the Projects page and opens its detail view', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/projects');
    await expect(page.locator('.project-card')).toHaveCount(2);

    await page.locator('.page-toolbar').getByRole('button', { name: 'New project' }).click();
    await expect(page.getByRole('dialog')).toBeVisible();
    await expect(page.getByRole('heading', { name: 'New project' })).toBeVisible();
    await page.locator('#project-name').fill('Mobile App');
    await page.locator('#project-desc').fill('Ship the mobile client.');
    await page.getByRole('button', { name: 'Create project' }).click();

    await expect(page.getByRole('dialog')).toHaveCount(0);
    await expect(page.locator('.toast')).toContainText('Project created');
    await expect(page).toHaveURL(/\/projects\/prj_new_1$/);
    await expect(page.getByRole('heading', { name: 'Mobile App', level: 2 })).toBeVisible();
    await expect(page.locator('.project-detail-title')).toContainText('Ship the mobile client.');
    await expect(page.getByRole('heading', { name: 'No agents in this project' })).toBeVisible();
    const req = app.lastRequest('POST', '/api/v1/projects');
    expect(req).toBeTruthy();
    expect(req.body).toEqual({ name: 'Mobile App', description: 'Ship the mobile client.' });
    expect(errors).toEqual([]);
  });

  test('validates project name and keeps the project modal draft on API errors', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/projects');
    await page.locator('.page-toolbar').getByRole('button', { name: 'New project' }).click();
    await page.locator('#project-name').fill('   ');
    await page.getByRole('button', { name: 'Create project' }).click();
    await expect(page.locator('.form-error')).toContainText('Project name is required.');
    expect(app.state.requests.filter(r => r.method === 'POST' && r.path === '/api/v1/projects')).toHaveLength(0);

    app.state.failNext['POST /api/v1/projects'] = { status: 400, body: { code: 'VALIDATION_ERROR', message: 'a project with this name already exists' } };
    await page.locator('#project-name').fill('A3S Core');
    await page.locator('#project-desc').fill('Keep this draft');
    await page.getByRole('button', { name: 'Create project' }).click();
    await expect(page.locator('.form-error')).toHaveText('a project with this name already exists');
    await expect(page.getByRole('dialog')).toBeVisible();
    await expect(page.locator('#project-name')).toHaveValue('A3S Core');
    await expect(page.locator('#project-desc')).toHaveValue('Keep this draft');
    expect(errors).toEqual([]);
  });

  test('edits a project and updates its cards and sidebar', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/projects/prj_lab');
    await page.locator('.project-detail-head').getByRole('button', { name: 'Edit' }).click();
    await expect(page.getByRole('heading', { name: 'Edit project' })).toBeVisible();
    await expect(page.locator('#project-name')).toHaveValue('Research Lab');
    await expect(page.locator('#project-desc')).toHaveValue('Experiments and prototypes.');

    await page.locator('#project-name').fill('Applied Research');
    await page.locator('#project-desc').fill('Updated lab description.');
    await page.getByRole('button', { name: 'Save changes' }).click();
    await expect(page.locator('.toast')).toContainText('Project updated');
    await expect(page.locator('.project-detail-title h2')).toHaveText('Applied Research');
    await expect(page.locator('.project-detail-title')).toContainText('Updated lab description.');
    await expect(page.locator('.sidebar')).toContainText('Applied Research');
    const req = app.lastRequest('PATCH', '/api/v1/projects/prj_lab');
    expect(req.body).toEqual({ name: 'Applied Research', description: 'Updated lab description.' });
    expect(errors).toEqual([]);
  });

  test('deletes an empty project and prevents deleting a project with agents', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/projects');

    const lab = page.locator('.project-card').filter({ hasText: 'Research Lab' });
    page.once('dialog', dialog => dialog.dismiss());
    await lab.getByRole('button', { name: 'Delete project' }).click();
    await expect(lab).toBeVisible();
    expect(app.state.requests.some(r => r.method === 'DELETE' && r.path === '/api/v1/projects/prj_lab')).toBeFalsy();

    page.once('dialog', dialog => dialog.accept());
    await lab.getByRole('button', { name: 'Delete project' }).click();
    await expect(page.locator('.toast')).toContainText('Project deleted');
    await expect(page.locator('.project-card')).toHaveCount(1);
    expect(app.lastRequest('DELETE', '/api/v1/projects/prj_lab')).toBeTruthy();

    const core = page.locator('.project-card').filter({ hasText: 'A3S Core' });
    page.once('dialog', dialog => dialog.accept());
    await core.getByRole('button', { name: 'Delete project' }).click();
    await expect(page.locator('.toast.error')).toContainText("Move or delete the project's agents");
    await expect(page.locator('.project-card').filter({ hasText: 'A3S Core' })).toBeVisible();
    expect(errors).toEqual([]);
  });

  test('deletes the currently open project and navigates back to projects', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/projects/prj_lab');
    page.once('dialog', dialog => dialog.accept());
    await page.locator('.project-detail-head').getByRole('button', { name: 'Delete' }).click();
    await expect(page.locator('.toast')).toContainText('Project deleted');
    await expect(page).toHaveURL(/\/projects$/);
    await expect(page.locator('.project-card')).toHaveCount(1);
    expect(errors).toEqual([]);
  });

  test('keeps a project page focused on its agents and exposes only Add agent', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/projects/prj_core');
    await expect(page.locator('.project-detail-title h2')).toHaveText('A3S Core');
    await expect(page.locator('.agent-card')).toHaveCount(2);
    await expect(page.locator('.agent-card').filter({ hasText: 'Adam' })).toBeVisible();
    await expect(page.locator('.agent-card').filter({ hasText: 'Atlas' })).toBeVisible();
    await expect(page.locator('.stat-card').filter({ hasText: 'Agents online' })).toContainText('1 / 2');
    await expect(page.locator('.project-detail-head').getByRole('button', { name: 'Add agent' })).toBeVisible();
    await expect(page.getByRole('button', { name: 'New session' })).toHaveCount(0);
    await expect(page.locator('.project-section table')).toHaveCount(0);
    await expect(page.locator('.sidebar-agents')).toContainText('Adam');
    await expect(page.locator('.sidebar-agents')).toContainText('Atlas');

    await page.locator('.sidebar').getByRole('link', { name: /Research Lab/ }).click();
    await expect(page).toHaveURL(/\/projects\/prj_lab$/);
    await expect(page.locator('.project-detail-title h2')).toHaveText('Research Lab');
    await expect(page.locator('.agent-card')).toHaveCount(0);
    await expect(page.getByRole('heading', { name: 'No agents in this project' })).toBeVisible();
    await expect(page.getByRole('heading', { name: 'No sessions in this project yet' })).toHaveCount(0);
    await expect(page.getByRole('button', { name: 'New session' })).toHaveCount(0);
    expect(errors).toEqual([]);
  });

  test('adds an agent directly into the current project', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/projects/prj_lab');
    await page.locator('.project-detail-head').getByRole('button', { name: 'Add agent' }).click();
    await expect(page.locator('#agent-project')).toHaveValue('prj_lab');
    await page.locator('#agent-name').fill('Nova');
    await page.locator('#agent-role').fill('Researcher');
    await page.locator('#agent-image').fill('example/nova:latest');
    await page.getByRole('button', { name: 'Create agent' }).click();
    await expect(page.locator('.toast')).toContainText('Agent created');
    const req = app.lastRequest('POST', '/api/v1/agents');
    expect(req.body.projectId).toBe('prj_lab');
    expect(req.body.name).toBe('Nova');
    await expect(page.locator('.agent-card').filter({ hasText: 'Nova' })).toBeVisible();
    await expect(page.locator('.project-detail-title')).toContainText('Research Lab');
    expect(errors).toEqual([]);
  });

  test('moves an agent to another project through the agent modal', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/projects/prj_core');
    const adam = page.locator('.agent-card').filter({ hasText: 'Adam' });
    await adam.getByRole('button', { name: 'Configure' }).click();
    await expect(page.locator('#agent-project')).toHaveValue('prj_core');
    await page.locator('#agent-project').selectOption('prj_lab');
    await page.getByRole('button', { name: 'Save changes' }).click();
    await expect(page.locator('.toast')).toContainText('Agent updated');
    const req = app.lastRequest('PATCH', '/api/v1/agents/agt_adam');
    expect(req.body.projectId).toBe('prj_lab');
    await expect(page.locator('.agent-card').filter({ hasText: 'Adam' })).toHaveCount(0);
    await expect(page.locator('.agent-card').filter({ hasText: 'Atlas' })).toBeVisible();

    await page.locator('.sidebar').getByRole('link', { name: /Research Lab/ }).click();
    await expect(page.locator('.agent-card').filter({ hasText: 'Adam' })).toBeVisible();
    expect(errors).toEqual([]);
  });

  test('only offers Add agent inside a project, not at workspace level', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page, { projects: [], agents: [], sessions: [] });
    await app.gotoAuthed('/projects');
    await expect(page.getByRole('button', { name: 'Add agent' })).toHaveCount(0);
    await expect(page.locator('.sidebar').getByRole('button', { name: 'Add agent' })).toHaveCount(0);

    await page.locator('.page-toolbar').getByRole('button', { name: 'New project' }).click();
    await page.locator('#project-name').fill('Alpha');
    await page.getByRole('button', { name: 'Create project' }).click();
    await expect(page).toHaveURL(/\/projects\/prj_new_1$/);
    await page.locator('.project-detail-head').getByRole('button', { name: 'Add agent' }).click();
    await expect(page.locator('#agent-project')).toContainText('Alpha');
    await expect(page.locator('#agent-project')).toHaveValue('prj_new_1');
    await page.getByRole('button', { name: 'Cancel' }).click();
    expect(errors).toEqual([]);
  });

  test('filters sessions by project and shows project names', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/sessions');
    await expect(page.locator('table tbody tr')).toHaveCount(5);
    await expect(page.locator('table tbody tr').first()).toContainText('A3S Core');

    await page.locator('.project-filter-row').getByRole('button', { name: /Research Lab/ }).click();
    await expect(page.locator('table tbody tr')).toHaveCount(0);
    await expect(page.getByRole('heading', { name: 'No sessions in this view' })).toBeVisible();

    await page.locator('.project-filter-row').getByRole('button', { name: /A3S Core/ }).click();
    await expect(page.locator('table tbody tr')).toHaveCount(5);
    await page.locator('.project-filter-row').getByRole('button', { name: /All projects/ }).click();
    await expect(page.locator('table tbody tr')).toHaveCount(5);
    expect(errors).toEqual([]);
  });

  test('opens session creation from an agent context with the agent locked', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/agents/agt_atlas');
    await expect(page.locator('.detail-title h2')).toHaveText('Atlas');
    await expect(page.locator('.breadcrumbs')).toContainText('A3S Core');
    await expect(page.locator('.breadcrumbs')).toContainText('Atlas');
    await page.locator('.project-detail-head').getByRole('button', { name: 'New session' }).click();
    await expect(page.getByRole('dialog')).toBeVisible();
    await expect(page.locator('#session-agent-summary')).toContainText('Atlas');
    await expect(page.locator('#session-agent-summary')).toContainText('Reviewer');
    await expect(page.locator('#session-agent-summary')).toContainText('A3S Core');
    await expect(page.locator('#session-agent')).toHaveValue('agt_atlas');
    await expect(page.locator('#session-agent optgroup')).toHaveCount(0);
    expect(errors).toEqual([]);
  });

  test('updates projects and project cards from SSE events', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page, {
      sseDelayMs: 300,
      sse: [
        { type: 'project.updated', data: { id: 'prj_lab', name: 'Live Lab', description: 'Updated over SSE.', createdAt: new Date().toISOString(), updatedAt: new Date().toISOString() } },
      ],
    });
    await app.gotoAuthed('/projects');
    await expect(page.locator('.project-card').filter({ hasText: 'Live Lab' })).toBeVisible({ timeout: 10_000 });
    expect(errors).toEqual([]);
  });
});
