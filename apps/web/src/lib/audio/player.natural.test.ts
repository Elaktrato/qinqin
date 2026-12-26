import { afterEach, describe, expect, it, vi } from 'vitest';
import { ClipCache } from '../context/caches';
import type { Api } from '../context/deps';
import { modelLoader } from '../speaking/modelSource';
import { activate } from './button';
import type { CardAudio } from './cue';
import { NaturalVoice, type NaturalSpeech, type SpeakRequest } from './naturalVoice.svelte';
import { createPlayer } from './player';

// The player's natural-voice step (docs/contracts/speech/, plan 2026-12-09-kokoro-speech-pack.md task E2): after the
// AI voice, before the device voice; and Play the model plays the very clip Say it drew as the model's wave (one POST).

class FakeAudio {
	src = '';
	playbackRate = 1;
	defaultPlaybackRate = 1;
	preservesPitch = false;
	log: string[] = [];
	private listeners = new Map<string, Set<() => void>>();
	addEventListener(type: string, fn: () => void) {
		if (!this.listeners.has(type)) this.listeners.set(type, new Set());
		this.listeners.get(type)?.add(fn);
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
	plays() {
		return this.log.filter((l) => l.startsWith('play'));
	}
}

const tick = () => new Promise((r) => setTimeout(r, 0));
const audio = (el: FakeAudio) => () => el as unknown as HTMLAudioElement;
const shell = () => ({ state: () => 'ok' as const, speak: vi.fn(() => Promise.resolve(true)), stop: vi.fn() });
const fakeAi = (clip: () => Promise<string>) => ({
	usable: vi.fn(() => true),
	clip: vi.fn(clip),
	failed: vi.fn(),
	speed: 1
});

function fakeNatural(answer: () => Promise<string | null> = async () => 'blob:natural-1', may = true) {
	const speak = vi.fn((_req: SpeakRequest) => answer());
	const failed = vi.fn();
	const mayTry = vi.fn((_lang: string) => may);
	const natural: NaturalSpeech = { mayTry, speak, failed };
	return { natural, speak, failed, mayTry };
}

afterEach(() => {
	vi.useRealTimers();
	vi.restoreAllMocks();
});

describe('createPlayer: the natural voice', () => {
	it('no AI voice: plays the natural voice’s clip at the play’s rate, with the reading in the request', async () => {
		const el = new FakeAudio();
		const native = shell();
		const n = fakeNatural();
		const p = createPlayer(audio(el), null, undefined, undefined, native, null, n.natural);
		const onEnd = vi.fn();
		expect(p.speak('银行', 'zh', onEnd, 0.75, { reading: 'yín háng' })).toBe(true);
		await tick();
		expect(n.speak).toHaveBeenCalledWith({ lang: 'zh', text: '银行', reading: 'yín háng' });
		expect(el.plays()).toEqual(['play blob:natural-1']);
		expect(el.playbackRate).toBe(0.75);
		el.fire('ended');
		await tick();
		expect(onEnd).toHaveBeenCalledOnce();
		expect(native.speak).not.toHaveBeenCalled();
	});

	it('the AI voice first; when it fails the natural voice speaks, and the AI notice does not promise the device voice', async () => {
		const el = new FakeAudio();
		const native = shell();
		const ai = fakeAi(() => Promise.reject(new Error('provider down')));
		const n = fakeNatural();
		const p = createPlayer(audio(el), null, undefined, undefined, native, ai, n.natural);
		p.speak('你好', 'zh', vi.fn(), 1, { ai: true, device: true });
		await tick();
		await tick();
		expect(ai.failed).toHaveBeenCalledWith(expect.any(Error), false);
		expect(n.speak).toHaveBeenCalledOnce();
		expect(el.plays()).toEqual(['play blob:natural-1']);
		expect(native.speak).not.toHaveBeenCalled();
	});

	it('the AI voice answering: the natural voice is not asked', async () => {
		const el = new FakeAudio();
		const ai = fakeAi(() => Promise.resolve('blob:ai-1'));
		const n = fakeNatural();
		const p = createPlayer(audio(el), null, undefined, undefined, shell(), ai, n.natural);
		p.speak('你好', 'zh', vi.fn(), 1, { ai: true, device: true });
		await tick();
		expect(el.plays()).toEqual(['play blob:ai-1']);
		expect(n.speak).not.toHaveBeenCalled();
	});

	it('no clip from the natural voice (not offered, refused, offline): the device voice', async () => {
		const native = shell();
		const n = fakeNatural(async () => null);
		const p = createPlayer(audio(new FakeAudio()), null, undefined, undefined, native, null, n.natural);
		const onEnd = vi.fn();
		p.speak('你好', 'zh', onEnd);
		await tick();
		expect(native.speak).toHaveBeenCalledWith('你好', 'zh');
		await tick();
		expect(onEnd).toHaveBeenCalledOnce();
	});

	it('a clip that will not play cools the natural voice down and the device voice speaks', async () => {
		const el = new FakeAudio();
		el.play = () => Promise.reject(new Error('NotSupportedError'));
		const native = shell();
		const n = fakeNatural();
		const p = createPlayer(audio(el), null, undefined, undefined, native, null, n.natural);
		p.speak('你好', 'zh', vi.fn());
		await tick();
		await tick();
		expect(n.failed).toHaveBeenCalledOnce();
		expect(native.speak).toHaveBeenCalledWith('你好', 'zh');
	});

	it('with the device fallback off, a failing natural voice stays silent and still ends', async () => {
		const native = shell();
		const n = fakeNatural(async () => null);
		const p = createPlayer(audio(new FakeAudio()), null, undefined, undefined, native, null, n.natural);
		const onEnd = vi.fn();
		expect(p.speak('你好', 'zh', onEnd, 1, { device: false })).toBe(true);
		await tick();
		expect(native.speak).not.toHaveBeenCalled();
		expect(onEnd).toHaveBeenCalledOnce();
	});

	it('may not be asked (Device voice only, offline, not offered, cooling down) or switched off for the speak: the device voice, as before', async () => {
		const native = shell();
		const n = fakeNatural(undefined, false);
		const p = createPlayer(audio(new FakeAudio()), null, undefined, undefined, native, null, n.natural);
		p.speak('你好', 'zh', vi.fn());
		expect(n.mayTry).toHaveBeenCalledWith('zh');
		expect(native.speak).toHaveBeenCalledTimes(1);
		const m = fakeNatural();
		const q = createPlayer(audio(new FakeAudio()), null, undefined, undefined, native, null, m.natural);
		q.speak('你好', 'zh', vi.fn(), 1, { natural: false });
		expect(m.speak).not.toHaveBeenCalled();
		expect(native.speak).toHaveBeenCalledTimes(2);
		// Nothing to say: never asked.
		q.speak('  ', 'zh', vi.fn());
		expect(m.speak).not.toHaveBeenCalled();
		expect(n.speak).not.toHaveBeenCalled();
	});

	it('stopped while the clip is on its way: the late clip neither plays nor falls back, and onEnd runs once', async () => {
		let answer: (url: string | null) => void = () => undefined;
		const el = new FakeAudio();
		const native = shell();
		const n = fakeNatural(() => new Promise((r) => (answer = r)));
		const p = createPlayer(audio(el), null, undefined, undefined, native, null, n.natural);
		const onEnd = vi.fn();
		p.speak('你好', 'zh', onEnd);
		p.stop();
		answer('blob:natural-1');
		await tick();
		expect(el.plays()).toEqual([]);
		expect(native.speak).not.toHaveBeenCalled();
		expect(onEnd).toHaveBeenCalledOnce();
	});

	it('no clip within 4 s: the device voice speaks instead, and the late clip is not played over it', async () => {
		vi.useFakeTimers();
		let answer: (url: string | null) => void = () => undefined;
		const el = new FakeAudio();
		const native = shell();
		const n = fakeNatural(() => new Promise((r) => (answer = r)));
		const p = createPlayer(audio(el), null, undefined, undefined, native, null, n.natural);
		const onEnd = vi.fn();
		p.speak('你好', 'zh', onEnd);
		await vi.advanceTimersByTimeAsync(3_999);
		expect(native.speak).not.toHaveBeenCalled();
		expect(p.playing).toBe(true);
		await vi.advanceTimersByTimeAsync(1);
		expect(native.speak).toHaveBeenCalledWith('你好', 'zh');
		// A slow answer is no failure: no cool-down, and its clip stays in the session's slots for the next play.
		expect(n.failed).not.toHaveBeenCalled();
		answer('blob:natural-1');
		await vi.advanceTimersByTimeAsync(0);
		expect(el.plays()).toEqual([]);
		expect(onEnd).toHaveBeenCalledOnce();
	});

	it('pressed twice: the second play replaces the first, never two sounds at once', async () => {
		const el = new FakeAudio();
		let n = 0;
		const voice = fakeNatural(async () => `blob:natural-${++n}`);
		const p = createPlayer(audio(el), null, undefined, undefined, shell(), null, voice.natural);
		const first = vi.fn();
		p.speak('你好', 'zh', first);
		p.speak('你好', 'zh', vi.fn());
		await tick();
		expect(el.plays()).toEqual(['play blob:natural-2']);
		expect(first).toHaveBeenCalledOnce();
	});
});

const KEY = 'b'.repeat(64);
const CLIP = `/api/speech/clips/${KEY}.wav`;
const STATUS = {
	enabled: true,
	languages: [
		{
			lang: 'zh',
			voices: ['female', 'male'],
			pack: { id: 'kokoro-zh', version: '1', licence: 'Apache-2.0', attribution: 'Kokoro' },
			packs: {
				female: { id: 'kokoro-zh', version: '1', licence: 'Apache-2.0', attribution: 'Kokoro' },
				male: { id: 'kokoro-zh', version: '1', licence: 'Apache-2.0', attribution: 'Kokoro' }
			}
		}
	],
	maxTextRunes: 200
};

describe('Play the model plays the clip Say it drew (E2)', () => {
	it('one POST serves the wave and the play: the same object URL, so the same bytes', async () => {
		let n = 0;
		vi.spyOn(URL, 'createObjectURL').mockImplementation(() => `blob:clip-${++n}`);
		vi.spyOn(URL, 'revokeObjectURL').mockImplementation(() => undefined);
		const api = vi.fn(async (path: string, options: { method?: string; body?: unknown } = {}) => {
			expect(path).toBe('/api/speech');
			return (options.method ?? 'GET') === 'GET' ? STATUS : { clip: CLIP, seconds: 0.6 };
		});
		const clips = new ClipCache();
		const fetchClip = vi.fn(async () => new Blob(['RIFF natural']));
		const natural = new NaturalVoice({
			settings: () => ({ naturalVoice: 'male' }),
			clips,
			online: () => true,
			api: api as unknown as Api,
			clip: fetchClip
		});
		const card: CardAudio = { clips: [], speakText: '银行', lang: 'zh', deviceVoice: true, reading: 'yín háng' };
		const read = vi.fn(async (url: string) => new Blob([url]));

		// The wave first (a take was recorded) ...
		const load = modelLoader({ audio: card, clips, ai: null, natural, read, canSynthesize: () => false });
		const model = await load?.();
		expect(model?.source).toBe('natural');
		const drawn = read.mock.calls[0]?.[0];
		expect(drawn).toBe('blob:clip-1');

		// ... then Play the model, as Say it and the cards press it.
		const el = new FakeAudio();
		const native = shell();
		const player = createPlayer(audio(el), null, undefined, undefined, native, null, natural);
		void activate(player, card, 'zh');
		await tick();
		await tick();
		expect(el.plays()).toEqual([`play ${drawn}`]);
		const posts = api.mock.calls.filter(([, o]) => o?.method === 'POST');
		expect(posts).toHaveLength(1);
		expect(posts[0]?.[1]?.body).toEqual({ lang: 'zh', text: '银行', reading: 'yín háng', voice: 'male' });
		expect(fetchClip).toHaveBeenCalledTimes(1);
		expect(native.speak).not.toHaveBeenCalled();
	});

	it('the other way round: a play first, then the wave from the same clip', async () => {
		let n = 0;
		vi.spyOn(URL, 'createObjectURL').mockImplementation(() => `blob:clip-${++n}`);
		vi.spyOn(URL, 'revokeObjectURL').mockImplementation(() => undefined);
		const api = vi.fn(async (_path: string, options: { method?: string } = {}) =>
			(options.method ?? 'GET') === 'GET' ? STATUS : { clip: CLIP, seconds: 0.6 }
		);
		const clips = new ClipCache();
		const natural = new NaturalVoice({
			settings: () => ({}),
			clips,
			online: () => true,
			api: api as unknown as Api,
			clip: async () => new Blob(['RIFF'])
		});
		const card: CardAudio = { clips: [], speakText: '学校', lang: 'zh', deviceVoice: true, reading: 'xué xiào' };
		const el = new FakeAudio();
		const player = createPlayer(audio(el), null, undefined, undefined, shell(), null, natural);
		void activate(player, card, 'zh');
		await tick();
		await tick();
		const read = vi.fn(async (url: string) => new Blob([url]));
		const model = await modelLoader({
			audio: card,
			clips,
			ai: null,
			natural,
			read,
			canSynthesize: () => false
		})?.();
		expect(model?.source).toBe('natural');
		expect(el.plays()).toEqual([`play ${read.mock.calls[0]?.[0]}`]);
		expect(api.mock.calls.filter(([, o]) => o?.method === 'POST')).toHaveLength(1);
	});

	it('offline, a clip already played this session plays again; another word gets the device voice', async () => {
		let n = 0;
		let online = true;
		vi.spyOn(URL, 'createObjectURL').mockImplementation(() => `blob:clip-${++n}`);
		vi.spyOn(URL, 'revokeObjectURL').mockImplementation(() => undefined);
		const api = vi.fn(async (_path: string, options: { method?: string } = {}) =>
			(options.method ?? 'GET') === 'GET' ? STATUS : { clip: CLIP, seconds: 0.6 }
		);
		const natural = new NaturalVoice({
			settings: () => ({}),
			clips: new ClipCache(),
			online: () => online,
			api: api as unknown as Api,
			clip: async () => new Blob(['RIFF'])
		});
		const el = new FakeAudio();
		const native = shell();
		const player = createPlayer(audio(el), null, undefined, undefined, native, null, natural);
		player.speak('学校', 'zh', vi.fn(), 1, { reading: 'xué xiào' });
		await tick();
		await tick();
		el.fire('ended');
		online = false;
		player.speak('学校', 'zh', vi.fn(), 1, { reading: 'xué xiào' });
		await tick();
		expect(el.plays()).toEqual(['play blob:clip-1', 'play blob:clip-1']);
		expect(api.mock.calls.filter(([, o]) => o?.method === 'POST')).toHaveLength(1);
		player.speak('老师', 'zh', vi.fn(), 1, { reading: 'lǎo shī' });
		expect(native.speak).toHaveBeenCalledWith('老师', 'zh');
	});
});
