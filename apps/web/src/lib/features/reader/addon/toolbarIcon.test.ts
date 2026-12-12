import { describe, expect, it, vi } from 'vitest';
import { ICON_PATH, dimPixels, paintToolbar } from './toolbarIcon';

// The toolbar button shows the switch (#372): the add-on's icon when on, a dimmed copy (grey, fainter) when off.

describe('dimPixels', () => {
	it('greys each pixel and makes it fainter, in place', () => {
		const px = new Uint8ClampedArray([255, 0, 0, 255, 10, 200, 30, 128, 0, 0, 0, 0]);
		dimPixels(px);
		expect([...px]).toEqual([76, 76, 76, 115, 124, 124, 124, 58, 0, 0, 0, 0]);
	});
});

describe('paintToolbar', () => {
	it('on: the add-on’s icon; off: the dimmed copy', async () => {
		const setIcon = vi.fn(async () => undefined);
		const dimmed = { 16: { width: 16 }, 32: { width: 32 } } as unknown as Record<number, ImageData>;
		await paintToolbar({ setIcon }, false, async () => dimmed);
		await paintToolbar({ setIcon }, true, async () => dimmed);
		expect(setIcon.mock.calls).toEqual([[{ imageData: dimmed }], [{ path: ICON_PATH }]]);
	});
	it('a browser that cannot draw the dimmed copy keeps the plain icon rather than failing', async () => {
		const setIcon = vi.fn(async () => undefined);
		await expect(
			paintToolbar({ setIcon }, false, async () => Promise.reject(new Error('no OffscreenCanvas')))
		).resolves.toBe(false);
		expect(setIcon).not.toHaveBeenCalled();
	});
});
