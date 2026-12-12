import { describe, expect, it, vi } from 'vitest';
import { createSlidePlayer, type AudioContextLike } from './slidePlayer';
import { playPlan } from './slide';

function fakeContext(state = 'suspended') {
	const started: { at: number; from: number; length: number | undefined; duration: number }[] = [];
	const stopped: number[] = [];
	const ctx = {
		currentTime: 10,
		destination: {} as AudioNode,
		state,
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
				start: (at: number, from: number, length?: number) =>
					started.push({ at, from, length, duration: node.buffer?.duration ?? 0 }),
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
		const player = createSlidePlayer({ makeContext: () => f.ctx, audioSession: () => null });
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

	it('plays both at once from the aligned offset: a take moved earlier starts with the model, part-way in', async () => {
		const f = fakeContext();
		const player = createSlidePlayer({ makeContext: () => f.ctx, audioSession: () => null });
		await player.play(playPlan('both', -0.5, 8, 4), sources);
		expect(f.started).toHaveLength(2);
		expect(f.started[0].at).toBeCloseTo(f.started[1].at, 9);
		expect(f.started.map((s) => [s.from, s.length])).toEqual([
			[0, 8],
			[0.5, 3.5]
		]);
	});

	it('plays the take where the model is a voice (no clip), and nothing for a plan that needs the model', async () => {
		const f = fakeContext();
		const player = createSlidePlayer({ makeContext: () => f.ctx, audioSession: () => null });
		const take = { model: null, take: sources.take };
		expect(await player.play(playPlan('take', 0, 0, 4), take)).not.toBeNull();
		expect(f.started.map((s) => s.duration)).toEqual([4]);
		expect(await player.play(playPlan('both', 0, 8, 4), take)).toBeNull();
		expect(await player.play(playPlan('model', 0, 8, 4), take)).toBeNull();
		expect(f.started).toHaveLength(1);
	});

	it('plays only as much as is drawn (a clip cut at 20 s stops there)', async () => {
		const f = fakeContext();
		const player = createSlidePlayer({ makeContext: () => f.ctx, audioSession: () => null });
		await player.play(playPlan('model', 0, 5, 4), sources);
		expect(f.started[0].length).toBe(5);
	});

	it('resumes a context iOS calls "interrupted", not only a suspended one', async () => {
		const f = fakeContext('interrupted');
		const player = createSlidePlayer({ makeContext: () => f.ctx, audioSession: () => null });
		await player.play(playPlan('model', 0, 8, 4), sources);
		expect(f.ctx.resume).toHaveBeenCalledTimes(1);
		const running = fakeContext('running');
		await createSlidePlayer({ makeContext: () => running.ctx, audioSession: () => null }).play(
			playPlan('model', 0, 8, 4),
			sources
		);
		expect(running.ctx.resume).not.toHaveBeenCalled();
	});

	it('decodes each clip once, stops what played before, and closes on dispose', async () => {
		const f = fakeContext();
		const player = createSlidePlayer({ makeContext: () => f.ctx, audioSession: () => null });
		const first = await player.play(playPlan('take', 0, 8, 4), sources);
		expect(first?.active()).toBe(true);
		const second = await player.play(playPlan('take', 0, 8, 4), sources);
		expect(first?.active()).toBe(false);
		expect(f.ctx.decodeAudioData).toHaveBeenCalledTimes(1);
		expect(f.stopped).toHaveLength(1);
		player.stop();
		expect(second?.active()).toBe(false);
		player.dispose();
		expect(f.ctx.close).toHaveBeenCalled();
	});

	it('asks iOS for a playback session (so the silent switch does not mute it) and gives the old one back on stop', async () => {
		const f = fakeContext();
		const session = { type: 'auto' };
		const player = createSlidePlayer({ makeContext: () => f.ctx, audioSession: () => session });
		await player.play(playPlan('model', 0, 8, 4), sources);
		expect(session.type).toBe('playback');
		await player.play(playPlan('take', 0, 8, 4), sources);
		player.stop();
		expect(session.type).toBe('auto');
	});

	it('plays where there is no audio session (other platforms)', async () => {
		const f = fakeContext();
		const player = createSlidePlayer({ makeContext: () => f.ctx, audioSession: () => undefined });
		expect(await player.play(playPlan('model', 0, 8, 4), sources)).not.toBeNull();
	});

	it('plays nothing where there is no audio', async () => {
		const player = createSlidePlayer({ makeContext: () => null, audioSession: () => null });
		expect(await player.play(playPlan('model', 0, 1, 1), sources)).toBeNull();
	});
});
