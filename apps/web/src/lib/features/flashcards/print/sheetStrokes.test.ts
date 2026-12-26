import { describe, expect, it, vi } from 'vitest';
import { StrokeCache } from '#lib/context/caches.ts';
import { loadSheetStrokes } from './sheetStrokes';

const data = {
	strokes: ['M 0 0 L 10 10 Z', 'M 5 0 L 5 10 Z'],
	medians: [
		[
			[0, 0],
			[10, 10]
		],
		[
			[5, 0],
			[5, 10]
		]
	]
};

describe('loadSheetStrokes', () => {
	it("asks in the sheet's language and fills the map as answers come; no data and failures are null", async () => {
		const fetchFn = vi.fn(async (input: RequestInfo | URL) => {
			const url = String(input);
			if (url.includes('U4E00')) return new Response(JSON.stringify(data), { status: 200 });
			if (url.includes('U4E8C')) return new Response('', { status: 500 });
			return new Response('', { status: 404 });
		});
		const updates: number[] = [];
		const map = await loadSheetStrokes(
			new StrokeCache(),
			['一', '二', '三'],
			'ja',
			(m) => updates.push(m.size),
			undefined,
			fetchFn
		);
		expect(fetchFn.mock.calls.map(([url]) => String(url))).toEqual(
			expect.arrayContaining([expect.stringContaining('/hanzi/U4E00.json?lang=ja')])
		);
		expect(map.get('一')?.outlines).toEqual(data.strokes);
		expect(map.get('二')).toBeNull();
		expect(map.get('三')).toBeNull();
		expect(updates.toSorted()).toEqual([1, 2, 3]);
	});

	it('stops asking once cancelled, and hands nothing more over', async () => {
		let stop = false;
		const fetchFn = vi.fn(async () => {
			stop = true;
			return new Response('', { status: 404 });
		});
		const updates: number[] = [];
		const chars = Array.from({ length: 20 }, (_, i) => String.fromCodePoint(0x4e00 + i));
		await loadSheetStrokes(
			new StrokeCache(),
			chars,
			'zh',
			(m) => updates.push(m.size),
			() => stop,
			fetchFn
		);
		// The first requests were already on their way (six at once); none after them.
		expect(fetchFn.mock.calls.length).toBeLessThanOrEqual(6);
		expect(updates).toEqual([]);
	});

	it('resolves at once for no characters', async () => {
		const fetchFn = vi.fn();
		expect((await loadSheetStrokes(new StrokeCache(), [], 'zh', () => undefined, undefined, fetchFn)).size).toBe(0);
		expect(fetchFn).not.toHaveBeenCalled();
	});
});
