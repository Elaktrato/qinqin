import { fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import Tabs from './Tabs.svelte';
import TabsHarness from './testing/TabsHarness.svelte';
import source from './Tabs.svelte?raw';

const TABS = [
	{ id: 'overview', label: 'Overview' },
	{ id: 'characters', label: 'Characters' },
	{ id: 'week', label: 'Week' }
];

describe('Tabs (in-page)', () => {
	it('is a named tablist with one selected, focusable tab', () => {
		render(Tabs, { label: 'Stats views', tabs: TABS, selected: 'characters' });
		expect(screen.getByRole('tablist', { name: 'Stats views' })).toBeTruthy();
		const tabs = screen.getAllByRole('tab');
		expect(tabs.map((t) => t.getAttribute('aria-selected'))).toEqual(['false', 'true', 'false']);
		expect(tabs.map((t) => t.getAttribute('tabindex'))).toEqual(['-1', '0', '-1']);
	});

	it('arrows move selection and focus, wrapping; Home and End jump', async () => {
		const onselect = vi.fn();
		render(Tabs, { label: 'Views', tabs: TABS, selected: 'overview', onselect });
		const first = screen.getByRole('tab', { name: 'Overview' });
		first.focus();
		await fireEvent.keyDown(first, { key: 'ArrowLeft' });
		const week = screen.getByRole('tab', { name: 'Week' });
		expect(week.getAttribute('aria-selected')).toBe('true');
		expect(document.activeElement).toBe(week);
		await fireEvent.keyDown(week, { key: 'ArrowRight' });
		expect(document.activeElement).toBe(first);
		await fireEvent.keyDown(first, { key: 'End' });
		expect(document.activeElement).toBe(week);
		await fireEvent.keyDown(week, { key: 'Home' });
		expect(document.activeElement).toBe(first);
		expect(onselect.mock.calls.map((c) => c[0])).toEqual(['week', 'overview', 'week', 'overview']);
	});

	it('a click selects; the panel is labelled by the selected tab and controlled by it', async () => {
		render(TabsHarness);
		await fireEvent.click(screen.getByRole('tab', { name: 'Week' }));
		const panel = screen.getByRole('tabpanel');
		const week = screen.getByRole('tab', { name: 'Week' });
		expect(panel.getAttribute('aria-labelledby')).toBe(week.id);
		expect(week.getAttribute('aria-controls')).toBe(panel.id);
		expect(panel.getAttribute('tabindex')).toBe('0');
		expect(panel.textContent).toBe('Panel for week');
		expect(screen.getByTestId('bound').textContent).toBe('week');
	});
});

// The scrollable mode (#487): a long row (the activity types) is one line that scrolls sideways. jsdom has no
// layout: every tab is 100 px wide with a 20 px gap and the row shows 300 px, so tabs past the third are out of view.
const LONG = ['Reviews', 'Practice', 'Reading', 'Journal', 'Writing', 'Grammar', 'Lessons'].map((label) => ({
	id: label.toLowerCase(),
	label
}));

describe('Tabs (scroll)', () => {
	let scrollBy: ReturnType<typeof vi.fn>;
	let reduce = false;
	beforeEach(() => {
		reduce = false;
		scrollBy = vi.fn();
		Object.defineProperty(HTMLElement.prototype, 'scrollBy', {
			value: scrollBy,
			configurable: true,
			writable: true
		});
		vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockImplementation(function (this: HTMLElement) {
			const row = this.parentElement;
			const i = row ? [...row.children].indexOf(this) : -1;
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
			if (this.matches('[role="tab"], a.tab')) return box(i * 120, 100) as DOMRect;
			return box(0, 300) as DOMRect;
		});
		vi.stubGlobal('matchMedia', (query: string) => ({
			matches: reduce && query.includes('reduce'),
			media: query,
			addEventListener() {},
			removeEventListener() {}
		}));
	});
	afterEach(() => {
		vi.restoreAllMocks();
		vi.unstubAllGlobals();
		delete (HTMLElement.prototype as { scrollBy?: unknown }).scrollBy;
	});

	it('is one row that does not wrap', () => {
		render(Tabs, { label: 'Activity types', tabs: LONG, scroll: true });
		const list = screen.getByRole('tablist', { name: 'Activity types' });
		expect(list.classList.contains('scroll')).toBe(true);
		const css = source.slice(source.indexOf('<style>'));
		expect(css).toMatch(/\.scroll \{[^}]*flex-wrap: nowrap;[^}]*overflow-x: auto;/);
		expect(css).toMatch(/\.scroll \.tab \{[^}]*white-space: nowrap;/);
	});

	it('without scroll the row wraps as before', () => {
		render(Tabs, { label: 'Views', tabs: TABS });
		expect(screen.getByRole('tablist').classList.contains('scroll')).toBe(false);
		expect(scrollBy).not.toHaveBeenCalled();
	});

	it('scrolls the row (never the page) so the selected tab is in view on mount, at once', () => {
		const into = vi.fn();
		Object.defineProperty(HTMLElement.prototype, 'scrollIntoView', {
			value: into,
			configurable: true,
			writable: true
		});
		const { container } = render(Tabs, { label: 'Activity types', tabs: LONG, selected: 'grammar', scroll: true });
		// Grammar is the sixth tab: 600..700 against a 300 px row, with a fade's width to spare.
		expect(scrollBy).toHaveBeenCalledTimes(1);
		expect(scrollBy.mock.contexts[0]).toBe(screen.getByRole('tablist'));
		const [{ left, behavior }] = scrollBy.mock.calls[0];
		expect(left).toBeGreaterThan(400);
		expect(behavior).toBe('auto');
		expect(into).not.toHaveBeenCalled();
		expect(container).toBeTruthy();
		delete (HTMLElement.prototype as { scrollIntoView?: unknown }).scrollIntoView;
	});

	it('a tab already in view does not scroll', () => {
		render(Tabs, { label: 'Activity types', tabs: LONG, selected: 'reviews', scroll: true });
		expect(scrollBy).not.toHaveBeenCalled();
	});

	it('arrows, Home and End still move selection and focus, and each change brings the tab into view, smoothly', async () => {
		const onselect = vi.fn();
		render(Tabs, { label: 'Activity types', tabs: LONG, selected: 'reviews', scroll: true, onselect });
		const first = screen.getByRole('tab', { name: 'Reviews' });
		expect(screen.getAllByRole('tab').map((t) => t.getAttribute('tabindex'))).toEqual([
			'0',
			'-1',
			'-1',
			'-1',
			'-1',
			'-1',
			'-1'
		]);
		first.focus();
		await fireEvent.keyDown(first, { key: 'End' });
		const last = screen.getByRole('tab', { name: 'Lessons' });
		expect(document.activeElement).toBe(last);
		expect(last.getAttribute('aria-selected')).toBe('true');
		expect(scrollBy).toHaveBeenLastCalledWith({ left: expect.any(Number), behavior: 'smooth' });
		expect(scrollBy.mock.lastCall![0].left).toBeGreaterThan(400);
		await fireEvent.keyDown(last, { key: 'ArrowRight' });
		expect(document.activeElement).toBe(first);
		await fireEvent.keyDown(first, { key: 'ArrowLeft' });
		expect(document.activeElement).toBe(last);
		await fireEvent.keyDown(last, { key: 'Home' });
		expect(document.activeElement).toBe(first);
		expect(onselect.mock.calls.map((c) => c[0])).toEqual(['lessons', 'reviews', 'lessons', 'reviews']);
	});

	it('under reduced motion a change scrolls at once', async () => {
		reduce = true;
		render(Tabs, { label: 'Activity types', tabs: LONG, selected: 'reviews', scroll: true });
		await fireEvent.click(screen.getByRole('tab', { name: 'Lessons' }));
		expect(scrollBy).toHaveBeenLastCalledWith({ left: expect.any(Number), behavior: 'auto' });
	});

	it('route tabs scroll too: the current link is brought into view', () => {
		render(Tabs, {
			label: 'Pages',
			tabs: LONG.map((t) => ({ ...t, href: `/x/${t.id}` })),
			selected: 'lessons',
			scroll: true
		});
		const nav = screen.getByRole('navigation', { name: 'Pages' });
		expect(nav.classList.contains('scroll')).toBe(true);
		expect(scrollBy.mock.contexts[0]).toBe(nav);
	});

	it('the overflow cue is a mask fade from tokens on the side where more lies, none in forced colours', () => {
		const css = source.slice(source.indexOf('<style>'));
		expect(css).toMatch(/\[data-more-left\][^{]*\{[^}]*--fade-left: var\(--space-6\)/);
		expect(css).toMatch(/\[data-more-right\][^{]*\{[^}]*--fade-right: var\(--space-6\)/);
		expect(css).toMatch(/mask-image: linear-gradient\(/);
		expect(css).toMatch(
			/@media \(forced-colors: active\), \(prefers-contrast: more\) \{[^}]*\.scroll \{[^}]*mask-image: none/
		);
	});
});

describe('Tabs (routes)', () => {
	it('renders links in a named nav, the current one aria-current', () => {
		const tabs = TABS.map((t) => ({ ...t, href: `/stats/${t.id}` }));
		render(Tabs, { label: 'Stats views', tabs, selected: 'week' });
		expect(screen.getByRole('navigation', { name: 'Stats views' })).toBeTruthy();
		expect(screen.queryByRole('tablist')).toBeNull();
		const links = screen.getAllByRole('link');
		expect(links.map((l) => l.getAttribute('aria-current'))).toEqual([null, null, 'page']);
		expect(links[0].getAttribute('href')).toBe('/stats/overview');
	});
});

describe('Tabs look', () => {
	it('selected: accent text at 700 with a 2.5px accent underline; others readable-muted (v0.11.0 design §5)', () => {
		const css = source.slice(source.indexOf('<style>'));
		expect(css).toMatch(
			/\[aria-selected='true'\][^{]*\{[^}]*color: var\(--reading-accent\);[^}]*font-weight: var\(--weight-bold\)/
		);
		expect(css).toMatch(/height: 2\.5px;[^}]*background: var\(--accent\)/);
		expect(css).toMatch(/min-height: var\(--hit\)/);
		expect(css).toMatch(/color: var\(--readable-muted\)/);
		expect(css).toMatch(/@media \(forced-colors: active\)/);
	});
});
