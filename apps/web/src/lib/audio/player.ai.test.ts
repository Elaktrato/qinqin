import { describe, expect, it, vi } from 'vitest';
import { createPlayer } from './player';
import type { AudioClip } from '../api/audio';

// The player's AI voice path (#301) and the result of play.

const clip = (n: string): AudioClip => ({
	url: `/c/${n}.opus`,
	packId: 'p',
	license: 'CC0',
	attribution: 'A',
	source: ''
});

class FakeAudio {
	src = '';
	playbackRate = 1;
	defaultPlaybackRate = 1;
	preservesPitch = false;
	log: string[] = [];
	private listeners = new Map<string, Set<() => void>>();
	addEventListener(type: string, fn: () => void) {
		if (!this.listeners.has(type)) this.listeners.set(type, new Set());
		this.listeners.get(type)!.add(fn);
	}
	removeEventListener(type: string, fn: () => void) {
		this.listeners.get(type)?.delete(fn);
	}
	play() {
		this.log.push(`play ${this.src}`);
		return Promise.resolve();
	}
	pause() {
		this.log.push('pause');
	}
	fire(type: string) {
		for (const fn of [...(this.listeners.get(type) ?? [])]) fn();
	}
}

const tick = () => new Promise((r) => setTimeout(r, 0));
const shell = (state: 'ok' | 'missing' = 'ok') => ({
	state: () => state,
	speak: vi.fn(() => Promise.resolve(true)),
	stop: vi.fn()
});
const fakeAi = (over: Partial<{ usable: boolean; clip: () => Promise<string>; speed: number }> = {}) => ({
	usable: vi.fn(() => over.usable ?? true),
	clip: vi.fn(over.clip ?? (() => Promise.resolve('blob:ai-1'))),
	failed: vi.fn(),
	speed: over.speed ?? 1
});
const audio = (el: FakeAudio) => () => el as unknown as HTMLAudioElement;

describe('createPlayer: play result and the AI voice (#301)', () => {
	it('play resolves true at the end and false when replaced', async () => {
		const el = new FakeAudio();
		const p = createPlayer(audio(el));
		const first = p.play([clip('a')]);
		await tick();
		const second = p.play([clip('b')]);
		expect(await first).toBe(false);
		await tick();
		el.fire('ended');
		expect(await second).toBe(true);
	});

	it('plays the AI clip on the element at rate × the AI speed, then ends', async () => {
		const el = new FakeAudio();
		const native = shell();
		const ai = fakeAi({ speed: 1.25 });
		const p = createPlayer(audio(el), null, undefined, undefined, native, ai);
		const onEnd = vi.fn();
		expect(p.speak('你好', 'zh', onEnd, 0.8, { ai: true, device: true })).toBe(true);
		await tick();
		expect(ai.clip).toHaveBeenCalledWith('你好', 'zh');
		expect(el.log.filter((l) => l.startsWith('play'))).toEqual(['play blob:ai-1']);
		expect(el.playbackRate).toBe(1);
		expect(el.preservesPitch).toBe(true);
		el.fire('ended');
		await tick();
		expect(onEnd).toHaveBeenCalledOnce();
		expect(native.speak).not.toHaveBeenCalled();
	});

	it('falls back to the device voice when the clip cannot be had, and cools down', async () => {
		const native = shell();
		const ai = fakeAi({ clip: () => Promise.reject(new Error('offline')) });
		const p = createPlayer(audio(new FakeAudio()), null, undefined, undefined, native, ai);
		const onEnd = vi.fn();
		p.speak('你好', 'zh', onEnd, 1, { ai: true, device: true });
		await tick();
		await tick();
		expect(ai.failed).toHaveBeenCalledOnce();
		expect(ai.failed).toHaveBeenCalledWith(expect.any(Error), true);
		expect(native.speak).toHaveBeenCalledWith('你好', 'zh');
		expect(onEnd).toHaveBeenCalledOnce();
	});

	it('falls back when the clip will not play', async () => {
		const el = new FakeAudio();
		el.play = () => Promise.reject(new Error('decode'));
		const native = shell();
		const ai = fakeAi();
		const p = createPlayer(audio(el), null, undefined, undefined, native, ai);
		const onEnd = vi.fn();
		p.speak('你好', 'zh', onEnd, 1, { ai: true, device: true });
		await tick();
		await tick();
		await tick();
		expect(ai.failed).toHaveBeenCalledOnce();
		expect(native.speak).toHaveBeenCalledOnce();
		expect(onEnd).toHaveBeenCalledOnce();
	});

	it('stays silent on a failure when the device voice is off', async () => {
		const native = shell();
		const ai = fakeAi({ clip: () => Promise.reject(new Error('quota')) });
		const p = createPlayer(audio(new FakeAudio()), null, undefined, undefined, native, ai);
		const onEnd = vi.fn();
		p.speak('你好', 'zh', onEnd, 1, { ai: true, device: false });
		await tick();
		await tick();
		expect(ai.failed).toHaveBeenCalledWith(expect.any(Error), false);
		expect(native.speak).not.toHaveBeenCalled();
		expect(onEnd).toHaveBeenCalledOnce();
	});

	it('a stop during the fetch neither plays nor falls back', async () => {
		const el = new FakeAudio();
		const native = shell();
		let fail: (e: Error) => void = () => undefined;
		const ai = fakeAi({ clip: () => new Promise<string>((_, reject) => (fail = reject)) });
		const p = createPlayer(audio(el), null, undefined, undefined, native, ai);
		const onEnd = vi.fn();
		p.speak('你好', 'zh', onEnd, 1, { ai: true, device: true });
		p.stop();
		fail(new Error('late'));
		await tick();
		await tick();
		expect(native.speak).not.toHaveBeenCalled();
		expect(el.log.some((l) => l.startsWith('play'))).toBe(false);
		expect(onEnd).toHaveBeenCalledOnce();
	});

	it('skips the AI voice when it is not usable or not asked for', () => {
		const native = shell();
		const off = fakeAi({ usable: false });
		const p = createPlayer(audio(new FakeAudio()), null, undefined, undefined, native, off);
		p.speak('你好', 'zh', undefined, 1, { ai: true });
		expect(off.clip).not.toHaveBeenCalled();
		expect(native.speak).toHaveBeenCalledTimes(1);
		const on = fakeAi();
		const q = createPlayer(audio(new FakeAudio()), null, undefined, undefined, native, on);
		q.speak('你好', 'zh');
		expect(on.clip).not.toHaveBeenCalled();
		expect(q.speak('你好', 'zh', undefined, 1, { ai: false, device: false })).toBe(false);
	});
});
