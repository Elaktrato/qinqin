// The storage overview (#310): an administrator opens Settings → Admin → Storage on a phone, the first visit measures
// the data directory in the background, the page shows the total, the categories, a learner's books under their
// name in the full list (never the book's title) and the packs, measures again on request and removes older safety copies.

import { expect, test } from '../support/fixtures';
import { signInPage } from '../support/api';
import { ADMIN } from '../support/build';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { addBook } from '../support/study';
import { msg, msgPattern } from '../support/messages';
import { confirmAsAdmin } from '../support/adminConfirm';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

test('an administrator sees where the disk space goes', async ({ page, admin, learner }) => {
	await addBook(learner, 'ja', '秘密の本のタイトル', ['私は学校に行きます。']);
	// Another spec on this worker's server may have scanned already (the dashboard starts one); a report up to 10
	// minutes old is reused, so ask for a fresh one that sees this book.
	await admin.post('/api/admin/storage/refresh', {});
	await signInPage(page, admin.base, ADMIN.username, ADMIN.password);
	await page.goto('/settings?tab=admin&section=storage');
	await expect(page.getByRole('heading', { name: msg('admin.section.storage'), level: 1 })).toBeVisible();

	// The page polls the running scan until the report is there.
	const scan = page.getByTestId('storage-scan');
	await expect(scan).toHaveText(msgPattern('admin.storage.scan.done'), { timeout: 30_000 });
	await expect(page.getByTestId('storage-total')).not.toBeEmpty();
	const categories = page.getByTestId('storage-categories');
	await expect(categories).toContainText(msg('admin.storage.cat.database'));
	await expect(categories).toContainText(msg('admin.storage.cat.books'));
	await expect(page.getByTestId('storage-users')).not.toBeEmpty();
	// Seeded packs keep no files in the data directory; they are listed by their database share.
	await expect(page.getByTestId('storage-packs')).not.toBeEmpty();
	await expect(page.getByTestId('storage-largest')).not.toBeEmpty();
	// The worker's server has other learners too: find this one in the full list, with their book counted for them.
	const all = await admin.get<{ users: { username: string; books: { bytes: number; files: number } }[] }>(
		'/api/admin/storage/users?limit=200'
	);
	const mine = all.users.find((u) => u.username === learner.username);
	expect(mine?.books.files, "the learner's book files").toBeGreaterThan(0);
	// Sizes and counts only: the book's title is nowhere on the page.
	await expect(page.locator('body')).not.toContainText('秘密の本のタイトル');
	await expectNoSidewaysScroll(page, 'Settings → Admin → Storage');

	// Measure again: the button waits for the scan, then the report is back.
	await page.getByRole('button', { name: msg('admin.storage.refresh') }).click();
	await expect(scan).toHaveText(msgPattern('admin.storage.scan.done'), { timeout: 30_000 });

	// Nobody restored anything: there is no older copy to remove.
	await page.getByRole('button', { name: new RegExp(`^${msg('admin.storage.prune')}`) }).click();
	await confirmAsAdmin(page, msg('admin.storage.prune.title'), msg('admin.storage.prune'));
	await expect(page.getByRole('status').filter({ hasText: msg('admin.storage.prunedNone') })).toBeVisible();
	await expectNoSidewaysScroll(page, 'Settings → Admin → Storage after the actions');
});

test('a learner cannot open the storage overview', async ({ learner, server }) => {
	const res = await fetch(`${server.url}/api/admin/storage`, {
		headers: { Authorization: `Bearer ${learner.api.token}` }
	});
	expect(res.status).toBe(403);
	const anonymous = await fetch(`${server.url}/api/admin/storage`);
	expect(anonymous.status).toBe(401);
});
