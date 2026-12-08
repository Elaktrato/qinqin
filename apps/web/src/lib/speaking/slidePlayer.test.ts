import { describe, expect, it, vi } from 'vitest';
import { createSlidePlayer, type AudioContextLike } from './slidePlayer';
import { playPlan } from './slide';

function fakeContext() {
	const started: { at: number; from: number; duration: number }[] = [];
	const stopped: number[] = [];
	const ctx = {
		currentTime: 10,
		destination: {} as AudioNode,
		state: 'suspended',
		resume: vi.fn(async () => {
			ctx.state = 'running';
		}),
		close: vi.fn(async () => undefined),
		decodeAudioData: vi.fn(async (data: ArrayBuffer) => ({ duration: data.byteLength }) as AudioBuffer),
		createBufferSource: () => {
			const node = {
				buffer: null as AudioBuffer | null,
				connect: () => undefined,
				disconnect: () => undefined,
				start: (at: number, from: number) => started.push({ at, from, duration: node.buffer?.duration ?? 0 }),
				stop: () => stopped.push(1)
			};
			return node as unknown as AudioBufferSourceNode;
		}
	};
	return { ctx: ctx as AudioContextLike & typeof ctx, started, stopped };
}

describe('the lined-up playback (#492)', () => {
	const sources = { model: new Blob(['12345678']), take: new Blob(['1234']) };

	it('decodes on the device and starts both clips on one clock, the take delayed by the offset', async () => {
		const f = fakeContext();
		const player = createSlidePlayer({ makeContext: () => f.ctx });
		const playing = await player.play(playPlan('both', 0.25, 8, 4), sources);
		expect(f.ctx.resume).toHaveBeenCalled();
		expect(playing?.startsAt).toBeCloseTo(10.05, 6);
		expect(f.started.map((s) => [s.from, s.duration])).toEqual([
			[0, 8],
			[0, 4]
		]);
		expect(f.started[0].at).toBeCloseTo(10.05, 6);
		expect(f.started[1].at).toBeCloseTo(10.3, 6);
	});

	it('decodes each clip once, stops what played before, and closes on dispose', async () => {
		const f = fakeContext();
		const player = createSlidePlayer({ makeContext: () => f.ctx });
		await player.play(playPlan('take', 0, 8, 4), sources);
		await player.play(playPlan('take', 0, 8, 4), sources);
		expect(f.ctx.decodeAudioData).toHaveBeenCalledTimes(1);
		expect(f.stopped).toHaveLength(1);
		player.dispose();
		expect(f.stopped).toHaveLength(2);
		expect(f.ctx.close).toHaveBeenCalled();
	});

	it('plays nothing where there is no audio', async () => {
		const player = createSlidePlayer({ makeContext: () => null });
		expect(await player.play(playPlan('model', 0, 1, 1), sources)).toBeNull();
	});
});
