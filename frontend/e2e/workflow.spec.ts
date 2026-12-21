import { Page, expect, test } from '@playwright/test';

/**
 * One complete story through the whole system: a manager plans work, a team member does
 * it, and the manager sees the result.
 */
const password = () => process.env['SEED_PASSWORD']!;
const PROJECT = 'Website relaunch';
const TASK = 'Design the home page';

async function signIn(page: Page, email: string): Promise<void> {
  await page.goto('/login');
  await page.locator('#email').fill(email);
  await page.locator('#password').fill(password());
  await page.locator('form button[type=submit]').click();
  await expect(page).toHaveURL(/workspace\/dashboard/);
}

async function signOut(page: Page): Promise<void> {
  await page.getByRole('button', { name: 'Sign out' }).click();
  await expect(page).toHaveURL(/login/);
}

test('a task goes from the manager to the team member and back', async ({ page }) => {
  await test.step('the manager creates a project', async () => {
    await signIn(page, 'manager@acme.test');
    await page.goto('/workspace/projects');
    await page.getByRole('button', { name: 'New project' }).click();
    await page.locator('#project-name').fill(PROJECT);
    await page.locator('#project-status').selectOption('active');
    await page.getByRole('button', { name: 'Create project' }).click();
    // Depending on the page, the new project is opened or listed. Open it either way.
    await page
      .getByRole('link', { name: PROJECT })
      .or(page.getByRole('heading', { name: PROJECT }))
      .first()
      .click();
    await expect(page.getByRole('heading', { name: PROJECT })).toBeVisible();
  });

  await test.step('adds a team member and gives them a task', async () => {
    const picker = page.locator('#member-picker');
    const priya = picker.locator('option', { hasText: 'Priya' });
    await picker.selectOption(await priya.getAttribute('value'));
    await page.getByRole('button', { name: 'Add member' }).click();
    await expect(picker.locator('option', { hasText: 'Priya' })).toHaveCount(0);

    await page.getByRole('button', { name: 'New task' }).click();
    await page.locator('#task-title').fill(TASK);
    const assignee = page.locator('#task-assignee');
    await assignee.selectOption(
      await assignee.locator('option', { hasText: 'Priya' }).getAttribute('value'),
    );
    await page.getByRole('button', { name: 'Create task' }).click();
    await expect(page.getByRole('link', { name: TASK })).toBeVisible();
    await signOut(page);
  });

  await test.step('the team member is told and opens the task', async () => {
    await signIn(page, 'priya@acme.test');
    await page.getByRole('link', { name: /Notifications/ }).click();
    await page.getByRole('button', { name: /A task was assigned to you/ }).click();
    await expect(page.getByRole('heading', { name: TASK })).toBeVisible();
    // A team member may work on the task, but not delete it.
    await expect(page.getByRole('button', { name: 'Delete' })).toHaveCount(0);
  });

  await test.step('comments, uploads a file and finishes the task', async () => {
    await page.locator('#new-comment').fill('The first draft is ready.');
    await page.getByRole('button', { name: 'Comment', exact: true }).click();
    await expect(page.getByText('The first draft is ready.')).toBeVisible();

    await page.locator('#task-file').setInputFiles({
      name: 'draft.txt',
      mimeType: 'text/plain',
      buffer: Buffer.from('Home page draft'),
    });
    const download = page.waitForEvent('download');
    await page.getByRole('button', { name: 'draft.txt' }).click();
    expect((await download).suggestedFilename()).toBe('draft.txt');

    await page.locator('#task-status-select').selectOption('done');
    await expect(page.getByText('Completed', { exact: true })).toBeVisible();
    await signOut(page);
  });

  await test.step('the manager sees the result', async () => {
    await signIn(page, 'manager@acme.test');
    await expect(page.getByText('1 of 1 tasks done')).toBeVisible();
    await page.getByRole('link', { name: /Notifications/ }).click();
    await expect(page.getByRole('button', { name: /Task status changed/ })).toBeVisible();
  });
});
