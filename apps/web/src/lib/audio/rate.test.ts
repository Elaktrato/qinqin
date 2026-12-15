import { afterEach, describe, expect, it, vi } from 'vitest';
import type { AudioClip } from '../api/audio';
import { activate } from './button';
import { createPlayer, type Player } from './player';

// Slow playback (#229, docs/contracts/cards/dictation.json `rates`): every source plays at a rate the caller gives.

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
	rates: number[] = [];
	private listeners = new Map<string, Set<() => void>>();
	addEventListener(type: string, fn: () => void) {
		if (!this.listeners.has(type)) this.listeners.set(type, new Set());
		this.listeners.get(type)!.add(fn);
	}
	removeEventListener(type: string, fn: () => void) {
		this.listeners.get(type)?.delete(fn);
	}
	play() {
		this.rates.push(this.playbackRate);
		return Promise.resolve();
	}
	pause() {}
	fire(type: string) {
		for (const fn of [...(this.listeners.get(type) ?? [])]) fn();
	}
}

const tick = () => new Promise((r) => setTimeout(r, 0));

afterEach(() => vi.unstubAllGlobals());

describe('playback rate', () => {
	it('a clip plays at the given rate with its pitch kept, and the next play is back at 1', async () => {
		const el = new FakeAudio();
		const p = createPlayer(() => el as unknown as HTMLAudioElement);
		const slow = p.play([clip('a')], 0.75);
		await tick();
		expect(el.rates).toEqual([0.75]);
		expect(el.preservesPitch).toBe(true);
		el.fire('ended');
		await slow;
		const normal = p.play([clip('a')]);
		await tick();
		expect(el.rates).toEqual([0.75, 1]);
		el.fire('ended');
		await normal;
	});

	it('the page voice speaks at the given rate', () => {
		const spoken: { rate: number }[] = [];
		const synth = {
			getVoices: () => [{ lang: 'zh-CN' }] as SpeechSynthesisVoice[],
			speak: (u: unknown) => spoken.push(u as never),
			cancel: vi.fn()
		} as unknown as SpeechSynthesis;
		vi.stubGlobal(
			'SpeechSynthesisUtterance',
			class {
				text: string;
				voice: unknown = null;
				lang = '';
				rate = 1;
				constructor(t: string) {
					this.text = t;
				}
			}
		);
		const p = createPlayer(() => new FakeAudio() as unknown as HTMLAudioElement, synth, undefined, undefined, null);
		p.speak('公式', 'zh', undefined, 0.75);
		p.speak('公式', 'zh');
		expect(spoken.map((u) => u.rate)).toEqual([0.75, 1]);
	});

	it('the shell voice gets the rate', async () => {
		const native = { state: () => 'ok' as const, speak: vi.fn(() => Promise.resolve(true)), stop: vi.fn() };
		const p = createPlayer(
			() => new FakeAudio() as unknown as HTMLAudioElement,
			null,
			undefined,
			undefined,
			native
		);
		p.speak('公式', 'zh', undefined, 0.75);
		await tick();
		expect(native.speak).toHaveBeenCalledWith('公式', 'zh', 0.75);
	});

	it('activate passes the rate to the clip and to the voice fallback', async () => {
		const play = vi.fn().mockRejectedValue(new Error('x'));
		const speak = vi.fn((_t: string, _l: string, done?: () => void) => {
			done?.();
			return true;
		});
		const player = { play, speak, stop: vi.fn(), playing: false } as unknown as Player;
		await activate(player, { clips: [clip('a')], speakText: '公式', deviceVoice: true }, 'zh', 0.75);
		expect(play).toHaveBeenCalledWith([clip('a')], 0.75);
		expect(speak).toHaveBeenCalledWith('公式', 'zh', expect.any(Function), 0.75);
	});
});
