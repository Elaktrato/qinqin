// Underline toggle tabs (#487): the activity widget's type filter, one row that scrolls sideways, a toolbar with
// a roving tabindex.
import { fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import FilterTabs from './FilterTabs.svelte';
import source from './FilterTabs.svelte?raw';

const ITEMS = ['Reviews', 'Practice', 'Reading', 'Journal', 'Writing', 'Grammar'].map((label, i) => ({
	id: label.toLowerCase(),
	label,
	count: i === 0 ? 4 : 0,
	name: `${label}, ${i === 0 ? 4 : 0} points`
}));

let scrollBy: ReturnType<typeof vi.fn>;
beforeEach(() => {
	scrollBy = vi.fn();
	Object.defineProperty(HTMLElement.prototype, 'scrollBy', { value: scrollBy, configurable: true, writable: true });
	vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockImplementation(function (this: HTMLElement) {
		const i = this.parentElement ? [...this.parentElement.children].indexOf(this) : -1;
		const box = (left: number, width: number) => ({
			left,
			right: left + width,
			width,
			top: 0,
			bottom: 44,
			height: 44,
			x: left,
			y: 0,
			toJSON: () => ({})
		});
		return (this.matches('button') ? box(i * 120, 100) : box(0, 300)) as DOMRect;
	});
});
afterEach(() => {
	vi.restoreAllMocks();
	delete (HTMLElement.prototype as { scrollBy?: unknown }).scrollBy;
});

describe('FilterTabs', () => {
	it('is a named toolbar of toggle buttons with their counts, one row that does not wrap', () => {
		render(FilterTabs, {
			label: 'Activity types',
			items: ITEMS,
			pressed: ['reviews', 'reading'],
			ontoggle: vi.fn()
		});
		const bar = screen.getByRole('toolbar', { name: 'Activity types' });
		expect(bar.classList.contains('scroll')).toBe(true);
		const buttons = screen.getAllByRole('button');
		expect(buttons.map((b) => b.getAttribute('aria-pressed'))).toEqual([
			'true',
			'false',
			'true',
			'false',
			'false',
			'false'
		]);
		expect(buttons[0].getAttribute('aria-label')).toBe('Reviews, 4 points');
		expect(buttons[0].textContent?.replace(/\s+/g, ' ').trim()).toBe('Reviews 4');
		const css = source.slice(source.indexOf('<style>'));
		expect(css).toMatch(/\.scroll \{[^}]*flex-wrap: nowrap;[^}]*overflow-x: auto;/);
		expect(css).toMatch(/min-height: var\(--hit\)/);
		expect(css).toMatch(/white-space: nowrap/);
	});

	it('one tab stop: arrows move focus (wrapping), Home and End jump, and the focused tab comes into view', async () => {
		const ontoggle = vi.fn();
		render(FilterTabs, { label: 'Activity types', items: ITEMS, pressed: [], ontoggle });
		const buttons = screen.getAllByRole('button');
		expect(buttons.map((b) => b.getAttribute('tabindex'))).toEqual(['0', '-1', '-1', '-1', '-1', '-1']);
		buttons[0].focus();
		await fireEvent.keyDown(buttons[0], { key: 'ArrowLeft' });
		expect(document.activeElement).toBe(buttons[5]);
		expect(buttons.map((b) => b.getAttribute('tabindex'))).toEqual(['-1', '-1', '-1', '-1', '-1', '0']);
		expect(scrollBy).toHaveBeenLastCalledWith({ left: expect.any(Number), behavior: expect.any(String) });
		expect(scrollBy.mock.lastCall![0].left).toBeGreaterThan(300);
		await fireEvent.keyDown(buttons[5], { key: 'ArrowRight' });
		expect(document.activeElement).toBe(buttons[0]);
		await fireEvent.keyDown(buttons[0], { key: 'End' });
		expect(document.activeElement).toBe(buttons[5]);
		await fireEvent.keyDown(buttons[5], { key: 'Home' });
		expect(document.activeElement).toBe(buttons[0]);
		await fireEvent.keyDown(buttons[0], { key: 'ArrowRight' });
		expect(document.activeElement).toBe(buttons[1]);
		// Moving never toggles.
		expect(ontoggle).not.toHaveBeenCalled();
	});

	it('a click toggles that type and makes it the tab stop', async () => {
		const ontoggle = vi.fn();
		render(FilterTabs, { label: 'Activity types', items: ITEMS, pressed: ['reviews'], ontoggle });
		await fireEvent.click(screen.getByRole('button', { name: 'Reading, 0 points' }));
		expect(ontoggle).toHaveBeenCalledWith('reading');
		expect(screen.getByRole('button', { name: 'Reading, 0 points' }).getAttribute('tabindex')).toBe('0');
	});

	it('no scrollbar: a click on a tab cut off at the edge scrolls it into view', async () => {
		render(FilterTabs, { label: 'Activity types', items: ITEMS, pressed: [], ontoggle: vi.fn() });
		// Tab 3 sits at 360-460, past the 300px row.
		await fireEvent.click(screen.getByRole('button', { name: 'Journal, 0 points' }));
		expect(scrollBy).toHaveBeenLastCalledWith({ left: expect.any(Number), behavior: expect.any(String) });
		expect(scrollBy.mock.lastCall![0].left).toBeGreaterThan(160);
		const css = source.slice(source.indexOf('<style>'));
		expect(css).toMatch(/\.scroll \{[^}]*scrollbar-width: none;/);
		expect(css).not.toMatch(/scrollbar-width: thin/);
		expect(css).toMatch(/::-webkit-scrollbar \{[^}]*display: none;/);
	});

	it('the look: muted at rest, the shown ones in the text colour on a 2px accent underline; a fade from tokens', () => {
		const css = source.slice(source.indexOf('<style>'));
		expect(css).toMatch(/color: var\(--readable-muted\)/);
		expect(css).toMatch(/\[aria-pressed='true'\][^{]*\{[^}]*color: var\(--text\)/);
		expect(css).toMatch(/height: 2px;[^}]*background: var\(--accent\)/);
		expect(css).toMatch(/\[data-more-right\][^{]*\{[^}]*--fade-right: var\(--space-6\)/);
		expect(css).toMatch(/@media \(forced-colors: active\)/);
	});
});
