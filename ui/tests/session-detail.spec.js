const { test, expect, mockApp, collectPageErrors } = require('./helpers');

test.describe('Session detail, transcript, composer and deletion', () => {
  test('renders multi-turn transcript, markdown, thinking, tools, logs, completion and usage', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/sessions/ses_done');
    await expect(page.getByRole('heading', { name: 'Completed session' })).toBeVisible();
    const transcript = page.locator('#transcript');
    await expect(transcript.locator('.prompt-bubble')).toHaveCount(2);
    await expect(transcript.locator('.prompt-bubble').first()).toContainText('Say hello using a code block.');
    await expect(transcript.locator('.prompt-bubble').nth(1)).toContainText('Now summarize it.');
    await expect(transcript.locator('.assistant-bubble .markdown strong').first()).toHaveText('Adam');
    await expect(transcript.locator('.assistant-bubble .markdown code').first()).toHaveText('hello');
    await expect(transcript.locator('.assistant-bubble pre code')).toContainText('console.log("hello");');
    await expect(transcript.locator('.assistant-bubble').last()).toContainText('Summary: hello printed from Adam.');
    await expect(transcript.locator('details.thinking-block')).toContainText('The user wants a greeting.');
    await expect(transcript.locator('.tool-card')).toContainText('bash');
    await expect(transcript.locator('.tool-card')).toContainText('echo hi');
    await expect(transcript.locator('.tool-card')).toContainText('hi');
    await expect(transcript.locator('.status-line').filter({ hasText: 'Finishing turn' })).toBeVisible();
    await expect(transcript.locator('.log-line')).toContainText('session saved');
    await expect(transcript.locator('.status-line').filter({ hasText: 'Turn completed' })).toHaveCount(2);

    const side = page.locator('.session-side');
    await expect(side).toContainText('ses_done');
    await expect(page.locator('.session-detail-head .status-pill')).toContainText('idle');
    await expect(side.locator('.kv-row').filter({ hasText: 'Status' })).toContainText('idle');
    await expect(side).toContainText('305 tokens');
    await expect(side).toContainText('$0.05');
    await expect(side.locator('.kv-row').filter({ hasText: 'Messages' })).toContainText('2');
    expect(errors).toEqual([]);
  });

  test('renders failed session errors and tool error output', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/sessions/ses_fail');
    await expect(page.getByRole('heading', { name: 'Failed session' })).toBeVisible();
    await expect(page.locator('.error-card')).toHaveText('provider returned 500');
    await expect(page.locator('.tool-card.error')).toContainText('exit status 1');
    await expect(page.locator('.session-side .form-error')).toContainText('provider returned 500');
    expect(errors).toEqual([]);
  });

  test('sends a follow-up message from the composer and keeps the session context', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/sessions/ses_done');
    const composer = page.locator('#composer-form');
    await composer.locator('textarea[name="message"]').fill('Add one more greeting.');
    await composer.getByRole('button', { name: 'Send' }).click();
    await expect(page.locator('.toast')).toContainText('Message sent');
    const req = app.lastRequest('POST', '/api/v1/sessions/ses_done/messages');
    expect(req).toBeTruthy();
    expect(req.body).toEqual({ message: 'Add one more greeting.', mode: 'auto' });
    await expect(page.locator('.prompt-bubble').last()).toContainText('Add one more greeting.');
    expect(errors).toEqual([]);
  });

  test('steers a running session and updates the transcript', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/sessions/ses_run');
    const composer = page.locator('#composer-form');
    await expect(composer.getByRole('button', { name: 'Steer' })).toBeVisible();
    await composer.locator('textarea[name="message"]').fill('Stop the build and run only unit tests.');
    await composer.getByRole('button', { name: 'Steer' }).click();

    await expect(page.locator('.toast')).toContainText('Steering message queued');
    const req = app.lastRequest('POST', '/api/v1/sessions/ses_run/messages');
    expect(req).toBeTruthy();
    expect(req.body).toEqual({ message: 'Stop the build and run only unit tests.', mode: 'steer' });
    await expect(page.locator('.prompt-bubble').last()).toContainText('Stop the build and run only unit tests.');
    await expect(page.locator('#transcript')).toContainText('Turn cancelled');
    expect(errors).toEqual([]);
  });

  test('rejects an empty composer message', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/sessions/ses_run');
    const composer = page.locator('#composer-form');
    await composer.locator('textarea[name="message"]').fill('   ');
    await composer.getByRole('button', { name: 'Send' }).click();
    await expect(page.locator('.toast')).toContainText('Write a message');
    expect(app.state.requests.some(r => r.path === '/api/v1/sessions/ses_run/messages')).toBeFalsy();
    expect(errors).toEqual([]);
  });

  test('cancels a running session and updates the detail view', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/sessions/ses_run');
    await expect(page.getByRole('heading', { name: 'Running session' })).toBeVisible();
    await page.getByRole('button', { name: 'Cancel' }).click();
    await expect(page.locator('.toast')).toContainText('Session cancelled');
    expect(app.lastRequest('POST', '/api/v1/sessions/ses_run/cancel')).toBeTruthy();
    await expect(page.locator('.session-detail-head .status-pill')).toContainText('idle');
    await expect(page.getByRole('button', { name: 'Cancel' })).toHaveCount(0);
    await expect(page.locator('#transcript')).toContainText('Turn cancelled');
    expect(errors).toEqual([]);
  });

  test('requires confirmation and deletes a session from its detail page', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/sessions/ses_done');

    page.once('dialog', dialog => dialog.dismiss());
    await page.getByRole('button', { name: 'Delete' }).click();
    await expect(page.getByRole('heading', { name: 'Completed session' })).toBeVisible();
    expect(app.state.requests.some(r => r.method === 'DELETE' && r.path === '/api/v1/sessions/ses_done')).toBeFalsy();

    page.once('dialog', dialog => dialog.accept());
    await page.getByRole('button', { name: 'Delete' }).click();
    await expect(page.locator('.toast')).toContainText('Session deleted');
    await expect(page).toHaveURL(/\/sessions$/);
    await expect(page.locator('table tbody tr').filter({ hasText: 'Completed session' })).toHaveCount(0);
    expect(app.lastRequest('DELETE', '/api/v1/sessions/ses_done')).toBeTruthy();
    expect(errors).toEqual([]);
  });

  test('shows an error state for a missing session and can go back', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/sessions/missing');
    await expect(page.getByRole('heading', { name: 'Could not load session' })).toBeVisible();
    await expect(page.getByText('Session not found')).toBeVisible();
    await page.getByRole('link', { name: 'Back to sessions' }).click();
    await expect(page).toHaveURL(/\/sessions$/);
    await expect(page.locator('.page-toolbar')).toContainText('Sessions are owned by agents');
    expect(errors).toEqual([]);
  });

  test('collapses tool calls and logs, and copies prompts, tool data and responses', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await page.addInitScript(() => {
      window.__copied = [];
      Object.defineProperty(navigator, 'clipboard', {
        configurable: true,
        value: { writeText: async (text) => { window.__copied.push(text); } },
      });
    });
    await app.gotoAuthed('/sessions/ses_done');
    const transcript = page.locator('#transcript');
    const tool = transcript.locator('.tool-card').first();
    await expect(tool).toContainText('bash');
    await expect(tool).toContainText('echo hi');
    expect(await tool.evaluate(el => el.open)).toBe(false);
    await tool.locator('summary').click();
    expect(await tool.evaluate(el => el.open)).toBe(true);
    await tool.getByRole('button', { name: 'Copy tool input' }).click();
    await expect(page.locator('.toast').last()).toContainText('Copied');
    expect(await page.evaluate(() => window.__copied.at(-1))).toContain('echo hi');

    const logBlock = transcript.locator('details.log-block');
    await expect(logBlock.locator('summary')).toContainText('Logs');
    await expect(logBlock).toContainText('session saved');
    expect(await logBlock.evaluate(el => el.open)).toBe(false);
    await logBlock.locator('summary').click();
    expect(await logBlock.evaluate(el => el.open)).toBe(true);

    await transcript.locator('.assistant-bubble').first().getByRole('button', { name: 'Copy response' }).click();
    await expect(page.locator('.toast').last()).toContainText('Copied');
    expect(await page.evaluate(() => window.__copied.at(-1))).toContain('hello');
    await transcript.locator('.prompt-bubble').first().getByRole('button', { name: 'Copy prompt' }).click();
    expect(await page.evaluate(() => window.__copied.at(-1))).toBe('Say hello using a code block.');
    expect(errors).toEqual([]);
  });

  test('edits a message in the composer and retries a previous message', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/sessions/ses_done');
    const transcript = page.locator('#transcript');
    await transcript.locator('.prompt-bubble').first().getByRole('button', { name: 'Edit message' }).click();
    await expect(page.locator('#composer-form textarea[name="message"]')).toHaveValue('Say hello using a code block.');

    await transcript.locator('.prompt-bubble').last().getByRole('button', { name: 'Retry message' }).click();
    await expect(page.locator('.toast')).toContainText('Retry queued');
    const req = app.lastRequest('POST', '/api/v1/sessions/ses_done/messages');
    expect(req).toBeTruthy();
    expect(req.body).toEqual({ message: 'Now summarize it.', mode: 'auto' });
    await expect(transcript.locator('.prompt-bubble').last()).toContainText('Now summarize it.');
    expect(errors).toEqual([]);
  });

  test('jumps to the latest transcript entry after scrolling up', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await page.setViewportSize({ width: 1280, height: 560 });
    await app.gotoAuthed('/sessions/ses_done');
    const transcript = page.locator('#transcript');
    const scrollable = await transcript.evaluate(el => el.scrollHeight > el.clientHeight + 20);
    expect(scrollable).toBe(true);
    await transcript.evaluate((el) => {
      el.scrollTop = 0;
      el.dispatchEvent(new Event('scroll'));
    });
    const jump = page.locator('#jump-latest');
    await expect(jump).toBeVisible();
    await jump.click();
    await expect(jump).toBeHidden();
    await expect.poll(async () => transcript.evaluate(el => el.scrollHeight - el.scrollTop - el.clientHeight)).toBeLessThan(80);
    expect(errors).toEqual([]);
  });

});
