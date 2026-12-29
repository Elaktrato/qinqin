import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, render, screen, within } from '@testing-library/svelte';
import { createRawSnippet } from 'svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('$app/state', () => import('#lib/testing/appState.svelte.ts'));

import { setUrl } from '#lib/testing/appState.svelte.ts';
import Layout from './+layout.svelte';

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
});

const view = createRawSnippet(() => ({ render: () => '<p>the view</p>' }));

function mount(path: string, language: string | null, stats = true) {
	setUrl(path);
	ctx.session.features.set({ list: [{ id: 'stats', enabled: stats }], status: 'ready' });
	ctx.session.workspaces.set({
		list: [],
		current: language === null ? null : ({ id: 1, language, name: 'w1' } as never)
	});
	return render(Layout, { props: { children: view }, context: ctx.context });
}

beforeEach(() => localStorage.clear());
afterEach(() => {
	cleanup();
	ctx.session.workspaces.set({ list: [], current: null });
});

describe('Stats switched off (#295)', () => {
	it('shows the switched-off notice with the link to Settings -> Features, and no tabs or view', () => {
		mount('/stats/week', 'zh', false);
		expect(screen.getByRole('heading', { level: 1, name: 'Stats are switched off' })).toBeTruthy();
		expect(screen.getByRole('link', { name: 'Turn it on in Settings' }).getAttribute('href')).toBe(
			'/settings?tab=features'
		);
		expect(screen.queryByRole('navigation', { name: 'Progress views' })).toBeNull();
		expect(screen.queryByText('the view')).toBeNull();
	});

	it('Goals stays: the daily goals moved here from Settings, a page with a back head to Home (#363)', () => {
		mount('/stats/goals', 'zh', false);
		expect(screen.getByRole('heading', { level: 1, name: 'Goals' })).toBeTruthy();
		expect(screen.getByRole('link', { name: 'Back' }).getAttribute('href')).toBe('/');
		expect(screen.queryByRole('navigation', { name: 'Progress views' })).toBeNull();
		expect(screen.getByRole('region', { name: 'Goals' }).textContent).toContain('the view');
	});

	it('waits for the switches before showing a view', () => {
		setUrl('/stats');
		ctx.session.features.set({ list: [], status: 'loading' });
		render(Layout, { props: { children: view }, context: ctx.context });
		expect(screen.getByRole('status').textContent?.trim()).toBe('Loading…');
		expect(screen.queryByText('the view')).toBeNull();
	});
});

describe('Progress layout (#363)', () => {
	it('the views are a nav of links filling the width, the current one aria-current="page"', () => {
		mount('/stats', 'zh');

		const nav = screen.getByRole('navigation', { name: 'Progress views' });
		const links = within(nav).getAllByRole('link');
		expect(links.map((link) => link.textContent)).toEqual(['Overview', 'Characters', 'Forecast', 'Goals']);
		expect(links.map((link) => link.getAttribute('href'))).toEqual([
			'/stats',
			'/stats/characters',
			'/stats/forecast',
			'/stats/goals'
		]);
		expect(links[0].getAttribute('aria-current')).toBe('page');
		expect(links[1].getAttribute('aria-current')).toBeNull();
		// A link that navigates is not an ARIA tab.
		expect(screen.queryByRole('tablist')).toBeNull();
		expect(screen.queryByRole('tab')).toBeNull();
	});

	it('shows the title of the place as its h1 and names the panel region after the view', () => {
		mount('/stats/characters', 'zh');

		const h1 = screen.getByRole('heading', { level: 1, name: 'Progress' });
		expect(h1.classList.contains('visually-hidden')).toBe(false);
		expect(screen.getByRole('region', { name: 'Characters' })).toBeTruthy();
		expect(screen.getByText('the view')).toBeTruthy();
	});

	it('your week has the back head to Progress instead of the tabs', () => {
		mount('/stats/week', 'zh');

		expect(screen.getByRole('heading', { level: 1, name: 'Your week' })).toBeTruthy();
		expect(screen.getByRole('link', { name: 'Back to Progress' }).getAttribute('href')).toBe('/stats');
		expect(screen.queryByRole('navigation', { name: 'Progress views' })).toBeNull();
		expect(screen.getByRole('region', { name: 'Your week' })).toBeTruthy();
	});

	it('Characters is absent in a Spanish workspace and a direct visit keeps its region', () => {
		mount('/stats/characters', 'es');

		const nav = screen.getByRole('navigation', { name: 'Progress views' });
		expect(
			within(nav)
				.getAllByRole('link')
				.map((link) => link.textContent)
		).toEqual(['Overview', 'Forecast', 'Goals']);
		expect(within(nav).queryByRole('link', { current: 'page' })).toBeNull();
		expect(screen.getByRole('region', { name: 'Characters' })).toBeTruthy();
	});

	it('Forecast leaves with flashcards off; with no workspace there are no tabs', () => {
		setUrl('/stats');
		ctx.session.features.set({
			list: [
				{ id: 'stats', enabled: true },
				{ id: 'flashcards', enabled: false }
			],
			status: 'ready'
		});
		ctx.session.workspaces.set({ list: [], current: { id: 1, language: 'zh', name: 'w1' } as never });
		const first = render(Layout, { props: { children: view }, context: ctx.context });
		const nav = screen.getByRole('navigation', { name: 'Progress views' });
		expect(
			within(nav)
				.getAllByRole('link')
				.map((link) => link.textContent)
		).toEqual(['Overview', 'Characters', 'Goals']);
		first.unmount();

		mount('/stats', null);
		expect(screen.queryByRole('navigation', { name: 'Progress views' })).toBeNull();
		expect(screen.getByRole('heading', { level: 1, name: 'Progress' })).toBeTruthy();
	});
});
