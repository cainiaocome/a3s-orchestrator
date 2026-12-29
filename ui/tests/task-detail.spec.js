const { test, expect, mockApp, collectPageErrors } = require('./helpers');

test.describe('Task detail, transcript, steering and deletion', () => {
  test('renders markdown, thinking, tools, logs, completion and usage details', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/tasks/tsk_done');
    await expect(page.getByRole('heading', { name: 'Completed task' })).toBeVisible();
    const transcript = page.locator('#transcript');
    await expect(transcript.locator('.prompt-bubble')).toContainText('Say hello using a code block.');
    await expect(transcript.locator('.assistant-bubble .markdown strong')).toHaveText('Adam');
    await expect(transcript.locator('.assistant-bubble .markdown code').first()).toHaveText('hello');
    await expect(transcript.locator('.assistant-bubble pre code')).toContainText('console.log("hello");');
    await expect(transcript.locator('details.thinking-block')).toContainText('The user wants a greeting.');
    await expect(transcript.locator('.tool-card')).toContainText('bash');
    await expect(transcript.locator('.tool-card')).toContainText('echo hi');
    await expect(transcript.locator('.tool-card')).toContainText('hi');
    await expect(transcript.locator('.status-line').filter({ hasText: 'Finishing task' })).toBeVisible();
    await expect(transcript.locator('.log-line')).toContainText('session saved');
    await expect(transcript.locator('.status-line').filter({ hasText: 'Task completed' })).toBeVisible();

    const side = page.locator('.task-side');
    await expect(side).toContainText('tsk_done');
    await expect(side).toContainText('completed');
    await expect(side).toContainText('305 tokens');
    await expect(side).toContainText('$0.05');
    await expect(side).toContainText('Exit code');
    await expect(side.locator('.kv-row').filter({ hasText: 'Exit code' })).toContainText('0');
    expect(errors).toEqual([]);
  });

  test('renders failed task errors and tool error output', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/tasks/tsk_fail');
    await expect(page.getByRole('heading', { name: 'Failed task' })).toBeVisible();
    await expect(page.locator('.error-card')).toHaveText('provider returned 500');
    await expect(page.locator('.tool-card.error')).toContainText('exit status 1');
    await expect(page.locator('.task-side .form-error')).toContainText('provider returned 500');
    expect(errors).toEqual([]);
  });

  test('cancels a running task and updates the detail view', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/tasks/tsk_run');
    await expect(page.getByRole('heading', { name: 'Running task' })).toBeVisible();
    await page.getByRole('button', { name: 'Cancel' }).click();
    await expect(page.locator('.toast')).toContainText('Cancellation requested');
    expect(app.lastRequest('POST', '/api/v1/tasks/tsk_run/cancel')).toBeTruthy();
    await expect(page.locator('.task-detail-head .status-pill')).toContainText('cancelled');
    await expect(page.getByRole('button', { name: 'Cancel' })).toHaveCount(0);
    expect(errors).toEqual([]);
  });

  test('steers a running task and navigates to the follow-up task', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/tasks/tsk_run');
    const form = page.locator('#steer-form');
    await expect(form).toBeVisible();
    await form.locator('textarea[name="message"]').fill('Stop the build and run only unit tests.');
    await form.getByRole('button', { name: 'Steer' }).click();

    await expect(page.locator('.toast')).toContainText('Steering message queued');
    await expect(page).toHaveURL(/\/tasks\/tsk_steer_1$/);
    await expect(page.locator('.prompt-bubble')).toContainText('Stop the build and run only unit tests.');
    await expect(page.locator('.task-side')).toContainText('Steer of');
    await expect(page.locator('.task-side')).toContainText('tsk_run');
    const req = app.lastRequest('POST', '/api/v1/agents/agt_adam/messages');
    expect(req.body).toEqual({ message: 'Stop the build and run only unit tests.', mode: 'steer' });
    expect(errors).toEqual([]);
  });

  test('rejects an empty steering message', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/tasks/tsk_run');
    await page.locator('#steer-form textarea[name="message"]').fill('   ');
    await page.locator('#steer-form').getByRole('button', { name: 'Steer' }).click();
    await expect(page.locator('.toast')).toContainText('Write a steering message');
    expect(app.state.requests.some(r => r.path === '/api/v1/agents/agt_adam/messages')).toBeFalsy();
    expect(errors).toEqual([]);
  });

  test('requires confirmation and deletes a task from its detail page', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/tasks/tsk_done');

    page.once('dialog', dialog => dialog.dismiss());
    await page.getByRole('button', { name: 'Delete' }).click();
    await expect(page.getByRole('heading', { name: 'Completed task' })).toBeVisible();
    expect(app.state.requests.some(r => r.method === 'DELETE' && r.path === '/api/v1/tasks/tsk_done')).toBeFalsy();

    page.once('dialog', dialog => dialog.accept());
    await page.getByRole('button', { name: 'Delete' }).click();
    await expect(page.locator('.toast')).toContainText('Task deleted');
    await expect(page).toHaveURL(/\/tasks$/);
    await expect(page.locator('table tbody tr').filter({ hasText: 'Completed task' })).toHaveCount(0);
    expect(app.lastRequest('DELETE', '/api/v1/tasks/tsk_done')).toBeTruthy();
    expect(errors).toEqual([]);
  });

  test('shows an error state for a missing task and can go back', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/tasks/missing');
    await expect(page.getByRole('heading', { name: 'Could not load task' })).toBeVisible();
    await expect(page.getByText('Task not found')).toBeVisible();
    await page.getByRole('link', { name: 'Back to tasks' }).click();
    await expect(page).toHaveURL(/\/tasks$/);
    await expect(page.getByRole('heading', { name: 'Task queue' })).toBeVisible();
    expect(errors).toEqual([]);
  });
});
