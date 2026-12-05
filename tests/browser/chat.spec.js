import { expect, test } from '@playwright/test';

test('restores a partial reply on refresh, then stops and retries it', async ({ page }) => {
    await page.goto('/login');
    await page.getByLabel('Email').fill('browser@example.test');
    await page.getByLabel('Password').fill('password');
    await page.getByRole('button', { name: 'Sign in' }).click();
    await expect(page).toHaveURL(/\/chat$/);

    const composer = page.getByRole('textbox', { name: 'Message Signal' });
    const prompt = 'Try this research prompt.';
    await composer.fill(prompt);
    await page.getByRole('button', { name: 'Send message' }).click();
    await expect(page.getByText('Partial browser test reply.')).toBeVisible();

    await expect(page).toHaveURL(/\/chat\/\d+$/);
    const frames = [];
    page.on('websocket', (socket) => {
        socket.on('framereceived', ({ payload }) => frames.push(JSON.parse(payload.toString()).event));
    });
    const authorized = page.waitForResponse((response) => new URL(response.url()).pathname === '/broadcasting/auth');
    await page.reload();
    expect((await authorized).ok()).toBe(true);
    await expect.poll(() => frames).toContain('reply.updated');
    await expect(page.getByText(prompt, { exact: true })).toHaveCount(1);
    await expect(page.getByText('Partial browser test reply.')).toBeVisible();

    await page.getByRole('button', { name: 'Stop generating' }).click();
    await expect(composer).toHaveValue(prompt);
    await expect(page.getByText('Partial browser test reply.')).toHaveCount(0);

    await page.getByRole('button', { name: 'Retry message' }).click();
    await expect(page).toHaveURL(/\/chat\/\d+$/);
    await expect(page.getByText('Completed browser test reply.')).toBeVisible();
    await page.reload();
    await expect(page.getByText(prompt, { exact: true })).toHaveCount(1);
    await expect(page.getByText('Completed browser test reply.')).toBeVisible();
});
