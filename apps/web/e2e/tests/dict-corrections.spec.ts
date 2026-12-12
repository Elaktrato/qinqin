// Dictionary corrections (#333) on a phone: the learner suggests a reading for everyone on the entry page, an
// administrator rejects it with a note (rejecting leaves the shared dictionary as it is for the other specs on the
// shared server), and the learner sees the status and the note under Your correction suggestions. Not run on the
// builder's machine (owner rule): CI runs it.

import { randomBytes } from 'node:crypto';
import { expect, test } from '../support/fixtures';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { msg } from '../support/messages';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

test('suggest a reading; an administrator rejects it with a note; the learner sees it', async ({
	page,
	admin,
	learner
}) => {
	const tag = randomBytes(3).toString('hex');
	const entry = await learner.entryId('zh', '好');

	await page.goto(`/entry/${entry}`);
	await page.getByRole('button', { name: msg('entry.corrections.suggest') }).click();
	await expect(page.getByText(/CC BY/)).toBeVisible();
	const reading = page.getByRole('textbox', {
		name: msg('entry.corrections.form.reading', { type: 'pinyin' })
	});
	await reading.fill(`hǎo ${tag}`);
	await page.getByRole('textbox', { name: msg('entry.corrections.form.reason') }).fill(`e2e ${tag}`);
	await page.getByRole('button', { name: msg('entry.corrections.form.submit') }).click();
	await expect(page.getByText(msg('entry.corrections.form.sent'))).toBeVisible();
	await expectNoSidewaysScroll(page, 'the entry page after suggesting a correction');

	const queue = await admin.get<{
		corrections: { id: number; reason: string }[];
	}>('/api/admin/corrections');
	const mine = queue.corrections.find((c) => c.reason === `e2e ${tag}`);
	expect(mine).toBeTruthy();
	await admin.post(`/api/admin/corrections/${mine!.id}/decision`, {
		action: 'reject',
		note: `not a reading ${tag}`
	});

	await page.goto('/corrections');
	const item = page.getByRole('listitem').filter({ hasText: `hǎo ${tag}` });
	await expect(item.getByText(msg('entry.corrections.status.rejected'))).toBeVisible();
	await expect(item.getByText(msg('entry.corrections.note', { note: `not a reading ${tag}` }))).toBeVisible();
	await expectNoSidewaysScroll(page, '/corrections');
});
