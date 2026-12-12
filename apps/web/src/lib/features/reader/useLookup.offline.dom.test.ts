// The Reader popup offline (#455): when the server cannot be reached the LookupController asks its `offline` option
// (the kept dictionaries), whose results are marked offline and not cached; any other error stays the server's.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { LookupResult } from '#lib/api/types.ts';

const layout = vi.hoisted(() => ({ caret: null as { node: Node; offset: number } | null }));
vi.mock('./dom', async (orig) => ({
	...(await orig<typeof import('./dom')>()),
	caretFromPoint: () => layout.caret,
	rangeContainsPoint: () => true,
	rangeForSpan: () => ({ getBoundingClientRect: () => new DOMRect(40, 600, 20, 30) }) as unknown as Range
}));
const server = vi.hoisted(() => ({ down: true as boolean | 'error', calls: 0 }));
vi.mock('#lib/api/lookup.ts', async (orig) => ({
	...(await orig<typeof import('#lib/api/lookup.ts')>()),
	lookupAt: async (): Promise<LookupResult[]> => {
		server.calls++;
		if (server.down === 'error')
			throw Object.assign(new Error('Bad request'), { status: 400, code: 'bad_request' });
		if (server.down) throw new TypeError('Failed to fetch');
		return [{ entryId: 7, term: '水', matched: '水', start: 0, end: 1 } as unknown as LookupResult];
	}
}));

import { LookupController } from './useLookup.svelte';

const TEXT = '私は水を飲みます。';
let clock = 0;
let container: HTMLElement;
let run: HTMLElement;
let cleanup: (() => void)[];
const device = vi.fn(async (_lang: string, _text: string, offset: number): Promise<LookupResult[] | null> => [
	{ entryId: 9, term: '水', matched: '水', start: offset, end: offset + 1, offline: true } as unknown as LookupResult
]);

function controller(offline = true): LookupController {
	const ctl = new LookupController({
		container: () => container,
		lang: () => 'ja',
		textLang: () => 'ja',
		runsOf: (p) => (p === 0 ? [{ text: TEXT }] : undefined),
		now: () => clock,
		offline: offline ? device : undefined
	});
	cleanup.push(ctl.attach(), ctl.listen(container));
	return ctl;
}

async function tap(): Promise<void> {
	const init = {
		bubbles: true,
		pointerId: 1,
		pointerType: 'touch',
		isPrimary: true,
		button: 0,
		clientX: 50,
		clientY: 610
	};
	run.dispatchEvent(new PointerEvent('pointerdown', init));
	clock += 80;
	run.dispatchEvent(new PointerEvent('pointerup', init));
	await vi.advanceTimersByTimeAsync(100);
}

beforeEach(() => {
	vi.useFakeTimers();
	clock = 1000;
	server.down = true;
	server.calls = 0;
	device.mockClear();
	cleanup = [];
	document.body.innerHTML = `<div id="text"><p data-p="0"><span data-r="0">${TEXT}</span></p></div>`;
	container = document.getElementById('text')!;
	run = container.querySelector('[data-r]')!;
	layout.caret = { node: run.firstChild!, offset: 2 };
});
afterEach(() => {
	for (const undo of cleanup) undo();
	document.body.innerHTML = '';
	vi.useRealTimers();
});

describe('the Reader popup offline', () => {
	it("shows the kept dictionaries' match when the server cannot be reached", async () => {
		const ctl = controller();
		await tap();
		expect(device).toHaveBeenCalledWith('ja', TEXT, 2, undefined);
		expect(ctl.stack.frames[0]?.error).toBeFalsy();
		expect(ctl.stack.frames[0]).toMatchObject({
			text: '水',
			results: [{ entryId: 9, offline: true, start: 2, end: 3 }]
		});
	});

	it('asks the server again next time: a device answer is not cached', async () => {
		const ctl = controller();
		await tap();
		server.down = false;
		await tap();
		expect(server.calls).toBe(2);
		expect(ctl.stack.frames[0]).toMatchObject({ results: [{ entryId: 7 }] });
		expect((ctl.stack.frames[0]?.results?.[0] as { offline?: boolean }).offline).toBeUndefined();
	});

	it("keeps the server's error for any other failure, and without the option", async () => {
		server.down = 'error';
		const ctl = controller();
		await tap();
		expect(device).not.toHaveBeenCalled();
		expect(ctl.stack.frames[0]?.error).toBeTruthy();
		for (const undo of cleanup.splice(0)) undo();
		server.down = true;
		const bare = controller(false);
		await tap();
		expect(bare.stack.frames[0]?.error).toBeTruthy();
	});

	it("keeps the server's error when no dictionary of the language is kept", async () => {
		device.mockResolvedValueOnce(null);
		const ctl = controller();
		await tap();
		expect(ctl.stack.frames[0]?.error).toBeTruthy();
	});
});
