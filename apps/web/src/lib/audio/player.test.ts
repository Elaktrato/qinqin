import { describe, expect, it, vi } from 'vitest';
import { createPlayer, deviceVoiceFor, otherVariantVoice } from './player';
import type { AudioClip } from '../api/audio';

const clip = (n: string): AudioClip => ({
	url: `/c/${n}.opus`,
	packId: 'p',
	license: 'CC0',
	attribution: 'A',
	source: ''
});

// A fake audio element: records what it was asked to do; tests end clips by hand.
class FakeAudio {
	src = '';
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

describe('createPlayer', () => {
	it('plays a sequence in order, one clip after the other', async () => {
		const el = new FakeAudio();
		const p = createPlayer(() => el as unknown as HTMLAudioElement);
		const done = p.play([clip('a'), clip('b')]);
		await tick();
		expect(el.log).toEqual(['play /c/a.opus']);
		expect(p.playing).toBe(true);
		el.fire('ended');
		await tick();
		expect(el.log.at(-1)).toBe('play /c/b.opus');
		el.fire('ended');
		await done;
		expect(p.playing).toBe(false);
	});

	it('a second play stops the first: no overlap, the first never advances', async () => {
		const el = new FakeAudio();
		const p = createPlayer(() => el as unknown as HTMLAudioElement);
		const first = p.play([clip('a'), clip('b')]);
		await tick();
		const second = p.play([clip('c')]);
		await first; // superseded: resolves quietly
		await tick();
		expect(el.log.filter((l) => l.startsWith('play'))).toEqual(['play /c/a.opus', 'play /c/c.opus']);
		el.fire('ended'); // the clip that is actually playing ends
		await second;
		expect(el.log.filter((l) => l.startsWith('play'))).toEqual(['play /c/a.opus', 'play /c/c.opus']);
		expect(p.playing).toBe(false);
	});

	it('stop ends the sequence and cancels speech', async () => {
		const el = new FakeAudio();
		const cancel = vi.fn();
		const p = createPlayer(() => el as unknown as HTMLAudioElement, {
			cancel,
			getVoices: () => [],
			speak: vi.fn()
		} as unknown as SpeechSynthesis);
		const done = p.play([clip('a'), clip('b')]);
		await tick();
		p.stop();
		await done;
		el.fire('ended');
		await tick();
		expect(el.log.filter((l) => l.startsWith('play'))).toEqual(['play /c/a.opus']);
		expect(cancel).toHaveBeenCalled();
		expect(p.playing).toBe(false);
	});

	it('rejects when a clip fails, so the caller can fall back', async () => {
		const el = new FakeAudio();
		const p = createPlayer(() => el as unknown as HTMLAudioElement);
		const done = p.play([clip('a')]);
		await tick();
		el.fire('error');
		await expect(done).rejects.toThrow();
		expect(p.playing).toBe(false);
	});

	it('speak uses a matching device voice and reports false without one', () => {
		const spoken: { text: string; voice: unknown; lang: string }[] = [];
		const voices = [{ lang: 'en-US' }, { lang: 'zh-TW' }] as SpeechSynthesisVoice[];
		const synth = {
			getVoices: () => voices,
			speak: (u: unknown) => spoken.push(u as never),
			cancel: vi.fn()
		} as unknown as SpeechSynthesis;
		vi.stubGlobal(
			'SpeechSynthesisUtterance',
			class {
				text: string;
				voice: unknown = null;
				lang = '';
				constructor(t: string) {
					this.text = t;
				}
			}
		);
		const p = createPlayer(() => new FakeAudio() as unknown as HTMLAudioElement, synth);
		expect(p.speak('你好', 'zh')).toBe(true);
		expect(spoken).toHaveLength(1);
		expect(spoken[0].voice).toBe(voices[1]);
		expect(p.speak('こんにちは', 'ja')).toBe(false);
		const none = createPlayer(() => new FakeAudio() as unknown as HTMLAudioElement, null);
		expect(none.speak('你好', 'zh')).toBe(false);
		vi.unstubAllGlobals();
	});
});

describe('createPlayer with a source resolver', () => {
	it('plays the resolved source, and a play superseded while resolving never starts', async () => {
		const el = new FakeAudio();
		const gates: Record<string, () => void> = {};
		const resolveSrc = (url: string) => new Promise<string>((r) => (gates[url] = () => r(`blob:${url}`)));
		const p = createPlayer(() => el as unknown as HTMLAudioElement, null, resolveSrc);
		const first = p.play([clip('a')]);
		const second = p.play([clip('b')]);
		gates['/c/a.opus']();
		gates['/c/b.opus']();
		await tick();
		await first;
		expect(el.log.filter((l) => l.startsWith('play'))).toEqual(['play blob:/c/b.opus']);
		el.fire('ended');
		await second;
	});

	it('rejects when the source cannot be resolved', async () => {
		const p = createPlayer(
			() => new FakeAudio() as unknown as HTMLAudioElement,
			null,
			() => Promise.reject(new Error('401'))
		);
		await expect(p.play([clip('a')])).rejects.toThrow('401');
		expect(p.playing).toBe(false);
	});
});

describe('createPlayer with a ready source (iOS: play inside the tap)', () => {
	it('calls play() synchronously when the clip is already loaded', () => {
		const el = new FakeAudio();
		const p = createPlayer(
			() => el as unknown as HTMLAudioElement,
			null,
			() => Promise.reject(new Error('not needed')),
			(url) => `blob:${url}`
		);
		void p.play([clip('a')]);
		// No await in between: a user-activation-gated play() must happen in the same tick.
		expect(el.log).toEqual(['play blob:/c/a.opus']);
	});

	it('falls back to the async path when the clip is not loaded yet', async () => {
		const el = new FakeAudio();
		const p = createPlayer(
			() => el as unknown as HTMLAudioElement,
			null,
			(u) => Promise.resolve(`blob:${u}`),
			() => null
		);
		void p.play([clip('a')]);
		expect(el.log).toEqual([]);
		await tick();
		expect(el.log).toEqual(['play blob:/c/a.opus']);
	});
});

describe('speak end callback', () => {
	it('calls onEnd when the utterance ends or fails', () => {
		const utterances: { onend?: () => void; onerror?: () => void }[] = [];
		const synth = {
			getVoices: () => [{ lang: 'ja-JP' }],
			speak: (u: never) => utterances.push(u),
			cancel: vi.fn()
		} as unknown as SpeechSynthesisVoice[] & SpeechSynthesis;
		vi.stubGlobal(
			'SpeechSynthesisUtterance',
			class {
				voice: unknown = null;
				lang = '';
				constructor(public text: string) {}
			}
		);
		const p = createPlayer(() => new FakeAudio() as unknown as HTMLAudioElement, synth);
		const ended = vi.fn();
		expect(p.speak('風', 'ja', ended)).toBe(true);
		expect(p.playing).toBe(true);
		utterances[0].onend?.();
		expect(ended).toHaveBeenCalledTimes(1);
		expect(p.playing).toBe(false);
		vi.unstubAllGlobals();
	});
});

describe('deviceVoiceFor', () => {
	const v = (lang: string) => ({ lang }) as SpeechSynthesisVoice;
	it('takes a voice of the language, preferring zh-CN and ja-JP', () => {
		expect(deviceVoiceFor('zh', [v('en-US'), v('zh-TW')])?.lang).toBe('zh-TW');
		expect(deviceVoiceFor('zh', [v('zh-TW'), v('zh-CN')])?.lang).toBe('zh-CN');
		expect(deviceVoiceFor('zh', [v('zh_CN')])?.lang).toBe('zh_CN');
		expect(deviceVoiceFor('ja', [v('ja-JP')])?.lang).toBe('ja-JP');
	});
	it('prefers a voice of the region asked for, else falls back to the language (#568)', () => {
		expect(deviceVoiceFor('zh-TW', [v('zh-CN'), v('zh-TW')])?.lang).toBe('zh-TW');
		expect(deviceVoiceFor('zh-TW', [v('zh-CN'), v('zh-Hant-TW')])?.lang).toBe('zh-Hant-TW');
		expect(deviceVoiceFor('zh-TW', [v('zh_TW')])?.lang).toBe('zh_TW');
		expect(deviceVoiceFor('zh-TW', [v('zh-HK'), v('zh-CN')])?.lang).toBe('zh-CN');
		expect(deviceVoiceFor('zh-TW', [v('en-US')])).toBeNull();
	});
	it('prefers a European Portuguese voice, also when the device lists a Brazilian one first (#735)', () => {
		const brFirst = [v('en-US'), v('pt-BR'), v('pt_BR'), v('pt-PT'), v('es-ES')];
		expect(deviceVoiceFor('pt', brFirst)?.lang).toBe('pt-PT');
		expect(deviceVoiceFor('pt-PT', brFirst)?.lang).toBe('pt-PT');
		// Only Brazilian voices: one is used (silence would be worse), and the hint says so.
		expect(deviceVoiceFor('pt', [v('pt-BR'), v('en-GB')])?.lang).toBe('pt-BR');
		expect(deviceVoiceFor('pt', [v('pt')])?.lang).toBe('pt');
		// Malay (#210) prefers Malaysia's voice; an Indonesian voice is another language.
		expect(deviceVoiceFor('ms', [v('ms-SG'), v('ms-MY'), v('id-ID')])?.lang).toBe('ms-MY');
		expect(deviceVoiceFor('ms', [v('id-ID')])).toBeNull();
		// British English is taught: a voice of the United Kingdom first, else any English voice.
		expect(deviceVoiceFor('en', [v('en-US'), v('en-GB')])?.lang).toBe('en-GB');
		expect(deviceVoiceFor('en', [v('en-US'), v('en-AU')])?.lang).toBe('en-US');
		expect(deviceVoiceFor('it', [v('it-CH'), v('it-IT')])?.lang).toBe('it-IT');
		expect(deviceVoiceFor('fr', [v('fr-CA'), v('fr-FR')])?.lang).toBe('fr-FR');
		expect(deviceVoiceFor('fr', [v('fr-CA')])?.lang).toBe('fr-CA');
	});
	it('otherVariantVoice: the voice that would speak is of another variety than the one taught (#735)', () => {
		expect(otherVariantVoice('pt', [v('pt-BR'), v('en-GB')])).toBe(true);
		expect(otherVariantVoice('pt', [v('pt-BR'), v('pt-PT')])).toBe(false);
		expect(otherVariantVoice('pt', [v('en-GB')])).toBe(false);
		expect(otherVariantVoice('pt', [v('pt')])).toBe(false);
		expect(otherVariantVoice('zh', [v('zh-TW')])).toBe(false);
		expect(otherVariantVoice('de', [v('de-AT')])).toBe(false);
	});
	it('prefers a voice of Spain for Spanish, the variety taught (#207); a Latin American one is another variety', () => {
		const usFirst = [v('es-US'), v('es-MX'), v('es-ES')];
		expect(deviceVoiceFor('es', usFirst)?.lang).toBe('es-ES');
		expect(deviceVoiceFor('es-MX', usFirst)?.lang).toBe('es-MX');
		expect(deviceVoiceFor('es', [v('es-US')])?.lang).toBe('es-US');
		expect(otherVariantVoice('es', [v('es-US'), v('en-GB')])).toBe(true);
		expect(otherVariantVoice('es', usFirst)).toBe(false);
	});
	it('is null when no voice speaks the language', () => {
		expect(deviceVoiceFor('zh', [v('en-US'), v('ja-JP')])).toBeNull();
		expect(deviceVoiceFor('zh', [])).toBeNull();
		expect(deviceVoiceFor('es', [v('ja-JP')])).toBeNull();
	});
});

describe('the shell voice', () => {
	const fakeNative = (state: 'ok' | 'missing' | 'unknown', spoken = Promise.resolve(true)) => ({
		state: () => state,
		speak: vi.fn(() => spoken),
		stop: vi.fn()
	});

	it('speaks through the shell and ends when the speech ends', async () => {
		const native = fakeNative('ok');
		const p = createPlayer(
			() => new FakeAudio() as unknown as HTMLAudioElement,
			null,
			undefined,
			undefined,
			native
		);
		const onEnd = vi.fn();
		expect(p.speak('你好', 'zh', onEnd)).toBe(true);
		expect(p.playing).toBe(true);
		await tick();
		expect(native.speak).toHaveBeenCalledWith('你好', 'zh');
		expect(onEnd).toHaveBeenCalledOnce();
		expect(p.playing).toBe(false);
	});

	it('says no when the shell has no voice for the language', () => {
		const native = fakeNative('missing');
		const p = createPlayer(
			() => new FakeAudio() as unknown as HTMLAudioElement,
			null,
			undefined,
			undefined,
			native
		);
		expect(p.speak('こんにちは', 'ja')).toBe(false);
		expect(native.speak).not.toHaveBeenCalled();
	});

	it('stop stops the shell voice', () => {
		const native = fakeNative('ok', new Promise(() => undefined));
		const p = createPlayer(
			() => new FakeAudio() as unknown as HTMLAudioElement,
			null,
			undefined,
			undefined,
			native
		);
		p.speak('你好', 'zh');
		p.stop();
		expect(native.stop).toHaveBeenCalled();
	});
});

describe('hasDeviceVoice', () => {
	it('asks the shell when there is one, else the browser voices', async () => {
		const { hasDeviceVoice } = await import('./player');
		const v = (lang: string) => ({ lang }) as SpeechSynthesisVoice;
		expect(hasDeviceVoice('zh', [v('zh-CN')], null)).toBe(true);
		expect(hasDeviceVoice('ja', [v('zh-CN')], null)).toBe(false);
		expect(hasDeviceVoice('zh', [v('zh-CN')], { state: () => 'unknown', speak: async () => true, stop() {} })).toBe(
			false
		);
		expect(hasDeviceVoice('zh', [], { state: () => 'ok', speak: async () => true, stop() {} })).toBe(true);
	});
});
