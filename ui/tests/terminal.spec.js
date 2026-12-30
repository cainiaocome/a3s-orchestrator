const { test, expect, mockApp, collectPageErrors } = require('./helpers');

test.describe('Live browser terminal', () => {
  test('streams terminal output and completion over SSE', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page, {
      sseDelayMs: 300,
      sse: [
        { type: 'terminal.output', data: { agentId: 'agt_adam', terminalId: 'term_agt_adam', stream: 'stdout', text: 'hello from terminal\n' } },
        { type: 'terminal.output', data: { agentId: 'agt_adam', terminalId: 'term_agt_adam', stream: 'stderr', text: 'warn line\n' } },
        { type: 'terminal.completed', data: { agentId: 'agt_adam', terminalId: 'term_agt_adam', exitCode: 0 } },
      ],
    });
    await app.gotoAuthed('/terminal/agt_adam');
    await expect(page.getByRole('heading', { name: 'Adam terminal' })).toBeVisible();
    await expect(page.locator('#terminal-screen')).toContainText('hello from terminal', { timeout: 10000 });
    await expect(page.locator('#terminal-screen .terminal-chunk.stderr')).toContainText('warn line');
    await expect(page.locator('#terminal-screen')).toContainText('Process exited with code 0', { timeout: 10000 });
    await expect(page.locator('#terminal-input')).toBeEnabled();
    expect(errors).toEqual([]);
  });

  test('submits commands to the terminal exec API and supports clear', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/terminal/agt_adam');
    const input = page.locator('#terminal-input');
    await input.fill('ls -la /workspace');
    await page.locator('#terminal-form').getByRole('button', { name: 'Run' }).click();
    const req = app.lastRequest('POST', '/api/v1/agents/agt_adam/terminal/exec');
    expect(req).toBeTruthy();
    expect(req.body).toEqual({ terminalId: 'term_agt_adam', command: 'ls -la /workspace' });
    await expect(page.locator('#terminal-output')).toContainText('$ ls -la /workspace');
    await expect(page.locator('#terminal-input')).toBeDisabled();
    await expect(page.locator('#terminal-run-state')).toContainText('running');

    app.state.sse ??= [];
    await page.getByRole('button', { name: 'Clear' }).click();
    await expect(page.locator('#terminal-output')).toContainText('Cleared');
    expect(errors).toEqual([]);
  });

  test('routes stopped agents to the start action and handles missing agents', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/terminal/agt_atlas');
    await expect(page.getByRole('heading', { name: 'Atlas is not running' })).toBeVisible();
    await page.getByRole('button', { name: 'Start agent' }).click();
    await expect(page.locator('.toast')).toContainText('Atlas is running');
    await expect(page.locator('#terminal-input')).toBeVisible();
    expect(app.lastRequest('POST', '/api/v1/agents/agt_atlas/start')).toBeTruthy();

    await app.gotoAuthed('/terminal/agt_missing');
    await expect(page.getByRole('heading', { name: 'Agent not found' })).toBeVisible();
    await page.getByRole('link', { name: 'All projects' }).click();
    await expect(page).toHaveURL(/\/projects$/);
    expect(errors).toEqual([]);
  });
});
