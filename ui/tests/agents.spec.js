const { test, expect, mockApp, collectPageErrors } = require('./helpers');

async function openCreateAgent(page) {
  await page.getByRole('button', { name: 'Add agent' }).first().click();
  await expect(page.getByRole('dialog')).toBeVisible();
  await expect(page.getByRole('heading', { name: 'Add an agent' })).toBeVisible();
}

test.describe('Agent configuration modals and actions', () => {
  test('creates an agent from every modal field and sends the expected payload', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/projects/prj_core');
    await openCreateAgent(page);

    await page.locator('#agent-name').fill('Nova');
    await page.locator('#agent-role').fill('Researcher');
    await page.locator('#agent-desc').fill('Finds answers in the sandbox');
    await page.locator('#agent-cpu').fill('1.5');
    await page.locator('#agent-memory').fill('2Gi');
    await page.locator('#agent-image').fill('ghcr.io/cainiaocome/a3s-agent/nova:latest');
    await page.locator('#agent-system').fill('You are Nova. Be thorough.');
    await page.locator('#agent-env').fill([
      '# comment line is ignored',
      'EDITOR=vim',
      'TOKEN=abc=def',
      'EMPTY=',
    ].join('\n'));
    await page.locator('#agent-files').fill(JSON.stringify([
      { path: '/root/.pi/agent/settings.json', content: '{"defaultProvider":"coralbricks"}\n', mode: '0600' },
      { path: '/workspace/data.txt', content: 'hello', mode: '0644' },
    ], null, 2));

    await page.getByRole('button', { name: 'Create agent' }).click();
    await expect(page.getByRole('dialog')).toHaveCount(0);
    await expect(page.locator('.toast')).toContainText('Agent created');

    const req = app.lastRequest('POST', '/api/v1/agents');
    expect(req).toBeTruthy();
    expect(req.headers['x-api-key']).toBe('test-key');
    expect(req.body).toEqual({
      projectId: 'prj_core',
      name: 'Nova',
      role: 'Researcher',
      description: 'Finds answers in the sandbox',
      systemPrompt: 'You are Nova. Be thorough.',
      image: 'ghcr.io/cainiaocome/a3s-agent/nova:latest',
      env: { EDITOR: 'vim', TOKEN: 'abc=def', EMPTY: '' },
      files: [
        { path: '/root/.pi/agent/settings.json', content: '{"defaultProvider":"coralbricks"}\n', mode: '0600' },
        { path: '/workspace/data.txt', content: 'hello', mode: '0644' },
      ],
      resourceLimits: { cpu: '1.5', memory: '2Gi' },
    });
    await expect(page.locator('.agent-card').filter({ hasText: 'Nova' })).toBeVisible();
    expect(errors).toEqual([]);
  });

  test('validates agent fields, env syntax, files JSON and keeps the modal open on errors', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/projects/prj_core');
    await openCreateAgent(page);

    await page.locator('#agent-name').fill('   ');
    await page.locator('#agent-image').fill('example/image:latest');
    await page.getByRole('button', { name: 'Create agent' }).click();
    await expect(page.locator('.form-error')).toContainText('Name is required.');
    expect(app.state.requests.filter(r => r.method === 'POST' && r.path === '/api/v1/agents')).toHaveLength(0);

    await page.locator('#agent-name').fill('Valid Name');
    await page.locator('#agent-image').fill('   ');
    await page.getByRole('button', { name: 'Create agent' }).click();
    await expect(page.locator('.form-error')).toContainText('Sandbox image is required.');

    await page.locator('#agent-image').fill('example/image:latest');
    await page.locator('#agent-env').fill('NOT_A_PAIR');
    await page.getByRole('button', { name: 'Create agent' }).click();
    await expect(page.locator('.form-error')).toContainText('Environment lines must use KEY=VALUE.');

    await page.locator('#agent-env').fill('A=1');
    await page.locator('#agent-files').fill('{"not": "an array"}');
    await page.getByRole('button', { name: 'Create agent' }).click();
    await expect(page.locator('.form-error')).toContainText('Sandbox files must be a JSON array.');

    await page.locator('#agent-files').fill('not json');
    await page.getByRole('button', { name: 'Create agent' }).click();
    await expect(page.locator('.form-error')).toBeVisible();
    expect(app.state.requests.filter(r => r.method === 'POST' && r.path === '/api/v1/agents')).toHaveLength(0);
    expect(errors).toEqual([]);
  });

  test('shows API failures inside the agent modal without losing the form', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/projects/prj_core');
    app.state.failNext['POST /api/v1/agents'] = { status: 500, body: { code: 'STORE_ERROR', message: 'store unavailable' } };
    await openCreateAgent(page);
    await page.locator('#agent-name').fill('Broken');
    await page.locator('#agent-image').fill('example/image:latest');
    await page.getByRole('button', { name: 'Create agent' }).click();
    await expect(page.locator('.form-error')).toHaveText('store unavailable');
    await expect(page.getByRole('dialog')).toBeVisible();
    await expect(page.locator('#agent-name')).toHaveValue('Broken');
    await expect(page.getByRole('button', { name: 'Create agent' })).toBeEnabled();
    expect(errors).toEqual([]);
  });

  test('edits an agent, preserves masked keys and PATCHes the expected fields', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/projects/prj_core');
    const card = page.locator('.agent-card').filter({ hasText: 'Adam' });
    await card.getByRole('button', { name: 'Configure' }).click();
    await expect(page.getByRole('dialog')).toBeVisible();
    await expect(page.getByRole('heading', { name: 'Configure agent' })).toBeVisible();

    await expect(page.locator('#agent-name')).toHaveValue('Adam');
    await expect(page.locator('#agent-role')).toHaveValue('Builder');
    await expect(page.locator('#agent-image')).toHaveValue('ghcr.io/cainiaocome/a3s-agent/adam:latest');
    await expect(page.locator('#agent-cpu')).toHaveValue('1');
    await expect(page.locator('#agent-memory')).toHaveValue('1Gi');
    await expect(page.locator('#agent-env')).toHaveValue(/CORALBRICKS_API_KEY=\*{8}/);
    await expect(page.locator('#agent-files')).toHaveValue(/README\.a3s\.md/);

    await page.locator('#agent-desc').fill('Updated description');
    await page.locator('#agent-env').fill('EDITOR=vim\nCORALBRICKS_API_KEY=********\nNEW_FLAG=yes');
    await page.getByRole('button', { name: 'Save changes' }).click();

    await expect(page.getByRole('dialog')).toHaveCount(0);
    await expect(page.locator('.toast')).toContainText('Agent updated');
    const req = app.lastRequest('PATCH', '/api/v1/agents/agt_adam');
    expect(req).toBeTruthy();
    expect(req.body.env).toEqual({ EDITOR: 'vim', CORALBRICKS_API_KEY: '********', NEW_FLAG: 'yes' });
    expect(req.body.description).toBe('Updated description');
    expect(req.body.projectId).toBe('prj_core');
    expect(req.body.image).toBe('ghcr.io/cainiaocome/a3s-agent/adam:latest');
    expect(req.body.files).toHaveLength(2);
    await expect(page.locator('.agent-card').filter({ hasText: 'Adam' })).toContainText('Updated description');
    expect(errors).toEqual([]);
  });

  test('starts and stops agents from their cards', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/projects/prj_core');

    const atlas = page.locator('.agent-card').filter({ hasText: 'Atlas' });
    await expect(atlas.getByRole('button', { name: 'Start' })).toBeVisible();
    await atlas.getByRole('button', { name: 'Start' }).click();
    await expect(page.locator('.toast').filter({ hasText: 'Atlas is running' })).toBeVisible();
    expect(app.lastRequest('POST', '/api/v1/agents/agt_atlas/start')).toBeTruthy();
    await expect(atlas.getByRole('button', { name: 'Stop' })).toBeVisible();

    const adam = page.locator('.agent-card').filter({ hasText: 'Adam' });
    await adam.getByRole('button', { name: 'Stop' }).click();
    await expect(page.locator('.toast').filter({ hasText: 'Adam stopped' })).toBeVisible();
    expect(app.lastRequest('POST', '/api/v1/agents/agt_adam/stop')).toBeTruthy();
    await expect(adam.getByRole('button', { name: 'Start' })).toBeVisible();
    expect(errors).toEqual([]);
  });

  test('requires confirmation before deleting an agent', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/projects/prj_core');
    const adam = page.locator('.agent-card').filter({ hasText: 'Adam' });

    page.once('dialog', dialog => dialog.dismiss());
    await adam.getByRole('button', { name: 'Delete' }).click();
    await expect(page.locator('.agent-card').filter({ hasText: 'Adam' })).toBeVisible();
    expect(app.state.requests.some(r => r.method === 'DELETE' && r.path === '/api/v1/agents/agt_adam')).toBeFalsy();

    page.once('dialog', dialog => dialog.accept());
    await adam.getByRole('button', { name: 'Delete' }).click();
    await expect(page.locator('.toast')).toContainText('Agent deleted');
    expect(app.lastRequest('DELETE', '/api/v1/agents/agt_adam')).toBeTruthy();
    await expect(page.locator('.agent-card').filter({ hasText: 'Adam' })).toHaveCount(0);
    expect(errors).toEqual([]);
  });

  test('deletes an agent from its detail page and returns to the project', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/agents/agt_adam');
    await expect(page.locator('.detail-title h2')).toHaveText('Adam');
    await expect(page.locator('.project-section table tbody tr')).toHaveCount(3);
    await expect(page.locator('.stat-card').filter({ hasText: 'Sessions' }).first().locator('.stat-value')).toHaveText('3');
    page.once('dialog', dialog => dialog.accept());
    await page.locator('.project-detail-head').getByRole('button', { name: 'Delete' }).click();
    await expect(page.locator('.toast')).toContainText('Agent deleted');
    await expect(page).toHaveURL(/\/projects\/prj_core$/);
    await expect(page.locator('.agent-card').filter({ hasText: 'Adam' })).toHaveCount(0);
    await expect(page.locator('.agent-card').filter({ hasText: 'Atlas' })).toBeVisible();
    expect(app.lastRequest('DELETE', '/api/v1/agents/agt_adam')).toBeTruthy();
    expect(errors).toEqual([]);
  });

  test('opens the live terminal and copies the container shell command with prompt fallback', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await page.addInitScript(() => {
      window.__copied = [];
      window.__prompted = [];
      window.prompt = (message, value) => { window.__prompted.push({ message, value }); return value; };
      Object.defineProperty(navigator, 'clipboard', {
        configurable: true,
        value: { writeText: async (text) => { window.__copied.push(text); } },
      });
    });
    await app.gotoAuthed('/projects/prj_core');
    const adam = page.locator('.agent-card').filter({ hasText: 'Adam' });
    await adam.getByRole('button', { name: 'Open terminal' }).click();
    await expect(page).toHaveURL(/\/terminal\/agt_adam$/);
    await expect(page.locator('.topbar h1')).toHaveText('Terminal');
    await expect(page.getByRole('heading', { name: 'Adam terminal' })).toBeVisible();
    await expect(page.locator('#terminal-input')).toBeEnabled();

    await page.getByRole('button', { name: 'Copy docker exec' }).click();
    await expect(page.locator('.toast')).toContainText('docker exec -it sandbox-sb-adam-1 /bin/bash');
    expect(app.lastRequest('GET', '/api/v1/agents/agt_adam/shell')).toBeTruthy();
    expect(await page.evaluate(() => window.__copied)).toEqual(['docker exec -it sandbox-sb-adam-1 /bin/bash']);

    await page.evaluate(() => {
      navigator.clipboard.writeText = async () => { throw new Error('clipboard denied'); };
    });
    await page.getByRole('button', { name: 'Copy docker exec' }).click();
    await expect.poll(() => page.evaluate(() => window.__prompted.length)).toBe(1);
    expect(await page.evaluate(() => window.__prompted[0].value)).toBe('docker exec -it sandbox-sb-adam-1 /bin/bash');
    expect(errors).toEqual([]);
  });

  test('closes modals via backdrop, Escape, Cancel and close button without closing on inside clicks', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/projects/prj_core');

    await openCreateAgent(page);
    await page.locator('#agent-name').click();
    await expect(page.getByRole('dialog')).toBeVisible();

    await page.locator('.modal-backdrop').click({ position: { x: 4, y: 4 } });
    await expect(page.getByRole('dialog')).toHaveCount(0);

    await openCreateAgent(page);
    await page.keyboard.press('Escape');
    await expect(page.getByRole('dialog')).toHaveCount(0);

    await openCreateAgent(page);
    await page.getByRole('button', { name: 'Cancel' }).click();
    await expect(page.getByRole('dialog')).toHaveCount(0);

    await openCreateAgent(page);
    await page.getByRole('button', { name: 'Close' }).click();
    await expect(page.getByRole('dialog')).toHaveCount(0);
    expect(errors).toEqual([]);
  });

  test('agent modal scrolls to and allows filling every field on desktop and mobile', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await page.setViewportSize({ width: 1280, height: 577 });
    await app.gotoAuthed('/projects/prj_core');
    await openCreateAgent(page);

    const metrics = await page.evaluate(() => {
      const modal = document.querySelector('.modal');
      const body = document.querySelector('.modal-body');
      const foot = document.querySelector('.modal-foot');
      return {
        scrollable: body.scrollHeight > body.clientHeight,
        scrollBarWidth: body.offsetWidth - body.clientWidth,
        overflowY: getComputedStyle(body).overflowY,
        footVisible: foot.getBoundingClientRect().bottom <= innerHeight + 1,
        modalVisible: modal.getBoundingClientRect().bottom <= innerHeight + 1,
      };
    });
    expect(metrics.scrollable).toBeTruthy();
    expect(metrics.scrollBarWidth).toBeGreaterThanOrEqual(8);
    expect(metrics.overflowY).toBe('auto');
    expect(metrics.footVisible).toBeTruthy();
    expect(metrics.modalVisible).toBeTruthy();

    await page.locator('#agent-files').scrollIntoViewIfNeeded();
    await page.locator('#agent-files').fill('[{"path":"/tmp/check.txt","content":"ok","mode":"0644"}]');
    await expect(page.locator('#agent-files')).toBeVisible();
    const box = await page.locator('#agent-files').boundingBox();
    expect(box).toBeTruthy();
    expect(box.y).toBeGreaterThanOrEqual(0);
    expect(box.y + box.height).toBeLessThanOrEqual(577);

    await page.setViewportSize({ width: 390, height: 640 });
    await page.getByRole('button', { name: 'Cancel' }).click();
    await openCreateAgent(page);
    const mobile = await page.evaluate(() => {
      const body = document.querySelector('.modal-body');
      const foot = document.querySelector('.modal-foot');
      return {
        scrollable: body.scrollHeight > body.clientHeight,
        footVisible: foot.getBoundingClientRect().bottom <= innerHeight + 1,
        modalInViewport: document.querySelector('.modal').getBoundingClientRect().bottom <= innerHeight + 1,
      };
    });
    expect(mobile.scrollable).toBeTruthy();
    expect(mobile.footVisible).toBeTruthy();
    expect(mobile.modalInViewport).toBeTruthy();
    await page.locator('#agent-name').fill('Mobile Agent');
    await page.locator('#agent-image').fill('example/mobile:latest');
    await expect(page.locator('#agent-name')).toHaveValue('Mobile Agent');
    expect(errors).toEqual([]);
  });
});
