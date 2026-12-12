// Flow: the study face on a 360 px phone (#486). The tags are one line; the tone pads sit side by side, a third of
// the row at most, with no 1–5 row under them, and each has a button that chooses its tone without a gesture
// (WCAG 2.5.1); a card graded Again adds one showing to the total ("2 / 3"), and the progress bar uses that total.

import type { Page } from '@playwright/test';
import { expect, test } from '../support/fixtures';
import type { Learner } from '../support/fixtures';
import { expectNoSidewaysScroll, PHONE } from '../support/layout';
import { msg, startButton } from '../support/messages';
import { addCards } from '../support/study';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

async function useWorkspace(page: Page, learner: Learner, language: string): Promise<void> {
	await page.addInitScript(
		(id) => localStorage.setItem('qinqin.workspace', String(id)),
		learner.workspaces[language]
	);
}

async function startStudying(page: Page): Promise<void> {
	await page.goto('/study');
	await page
		.getByRole('dialog', { name: msg('study.start.title') })
		.getByRole('button', { name: startButton() })
		.click();
	await expect(page).toHaveURL(/\/study\/session$/);
}

/** The face's tags stay on one line: the header is no taller than its task tag (with a pixel for rounding). */
async function expectOneTagLine(page: Page): Promise<void> {
	const head = page.locator('.face-head');
	const kind = head.locator('.kind');
	await expect(kind).toBeVisible();
	const headBox = await head.boundingBox();
	const kindBox = await kind.boundingBox();
	expect(headBox && kindBox, 'the face header is laid out').toBeTruthy();
	expect(headBox!.height, 'the tags are one line').toBeLessThanOrEqual(kindBox!.height + 1);
	expect(await head.locator('.face-tags > li').count(), 'at most three tags after the task').toBeLessThanOrEqual(3);
}

test('the tone card on a phone: pads side by side, no 1–5 row, a tone button per pad (#486)', async ({
	page,
	learner
}) => {
	await useWorkspace(page, learner, 'zh');
	// 你好 is in study (reviewed, not due today) and its tone card is new. Tone is not a deck opt-in (deckSettings
	// cardTypes holds only the opt-in kinds): the study modal's Tone switch mixes it in.
	await addCards(learner, 'zh', [
		{ kind: 'vocab', written: '你好', reviewedDaysAgo: 3 },
		{ kind: 'tone', written: '你好' }
	]);
	await page.goto('/study');
	const modal = page.getByRole('dialog', { name: msg('study.start.title') });
	const tone = modal.getByRole('switch', { name: new RegExp(`^${msg('study.cardType.tone')}`) });
	await expect(tone).toBeEnabled();
	if ((await tone.getAttribute('aria-checked')) !== 'true') await tone.click();
	await expect(tone).toBeChecked();
	await modal.getByRole('button', { name: startButton() }).click();
	await expect(page).toHaveURL(/\/study\/session$/);

	const card = page.getByRole('article', {
		name: msg('study.session.cardLabel', { kind: msg('study.session.kind.tone') })
	});
	await expect(card).toBeVisible();
	const pads = card.locator('.pad[role="img"]');
	await expect(pads).toHaveCount(2);
	await expectOneTagLine(page);

	// Side by side, each at most a third of the row.
	const row = await card.getByRole('list', { name: msg('flashcards.tone.syllables') }).boundingBox();
	const [a, b] = [await pads.nth(0).boundingBox(), await pads.nth(1).boundingBox()];
	expect(row && a && b).toBeTruthy();
	expect(Math.abs(a!.y - b!.y), 'one row').toBeLessThanOrEqual(1);
	expect(a!.width, 'a third of the row at most').toBeLessThanOrEqual(row!.width / 3 + 1);
	expect(Math.abs(a!.width - a!.height), 'square').toBeLessThanOrEqual(1);

	// No row of tone numbers under the pads.
	await expect(
		card.getByRole('button', {
			name: msg('flashcards.tone.button', { tone: 1, name: msg('flashcards.tone.name1') })
		})
	).toHaveCount(0);

	// The tone button of the first pad opens the five tones; a choice closes them and sets the pad.
	const open = card.getByRole('button', { name: msg('flashcards.tone.toneForN', { n: 1 }) });
	await open.click();
	const group = card.getByRole('group', { name: msg('flashcards.tone.toneForN', { n: 1 }) });
	await expect(group.getByRole('button')).toHaveCount(5);
	await expectNoSidewaysScroll(page, 'tone card with the tones open');
	await group
		.getByRole('button', { name: msg('flashcards.tone.button', { tone: 3, name: msg('flashcards.tone.name3') }) })
		.click();
	await expect(group).toHaveCount(0);
	await expect(open).toBeFocused();
	await expect(pads.nth(0)).toHaveAccessibleName(new RegExp(msg('flashcards.tone.name3')));

	// The keys still work: 3 for the second syllable, then Check.
	await page.keyboard.press('3');
	await expect(pads.nth(1)).toHaveAccessibleName(new RegExp(msg('flashcards.tone.name3')));
	await expectNoSidewaysScroll(page, 'tone card');
});

test('a card graded Again adds one to the total, and the bar uses it (#486)', async ({ page, learner }) => {
	await addCards(learner, 'ja', [
		{ kind: 'vocab', written: '私' },
		{ kind: 'vocab', written: '水' }
	]);
	await startStudying(page);

	await expect(page.getByText(msg('study.session.count', { position: 1, total: 2 }), { exact: true })).toBeVisible();
	await expectOneTagLine(page);
	const options = page.getByRole('button', { name: msg('study.menu.open') });
	await expect(options).toBeEnabled();
	await page.getByRole('button', { name: msg('flashcards.card.showAnswer') }).click();
	await page.getByRole('button', { name: new RegExp(`^${msg('study.grade.again')}\\b`) }).click();

	await expect(page.getByText(msg('study.session.count', { position: 2, total: 3 }), { exact: true })).toBeVisible();
	const bar = page.getByRole('progressbar', { name: msg('study.session.progressBar') });
	await expect(bar).toHaveAttribute('aria-valuemax', '3');
	await expect(bar).toHaveAttribute('aria-valuenow', '1');
	// The options button never left the top bar.
	await expect(options).toBeEnabled();
	await expectNoSidewaysScroll(page, 'study session after an Again');
});
