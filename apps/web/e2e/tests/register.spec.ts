// Extra flow: open registration and create an account in the browser.

import { randomBytes } from 'node:crypto';
import { ADMIN } from '../support/build';
import { Api, login } from '../support/api';
import { expect, test } from '../support/fixtures';

test.use({ signedIn: false });

test('with registration open, a newcomer creates an account, sets it up in five steps and lands on Home', async ({
	page,
	admin,
	server
}) => {
	await admin.call('PATCH', '/api/admin/settings/auth', { registration: 'open', currentPassword: ADMIN.password });
	const username = `newcomer-${randomBytes(4).toString('hex')}`;

	await page.goto('/register');
	await expect(page.getByRole('heading', { level: 1, name: 'Create your account' })).toBeVisible();
	await page.getByLabel('Username').fill(username);
	// #316: the checklist under the field ticks each rule as it is met, before submit.
	const rules = page.getByRole('list', { name: 'Password rules' });
	await page.getByLabel('Password', { exact: true }).fill('short');
	await expect(rules.getByText('Not yet: At least 12 characters')).toBeAttached();
	await page.getByLabel('Password', { exact: true }).fill(`e2e-${randomBytes(8).toString('hex')}-Pw1!`);
	await expect(rules.getByText('Met: At least 12 characters')).toBeAttached();
	await expect(rules.getByText('Met: A special character, such as ! or %')).toBeAttached();
	const password = await page.getByLabel('Password', { exact: true }).inputValue();
	await page.getByRole('button', { name: 'Create account' }).click();

	// #368: a new account goes on to Setup (SignUp → Setup board), which writes what the starter flow writes.
	await expect(page).toHaveURL(/\/setup$/);
	await expect(page.getByRole('heading', { level: 1, name: 'What are you learning?' })).toBeVisible();
	await page.getByRole('checkbox', { name: 'Chinese' }).check();
	await page.getByRole('button', { name: 'Continue' }).click();
	await expect(page.getByRole('heading', { level: 1, name: 'Where are you starting?' })).toBeVisible();
	await page
		.getByRole('radiogroup', { name: 'Where you start in Chinese' })
		.getByRole('radio', { name: /I know some already/ })
		.click();
	await page.getByRole('radiogroup', { name: 'Known up to' }).getByRole('radio').first().click();
	await page.getByRole('button', { name: 'Continue' }).click();
	await expect(page.getByRole('heading', { level: 1, name: 'How much a day?' })).toBeVisible();
	await page.getByRole('radio', { name: 'Light · 10 min' }).click();
	await page.getByRole('button', { name: 'Continue' }).click();
	// Step 4: the default goals (Learn words, Reading and grammar), the Reader switched off by hand.
	await expect(page.getByRole('heading', { level: 1, name: 'How do you want to study?' })).toBeVisible();
	await page.getByRole('button', { name: 'Choose each one' }).click();
	await page.getByRole('switch', { name: /^Reader/ }).click();
	await page.getByRole('button', { name: 'Continue' }).click();
	// Step 5: the look, Dark.
	await expect(page.getByRole('heading', { level: 1, name: 'Pick a look' })).toBeVisible();
	await page.getByRole('radio', { name: 'Dark' }).click();
	await page.getByRole('button', { name: 'Start studying' }).click();

	await expect(page).toHaveURL(/\/$/);
	await expect(page.getByRole('navigation', { name: 'Main' })).toBeVisible();
	const { users } = await admin.get<{ users: { username: string }[] }>('/api/admin/users');
	expect(users.map((u) => u.username)).toContain(username);

	// What Setup wrote, read back as the newcomer.
	const api = new Api(server.url, await login(server.url, username, password));
	const zh = (await api.get<{ id: number; language: string }[]>('/api/workspaces')).find((w) => w.language === 'zh')!;
	const goals = await api.get<{ data: { history: { metric: string; target: number }[] } }>(
		`/api/rows/goals:workspace?workspace=${zh.id}`
	);
	expect(goals.data.history.at(-1)).toMatchObject({ metric: 'flashcards:studyTime', target: 10 });
	expect((await api.get<unknown[]>(`/api/rows?workspace=${zh.id}&prefix=known:`)).length).toBeGreaterThan(0);
	const features = await api.get<{ id: string; enabled: boolean }[]>('/api/features');
	// The Journal is in no picked goal, the Reader was switched off by hand.
	expect(features.find((f) => f.id === 'journal')?.enabled).toBe(false);
	expect(features.find((f) => f.id === 'reader')?.enabled).toBe(false);
	// Tone pairs belongs to Listen and speak, not picked: hidden in the workspace.
	const workspace = (await api.get<{ id: number; settings: Record<string, unknown> }[]>('/api/workspaces')).find(
		(w) => w.id === zh.id
	)!;
	expect(workspace.settings.practiceDrills).toEqual({
		'tone-pairs': false,
		'look-alikes': false,
		'sentence-dictation': false,
		'hear-tones': false
	});
});

test('with approval required, a sign-up waits, cannot sign in, and signs in once approved (#321)', async ({
	page,
	admin
}) => {
	await admin.call('PATCH', '/api/admin/settings/auth', {
		registration: 'approval',
		currentPassword: ADMIN.password
	});
	const username = `waiting-${randomBytes(4).toString('hex')}`;
	const password = `e2e-${randomBytes(8).toString('hex')}-Pw!`;

	await page.goto('/register');
	await expect(page.getByText('An administrator approves new accounts.', { exact: false })).toBeVisible();
	await page.getByLabel('Username').fill(username);
	await page.getByLabel('Password', { exact: true }).fill(password);
	await page.getByRole('button', { name: 'Create account' }).click();
	await expect(page.getByRole('heading', { level: 1, name: 'Waiting for approval' })).toBeVisible();

	// No account yet: the admin's user list does not have it, and sign-in says it waits.
	const { users } = await admin.get<{ users: { username: string }[] }>('/api/admin/users');
	expect(users.map((u) => u.username)).not.toContain(username);
	await page.goto('/login');
	await page.getByLabel('Username').fill(username);
	await page.getByLabel('Password', { exact: true }).fill(password);
	await page.getByRole('button', { name: 'Sign in' }).click();
	await expect(page.getByRole('alert')).toContainText("waiting for an administrator's approval");

	const { requests } = await admin.get<{ requests: { id: number; username: string }[] }>('/api/admin/registrations');
	const mine = requests.find((r) => r.username === username);
	expect(mine).toBeTruthy();
	await admin.post(`/api/admin/registrations/${mine!.id}/approve`, { groupIds: [] });

	await page.getByLabel('Username').fill(username);
	await page.getByLabel('Password', { exact: true }).fill(password);
	await page.getByRole('button', { name: 'Sign in' }).click();
	await expect(page).toHaveURL(/\/$/);
	await expect(page.getByRole('navigation', { name: 'Main' })).toBeVisible();
	await admin.call('PATCH', '/api/admin/settings/auth', { registration: 'closed' });
});
