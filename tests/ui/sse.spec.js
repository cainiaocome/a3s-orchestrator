const { test, expect, mockApp, collectPageErrors, makeDefaultAgents } = require('./helpers');

test.describe('Live SSE updates', () => {
  test('appends streamed assistant text to a running task', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page, {
      sseDelayMs: 400,
      sse: [
        { type: 'task.delta', data: { taskId: 'tsk_run', kind: 'text', text: 'Live stream arrived.' } },
      ],
    });
    await app.gotoAuthed('/tasks/tsk_run');
    await expect(page.getByRole('heading', { name: 'Running task' })).toBeVisible();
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
    await app.gotoAuthed('/swarm');
    const atlas = page.locator('.agent-card').filter({ hasText: 'Atlas' });
    await expect(atlas).toContainText('Updated live over SSE.', { timeout: 10_000 });
    await expect(atlas).toContainText('running');
    await expect(atlas).toContainText('sb-atlas-live');
    expect(errors).toEqual([]);
  });

  test('receives live task events on the task detail timeline', async ({ page }) => {
    const errors = collectPageErrors(page);
    const app = await mockApp(page, {
      sseDelayMs: 400,
      sse: [
        {
          type: 'task.event',
          data: {
            taskId: 'tsk_run',
            event: { seq: 99, type: 'assistant', text: 'Streamed assistant event', timestamp: new Date().toISOString() },
          },
        },
      ],
    });
    await app.gotoAuthed('/tasks/tsk_run');
    await expect(page.getByRole('heading', { name: 'Running task' })).toBeVisible();
    await expect(page.locator('#transcript')).toContainText('Streamed assistant event', { timeout: 10_000 });
    expect(errors).toEqual([]);
  });
});
