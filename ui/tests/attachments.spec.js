const { test, expect, mockApp, collectPageErrors } = require('./helpers');

test.describe('Composer attachments and transcript downloads', () => {
  test('renders transcript attachments and downloads them', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/sessions/ses_done');
    const chip = page.locator('.prompt-bubble .attachment-chip').filter({ hasText: 'notes.txt' });
    await expect(chip).toBeVisible();
    await expect(chip).toContainText('12 B');
    await chip.click();
    await expect(page.locator('.toast')).toContainText('Downloaded notes.txt');
    const req = app.lastRequest('GET', '/api/v1/sessions/ses_done/attachments/msg_done_1/notes.txt');
    expect(req).toBeTruthy();
    expect(errors).toEqual([]);
  });

  test('attaches a file, sends it as base64 and renders the sent attachment', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/sessions/ses_done');
    const composer = page.locator('#composer-form');
    await composer.locator('textarea[name="message"]').fill('Inspect the attached file.');
    await page.locator('#composer-file-input').setInputFiles({
      name: 'sample.txt',
      mimeType: 'text/plain',
      buffer: Buffer.from('hello attachment'),
    });
    await expect(composer.locator('.attachment-chip.pending')).toContainText('sample.txt');
    await expect(composer.locator('.attachment-chip.pending')).toContainText('16 B');
    await composer.getByRole('button', { name: 'Send' }).click();

    await expect(page.locator('.toast')).toContainText('Message sent with attachments');
    const req = app.lastRequest('POST', '/api/v1/sessions/ses_done/messages');
    expect(req.body).toEqual({
      message: 'Inspect the attached file.',
      mode: 'auto',
      attachments: [{
        name: 'sample.txt',
        mimeType: 'text/plain',
        dataBase64: Buffer.from('hello attachment').toString('base64'),
      }],
    });
    await expect(composer.locator('.attachment-chip.pending')).toHaveCount(0);
    await expect(composer.locator('textarea[name="message"]')).toHaveValue('');
    const sent = page.locator('.prompt-bubble').last();
    await expect(sent).toContainText('Inspect the attached file.');
    await expect(sent.locator('.attachment-chip')).toContainText('sample.txt');
    expect(errors).toEqual([]);
  });

  test('removes attachments, validates limits and preserves drafts on API errors', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/sessions/ses_done');
    const composer = page.locator('#composer-form');

    await page.locator('#composer-file-input').setInputFiles({
      name: 'drop.txt',
      mimeType: 'text/plain',
      buffer: Buffer.from('remove me'),
    });
    await expect(composer.locator('.attachment-chip.pending')).toHaveCount(1);
    await composer.getByRole('button', { name: 'Remove attachment' }).click();
    await expect(composer.locator('.attachment-chip.pending')).toHaveCount(0);

    const tooMany = Array.from({ length: 6 }, (_, i) => ({
      name: `file-${i}.txt`, mimeType: 'text/plain', buffer: Buffer.from(`file ${i}`),
    }));
    await page.locator('#composer-file-input').setInputFiles(tooMany);
    await expect(page.locator('.toast.error').last()).toContainText('At most 5 attachments');
    await expect(composer.locator('.attachment-chip.pending')).toHaveCount(0);

    app.state.failNext['POST /api/v1/sessions/ses_done/messages'] = { status: 500, body: { code: 'STORE_ERROR', message: 'store down' } };
    await page.locator('#composer-file-input').setInputFiles({
      name: 'keep.txt', mimeType: 'text/plain', buffer: Buffer.from('keep me'),
    });
    await composer.locator('textarea[name="message"]').fill('Keep this draft');
    await composer.getByRole('button', { name: 'Send' }).click();
    await expect(page.locator('.toast.error').last()).toContainText('store down');
    await expect(composer.locator('textarea[name="message"]')).toHaveValue('Keep this draft');
    await expect(composer.locator('.attachment-chip.pending')).toContainText('keep.txt');
    expect(errors).toEqual([]);
  });

  test('accepts files via drag and drop', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page);
    await app.gotoAuthed('/sessions/ses_done');
    const dataTransfer = await page.evaluateHandle(() => {
      const dt = new DataTransfer();
      dt.items.add(new File(['dropped content'], 'dropped.txt', { type: 'text/plain' }));
      return dt;
    });
    await page.locator('#composer-form').dispatchEvent('drop', { dataTransfer });
    await expect(page.locator('#composer-form .attachment-chip.pending')).toContainText('dropped.txt');
    expect(errors).toEqual([]);
  });
});
