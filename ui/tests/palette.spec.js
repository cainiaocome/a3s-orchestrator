const { test, expect, mockApp, collectPageErrors } = require('./helpers');

test.describe('Command palette and global search', () => {
  test('opens with Ctrl+K, searches sessions and navigates with Enter', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/');
    await page.keyboard.press('Control+k');
    await expect(page.locator('.palette')).toBeVisible();
    await expect(page.locator('#palette-input')).toBeFocused();
    await page.locator('#palette-input').fill('ses_fail');
    await expect(page.locator('.palette-item').filter({ hasText: 'Failed session' })).toBeVisible();
    await expect(page.locator('.palette-item').filter({ hasText: 'Failed session' })).toContainText('Session');
    await page.keyboard.press('Enter');
    await expect(page.locator('.palette')).toHaveCount(0);
    await expect(page).toHaveURL(/\/sessions\/ses_fail$/);
    await expect(page.getByRole('heading', { name: 'Failed session' })).toBeVisible();
    expect(errors).toEqual([]);
  });

  test('searches projects and agents, supports clicks and Escape', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/');
    await page.locator('.topbar').getByRole('button', { name: 'Search or run a command' }).click();
    await expect(page.locator('.palette')).toBeVisible();
    await page.locator('#palette-input').fill('Research');
    const projectResult = page.locator('.palette-item').filter({ hasText: 'Research Lab' });
    await expect(projectResult).toContainText('Project');
    await projectResult.click();
    await expect(page).toHaveURL(/\/projects\/prj_lab$/);
    await expect(page.getByRole('heading', { name: 'Research Lab', level: 2 })).toBeVisible();

    await page.keyboard.press('Control+k');
    await page.locator('#palette-input').fill('Atlas');
    const agentResult = page.locator('.palette-item').filter({ has: page.locator('.palette-kind', { hasText: /^Agent$/ }) }).filter({ hasText: 'Atlas' });
    await expect(agentResult).toContainText('Reviewer');
    await expect(agentResult).toContainText('A3S Core');
    await agentResult.click();
    await expect(page).toHaveURL(/\/agents\/agt_atlas$/);
    await expect(page.locator('.detail-title h2')).toHaveText('Atlas');
    expect(errors).toEqual([]);
  });

  test('runs commands and supports arrow-key navigation', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/');
    await page.keyboard.press('Control+k');
    await page.locator('#palette-input').fill('New project');
    await expect(page.locator('.palette-item.active')).toContainText('New project');
    await page.keyboard.press('Enter');
    await expect(page.locator('.palette')).toHaveCount(0);
    await expect(page.getByRole('heading', { name: 'New project' })).toBeVisible();
    await page.getByRole('button', { name: 'Cancel' }).click();

    await page.keyboard.press('Control+k');
    await page.locator('#palette-input').fill('Open ');
    const active = page.locator('.palette-item.active');
    await expect(active).toContainText('Open Inbox');
    await page.keyboard.press('ArrowDown');
    await expect(page.locator('.palette-item.active')).toContainText('Open Dashboard');
    await page.keyboard.press('Enter');
    await expect(page).toHaveURL(/\/$/);
    expect(errors).toEqual([]);
  });
});
