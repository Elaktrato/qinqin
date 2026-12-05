// /study, the Study place (#356): Study all, the members as tiles, and the study modal on a direct or programmatic
// open (not on a link or Back).
import { cleanup, fireEvent, render, screen, within } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';

type Nav = { type: string };
const { hooks } = vi.hoisted(() => ({ hooks: [] as ((nav: Nav) => void)[] }));
vi.mock('$app/navigation', () => ({ goto: vi.fn(() => Promise.resolve()), afterNavigate: (fn: (nav: Nav) => void) => hooks.push(fn) }));

import { FLASHCARDS_ID, READER_ID } from '$lib/features';
import { testContext } from '$lib/testing/context';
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
	it('is the Study place: a heading, Study all and the members as tiles with the notebook', () => {
		mount();
		expect(screen.getByRole('heading', { level: 1, name: 'Study' })).toBeTruthy();
		const tiles = within(screen.getByRole('list', { name: 'Ways to study' })).getAllByRole('link');
		expect(tiles.map((a) => a.textContent?.trim())).toContain('Decks');
		expect(tiles.map((a) => a.textContent?.trim())).toContain('Grammar');
		expect(tiles.at(-1)?.getAttribute('href')).toBe('/notebook');
		expect(tiles.map((a) => a.textContent?.trim())).not.toContain('Reader');
	});

	it('Study all opens the study modal', async () => {
		const ctx = mount();
		await fireEvent.click(screen.getByRole('button', { name: 'Study all' }));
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
