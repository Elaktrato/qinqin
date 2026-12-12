// Flow: passkeys (#156) with Chromium's virtual authenticator (CDP WebAuthn). This spec's server is reached at
// http://localhost:<port> and has that as QINQIN_PUBLIC_URL: a passkey's RP ID cannot be an IP address. A learner adds
// a passkey in Settings, Account (password re-authentication; the first one shows recovery codes), signs out, signs
// in with the passkey alone, then with the password and the passkey as the second step, confirms creating an access
// token with the passkey, and removes it with the passkey. Real phones and security keys: the plan's Local follow-up.

import type { Page } from '@playwright/test';
import { test as base, expect } from '../support/fixtures';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { startServer, type RunningServer } from '../support/server';

const test = base.extend<object, { server: RunningServer }>({
	server: [
		async ({}, use, workerInfo) => {
			const server = await startServer(workerInfo.project.outputDir, `passkeys-w${workerInfo.workerIndex}`, {
				localhost: true
			});
			await use(server);
			await server.stop();
		},
		{ scope: 'worker', timeout: 60_000 }
	]
});

/**
 * A platform authenticator with user verification, answering without a prompt. It would answer the sign-in page's
 * autofill request (conditional UI) at once, so the page reports autofill as unavailable unless the spec turns it on.
 */
async function virtualAuthenticator(page: Page): Promise<void> {
	await page.addInitScript(() => {
		if (localStorage.getItem('e2e.passkeyAutofill') !== '1') {
			(
				PublicKeyCredential as unknown as { isConditionalMediationAvailable: () => Promise<boolean> }
			).isConditionalMediationAvailable = async () => false;
		}
	});
	const cdp = await page.context().newCDPSession(page);
	await cdp.send('WebAuthn.enable');
	await cdp.send('WebAuthn.addVirtualAuthenticator', {
		options: {
			protocol: 'ctap2',
			transport: 'internal',
			hasResidentKey: true,
			hasUserVerification: true,
			isUserVerified: true,
			automaticPresenceSimulation: true
		}
	});
}

async function signOut(page: Page): Promise<void> {
	await page.getByRole('button', { name: 'Account menu' }).click();
	await page.getByRole('menuitem', { name: /sign out/i }).click();
	await expect(page).toHaveURL(/\/login$/);
}

test('a learner adds a passkey, signs in with it, confirms with it and removes it', async ({ page, learner }) => {
	await virtualAuthenticator(page);
	await page.goto('/settings?tab=signin');
	const section = page.getByRole('region', { name: 'Passkeys' });
	await expect(section.getByText('You have no passkeys yet.')).toBeVisible();

	await section.getByRole('button', { name: 'Add a passkey' }).click();
	await section.getByLabel('Name').fill('Laptop');
	await section.getByLabel('Your password').fill(learner.password);
	await section.getByRole('button', { name: 'Create passkey' }).click();
	// The account's first second step: recovery codes, shown once.
	await expect(section.getByText(/first passkey turns on two-step sign-in/)).toBeVisible();
	await section.getByRole('switch', { name: 'I have saved these codes' }).click();
	await section.getByRole('button', { name: 'Continue' }).click();
	await expect(section.getByText('Laptop')).toBeVisible();
	await expect(section.getByText(/only at http:\/\/localhost:\d+/)).toBeVisible();

	// The passkey alone signs in (the button).
	await signOut(page);
	await page.getByRole('button', { name: 'Use a passkey' }).click();
	await expect(page).toHaveURL(/\/$/);
	await expect(page.getByRole('navigation', { name: 'Main' })).toBeVisible();

	// The browser's autofill (conditional UI): the sign-in page's pending request, which the virtual authenticator
	// answers at once, signs in with the passkey.
	await signOut(page);
	await page.evaluate(() => localStorage.setItem('e2e.passkeyAutofill', '1'));
	await page.reload();
	await expect(page).toHaveURL(/\/$/);
	await expect(page.getByRole('navigation', { name: 'Main' })).toBeVisible();
	await page.evaluate(() => localStorage.removeItem('e2e.passkeyAutofill'));
	// A fresh document, so the init script hides the autofill again (signing out does not reload the page).
	await page.reload();

	// The password now asks for the second step, which the passkey answers.
	await signOut(page);
	await page.getByLabel('Username').fill(learner.username);
	await page.getByLabel('Password', { exact: true }).fill(learner.password);
	await page.getByRole('button', { name: 'Sign in', exact: true }).click();
	await expect(page.getByText(/Confirm with your passkey/)).toBeVisible();
	await page.getByRole('button', { name: 'Use passkey' }).click();
	await expect(page).toHaveURL(/\/$/);

	// A passkey confirms creating an access token instead of the password.
	await page.goto('/settings?tab=tokens');
	await page.getByRole('button', { name: /new token/i }).click();
	const dialog = page.getByRole('dialog');
	await dialog.getByLabel('Name').fill('sync');
	await dialog.getByRole('button', { name: 'Confirm with a passkey instead' }).click();
	await expect(dialog.getByLabel('Your new access token')).toHaveValue(/^qq_pat_/);
	await dialog.getByRole('button', { name: 'Done' }).click();

	// Removing it with a passkey confirmation; the password alone signs in again afterwards.
	await page.goto('/settings?tab=signin');
	await page.setViewportSize(PHONE);
	await expectNoSidewaysScroll(page, '/settings?tab=signin (passkeys)');
	await section.getByRole('button', { name: 'Remove' }).click();
	await section.getByRole('button', { name: 'Confirm with a passkey instead' }).click();
	await expect(section.getByText('Passkey removed.')).toBeVisible();
	await expect(section.getByText('You have no passkeys yet.')).toBeVisible();
	const login = await page.request.post('/api/auth/login', {
		data: { username: learner.username, password: learner.password }
	});
	expect((await login.json()).status).toBe('ok');
});
