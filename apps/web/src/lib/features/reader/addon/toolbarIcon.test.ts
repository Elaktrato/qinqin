import { describe, expect, it, vi } from 'vitest';
import { BADGE_COLOR, BADGE_DOT, ICON_PATH, dimPixels, paintBadge, paintToolbar } from './toolbarIcon';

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

// The update notice's dot (#754): a badge on the toolbar button while "Version X is available" shows.
describe('paintBadge', () => {
	it('a dot while there is a notice, nothing otherwise', async () => {
		const setBadgeText = vi.fn(async (_d: { text: string }) => undefined);
		const setBadgeBackgroundColor = vi.fn(async (_d: { color: string }) => undefined);
		const action = { setIcon: async () => undefined, setBadgeText, setBadgeBackgroundColor };
		expect(await paintBadge(action, true)).toBe(true);
		expect(await paintBadge(action, false)).toBe(true);
		expect(setBadgeText.mock.calls).toEqual([[{ text: BADGE_DOT }], [{ text: '' }]]);
		expect(setBadgeBackgroundColor.mock.calls).toEqual([[{ color: BADGE_COLOR }]]);
		expect(BADGE_DOT).toHaveLength(1);
	});
	it('a browser without a badge keeps going', async () => {
		expect(await paintBadge({ setIcon: async () => undefined }, true)).toBe(false);
		const failing = { setIcon: async () => undefined, setBadgeText: async () => Promise.reject(new Error('x')) };
		expect(await paintBadge(failing, true)).toBe(false);
	});
});
