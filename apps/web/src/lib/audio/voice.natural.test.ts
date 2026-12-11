import { afterEach, describe, expect, it, vi } from 'vitest';
import type { SpeakRequest } from './naturalVoice.svelte';
import type { Player } from './player';
import { naturalVoiceSource, withFallback, type NaturalReader, type SpeakEnd, type VoiceSource } from './voice';

// The server's natural voice as a read-aloud source (docs/contracts/audio/ai-voice.json `order`, task E3): its clips
// on the shared player, a sentence it cannot give handed to the device voice, at most 4 s of waiting.

const tick = () => new Promise((r) => setTimeout(r, 0));

function fakeNatural(over: { usable?: boolean; speak?: (req: SpeakRequest) => Promise<string | null> } = {}) {
	const speak = vi.fn(over.speak ?? (async (req: SpeakRequest) => `blob:${req.text ?? ''}`));
	const failed = vi.fn();
	const usable = vi.fn((_lang: string) => over.usable ?? true);
	const natural: NaturalReader = { usable, mayTry: usable, speak, failed };
	return { natural, speak, failed, usable };
}

function fakePlayer(result: Promise<boolean> | (() => Promise<boolean>) = Promise.resolve(true)) {
	const play = vi.fn((_clips: unknown, _rate?: number) => (typeof result === 'function' ? result() : result));
	const stop = vi.fn();
	const player = { playing: false, play, speak: vi.fn(() => true), stop } as unknown as Player;
	return { player, play, stop };
}

function fakeDevice(end: SpeakEnd = 'ended') {
	const speak = vi.fn(async (_text: string, _lang: string, _rate: number) => end);
	const device: VoiceSource = {
		id: 'device',
		canOpenSettings: true,
		openSettings: async () => undefined,
		check: async () => 'ok',
		speak,
		stop: vi.fn()
	};
	return { device, speak };
}

afterEach(() => {
	vi.useRealTimers();
	vi.restoreAllMocks();
});

describe('naturalVoiceSource', () => {
	it('checks the language, plays the sentence’s clip at the read-aloud speed and says it ended', async () => {
		const n = fakeNatural();
		const p = fakePlayer();
		const v = naturalVoiceSource(n.natural, p.player);
		expect(v.id).toBe('natural');
		expect(await v.check('zh')).toBe('ok');
		expect(await v.speak('你好。', 'zh', 0.9)).toBe('ended');
		expect(n.speak).toHaveBeenCalledWith({ lang: 'zh', text: '你好。' });
		expect(p.play).toHaveBeenCalledWith([expect.objectContaining({ url: 'blob:你好。', source: 'natural' })], 0.9);
	});

	it('not offered for the language (or Device voice only, offline, cooling down): missing, and a sentence fails at once', async () => {
		const n = fakeNatural({ usable: false });
		const p = fakePlayer();
		const v = naturalVoiceSource(n.natural, p.player);
		expect(await v.check('es')).toBe('missing');
		expect(await v.speak('Hola.', 'es', 1)).toBe('failed');
		expect(n.speak).not.toHaveBeenCalled();
	});

	it('no clip (a refusal, busy): failed, so the device voice reads the sentence', async () => {
		const n = fakeNatural({ speak: async () => null });
		const d = fakeDevice();
		const v = withFallback(naturalVoiceSource(n.natural, fakePlayer().player), d.device);
		expect(await v.speak('你好。', 'zh', 1)).toBe('ended');
		expect(d.speak).toHaveBeenCalledWith('你好。', 'zh', 1);
	});

	it('no clip within 4 s: failed, and the device voice reads it', async () => {
		vi.useFakeTimers();
		const n = fakeNatural({ speak: () => new Promise(() => undefined) });
		const d = fakeDevice();
		const v = withFallback(naturalVoiceSource(n.natural, fakePlayer().player), d.device);
		const end = v.speak('你好。', 'zh', 1);
		await vi.advanceTimersByTimeAsync(3_999);
		expect(d.speak).not.toHaveBeenCalled();
		await vi.advanceTimersByTimeAsync(1);
		expect(await end).toBe('ended');
		expect(d.speak).toHaveBeenCalledOnce();
	});

	it('a clip that will not play cools the voice down and fails', async () => {
		const n = fakeNatural();
		const v = naturalVoiceSource(n.natural, fakePlayer(() => Promise.reject(new Error('decode'))).player);
		expect(await v.speak('你好。', 'zh', 1)).toBe('failed');
		expect(n.failed).toHaveBeenCalledOnce();
	});

	it('another sound on the player interrupts it, and stop stops the player', async () => {
		const p = fakePlayer(Promise.resolve(false));
		const v = naturalVoiceSource(fakeNatural().natural, p.player);
		expect(await v.speak('你好。', 'zh', 1)).toBe('interrupted');
		let answer: (url: string | null) => void = () => undefined;
		const q = fakePlayer();
		const w = naturalVoiceSource(fakeNatural({ speak: () => new Promise((r) => (answer = r)) }).natural, q.player);
		const end = w.speak('你好。', 'zh', 1);
		await tick();
		w.stop();
		expect(q.stop).toHaveBeenCalledOnce();
		answer('blob:x');
		expect(await end).toBe('interrupted');
		expect(q.play).not.toHaveBeenCalled();
	});

	it('prepare asks for the next sentence behind the current one, one request at a time', async () => {
		const order: string[] = [];
		let release: () => void = () => undefined;
		const n = fakeNatural({
			speak: async (req) => {
				order.push(`start ${req.text ?? ''}`);
				if (req.text === '一。') await new Promise<void>((r) => (release = r));
				order.push(`end ${req.text ?? ''}`);
				return `blob:${req.text ?? ''}`;
			}
		});
		const v = naturalVoiceSource(n.natural, fakePlayer().player);
		const first = v.speak('一。', 'zh', 1);
		v.prepare?.('二。', 'zh');
		await tick();
		expect(order).toEqual(['start 一。']);
		release();
		expect(await first).toBe('ended');
		await tick();
		expect(order).toEqual(['start 一。', 'end 一。', 'start 二。', 'end 二。']);
	});
});
