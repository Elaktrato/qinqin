// Extra flow: open registration and create an account in the browser.

import { randomBytes } from 'node:crypto';
import { ADMIN } from '../support/build';
import { expect, test } from '../support/fixtures';

test.use({ signedIn: false });

test('with registration open, a newcomer creates an account and lands on Home', async ({ page, admin }) => {
	await admin.call('PATCH', '/api/admin/settings/auth', { registration: 'open', currentPassword: ADMIN.password });
	const username = `newcomer-${randomBytes(4).toString('hex')}`;

	await page.goto('/register');
	await expect(page.getByRole('heading', { level: 1, name: 'Create account' })).toBeVisible();
	await page.getByLabel('Username').fill(username);
	// #316: the checklist under the field ticks each rule as it is met, before submit.
	const rules = page.getByRole('list', { name: 'Password rules' });
	await page.getByLabel('Password', { exact: true }).fill('short');
	await expect(rules.getByText('Not yet: At least 12 characters')).toBeAttached();
	await page.getByLabel('Password', { exact: true }).fill(`e2e-${randomBytes(8).toString('hex')}-Pw1!`);
	await expect(rules.getByText('Met: At least 12 characters')).toBeAttached();
	await expect(rules.getByText('Met: A special character, such as ! or %')).toBeAttached();
	await page.getByRole('button', { name: 'Create account' }).click();

	await expect(page).toHaveURL(/\/$/);
	await expect(page.getByRole('navigation', { name: 'Main' })).toBeVisible();
	const { users } = await admin.get<{ users: { username: string }[] }>('/api/admin/users');
	expect(users.map((u) => u.username)).toContain(username);
});
