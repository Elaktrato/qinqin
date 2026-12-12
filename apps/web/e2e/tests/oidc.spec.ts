// Flow: sign-in providers (#337) against a small OpenID provider in the test (support/oidcProvider.ts). This spec's
// server has http://localhost:<port> as QINQIN_PUBLIC_URL (the redirect URI) and QINQIN_OIDC_ALLOW_PRIVATE=1 (the
// provider listens on 127.0.0.1). The administrator adds the provider in Settings, Admin, Sign-in; a learner links it
// in Settings, Account (password re-authentication), signs out, and signs in with the provider's button. Real
// Authentik, Authelia, Keycloak, Google and Microsoft: the plan's Local follow-up.

import type { Page } from '@playwright/test';
import { test as base, expect } from '../support/fixtures';
import { sessionState } from '../support/api';
import { ADMIN } from '../support/build';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { startFakeProvider, type FakeProvider } from '../support/oidcProvider';
import { startServer, type RunningServer } from '../support/server';

const test = base.extend<object, { server: RunningServer; idp: FakeProvider }>({
	server: [
		async ({}, use, workerInfo) => {
			const server = await startServer(workerInfo.project.outputDir, `oidc-w${workerInfo.workerIndex}`, {
				localhost: true,
				env: { QINQIN_OIDC_ALLOW_PRIVATE: '1' }
			});
			await use(server);
			await server.stop();
		},
		{ scope: 'worker', timeout: 60_000 }
	],
	idp: [
		async ({}, use) => {
			const idp = await startFakeProvider();
			await use(idp);
			await idp.stop();
		},
		{ scope: 'worker' }
	]
});

async function signOut(page: Page): Promise<void> {
	await page.getByRole('button', { name: 'Account menu' }).click();
	await page.getByRole('menuitem', { name: /sign out/i }).click();
	await expect(page).toHaveURL(/\/login$/);
}

test('the administrator adds a provider; a learner links it and signs in with it', async ({
	page,
	learner,
	idp,
	server,
	browser,
	admin: _admin
}) => {
	// The administrator, in their own browser context.
	const adminContext = await browser.newContext({
		baseURL: server.url,
		storageState: await sessionState(server.url, ADMIN.username, ADMIN.password)
	});
	const admin = await adminContext.newPage();
	await admin.goto('/settings?tab=admin&section=signin');
	const section = admin.getByRole('main');
	await expect(section.getByText(`${server.url}/api/auth/oidc/callback`)).toBeVisible();
	await section.getByRole('button', { name: 'Add a sign-in service' }).click();
	await section.getByLabel('Button name').fill('Keycloak');
	await section.getByLabel('Short name').fill('kc');
	await section.getByLabel('Issuer URL').fill(idp.issuer);
	await section.getByLabel('Client ID').fill(idp.clientId);
	await section.getByLabel('Client secret').fill(idp.clientSecret);
	await section.getByRole('button', { name: 'Save' }).click();
	const sheet = admin.getByRole('dialog', { name: 'Add this provider?' });
	await sheet.getByLabel('Your own password, to confirm').fill(ADMIN.password);
	await sheet.getByRole('button', { name: 'Save' }).click();
	await expect(section.getByText('Sign-in service added.')).toBeVisible();
	await expect(section.getByText(idp.issuer)).toBeVisible();
	await adminContext.close();

	// The learner links it.
	idp.signInAs(`sub-${learner.username}`, `${learner.username}@corp.example`);
	await page.goto('/settings?tab=signin');
	const linked = page.getByRole('region', { name: 'Linked accounts' });
	await expect(linked.getByText('Not linked')).toBeVisible();
	await linked.getByRole('button', { name: 'Link Keycloak' }).click();
	await linked.getByLabel('Your password').fill(learner.password);
	await linked.getByRole('button', { name: 'Continue to Keycloak' }).click();
	// Off to the provider and back: the handoff in the fragment, finished with the kept binding.
	await expect(linked.getByText('Keycloak is now linked. You can sign in with it.')).toBeVisible();
	await expect(linked.getByText(`${learner.username}@corp.example`)).toBeVisible();
	expect(new URL(page.url()).hash).toBe('');

	await page.setViewportSize(PHONE);
	await expectNoSidewaysScroll(page, 'Settings, Account with a linked account');

	// The provider alone signs in.
	await signOut(page);
	await page.getByRole('button', { name: 'Continue with Keycloak' }).click();
	await expect(page).toHaveURL(/\/$/);
	await expect(page.getByRole('navigation', { name: 'Main' })).toBeVisible();

	// Someone the provider knows but qinqin does not: told to link, not signed in.
	await signOut(page);
	idp.signInAs('a-stranger', 'stranger@corp.example');
	await page.getByRole('button', { name: 'Continue with Keycloak' }).click();
	await expect(page.getByRole('alert')).toContainText('No qinqin account is linked to this account yet');
	await expect(page).toHaveURL(/\/login$/);
});
