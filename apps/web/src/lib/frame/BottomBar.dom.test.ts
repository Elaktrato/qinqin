import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';

vi.mock('$app/state', () => import('#lib/testing/appState.svelte.ts'));

import { setUrl } from '#lib/testing/appState.svelte.ts';
import { testContext } from '#lib/testing/context.ts';
import BottomBar from './BottomBar.svelte';
import { DEFAULT_BAR } from './navLayout';
import { homeSection, type FrameSection } from './sections';

const S = (id: string, label: string, icon = 'plugin', parent?: string): FrameSection =>
	({
		id,
		label,
		href: id === 'home' ? '/' : `/${id}`,
		icon,
		match: [`/${id}`],
		...(parent ? { parent } : {})
	}) as FrameSection;

// The five places, two Study members, and (in `six`) a plugin's own top-level section.
const places = [
	homeSection(),
	S('study', 'Study', 'study'),
	S('reader', 'Read', 'reader'),
	S('search', 'Dictionary', 'search'),
	S('stats', 'Progress', 'stats'),
	S('community', 'Community', 'community'),
	S('flashcards', 'Decks', 'study', 'study'),
	S('grammar', 'Grammar', 'grammar', 'study')
];
const six = [...places, S('garden', 'Garden')];

afterEach(() => {
	cleanup();
	vi.unstubAllGlobals();
});

function items(nav: HTMLElement): string[] {
	return [...nav.querySelectorAll('li')].map((li) => li.textContent?.trim() ?? '');
}

describe('BottomBar', () => {
	it('is a nav landmark named like the desktop bar, with icon and label items in pin order', () => {
		setUrl('/reader');
		render(BottomBar, { sections: places, bar: DEFAULT_BAR, current: 'reader' });
		const nav = screen.getByRole('navigation', { name: 'Main' });
		expect(items(nav)).toEqual(['Study', 'Read', 'Dictionary', 'Progress', 'Community']);
		for (const link of within(nav).getAllByRole('link')) {
			expect(link.querySelector('svg[aria-hidden="true"]')).toBeTruthy();
			expect(link.querySelector('.label')?.textContent).toBeTruthy();
		}
		expect(within(nav).queryByRole('button', { name: 'More' })).toBeNull();
	});

	it('marks only the current item: aria-current="page"; a member\'s page marks its place', () => {
		setUrl('/reader');
		const { rerender } = render(BottomBar, { sections: places, bar: DEFAULT_BAR, current: 'reader' });
		const nav = screen.getByRole('navigation', { name: 'Main' });
		const marked = () =>
			within(nav)
				.getAllByRole('link')
				.filter((a) => a.getAttribute('aria-current') === 'page')
				.map((a) => a.textContent);
		expect(marked()).toEqual(['Read']);
		setUrl('/grammar');
		void rerender({ sections: places, bar: DEFAULT_BAR, current: 'grammar' });
		return waitFor(() => expect(marked()).toEqual(['Study']));
	});

	it('pins come first; what does not fit goes behind More, members after the places', async () => {
		setUrl('/');
		render(BottomBar, { sections: places, bar: ['flashcards', 'reader'], current: 'home' });
		const nav = screen.getByRole('navigation', { name: 'Main' });
		expect(items(nav)).toEqual(['Decks', 'Read', 'Study', 'Dictionary', 'More']);
		await fireEvent.click(within(nav).getByRole('button', { name: 'More' }));
		const sheet = await screen.findByRole('dialog', { name: 'More' });
		expect(
			within(sheet)
				.getAllByRole('link')
				.map((a) => a.textContent?.trim())
		).toEqual(['Progress', 'Community', 'Grammar', 'Edit the bar']);
	});

	it('four items and More when the sections do not fit; More is a button that opens the sheet', async () => {
		setUrl('/');
		render(BottomBar, { sections: six, bar: DEFAULT_BAR, current: 'home' });
		const nav = screen.getByRole('navigation', { name: 'Main' });
		expect(items(nav)).toEqual(['Study', 'Read', 'Dictionary', 'Progress', 'More']);
		const more = within(nav).getByRole('button', { name: 'More' });
		expect(more.getAttribute('aria-haspopup')).toBe('dialog');
		expect(more.getAttribute('aria-expanded')).toBe('false');
		expect(more.hasAttribute('aria-current')).toBe(false);
		await fireEvent.click(more);
		const sheet = await screen.findByRole('dialog', { name: 'More' });
		expect(more.getAttribute('aria-expanded')).toBe('true');
		const links = within(sheet).getAllByRole('link');
		expect(links.map((a) => a.textContent?.trim())).toEqual([
			'Community',
			'Garden',
			'Decks',
			'Grammar',
			'Edit the bar'
		]);
		// Home's edit mode at the bottom bar (#493).
		expect(links.at(-1)!.getAttribute('href')).toBe('/?edit=bar');
	});

	it('Edit the bar leaves a request only on Home itself; elsewhere the address opens it, once (#493 review)', async () => {
		const ctx = testContext();
		setUrl('/garden');
		render(BottomBar, { props: { sections: six, bar: DEFAULT_BAR, current: 'garden' }, context: ctx.context });
		await fireEvent.click(screen.getByRole('button', { name: 'More' }));
		const away = new MouseEvent('click', { bubbles: true, cancelable: true });
		within(await screen.findByRole('dialog', { name: 'More' }))
			.getByRole('link', { name: 'Edit the bar' })
			.dispatchEvent(away);
		expect(ctx.app.homeEdit.pending).toBeNull();
		expect(away.defaultPrevented).toBe(false);
		cleanup();
		setUrl('/');
		render(BottomBar, { props: { sections: six, bar: DEFAULT_BAR, current: 'home' }, context: ctx.context });
		await fireEvent.click(screen.getByRole('button', { name: 'More' }));
		const home = new MouseEvent('click', { bubbles: true, cancelable: true });
		within(await screen.findByRole('dialog', { name: 'More' }))
			.getByRole('link', { name: 'Edit the bar' })
			.dispatchEvent(home);
		expect(ctx.app.homeEdit.pending).toBe('bar');
		expect(home.defaultPrevented).toBe(true);
	});

	it('More is current on a page of one of its rows, and the sheet marks that row', async () => {
		setUrl('/garden');
		render(BottomBar, { sections: six, bar: DEFAULT_BAR, current: 'garden' });
		const more = screen.getByRole('button', { name: 'More' });
		expect(more.getAttribute('aria-current')).toBe('true');
		expect(
			screen
				.getAllByRole('link')
				.filter((a) => a.getAttribute('aria-current'))
				.map((a) => a.textContent)
		).toEqual([]);
		await fireEvent.click(more);
		const sheet = await screen.findByRole('dialog', { name: 'More' });
		expect(within(sheet).getByRole('link', { name: 'Garden' }).getAttribute('aria-current')).toBe('page');
		expect(within(sheet).getByRole('link', { name: 'Grammar' }).hasAttribute('aria-current')).toBe(false);
	});

	it('choosing a row closes the sheet; so does a navigation', async () => {
		setUrl('/');
		const { rerender } = render(BottomBar, { sections: six, bar: DEFAULT_BAR, current: 'home' });
		await fireEvent.click(screen.getByRole('button', { name: 'More' }));
		const sheet = await screen.findByRole('dialog', { name: 'More' });
		const row = within(sheet).getByRole('link', { name: 'Garden' });
		row.addEventListener('click', (e) => e.preventDefault());
		await fireEvent.click(row);
		await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());

		await fireEvent.click(screen.getByRole('button', { name: 'More' }));
		await screen.findByRole('dialog', { name: 'More' });
		setUrl('/garden');
		await rerender({ sections: six, bar: DEFAULT_BAR, current: 'garden' });
		await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
	});

	it('Escape closes the sheet and focus returns to More', async () => {
		setUrl('/');
		render(BottomBar, { sections: six, bar: DEFAULT_BAR, current: 'home' });
		const more = screen.getByRole('button', { name: 'More' });
		more.focus();
		await fireEvent.click(more);
		const sheet = await screen.findByRole('dialog', { name: 'More' });
		await fireEvent.keyDown(sheet, { key: 'Escape' });
		await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
		await waitFor(() => expect(document.activeElement).toBe(more));
	});

	it('every item is a real link or button (keyboard reachable, no tabindex tricks)', () => {
		setUrl('/');
		render(BottomBar, { sections: six, bar: DEFAULT_BAR, current: 'home' });
		const nav = screen.getByRole('navigation', { name: 'Main' });
		const controls = [...nav.querySelectorAll('a[href], button')];
		expect(controls).toHaveLength(5);
		expect(nav.querySelectorAll('[tabindex]')).toHaveLength(0);
	});

	it('steps aside while a text field has focus on a touch screen (the on-screen keyboard)', async () => {
		vi.stubGlobal('matchMedia', (q: string) => ({
			matches: q === '(pointer: coarse)',
			addEventListener() {},
			removeEventListener() {}
		}));
		setUrl('/');
		const field = document.createElement('input');
		document.body.append(field);
		try {
			const { container } = render(BottomBar, { sections: places, bar: DEFAULT_BAR, current: 'home' });
			const nav = container.querySelector('[data-bottom-bar]') as HTMLElement;
			expect(nav.classList.contains('keyboard')).toBe(false);
			field.focus();
			await waitFor(() => expect(nav.classList.contains('keyboard')).toBe(true));
			field.blur();
			await waitFor(() => expect(nav.classList.contains('keyboard')).toBe(false));
		} finally {
			field.remove();
		}
	});

	it('leaving the phone frame (rotation, resize) closes the More sheet', async () => {
		const listeners: ((e: { matches: boolean }) => void)[] = [];
		vi.stubGlobal('matchMedia', () => ({
			matches: true,
			addEventListener: (_: string, fn: (e: { matches: boolean }) => void) => listeners.push(fn),
			removeEventListener() {}
		}));
		setUrl('/');
		render(BottomBar, { sections: six, bar: DEFAULT_BAR, current: 'home' });
		await fireEvent.click(screen.getByRole('button', { name: 'More' }));
		await screen.findByRole('dialog', { name: 'More' });
		for (const fn of listeners) fn({ matches: false });
		await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
	});
});
