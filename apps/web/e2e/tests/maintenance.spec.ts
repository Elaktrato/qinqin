// Maintenance mode (#340): the administrator starts it in Settings → Admin → Maintenance; every page shows the
// banner with the message; a learner keeps studying, the server stores nothing meanwhile, and the reviews queued on
// the device reach the server once maintenance ends, exactly once. The server is the worker's own and shared by
// its specs, so every test ends maintenance in a finally.

import type { Page } from '@playwright/test';
import { expect, test } from '../support/fixtures';
import type { Api } from '../support/api';
import { signInPage } from '../support/api';
import { ADMIN } from '../support/build';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { msg } from '../support/messages';
import { addCards } from '../support/study';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

const MESSAGE = 'Updating the server. Reading works; changes wait until about noon.';

async function endMaintenance(admin: Api): Promise<void> {
	await admin.call('PUT', '/api/admin/maintenance', { active: false });
}

function banner(page: Page) {
	return page.getByRole('status').filter({ hasText: msg('app.maintenance.title') });
}

test('the administrator starts and ends maintenance in Settings; the banner shows the message', async ({ page, admin }) => {
	try {
		await signInPage(page, admin.base, ADMIN.username, ADMIN.password);
		await page.goto('/settings?tab=admin&section=maintenance');
		await expect(page.getByTestId('maintenance-status')).toHaveText(msg('admin.maintenance.statusOff'));
		await page.getByLabel(msg('admin.maintenance.message')).fill(MESSAGE);
		await page.getByRole('button', { name: msg('admin.maintenance.start') }).click();
		await expect(page.getByRole('status').filter({ hasText: msg('admin.maintenance.started') })).toBeVisible();
		const shown = banner(page);
		await expect(shown).toContainText(MESSAGE);
		await expectNoSidewaysScroll(page, 'Settings → Admin → Maintenance while on');

		// The public status says so too (what every tab polls).
		const status = await admin.call<{ active: boolean }>('GET', '/api/maintenance');
		expect(status.active).toBe(true);

		await page.getByRole('button', { name: msg('admin.maintenance.end') }).click();
		await expect(page.getByRole('status').filter({ hasText: msg('admin.maintenance.ended') })).toBeVisible();
		await expect(shown).toHaveCount(0);
	} finally {
		await endMaintenance(admin);
	}
});

test('reviews given during maintenance wait on the device and are sent once afterwards', async ({ page, admin, learner }) => {
	await addCards(learner, 'ja', [{ kind: 'vocab', written: '私' }]);
	const ws = learner.workspaces.ja;
	try {
		await admin.call('PUT', '/api/admin/maintenance', { active: true, message: MESSAGE });
		await page.goto('/study');
		await expect(banner(page)).toContainText(MESSAGE);
		await expectNoSidewaysScroll(page, 'the study page with the maintenance banner');

		const modal = page.getByRole('dialog', { name: msg('study.modal.title') });
		await modal.getByRole('button', { name: msg('study.summary.start') }).click();
		await page.getByRole('button', { name: msg('flashcards.card.showAnswer') }).click();
		await page.getByRole('button', { name: new RegExp(`^${msg('study.grade.good')}\\b`) }).click();
		await expect(page.getByText(msg('study.session.complete'))).toBeVisible();

		// The server refused the review and stored nothing; the device keeps it.
		expect(await learner.api.reviews(ws)).toHaveLength(0);

		await endMaintenance(admin);
		// The tab notices the end (here: the browser's online event; otherwise its next poll) and sends what waited.
		await page.evaluate(() => window.dispatchEvent(new Event('online')));
		await expect(banner(page)).toHaveCount(0);
		await expect.poll(async () => (await learner.api.reviews(ws)).length, { timeout: 30_000 }).toBe(1);
		const sent = await learner.api.reviews(ws);
		expect(sent[0].payload.grade).toBe(3);
	} finally {
		await endMaintenance(admin);
	}
});
