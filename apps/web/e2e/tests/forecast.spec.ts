// Flow: the review forecast on Progress → Forecast (#304, #363, docs/contracts/stats/forecast.json). A learner with a card due in a few
// days, an overdue card and two new cards sees the reviews of the next 30 days with today's, the new cards at the
// daily limit and the overdue line; 7 days narrows the range; the table carries the numbers; a suspended card
// (#302) leaves the forecast.

import { expect, test } from '../support/fixtures';
import { msg } from '../support/messages';
import { addCards } from '../support/study';

test('the forecast counts due, overdue and new cards, narrows to 7 days, and leaves a suspended card out', async ({
	page,
	learner
}) => {
	// One Easy review: due about 8 days later (FSRS), so 学校 (3 days ago) comes in a few days and 本 (20 days ago) is overdue.
	await addCards(learner, 'ja', [
		{ kind: 'vocab', written: '学校', reviewedDaysAgo: 3 },
		{ kind: 'vocab', written: '本', reviewedDaysAgo: 20 },
		{ kind: 'vocab', written: '水' },
		{ kind: 'vocab', written: '私' }
	]);

	await page.goto('/stats/forecast');
	const widget = page.getByRole('region', { name: msg('stats.tabs.forecast') });
	const summary = widget.getByTestId('forecast-summary');
	await expect(summary).toContainText(msg('stats.forecast.summary', { count: 2, days: 30, today: 1 }));
	await expect(summary).toContainText(msg('stats.forecast.newCards', { count: 2 }));
	await expect(widget.getByText(msg('stats.forecast.overdue', { count: 1 }))).toBeVisible();

	await widget.getByRole('radio', { name: msg('stats.forecast.rangeDays', { count: 7 }) }).check();
	await expect(summary).toContainText(msg('stats.forecast.summary', { count: 2, days: 7, today: 1 }));
	await expect(widget.locator('.column')).toHaveCount(7);

	await widget.getByText(msg('stats.forecast.showTable')).click();
	const table = widget.getByRole('table', { name: msg('stats.forecast.caption') });
	await expect(table.getByRole('row')).toHaveCount(8);
	// Today: the overdue card (young) and the two new cards.
	const today = table.getByRole('row', { name: new RegExp(`^${msg('stats.forecast.today')}`) });
	await expect(today.getByRole('cell').last()).toHaveText('3');

	// Suspending the overdue word takes it out of the forecast.
	const entry = await learner.entryId('ja', '本');
	await page.goto(`/entry/${entry}`);
	await page.getByRole('button', { name: msg('entry.study.suspendLabel') }).click();
	await expect(page.getByRole('button', { name: msg('entry.study.suspendLabel') })).toHaveAttribute(
		'aria-pressed',
		'true'
	);
	// The button shows as the write is made; its push lands a moment later, and the full page load below would cut it
	// short under load (the forecast then still counts the card): wait until the server has the suspension.
	const ws = learner.workspaces.ja;
	await expect
		.poll(async () => {
			const pulled = await learner.api.get<{
				collections: { cards: { id: string; extra: { suspended?: unknown } }[] };
			}>(`/api/sync/pull?v=2&collections=cards&limit=2000&workspace=${ws}`);
			return pulled.collections.cards.some((card) => card.extra.suspended !== undefined);
		})
		.toBe(true);
	await page.goto('/stats/forecast');
	await expect(summary).toContainText(msg('stats.forecast.summary', { count: 1, days: 30, today: 0 }));
	await expect(widget.getByText(msg('stats.forecast.overdue', { count: 1 }))).toHaveCount(0);
});
