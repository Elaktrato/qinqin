// The selection bar (PickedBar): its actions, the copy status read out each time, Highlight closing the bar or
// saying why it could not highlight, and a press on it keeping the page's selection (ActionBar floating).
import { cleanup, fireEvent, render, screen } from '@testing-library/svelte';
import { tick } from 'svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import PickedBar from './PickedBar.svelte';
import type { HighlightActions } from './highlightUi';
import type { PickedSelection } from './selectionLookup';
import type { LookupController } from './useLookup.svelte';

const copy = vi.hoisted(() => ({ ok: true, texts: [] as string[] }));
vi.mock('./copySelection', async (orig) => ({
	...(await orig<typeof import('./copySelection')>()),
	copyText: async (text: string) => {
		copy.texts.push(text);
		return copy.ok;
	}
}));

afterEach(() => {
	cleanup();
	copy.ok = true;
	copy.texts = [];
});

const picked: PickedSelection = {
	span: { p: 0, start: 2, end: 9 },
	target: { start: 2, end: 9, text: '水を飲みます', kind: 'word' },
	paragraph: '私は水を飲みます。',
	copy: '水を飲みます。'
};

function fakeLookup() {
	return {
		picked,
		lookUpPicked: vi.fn(async () => {}),
		dismissPicked: vi.fn(),
		keepWordAbove: vi.fn()
	};
}

function marks(over: Partial<HighlightActions> = {}): HighlightActions {
	return { color: 'yellow', ready: true, notice: '', pick: vi.fn(async () => true), note: vi.fn(), ...over };
}

function show(
	lookup = fakeLookup(),
	highlighter: HighlightActions | null = null,
	explain: ((sentence: string) => void) | null = null
) {
	render(PickedBar, { props: { lookup: lookup as unknown as LookupController, highlighter, explain } });
	return lookup;
}

const button = (name: string) => screen.getByRole('button', { name });

describe('PickedBar', () => {
	it('with explain, Explain opens the sentence the selection is in', async () => {
		const explain = vi.fn();
		show(fakeLookup(), null, explain);
		expect(screen.getAllByRole('button').map((b) => b.textContent?.trim())).toEqual(['Look up', 'Copy', 'Explain']);
		await fireEvent.click(button('Explain'));
		expect(explain).toHaveBeenCalledWith('私は水を飲みます。');
	});

	it('outside a book offers Look up and Copy only', () => {
		show();
		expect(screen.getByRole('toolbar', { name: 'Selected text' })).toBeTruthy();
		expect(screen.getAllByRole('button').map((b) => b.textContent?.trim())).toEqual(['Look up', 'Copy']);
	});

	it('in a book adds Highlight, and Listen only when reading aloud is there', () => {
		show(fakeLookup(), marks());
		expect(screen.queryByRole('button', { name: 'Listen' })).toBeNull();
		cleanup();
		show(fakeLookup(), marks({ readAloud: vi.fn() }));
		expect(button('Highlight')).toBeTruthy();
		expect(button('Listen')).toBeTruthy();
	});

	it('scrolls the selection above the bar once, when it comes up, not again on a resize', async () => {
		const lookup = show();
		await tick();
		expect(lookup.keepWordAbove).toHaveBeenCalledOnce();
		window.dispatchEvent(new Event('resize'));
		await tick();
		expect(lookup.keepWordAbove).toHaveBeenCalledOnce();
	});

	it('Look up opens the lookup', async () => {
		const lookup = show();
		await fireEvent.click(button('Look up'));
		expect(lookup.lookUpPicked).toHaveBeenCalledOnce();
	});

	it("Copy copies the selection and says so, again on a second Copy; a failure points to the device's own Copy", async () => {
		show();
		const status = screen.getByRole('status');
		expect(status.textContent?.trim()).toBe('');
		await fireEvent.click(button('Copy'));
		await vi.waitFor(() => expect(status.textContent?.trim()).toBe('Copied.'));
		expect(copy.texts).toEqual(['水を飲みます。']);
		await fireEvent.click(button('Copy'));
		// Emptied for a moment, so it is read out again.
		expect(status.textContent?.trim()).toBe('');
		await vi.waitFor(() => expect(status.textContent?.trim()).toBe('Copied.'));
		copy.ok = false;
		await fireEvent.click(button('Copy'));
		await vi.waitFor(() => expect(status.textContent).toContain('Could not copy'));
	});

	it('Highlight closes the bar once the highlight is made', async () => {
		const lookup = show(fakeLookup(), marks());
		await fireEvent.click(button('Highlight'));
		await tick();
		expect(lookup.dismissPicked).toHaveBeenCalledExactlyOnceWith(false);
	});

	it('Highlight that is refused keeps the bar and shows why', async () => {
		const actions = marks({ notice: 'Too long to highlight.', pick: vi.fn(async () => false) });
		const lookup = show(fakeLookup(), actions);
		await fireEvent.click(button('Highlight'));
		await vi.waitFor(() => expect(screen.getByRole('status').textContent).toContain('Too long to highlight.'));
		expect(lookup.dismissPicked).not.toHaveBeenCalled();
	});

	it('a press on the bar keeps the focus and the selection where they are', () => {
		show();
		const down = new PointerEvent('pointerdown', { bubbles: true, cancelable: true });
		button('Copy').dispatchEvent(down);
		expect(down.defaultPrevented).toBe(true);
		const mouse = new MouseEvent('mousedown', { bubbles: true, cancelable: true });
		button('Copy').dispatchEvent(mouse);
		expect(mouse.defaultPrevented).toBe(true);
	});
});
