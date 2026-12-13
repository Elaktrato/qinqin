// openAt (#467): a page that shows its words as buttons (the photo lookup) opens the lookup of a word itself, on a
// click or a key, the way a tap on that word does. The layout and the server lookup are faked as in the tap tests.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { LookupResult } from '#lib/api/types.ts';

vi.mock('./dom', async (orig) => ({
	...(await orig<typeof import('./dom')>()),
	rangeForSpan: () => ({ getBoundingClientRect: () => new DOMRect(40, 600, 20, 30) }) as unknown as Range
}));
vi.mock('#lib/api/lookup.ts', async (orig) => ({
	...(await orig<typeof import('#lib/api/lookup.ts')>()),
	// 出口 is a word; everything else has no entry.
	lookupAt: async (_lang: string, text: string): Promise<LookupResult[]> =>
		text.startsWith('出口')
			? [{ entryId: 9, term: '出口', matched: '出口', start: 0, end: 2 } as unknown as LookupResult]
			: []
}));

import { LookupController } from './useLookup.svelte';

const LINES = [['東京駅'], ['出口', 'は', 'こちら']];
let container: HTMLElement;
let onLookup: ReturnType<typeof vi.fn<(entryId: number, mode: 'hover' | 'selection') => void>>;
let ctl: LookupController;
let cleanup: (() => void)[];

beforeEach(() => {
	document.body.innerHTML = `<div id="text">${LINES.map(
		(runs, p) =>
			`<p data-p="${p}">${runs.map((r, i) => `<button type="button"><span data-r="${i}">${r}</span></button>`).join('')}</p>`
	).join('')}</div>`;
	container = document.getElementById('text')!;
	onLookup = vi.fn<(entryId: number, mode: 'hover' | 'selection') => void>();
	ctl = new LookupController({
		container: () => container,
		lang: () => 'ja',
		textLang: () => 'ja',
		runsOf: (p) => LINES[p]?.map((text) => ({ text })),
		onLookup
	});
	cleanup = [ctl.attach(), ctl.listen(container)];
});
afterEach(() => {
	for (const undo of cleanup) undo();
	document.body.innerHTML = '';
});

describe('openAt', () => {
	it('opens a sticky lookup of the word at a code point of a line, counted in the history', async () => {
		await ctl.openAt(1, 0);
		expect(ctl.info).toMatchObject({ mode: 'selection', lang: 'ja', paragraph: '出口はこちら' });
		expect(ctl.stack.frames).toHaveLength(1);
		expect(ctl.stack.frames[0]).toMatchObject({ text: '出口', results: [{ entryId: 9 }] });
		expect(ctl.selectedSpan).toEqual({ p: 1, start: 0, end: 2, clamped: false });
		expect(onLookup).toHaveBeenCalledExactlyOnceWith(9, 'selection');
	});

	it('replaces the open lookup, and a word without an entry opens the not-found lookup', async () => {
		await ctl.openAt(1, 0);
		await ctl.openAt(0, 0);
		expect(ctl.stack.frames).toHaveLength(1);
		expect(ctl.stack.frames[0]).toMatchObject({ text: '東', results: [] });
		expect(onLookup).toHaveBeenCalledOnce();
	});

	it('does nothing for a line or an offset that is not there', async () => {
		await ctl.openAt(5, 0);
		await ctl.openAt(0, 9);
		expect(ctl.info).toBeNull();
	});

	it('gives the source a line time when the page has one (#470: a line of a video)', async () => {
		const timed = new LookupController({
			container: () => container,
			lang: () => 'ja',
			textLang: () => 'ja',
			runsOf: (p) => LINES[p]?.map((text) => ({ text })),
			book: () => ({ bookId: 4, chapter: 2 }),
			timeOf: (p) => (p === 1 ? 605000 : undefined)
		});
		await timed.openAt(1, 0);
		expect(timed.info?.source).toEqual({ bookId: 4, chapter: 2, paragraph: 1, time: 605000 });
		await timed.openAt(0, 0);
		expect(timed.info?.source).toEqual({ bookId: 4, chapter: 2, paragraph: 0 });
	});
});
