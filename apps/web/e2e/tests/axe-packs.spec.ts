// axe checks on the v0.15 screens that only show with a real pack installed: this spec's server holds the bundled
// Japanese course, travel course, phrasebook and JLPT N5 exam (plugins/data; no other spec sees them). The courses
// overview's cards, a phrasebook situation and its Show this screen, and an exam from its start screen through a
// question, the check screen and the hand-in question to its report and print view, each audited once on screen with
// the rules and bar of axe.spec.ts (support/axe.ts), at phone width, where the exam's bottom row also has to fit at
// 320 px (WCAG 1.4.10).

import { cpSync } from 'node:fs';
import { join } from 'node:path';
import { axeFindings, type AxeFinding } from '../support/axe';
import { bundledPacks, scratchDir } from '../support/build';
import { expect, test as base } from '../support/fixtures';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { msg } from '../support/messages';
import { startServer, type RunningServer } from '../support/server';

const PACKS = ['ja-course', 'ja-travel', 'ja-phrasebook', 'ja-exam-n5'];

const test = base.extend<object, { server: RunningServer }>({
	server: [
		async ({}, use, workerInfo) => {
			const root = scratchDir('qinqin-e2e-axe-packs-');
			for (const pack of PACKS) cpSync(join(bundledPacks, pack), join(root, pack), { recursive: true });
			const server = await startServer(workerInfo.project.outputDir, `axe-packs-w${workerInfo.workerIndex}`, {
				seed: root
			});
			await use(server);
			await server.stop();
		},
		{ scope: 'worker', timeout: 120_000 }
	]
});

test.use({ reducedMotion: 'reduce', serviceWorkers: 'block', viewport: PHONE, isMobile: true, hasTouch: true });
test.describe.configure({ timeout: 180_000 });

test.beforeEach(async ({ page, learner }) => {
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.ja);
});

test('the courses overview, a phrasebook situation and Show this', async ({ page }) => {
	const found: AxeFinding[] = [];
	await page.goto('/courses');
	await expect(page.locator('[data-testid="course-card"][href="/courses/ja-travel"]')).toBeVisible();
	found.push(...(await axeFindings(page, 'courses overview')));

	await page.goto('/courses/phrasebook');
	await page.locator('main a[href^="/courses/phrasebook/"]').first().click();
	const show = page.getByRole('button', { name: msg('courses.phrasebook.show') }).first();
	await expect(show).toBeVisible();
	found.push(...(await axeFindings(page, 'phrasebook situation')));
	await show.click();
	await expect(page.getByRole('dialog', { name: msg('courses.phrasebook.showTitle') })).toBeVisible();
	found.push(...(await axeFindings(page, 'show this')));
	expect(found, 'axe violations').toEqual([]);
});

test('an exam: start, a question, the check screen, the hand-in question, the report and its print view', async ({
	page
}) => {
	const found: AxeFinding[] = [];
	await page.goto('/practice/exam');
	await page.locator('main a[href^="/practice/exam/start/"]').first().click();
	const start = page.getByRole('button', { name: /^Start · / });
	await expect(start).toBeVisible();
	found.push(...(await axeFindings(page, 'exam start')));

	await start.click();
	await expect(page).toHaveURL(/\/practice\/exam\/run$/);
	await expect(page.getByRole('timer')).toBeVisible();
	await expect(page.getByRole('heading', { level: 1 })).toHaveCount(1);
	found.push(...(await axeFindings(page, 'exam question')));
	await page.getByRole('radio').first().check({ force: true });
	found.push(...(await axeFindings(page, 'exam question answered')));
	await page.setViewportSize({ width: 320, height: 640 });
	await expectNoSidewaysScroll(page, 'exam question at 320 px');
	await page.setViewportSize(PHONE);

	await page.getByRole('button', { name: msg('practice.exam.run.all') }).click();
	const sheet = page.getByRole('dialog', { name: msg('practice.exam.run.all') });
	await expect(sheet).toBeVisible();
	found.push(...(await axeFindings(page, 'exam question list')));
	await sheet.getByRole('button', { name: msg('practice.exam.run.checkAndHandIn') }).click();
	await expect(page.getByRole('heading', { name: msg('practice.exam.run.checkTitle') })).toBeVisible();
	found.push(...(await axeFindings(page, 'exam check screen')));

	await page.getByRole('button', { name: msg('practice.exam.run.handIn') }).click();
	const confirm = page.getByRole('dialog', { name: /^Hand in with \d+ questions? not answered\?$/ });
	await expect(confirm).toBeVisible();
	found.push(...(await axeFindings(page, 'exam hand-in question')));
	await confirm.getByRole('button', { name: msg('practice.exam.run.handIn') }).click();
	await expect(page).toHaveURL(/\/practice\/exam\/[0-9A-HJKMNP-TV-Z]{26}$/);
	await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
	found.push(...(await axeFindings(page, 'exam report')));

	await page.goto(`${page.url()}/print`);
	await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
	found.push(...(await axeFindings(page, 'exam print view')));
	expect(found, 'axe violations').toEqual([]);
});
