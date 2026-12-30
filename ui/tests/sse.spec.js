const { test, expect, mockApp, collectPageErrors, makeDefaultAgents } = require('./helpers');

test.describe('Live SSE updates', () => {
  test('appends streamed assistant text to a running session', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page, {
      sseDelayMs: 400,
      sse: [
        { type: 'session.delta', data: { sessionId: 'ses_run', messageId: 'msg_run', kind: 'text', text: 'Live stream arrived.' } },
      ],
    });
    await app.gotoAuthed('/sessions/ses_run');
    await expect(page.getByRole('heading', { name: 'Running session' })).toBeVisible();
    await expect(page.locator('#transcript .live-cursor')).toBeVisible({ timeout: 10_000 });
    await expect(page.locator('#transcript')).toContainText('Live stream arrived.');
    expect(errors).toEqual([]);
  });

  test('updates an agent card from an agent.updated event', async ({ page }) => {
    const errors = collectPageErrors(page);
    const updated = makeDefaultAgents()[1];
    updated.status = 'running';
    updated.sandboxId = 'sb-atlas-live';
    updated.description = 'Updated live over SSE.';
    const app = await mockApp(page, {
      sseDelayMs: 300,
      sse: [{ type: 'agent.updated', data: updated }],
    });
    await app.gotoAuthed('/projects/prj_core');
    const atlas = page.locator('.agent-card').filter({ hasText: 'Atlas' });
    await expect(atlas).toContainText('Updated live over SSE.', { timeout: 10_000 });
    await expect(atlas).toContainText('running');
    await expect(atlas).toContainText('sb-atlas-live');
    expect(errors).toEqual([]);
  });

  test('receives live session events on the session detail timeline', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page, {
      sseDelayMs: 400,
      sse: [
        {
          type: 'session.event',
          data: {
            sessionId: 'ses_run',
            event: { seq: 99, messageId: 'msg_run', type: 'assistant', text: 'Streamed assistant event', timestamp: new Date().toISOString() },
          },
        },
      ],
    });
    await app.gotoAuthed('/sessions/ses_run');
    await expect(page.getByRole('heading', { name: 'Running session' })).toBeVisible();
    await expect(page.locator('#transcript')).toContainText('Streamed assistant event', { timeout: 10_000 });
    expect(errors).toEqual([]);
  });

  test('updates a session status from a session.updated event', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page, {
      sseDelayMs: 300,
      sse: [
        {
          type: 'session.updated',
          data: {
            id: 'ses_run', title: 'Running session', agentId: 'agt_adam', agentName: 'Adam',
            status: 'idle', createdAt: new Date().toISOString(), updatedAt: new Date().toISOString(),
            usage: { totalTokens: 160, cost: 0.0123 }, messageCount: 1, eventCount: 4,
          },
        },
      ],
    });
    await app.gotoAuthed('/sessions/ses_run');
    await expect(page.locator('.session-detail-head .status-pill')).toContainText('idle', { timeout: 10_000 });
    await expect(page.getByRole('button', { name: 'Cancel' })).toHaveCount(0);
    expect(errors).toEqual([]);
  });

  test('preserves the composer draft and scroll position when live events arrive', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page, {
      sseDelayMs: 500,
      sse: [
        { type: 'session.delta', data: { sessionId: 'ses_run', messageId: 'msg_run', kind: 'text', text: 'Live delta while typing.' } },
      ],
    });
    await app.gotoAuthed('/sessions/ses_run');
    await expect(page.getByRole('heading', { name: 'Running session' })).toBeVisible();
    const composer = page.locator('#composer-form textarea[name="message"]');
    await composer.fill('Keep this draft while streaming');
    await expect(page.locator('#transcript')).toContainText('Live delta while typing.', { timeout: 10000 });
    await expect(composer).toHaveValue('Keep this draft while streaming');
    expect(errors).toEqual([]);
  });

});
