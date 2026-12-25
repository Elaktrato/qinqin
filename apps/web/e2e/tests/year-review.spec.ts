// Flow: Progress → Your year (docs/contracts/stats/year.json). A learner with a few reviews this year opens the year in
// review from the overview's link: the headline counts the days studied, the chart starts day by day (a short span),
// the measure and the grain switch what it shows, the arrow keys read a column, and the calendar reads a day. At
// 360 px nothing scrolls sideways.

import { expect, test } from '../support/fixtures';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { msg } from '../support/messages';
import { addCards } from '../support/study';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

test('the year in review counts the days, and its chart and calendar switch and read', async ({ page, learner }) => {
	// Reviews on today's and earlier days of this month only, so the month's column holds all three on any date.
	const now = new Date();
	const back = (n: number) => Math.min(n, now.getUTCDate() - 1);
	await addCards(learner, 'ja', [
		{ kind: 'vocab', written: '学校', reviewedDaysAgo: back(2), answerMs: 20_000 },
		{ kind: 'vocab', written: '本', reviewedDaysAgo: back(1), answerMs: 30_000 },
		{ kind: 'vocab', written: '水', reviewedDaysAgo: 0, answerMs: 10_000 }
	]);
	const year = String(now.getUTCFullYear());

	await page.goto('/stats');
	await page.getByRole('link', { name: msg('stats.year.link', { year }) }).click();
	await expect(page).toHaveURL(/\/stats\/year$/);
	await expect(page.getByRole('heading', { level: 1, name: msg('stats.year.title') })).toBeVisible();
	await expect(page.getByRole('heading', { level: 2, name: year })).toBeVisible();
	await expect(page.getByText(new RegExp(msg('stats.year.stat.days')))).toBeVisible();

	const chart = page.getByRole('slider', {
		name: msg('stats.year.chart.perDay', { metric: msg('stats.year.metric.time') })
	});
	await expect(chart).toBeVisible();
	await page.getByRole('radio', { name: msg('stats.year.metric.reviews') }).click();
	await page.getByRole('radio', { name: msg('stats.year.grain.month') }).click();
	const monthly = page.getByRole('slider', {
		name: msg('stats.year.chart.perMonth', { metric: msg('stats.year.metric.reviews') })
	});
	await monthly.focus();
	await page.keyboard.press('End');
	await expect(monthly).toHaveAttribute('aria-valuetext', /3/);

	const calendar = page.getByRole('slider', {
		name: msg('stats.year.calendar.label', { metric: msg('stats.year.metric.reviews'), year })
	});
	// Unpicked, the calendar reports today, the last counted day; a key moves a day back from it.
	const today = Number(await calendar.getAttribute('aria-valuemax'));
	await expect(calendar).toHaveAttribute('aria-valuenow', String(today));
	await calendar.focus();
	await page.keyboard.press('ArrowDown');
	// On Jan 1 there is no day before today: the pick stays.
	await expect(calendar).toHaveAttribute('aria-valuenow', String(Math.max(1, today - 1)));
	await expect(calendar).toHaveAttribute('aria-valuetext', /: /);
	await page.keyboard.press('PageUp');
	await expect(calendar).toHaveAttribute('aria-valuenow', String(today));

	await expect(page.getByRole('heading', { name: msg('stats.year.records.heading') })).toBeVisible();
	await expectNoSidewaysScroll(page, '/stats/year');
});
