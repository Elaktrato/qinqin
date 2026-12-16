import { describe, expect, it, vi } from 'vitest';
import { manualTimers } from '#lib/testing/context.ts';
import { SEARCH_PAUSE_MS, SearchBox } from './searchBox.svelte';

function setup(initial = '') {
	const timers = manualTimers();
	const commit = vi.fn<(q: string) => void>();
	return { timers, commit, box: new SearchBox(timers, initial, commit) };
}

describe('SearchBox', () => {
	it('starts from the address', () => {
		expect(setup('cat').box.text).toBe('cat');
	});

	it('shows a keystroke at once and writes the address after the pause', () => {
		const { timers, commit, box } = setup();
		box.input('c');
		expect(box.text).toBe('c');
		timers.advance(SEARCH_PAUSE_MS - 1);
		expect(commit).not.toHaveBeenCalled();
		timers.advance(1);
		expect(commit).toHaveBeenCalledWith('c');
	});

	it('writes only the last of quick keystrokes', () => {
		const { timers, commit, box } = setup();
		box.input('c');
		timers.advance(SEARCH_PAUSE_MS - 1);
		box.input('ca');
		timers.advance(SEARCH_PAUSE_MS);
		expect(commit.mock.calls).toEqual([['ca']]);
	});

	it('keeps the typed text when the address follows its own write', () => {
		const { box } = setup();
		box.input('cat');
		box.sent('ca');
		box.follow('ca');
		expect(box.text).toBe('cat');
	});

	it('takes the address text after Back or a saved filter and drops the pending write', () => {
		const { timers, commit, box } = setup('cat');
		box.input('cats');
		box.follow('dog');
		expect(box.text).toBe('dog');
		timers.advance(SEARCH_PAUSE_MS);
		expect(commit).not.toHaveBeenCalled();
	});

	it('a followed address becomes the last one sent', () => {
		const { box } = setup('cat');
		box.follow('dog');
		box.text = 'typed';
		box.follow('dog');
		expect(box.text).toBe('typed');
	});

	it('dispose cancels the pending write', () => {
		const { timers, box } = setup();
		box.input('c');
		box.dispose();
		expect(timers.pending()).toBe(0);
	});
});
