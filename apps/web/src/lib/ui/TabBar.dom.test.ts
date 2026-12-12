import { fireEvent, render, screen, within } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';
import TabBar from './TabBar.svelte';
import tabBarSource from './TabBar.svelte?raw';
import IconButton from './IconButton.svelte';

const places = [
	{ id: 'study', label: 'Study', href: '/study', icon: 'study' as const },
	{ id: 'read', label: 'Read', href: '/reader', icon: 'reader' as const },
	{ id: 'dictionary', label: 'Dictionary', href: '/search', icon: 'search' as const }
];

describe('TabBar', () => {
	it('is a named nav landmark of links, each named by its label, the current one marked as the page', () => {
		render(TabBar, { label: 'Main', items: places, current: 'read' });
		const nav = screen.getByRole('navigation', { name: 'Main' });
		const links = within(nav).getAllByRole('link');
		expect(links.map((a) => a.textContent)).toEqual(['Study', 'Read', 'Dictionary']);
		expect(links.map((a) => a.getAttribute('href'))).toEqual(['/study', '/reader', '/search']);
		expect(within(nav).getByRole('link', { name: 'Read' }).getAttribute('aria-current')).toBe('page');
		expect(links.filter((a) => a.hasAttribute('aria-current'))).toHaveLength(1);
		// Icons are decorative: the label names the link.
		for (const a of links) expect(a.querySelector('svg')!.getAttribute('aria-hidden')).toBe('true');
	});

	it('marks nothing on a page of no place', () => {
		render(TabBar, { label: 'Main', items: places, current: null });
		expect(screen.getAllByRole('link').some((a) => a.hasAttribute('aria-current'))).toBe(false);
	});

	it("ends with a More button that opens the caller's sheet and says whether it is open", async () => {
		const onclick = vi.fn();
		render(TabBar, {
			label: 'Main',
			items: places,
			current: 'more',
			more: { label: 'More', expanded: true, controls: 'sheet-1', onclick }
		});
		const more = screen.getByRole('button', { name: 'More' });
		expect(more.getAttribute('aria-haspopup')).toBe('dialog');
		expect(more.getAttribute('aria-expanded')).toBe('true');
		expect(more.getAttribute('aria-controls')).toBe('sheet-1');
		expect(more.getAttribute('aria-current')).toBe('true');
		await fireEvent.click(more);
		expect(onclick).toHaveBeenCalledOnce();
		expect(screen.getAllByRole('listitem')).toHaveLength(4);
	});

	it('the soft pill never outgrows its item (five items at 150 % interface size on a 360 px phone, #234)', () => {
		expect(tabBarSource.slice(tabBarSource.indexOf('<style>'))).toMatch(
			/\.pill \{[^}]*width: min\(3\.5rem, 100%\)/
		);
	});
});

describe('IconButton dot', () => {
	it('draws a decorative dot; the label says it in words', () => {
		render(IconButton, { label: 'Notifications, 3 new', icon: 'bell', dot: true });
		const button = screen.getByRole('button', { name: 'Notifications, 3 new' });
		expect(button.querySelector('.dot')!.getAttribute('aria-hidden')).toBe('true');
	});

	it('has no dot unless asked', () => {
		render(IconButton, { label: 'Notifications', icon: 'bell', href: '/announcements' });
		expect(screen.getByRole('link', { name: 'Notifications' }).querySelector('.dot')).toBeNull();
	});
});
