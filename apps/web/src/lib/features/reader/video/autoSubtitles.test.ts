import { describe, expect, it, vi } from 'vitest';
import { ApiError } from '#lib/api/client.ts';
import { PIECE_RATE } from './autoPieces';
import { makeSubtitles, newAutoState, type AutoDeps } from './autoSubtitles';

/** A minute of "speech": 4 s talks with 700 ms pauses, as one decoded part. */
function minute(): Float32Array {
	const out = new Float32Array(60 * PIECE_RATE);
	for (let i = 0; i < out.length; i++) {
		const inTalk = (i / PIECE_RATE) % 4.7 < 4;
		out[i] = inTalk ? 0.3 * Math.sin((2 * Math.PI * 200 * i) / PIECE_RATE) : 0.0005 * Math.sin(i);
	}
	return out;
}

const file = new File([new Uint8Array(10)], 'talk.m4a', { type: 'audio/mp4' });

describe('makeSubtitles', () => {
	it('sends the pieces one after another and gathers their lines in time order', async () => {
		let n = 0;
		const deps: AutoDeps = {
			decode: async () => [minute()],
			send: vi.fn(async () => ({ text: `第${++n}句。还有。` }))
		};
		const progress = vi.fn();
		const state = newAutoState();
		const cues = await makeSubtitles(file, 'zh', state, deps, progress);
		expect(deps.send).toHaveBeenCalledTimes(n);
		expect(n).toBeGreaterThanOrEqual(2);
		expect(n).toBeLessThanOrEqual(4);
		expect(cues).toHaveLength(2 * n);
		for (let i = 1; i < cues.length; i++) expect(cues[i].start).toBeGreaterThanOrEqual(cues[i - 1].end);
		expect(cues[0].text).toBe('第1句。');
		expect(progress).toHaveBeenLastCalledWith({ doneMs: state.doneMs, lines: 2 * n });
		expect(state.doneMs).toBeGreaterThan(55_000);
	});

	it('goes on after a failure from the piece that failed', async () => {
		let calls = 0;
		const deps: AutoDeps = {
			decode: async () => [minute()],
			send: async () => {
				calls++;
				if (calls === 2) throw new Error('rate_limited');
				return { text: `${calls}。` };
			}
		};
		const state = newAutoState();
		await expect(makeSubtitles(file, 'zh', state, deps, () => {})).rejects.toThrow('rate_limited');
		expect(state.cues.map((c) => c.text)).toEqual(['1。']);
		const cues = await makeSubtitles(file, 'zh', state, deps, () => {});
		expect(cues[0].text).toBe('1。');
		expect(cues[1].text).toBe('3。');
		expect(new Set(cues.map((c) => c.text)).size).toBe(cues.length);
	});

	it('makes no request for silence', async () => {
		const deps: AutoDeps = { decode: async () => [new Float32Array(40 * PIECE_RATE)], send: vi.fn() };
		expect(await makeSubtitles(file, 'zh', newAutoState(), deps, () => {})).toEqual([]);
		expect(deps.send).not.toHaveBeenCalled();
	});

	it('sends a piece again while the server still runs the last one, and gives up after a few tries', async () => {
		const busy = (): ApiError => new ApiError(409, '{"error":"in_flight"}');
		const wait = vi.fn(async () => {});
		const send = vi
			.fn()
			.mockRejectedValueOnce(busy())
			.mockRejectedValueOnce(busy())
			.mockResolvedValue({ text: '好。' });
		const cues = await makeSubtitles(
			file,
			'zh',
			newAutoState(),
			{ decode: async () => [minute()], send, wait },
			() => {}
		);
		expect(cues.length).toBeGreaterThan(0);
		expect(wait).toHaveBeenCalledTimes(2);
		expect(wait).toHaveBeenCalledWith(2000, undefined);
		const stuck = vi.fn().mockRejectedValue(busy());
		await expect(
			makeSubtitles(file, 'zh', newAutoState(), { decode: async () => [minute()], send: stuck, wait }, () => {})
		).rejects.toBeInstanceOf(ApiError);
		expect(stuck).toHaveBeenCalledTimes(5);
	});

	it('stops at once while the browser is still decoding', async () => {
		const ctl = new AbortController();
		const never = new Promise<Float32Array[]>(() => {});
		const run = makeSubtitles(
			file,
			'zh',
			newAutoState(),
			{ decode: () => never, send: vi.fn() },
			() => {},
			ctl.signal
		);
		ctl.abort(new DOMException('stopped', 'AbortError'));
		await expect(run).rejects.toThrow('stopped');
	});
});
