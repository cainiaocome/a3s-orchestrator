const { test, expect, mockApp, collectPageErrors } = require('./helpers');

test.describe('Authentication and session', () => {
  test('shows the login screen and rejects an invalid API key', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await page.goto('/');
    await expect(page.getByRole('heading', { name: 'Connect to your swarm' })).toBeVisible();
    await expect(page.getByRole('button', { name: 'Unlock cockpit' })).toBeVisible();
    await expect(page.getByText('ORCHESTRATOR_API_KEY', { exact: false })).toBeVisible();

    await page.locator('input[name="apiKey"]').fill('wrong-key');
    await page.getByRole('button', { name: 'Unlock cockpit' }).click();
    await expect(page.locator('.form-error')).toHaveText('Invalid API key');
    await expect(page.getByRole('heading', { name: 'Connect to your swarm' })).toBeVisible();
    expect(await page.evaluate(() => localStorage.getItem('a3s-api-key'))).toBeNull();
    expect(app.state.requests.some(r => r.path === '/api/v1/overview' && r.headers['x-api-key'] === 'wrong-key')).toBeTruthy();
    expect(errors).toEqual([]);
  });

  test('logs in with a valid key, stores it, and loads the dashboard', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.login();
    await expect(page.locator('.topbar h1')).toHaveText('Command center');
    await expect(page.getByText('Projects, swarms, many sessions.')).toBeVisible();
    await expect(page.getByText('Adam', { exact: true }).first()).toBeVisible();
    expect(await page.evaluate(() => localStorage.getItem('a3s-api-key'))).toBe('test-key');

    const overview = app.lastRequest('GET', '/api/v1/overview');
    expect(overview.headers['x-api-key']).toBe('test-key');
    expect(app.lastRequest('GET', '/api/v1/sessions').headers['x-api-key']).toBe('test-key');
    expect(errors).toEqual([]);
  });

  test('restores a saved session from localStorage on reload', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/');
    await expect(page.locator('.topbar h1')).toHaveText('Command center');
    await page.reload();
    await expect(page.locator('.topbar h1')).toHaveText('Command center');
    await expect(page.getByRole('heading', { name: 'Connect to your swarm' })).toHaveCount(0);
    expect(errors).toEqual([]);
  });

  test('lock cockpit clears the key and returns to login', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/');
    await page.getByRole('button', { name: 'Lock cockpit' }).click();
    await expect(page.getByRole('heading', { name: 'Connect to your swarm' })).toBeVisible();
    expect(await page.evaluate(() => localStorage.getItem('a3s-api-key'))).toBeNull();
    expect(errors).toEqual([]);
  });

  test('lock button in settings also ends the session', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/settings');
    await page.getByRole('button', { name: 'Lock', exact: true }).click();
    await expect(page.getByRole('heading', { name: 'Connect to your swarm' })).toBeVisible();
    expect(await page.evaluate(() => localStorage.getItem('a3s-api-key'))).toBeNull();
    expect(errors).toEqual([]);
  });
});
