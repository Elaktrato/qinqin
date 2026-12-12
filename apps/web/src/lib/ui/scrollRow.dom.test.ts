// The sideways-scrolling row (#487): which edges hide more, and bringing an item into view by scrolling the row only.
import { afterEach, describe, expect, it, vi } from 'vitest';
import { revealIn, rowEdges, watchEdges } from './scrollRow';

function row(opts: {
	scrollWidth: number;
	clientWidth: number;
	scrollLeft?: number;
	dir?: 'ltr' | 'rtl';
}): HTMLElement {
	const el = document.createElement('div');
	el.dir = opts.dir ?? 'ltr';
	el.style.direction = opts.dir ?? 'ltr';
	Object.defineProperty(el, 'scrollWidth', { value: opts.scrollWidth, configurable: true });
	Object.defineProperty(el, 'clientWidth', { value: opts.clientWidth, configurable: true });
	el.scrollLeft = 0;
	Object.defineProperty(el, 'scrollLeft', { value: opts.scrollLeft ?? 0, writable: true, configurable: true });
	document.body.append(el);
	return el;
}

const rect = (left: number, width: number) =>
	({
		left,
		right: left + width,
		width,
		top: 0,
		bottom: 44,
		height: 44,
		x: left,
		y: 0,
		toJSON: () => ({})
	}) as DOMRect;

afterEach(() => {
	document.body.replaceChildren();
	vi.restoreAllMocks();
});

describe('rowEdges', () => {
	it('a row that fits hides nothing', () => {
		expect(rowEdges(row({ scrollWidth: 300, clientWidth: 300 }))).toEqual({ left: false, right: false });
	});

	it('at the start more lies to the right; in the middle on both sides; at the end to the left', () => {
		expect(rowEdges(row({ scrollWidth: 900, clientWidth: 300, scrollLeft: 0 }))).toEqual({
			left: false,
			right: true
		});
		expect(rowEdges(row({ scrollWidth: 900, clientWidth: 300, scrollLeft: 200 }))).toEqual({
			left: true,
			right: true
		});
		expect(rowEdges(row({ scrollWidth: 900, clientWidth: 300, scrollLeft: 600 }))).toEqual({
			left: true,
			right: false
		});
	});

	it('right to left: the start is at the right (scrollLeft runs from 0 down to minus the overflow)', () => {
		expect(rowEdges(row({ scrollWidth: 900, clientWidth: 300, scrollLeft: 0, dir: 'rtl' }))).toEqual({
			left: true,
			right: false
		});
		expect(rowEdges(row({ scrollWidth: 900, clientWidth: 300, scrollLeft: -600, dir: 'rtl' }))).toEqual({
			left: false,
			right: true
		});
	});
});

describe('watchEdges', () => {
	it('marks the hidden sides on the row and follows its scrolling; stops when disposed', () => {
		const el = row({ scrollWidth: 900, clientWidth: 300 });
		const stop = watchEdges(el);
		expect(el.hasAttribute('data-more-left')).toBe(false);
		expect(el.hasAttribute('data-more-right')).toBe(true);
		el.scrollLeft = 600;
		el.dispatchEvent(new Event('scroll'));
		expect(el.hasAttribute('data-more-left')).toBe(true);
		expect(el.hasAttribute('data-more-right')).toBe(false);
		stop();
		el.scrollLeft = 0;
		el.dispatchEvent(new Event('scroll'));
		expect(el.hasAttribute('data-more-left')).toBe(true);
	});
});

describe('revealIn', () => {
	function setup(item: DOMRect) {
		const el = row({ scrollWidth: 900, clientWidth: 300 });
		const child = document.createElement('button');
		el.append(child);
		const scrollBy = vi.fn();
		Object.defineProperty(el, 'scrollBy', { value: scrollBy });
		vi.spyOn(el, 'getBoundingClientRect').mockReturnValue(rect(0, 300));
		vi.spyOn(child, 'getBoundingClientRect').mockReturnValue(item);
		return { el, child, scrollBy };
	}

	it('an item past the right edge: scrolls right so it shows with room for the fade', () => {
		const { el, child, scrollBy } = setup(rect(400, 100));
		revealIn(el, child, false);
		expect(scrollBy).toHaveBeenCalledWith({ left: 232, behavior: 'auto' });
	});

	it('an item past the left edge: scrolls left', () => {
		const { el, child, scrollBy } = setup(rect(-150, 100));
		revealIn(el, child, true);
		expect(scrollBy).toHaveBeenCalledWith({ left: -182, behavior: 'smooth' });
	});

	it('an item in view: no scroll', () => {
		const { el, child, scrollBy } = setup(rect(100, 100));
		revealIn(el, child, true);
		expect(scrollBy).not.toHaveBeenCalled();
	});

	it('a narrow row keeps a quarter of its width as the margin', () => {
		const { el, child, scrollBy } = setup(rect(100, 30));
		vi.mocked(el.getBoundingClientRect).mockReturnValue(rect(0, 80));
		revealIn(el, child, false);
		expect(scrollBy).toHaveBeenCalledWith({ left: 70, behavior: 'auto' });
	});
});
