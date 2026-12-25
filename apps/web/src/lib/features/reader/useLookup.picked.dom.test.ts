// The selection bar (#touch selection): a selection made with a finger or a pen keeps the page selected and waits on
// the bar (LookupController.picked) instead of opening a lookup, which on a phone is a modal sheet that would take
// the selection away; a mouse or keyboard selection opens its lookup as before. The DOM mapping and the lookup are
// mocked; the selection is jsdom's own.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { LookupResult } from '#lib/api/types.ts';

vi.mock('./selectionLookup', async (orig) => ({
	...(await orig<typeof import('./selectionLookup')>()),
	selectionSpanTarget: () => ({ start: 2, end: 3, text: '水', kind: 'character' }),
	lookupSelection: async () => ({
		results: [{ entryId: 5, term: '水', matched: '水', start: 2, end: 3 } as unknown as LookupResult],
		note: ''
	})
}));
const layout = vi.hoisted(() => ({ gone: false }));
const outside = vi.hoisted(() => ({ on: false }));
vi.mock('./dom', async (orig) => ({
	...(await orig<typeof import('./dom')>()),
	rangeForSpan: () =>
		layout.gone ? null : ({ getBoundingClientRect: () => new DOMRect(0, 0, 10, 10) } as unknown as Range),
	selectionSpan: () => (outside.on ? null : { p: 0, start: 2, end: 3 }),
	highlightSpan: () => ({ p: 0, start: 2, end: 3, clamped: false })
}));

const server = vi.hoisted(() => ({ pending: null as Promise<unknown> | null }));
vi.mock('#lib/api/lookup.ts', async (orig) => ({
	...(await orig<typeof import('#lib/api/lookup.ts')>()),
	lookupAt: async () => (server.pending ? await server.pending : [])
}));

import { LookupController } from './useLookup.svelte';

let ctl: LookupController;
let clock = 0;
let detach: () => void;
let container: HTMLElement;

function press(pointerType: string, target: EventTarget = container): void {
	for (const type of ['pointerdown', 'pointerup'])
		target.dispatchEvent(
			new PointerEvent(type, { bubbles: true, pointerId: 1, pointerType, isPrimary: true, button: 0 })
		);
}

/** Selects 水 of the paragraph's text node (with its furigana run after it), as a long press does. */
async function select(): Promise<void> {
	const text = container.querySelector('[data-r]')!.firstChild!;
	const range = document.createRange();
	range.setStart(text, 2);
	range.setEnd(container.querySelector('rt')!, 1);
	window.getSelection()!.removeAllRanges();
	window.getSelection()!.addRange(range);
	document.dispatchEvent(new Event('selectionchange'));
	await vi.advanceTimersByTimeAsync(300);
}

beforeEach(() => {
	vi.useFakeTimers();
	clock = 1000;
	layout.gone = false;
	outside.on = false;
	server.pending = null;
	document.body.innerHTML = `<div id="text"><p data-p="0"><span data-r="0">私は水<rt>みず</rt></span></p></div>`;
	container = document.getElementById('text')!;
	ctl = new LookupController({
		container: () => container,
		lang: () => 'ja',
		textLang: () => 'ja',
		runsOf: () => [{ text: '私は水を飲みます。' }],
		now: () => clock
	});
	detach = ctl.attach();
});
afterEach(() => {
	detach();
	window.getSelection()?.removeAllRanges();
	document.body.innerHTML = '';
	vi.useRealTimers();
});

describe('a touch selection', () => {
	it('waits on the selection bar: no lookup, the page stays selected', async () => {
		press('touch');
		await select();
		expect(ctl.info).toBeNull();
		expect(ctl.picked).toMatchObject({ span: { p: 0, start: 2, end: 3 }, paragraph: '私は水を飲みます。' });
		// Copy takes the text as it reads: no furigana.
		expect(ctl.picked?.copy).toBe('水');
		expect(ctl.selectedSpan).toEqual({ p: 0, start: 2, end: 3, clamped: false });
		expect(window.getSelection()?.isCollapsed).toBe(false);
	});

	it('Look up opens the lookup a mouse selection would', async () => {
		press('pen');
		await select();
		await ctl.lookUpPicked();
		expect(ctl.picked).toBeNull();
		expect(ctl.info?.mode).toBe('selection');
		expect(ctl.stack.frames[0]).toMatchObject({ text: '水', results: [{ entryId: 5 }] });
		// The highlighter still acts on the selection.
		expect(ctl.selectedSpan).toEqual({ p: 0, start: 2, end: 3, clamped: false });
	});

	it('closes when the selection goes, but not when a press on the bar took it', async () => {
		const bar = document.createElement('div');
		bar.dataset.pickedBar = '';
		document.body.append(bar);
		press('touch');
		await select();
		press('touch', bar);
		window.getSelection()!.removeAllRanges();
		document.dispatchEvent(new Event('selectionchange'));
		await vi.advanceTimersByTimeAsync(300);
		expect(ctl.picked).not.toBeNull();
		// Later (the phone's own Copy menu ended it), the selection going closes the bar.
		clock += 2000;
		await select();
		window.getSelection()!.removeAllRanges();
		document.dispatchEvent(new Event('selectionchange'));
		await vi.advanceTimersByTimeAsync(300);
		expect(ctl.picked).toBeNull();
	});

	it('a selection the bar press clears only after its release (Android) keeps the bar', async () => {
		const bar = document.createElement('div');
		bar.dataset.pickedBar = '';
		document.body.append(bar);
		press('touch');
		await select();
		bar.dispatchEvent(
			new PointerEvent('pointerdown', { bubbles: true, pointerId: 1, pointerType: 'touch', isPrimary: true })
		);
		clock += 600;
		bar.dispatchEvent(
			new PointerEvent('pointerup', { bubbles: true, pointerId: 1, pointerType: 'touch', isPrimary: true })
		);
		clock += 200;
		window.getSelection()!.removeAllRanges();
		document.dispatchEvent(new Event('selectionchange'));
		clock += 250;
		await vi.advanceTimersByTimeAsync(300);
		expect(ctl.picked).not.toBeNull();
	});

	it('a press outside the bar with nothing selected closes it', async () => {
		const bar = document.createElement('div');
		bar.dataset.pickedBar = '';
		document.body.append(bar);
		press('touch');
		await select();
		press('touch', bar);
		window.getSelection()!.removeAllRanges();
		document.dispatchEvent(new Event('selectionchange'));
		await vi.advanceTimersByTimeAsync(300);
		expect(ctl.picked).not.toBeNull();
		press('touch', document.body);
		expect(ctl.picked).toBeNull();
	});

	it('Look up from the bar gives the focus to the paragraph', async () => {
		const bar = document.createElement('div');
		bar.dataset.pickedBar = '';
		const button = document.createElement('button');
		bar.append(button);
		document.body.append(bar);
		press('touch');
		await select();
		button.focus();
		await ctl.lookUpPicked();
		expect(document.activeElement).toBe(container.querySelector('[data-p]'));
	});

	it('Look up with the text changed under it closes the bar', async () => {
		press('touch');
		await select();
		layout.gone = true;
		await ctl.lookUpPicked();
		expect(ctl.picked).toBeNull();
		expect(ctl.info).toBeNull();
	});

	it('a new selection with nothing to look up in it closes the bar', async () => {
		press('touch');
		await select();
		outside.on = true;
		await select();
		expect(ctl.picked).toBeNull();
		expect(ctl.info).toBeNull();
	});

	it('Escape closes the bar and the selection, the focus going to the paragraph', async () => {
		const bar = document.createElement('div');
		bar.dataset.pickedBar = '';
		const button = document.createElement('button');
		bar.append(button);
		document.body.append(bar);
		press('touch');
		await select();
		button.focus();
		window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }));
		expect(document.activeElement).toBe(container.querySelector('[data-p]'));
		expect(ctl.picked).toBeNull();
		expect(window.getSelection()?.isCollapsed).toBe(true);
	});
});

describe('a touch selection while a tap lookup is on its way', () => {
	it('keeps the bar: the late lookup opens nothing', async () => {
		let answer!: (r: LookupResult[]) => void;
		server.pending = new Promise((resolve) => (answer = resolve));
		const opening = ctl.openAt(0, 2);
		press('touch');
		await select();
		answer([{ entryId: 5, term: '水', matched: '水', start: 2, end: 3 } as unknown as LookupResult]);
		await opening;
		expect(ctl.info).toBeNull();
		expect(ctl.picked).not.toBeNull();
	});
});

describe('a mouse selection', () => {
	it('opens its lookup at once', async () => {
		press('mouse');
		await select();
		expect(ctl.picked).toBeNull();
		expect(ctl.info?.mode).toBe('selection');
	});

	it('a keyboard selection after a touch opens its lookup', async () => {
		press('touch');
		window.dispatchEvent(new KeyboardEvent('keydown', { key: 'a', ctrlKey: true }));
		await select();
		expect(ctl.picked).toBeNull();
		expect(ctl.info?.mode).toBe('selection');
	});

	it('a press on the bar with a mouse keeps a touch selection on the bar', async () => {
		const bar = document.createElement('div');
		bar.dataset.pickedBar = '';
		document.body.append(bar);
		press('touch');
		await select();
		press('mouse', bar);
		await select();
		expect(ctl.info).toBeNull();
		expect(ctl.picked).not.toBeNull();
	});
});
