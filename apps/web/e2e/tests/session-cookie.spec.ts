// The session cookie (#377, docs/contracts/auth/session-cookie.json): no page script can read the session token, a
// session an earlier version kept in localStorage moves to the cookie, and tabs follow each other.

import { expect, test } from '../support/fixtures';
import { login } from '../support/api';

test.use({ signedIn: false });

const SESSION_COOKIE = /^(__Host-)?qinqin_session$/;

test('signing in sets an HttpOnly cookie the page cannot read; signing out clears it', async ({ page, context, baseURL, learner }) => {
	await page.goto('/login');
	await page.getByLabel('Username').fill(learner.username);
	await page.getByLabel('Password').fill(learner.password);
	await page.getByRole('button', { name: 'Sign in' }).click();
	await expect(page.getByRole('navigation', { name: 'Main' })).toBeVisible();

	const cookies = (await context.cookies()).filter((c) => SESSION_COOKIE.test(c.name));
	expect(cookies).toHaveLength(1);
	expect(cookies[0]).toMatchObject({ httpOnly: true, sameSite: 'Strict', path: '/' });
	const seen = await page.evaluate(() => ({
		cookie: document.cookie,
		key: localStorage.getItem('qinqin.sessionKey'),
		legacy: localStorage.getItem('qinqin.token'),
		values: Object.keys(localStorage).map((k) => localStorage.getItem(k) ?? '')
	}));
	expect(seen.cookie).not.toContain('qinqin_session');
	expect(seen.key).toMatch(/^[0-9a-f]{64}$/);
	expect(seen.legacy).toBeNull();
	// Nothing the page can read holds the token.
	for (const v of seen.values) expect(v).not.toContain(cookies[0].value);

	// The token alone is a bearer no more than the key alone is a session.
	const asKey = await fetch(`${baseURL}/api/auth/me`, { headers: { 'x-qinqin-csrf': seen.key! } });
	expect(asKey.status).toBe(401);

	await page.reload();
	await expect(page.getByRole('navigation', { name: 'Main' })).toBeVisible();

	await page.getByRole('button', { name: /account/i }).click();
	await page.getByRole('menuitem', { name: /sign out/i }).click();
	await expect(page).toHaveURL(/\/login$/);
	await expect.poll(async () => (await context.cookies()).filter((c) => SESSION_COOKIE.test(c.name)).length).toBe(0);
	expect(await page.evaluate(() => localStorage.getItem('qinqin.sessionKey'))).toBeNull();
});

test('a session kept by an earlier version moves to the cookie without signing in again', async ({ browser, baseURL, learner }) => {
	const legacy = await login(baseURL!, learner.username, learner.password);
	const ctx = await browser.newContext({ storageState: { cookies: [], origins: [{ origin: baseURL!, localStorage: [{ name: 'qinqin.token', value: legacy }] }] } });
	const page = await ctx.newPage();
	await page.goto('/');
	await expect(page.getByRole('navigation', { name: 'Main' })).toBeVisible();
	await expect.poll(() => page.evaluate(() => localStorage.getItem('qinqin.token'))).toBeNull();
	expect(await page.evaluate(() => localStorage.getItem('qinqin.sessionKey'))).toMatch(/^[0-9a-f]{64}$/);
	expect((await ctx.cookies()).filter((c) => SESSION_COOKIE.test(c.name) && c.httpOnly)).toHaveLength(1);
	// The token that sat in localStorage works no more.
	const old = await fetch(`${baseURL}/api/auth/me`, { headers: { authorization: `Bearer ${legacy}` } });
	expect(old.status).toBe(401);
	// The learner's own API session is untouched.
	expect((await learner.api.get<{ username: string }>('/api/auth/me')).username).toBe(learner.username);
	await ctx.close();
});

test('two tabs share the session: signing out in one signs out the other', async ({ browser, learner }) => {
	const ctx = await browser.newContext({ storageState: learner.browserState });
	const a = await ctx.newPage();
	const b = await ctx.newPage();
	await a.goto('/');
	await b.goto('/');
	await expect(a.getByRole('navigation', { name: 'Main' })).toBeVisible();
	await expect(b.getByRole('navigation', { name: 'Main' })).toBeVisible();
	await a.getByRole('button', { name: /account/i }).click();
	await a.getByRole('menuitem', { name: /sign out/i }).click();
	await expect(a).toHaveURL(/\/login$/);
	await expect(b).toHaveURL(/\/login$/);
	await ctx.close();
});
