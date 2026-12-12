// /study, the Study place (#356, #358 Study board): Study all, the members as tiles in the board's order with their
// counts, the pond below them, and the study modal on a direct or programmatic open (not on a link or Back).
import { cleanup, fireEvent, render, screen, within } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';

type Nav = { type: string };
const { hooks } = vi.hoisted(() => ({ hooks: [] as ((nav: Nav) => void)[] }));
vi.mock('$app/navigation', () => ({
	goto: vi.fn(() => Promise.resolve()),
	afterNavigate: (fn: (nav: Nav) => void) => hooks.push(fn)
}));

import { FLASHCARDS_ID, READER_ID } from '#lib/features/index.ts';
import { testContext } from '#lib/testing/context.ts';
import Page from './+page.svelte';

afterEach(() => {
	cleanup();
	hooks.length = 0;
	vi.clearAllMocks();
});

// navigated: a client navigation has already happened in this visit (the usual case for these tests).
function mount(navigated = true) {
	const ctx = testContext();
	ctx.app.navigated = navigated;
	ctx.session.features.set({
		list: [
			{ id: FLASHCARDS_ID, enabled: true },
			{ id: READER_ID, enabled: true },
			{ id: 'grammar', enabled: true }
		],
		status: 'ready'
	});
	render(Page, { context: ctx.context });
	return ctx;
}

describe('/study', () => {
	it('is the Study place: a hidden heading, Study all and the members as tiles in the board order, the notebook last', () => {
		mount();
		const h1 = screen.getByRole('heading', { level: 1, name: 'Study' });
		expect(h1.classList.contains('visually-hidden')).toBe(true);
		const tiles = within(screen.getByRole('list', { name: 'Ways to study' })).getAllByRole('link');
		expect(tiles.map((a) => a.textContent?.trim())).toEqual([
			'Courses',
			'Decks',
			'Grammar',
			'Journal',
			'Mistake notebook'
		]);
		expect(tiles.at(-1)?.getAttribute('href')).toBe('/notebook');
	});

	it('the koi pond is a band below the tiles, never behind them; the setting hides it', () => {
		const ctx = mount();
		const pond = document.querySelector('.pond') as HTMLElement;
		expect(pond.getAttribute('aria-hidden')).toBe('true');
		expect(
			screen.getByRole('list', { name: 'Ways to study' }).compareDocumentPosition(pond) &
				Node.DOCUMENT_POSITION_FOLLOWING
		).toBeTruthy();
		expect(pond.querySelector('.koi-field')).not.toBeNull();
		cleanup();
		ctx.app.theme.setPreview({ ...ctx.app.theme.appearance, koi: false });
		render(Page, { context: ctx.context });
		expect(document.querySelector('.pond')).toBeNull();
		expect(document.querySelector('.koi-field')).toBeNull();
	});

	it('Study all opens the study modal', async () => {
		const ctx = mount();
		await fireEvent.click(screen.getByRole('button', { name: /^Study all/ }));
		expect(ctx.session.studyModal.open).toBe(true);
	});

	it('a direct visit or a programmatic open shows the study modal over the place; a link or Back does not', () => {
		for (const [type, open] of [
			['enter', true],
			['goto', true],
			['link', false],
			['popstate', false]
		] as const) {
			const ctx = mount();
			for (const fn of hooks) fn({ type });
			expect(ctx.session.studyModal.open, type).toBe(open);
			cleanup();
			hooks.length = 0;
		}
	});

	it('the first page of a visit (mounted after the app booted, so its afterNavigate misses "enter") shows the modal', () => {
		expect(testContext().app.navigated).toBe(false);
		expect(mount(false).session.studyModal.open).toBe(true);
		cleanup();
		expect(mount(true).session.studyModal.open).toBe(false);
	});
});
