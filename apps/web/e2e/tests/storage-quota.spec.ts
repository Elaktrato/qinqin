// Storage quotas (#317): quotas are off by default; an administrator sets one for a learner, the learner's next book
// upload is refused with quota_exceeded before anything is stored, and Settings → Account → Storage shows the learner
// their usage and that the quota is used up, on a phone. Nothing the learner stored is deleted.

import { expect, test } from '../support/fixtures';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { addBook } from '../support/study';
import { msg } from '../support/messages';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

test('an upload over a quota is refused and the learner sees why', async ({ page, admin, learner }) => {
	// Off by default: the learner uploads a book.
	await addBook(learner, 'ja', '最初の本', ['私は学校に行きます。']);
	const { users } = await admin.get<{ users: { id: number; username: string }[] }>('/api/admin/users');
	const id = users.find((u) => u.username === learner.username)?.id;
	expect(id, 'the learner in the admin list').toBeTruthy();
	// The quota is exactly what the learner stores now: it is used up.
	const { totalBytes } = await learner.api.get<{ totalBytes: number }>('/api/account/storage');
	expect(totalBytes).toBeGreaterThan(0);
	await admin.call('PUT', `/api/admin/storage/quotas/users/${id}`, {
		limits: { total: totalBytes, books: null, journalPhotos: null, avatars: null }
	});

	const refused = await addBook(learner, 'ja', '二冊目の本', ['今日は雨です。']).then(
		() => '',
		(err: Error) => err.message
	);
	expect(refused).toContain('413');
	expect(refused).toContain('quota_exceeded');
	const books = await learner.api.get<unknown[]>(`/api/library/books?workspace=${learner.workspaces.ja}`);
	expect(books, 'the first book stays, the second was not stored').toHaveLength(1);

	await page.goto('/settings?tab=files');
	await expect(
		page.getByRole('heading', { level: 1, name: msg('settings.screens.files'), exact: true })
	).toBeVisible();
	await expect(page.getByTestId('storage-notice')).toHaveAttribute('role', 'alert');
	await expect(page.getByTestId('storage-notice')).toContainText(msg('admin.storage.quota.key.total'));
	await expectNoSidewaysScroll(page, 'Settings → Account → Your files over the quota');
});
