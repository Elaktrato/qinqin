import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, render, screen, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { FLASHCARDS_ID, READER_ID } from '#lib/features/index.ts';
import { currentSection, frameSections } from './sections';
import TopBar from './TopBar.svelte';

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
});

const sections = frameSections({
	list: [
		{ id: FLASHCARDS_ID, enabled: true },
		{ id: READER_ID, enabled: true },
		{ id: 'journal', enabled: true },
		{ id: 'grammar', enabled: true }
	],
	status: 'ready'
});

function mount(path: string) {
	return render(TopBar, { props: { sections, current: currentSection(path, sections) }, context: ctx.context });
}

beforeEach(() => {
	ctx.app.auth.set({
		token: 'tok',
		user: {
			id: 1,
			username: 'mei',
			admin: false,
			email: null,
			emailVerified: false,
			mustChangePassword: false,
			createdAt: 't'
		}
	});
	ctx.session.workspaces.set({
		list: [{ id: 1, language: 'zh', name: '', settings: {}, updatedAt: '' }],
		current: null
	});
});
afterEach(() => {
	cleanup();
	ctx.app.auth.set({ token: null, user: null });
});

describe('TopBar', () => {
	it('the logo is the Home link named "qinqin, home" with a "Home" tooltip, current on /', () => {
		const { container } = mount('/');
		const logo = screen.getByRole('link', { name: 'qinqin, home' });
		expect(logo.getAttribute('href')).toBe('/');
		expect(logo.getAttribute('aria-current')).toBe('page');
		expect(logo.hasAttribute('title')).toBe(false);
		expect(logo.querySelector('svg')?.getAttribute('width')).toBe('46');
		expect(logo.parentElement?.querySelector('[role="tooltip"]')?.textContent).toBe('Home');
		expect(container.querySelectorAll('[aria-current="page"]')).toHaveLength(1);
	});

	it('the places render as icon-only links with tooltips (members are reached through their place)', () => {
		mount('/settings');
		const nav = screen.getByRole('navigation', { name: 'Main' });
		const links = within(nav).getAllByRole('link');
		expect(links.map((l) => l.getAttribute('aria-label'))).toEqual([
			'Study',
			'Read',
			'Dictionary',
			'Progress',
			'Community'
		]);
		expect(links.map((l) => l.getAttribute('href'))).toEqual([
			'/study',
			'/reader',
			'/search',
			'/stats',
			'/community'
		]);
		for (const link of links) {
			expect(link.textContent?.trim()).toBe('');
			expect(link.querySelector('svg')).not.toBeNull();
			expect(link.parentElement?.querySelector('[role="tooltip"]')?.textContent).toBe(
				link.getAttribute('aria-label')
			);
		}
		expect(nav.querySelector('[aria-current]')).toBeNull();
		expect(screen.getByRole('link', { name: 'qinqin, home' }).hasAttribute('aria-current')).toBe(false);
	});

	it('the current place has aria-current="page" and the soft pill', () => {
		mount('/stats/week');
		const nav = screen.getByRole('navigation', { name: 'Main' });
		const current = within(nav).getByRole('link', { name: 'Progress' });
		expect(current.getAttribute('aria-current')).toBe('page');
		expect(nav.querySelectorAll('.section.current')).toHaveLength(1);
		expect(current.closest('.section')?.classList.contains('current')).toBe(true);
	});

	it("a member's page marks its place (Grammar → Study)", () => {
		mount('/grammar');
		const nav = screen.getByRole('navigation', { name: 'Main' });
		expect(within(nav).getByRole('link', { name: 'Study' }).getAttribute('aria-current')).toBe('page');
		expect(nav.querySelectorAll('[aria-current]')).toHaveLength(1);
	});

	it('bell, flag and avatar sit after the nav, in that order', () => {
		const { container } = mount('/');
		const nav = screen.getByRole('navigation', { name: 'Main' });
		const bell = screen.getByRole('link', { name: 'Notifications' });
		const flag = screen.getByRole('button', { name: /^Workspace:/ });
		const avatar = screen.getByRole('button', { name: 'Account menu' });
		const order = [...container.querySelectorAll('a, button')];
		const lastPlace = within(nav).getAllByRole('link').at(-1) as Element;
		expect(order.indexOf(bell)).toBeGreaterThan(order.indexOf(lastPlace));
		expect(order.indexOf(flag)).toBeGreaterThan(order.indexOf(bell));
		expect(order.indexOf(avatar)).toBeGreaterThan(order.indexOf(flag));
		expect(bell.getAttribute('href')).toBe('/notifications');
		expect(nav.contains(flag)).toBe(false);
	});

	it('the flag and avatar tooltips open toward the start (never past the window edge)', () => {
		mount('/');
		for (const control of [
			screen.getByRole('link', { name: 'Notifications' }),
			screen.getByRole('button', { name: /^Workspace:/ }),
			screen.getByRole('button', { name: /^Account menu$/ })
		]) {
			const tip = control.parentElement?.querySelector('[role="tooltip"]');
			expect(tip?.classList.contains('below-end')).toBe(true);
		}
	});
});
