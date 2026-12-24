import { afterEach, describe, expect, it, vi } from 'vitest';
import type { AiSpeech } from '#lib/audio/aiVoice.svelte.ts';
import type { CardAudio } from '#lib/audio/cue.ts';
import { NaturalVoice, type NaturalSpeech, type SpeakRequest } from '#lib/audio/naturalVoice.svelte.ts';
import { ClipCache } from '#lib/context/caches.ts';
import type { Api } from '#lib/context/deps.ts';
import { audible, modelLoader, modelSources } from './modelSource';

// The server's natural voice as the model's wave in Say it (plan 2026-12-09-kokoro-speech-pack.md, task E1): after
// the AI voice, before the device voice spoken into a file (also in the Android app), and only while it may be asked.

afterEach(() => {
	vi.restoreAllMocks();
	vi.unstubAllGlobals();
});

const voiceAudio = (over: Partial<CardAudio> = {}): CardAudio => ({
	clips: [],
	speakText: '故乡',
	lang: 'zh',
	deviceVoice: true,
	...over
});

function naturalVoice(answer: string | null = 'blob:natural', may = true) {
	const speak = vi.fn(async (_req: SpeakRequest) => answer);
	const failed = vi.fn();
	const mayTry = vi.fn((_lang: string) => may);
	const natural: NaturalSpeech = { mayTry, speak, failed };
	return { natural, speak, failed, mayTry };
}

function aiVoice(fails: boolean) {
	const failed = vi.fn();
	const clip = vi.fn(async () => (fails ? Promise.reject(new Error('provider down')) : 'blob:ai'));
	const ai: AiSpeech = { usable: () => true, clip, failed, speed: 1 };
	return { ai, failed, clip };
}

const read = () => vi.fn(async (url: string) => new Blob([url]));

describe('modelSources with the natural voice', () => {
	it('after the AI voice and before the device voice', () => {
		expect(modelSources({ clip: false, ai: true, natural: true, deviceAudio: true })).toEqual([
			'ai',
			'natural',
			'device'
		]);
		expect(modelSources({ clip: false, ai: false, natural: true, deviceAudio: true })).toEqual([
			'natural',
			'device'
		]);
		expect(modelSources({ clip: false, ai: false, natural: true, deviceAudio: false })).toEqual(['natural']);
	});

	it('a clip is still the model alone', () => {
		expect(modelSources({ clip: true, ai: true, natural: true, deviceAudio: true })).toEqual(['clip']);
	});
});

describe('modelLoader with the natural voice', () => {
	it('no clip and no AI voice: the natural voice’s clip, asked with the word’s text and reading', async () => {
		const { natural, speak } = naturalVoice();
		const r = read();
		const synthesize = vi.fn(async () => new Blob(['wav']));
		const load = modelLoader({
			audio: voiceAudio({ reading: 'gù xiāng' }),
			clips: new ClipCache(),
			ai: null,
			natural,
			read: r,
			synthesize,
			canSynthesize: () => true,
			deviceReady: () => true
		});
		const got = await load?.();
		expect(got?.source).toBe('natural');
		expect(await got?.blob.text()).toBe('blob:natural');
		expect(speak).toHaveBeenCalledWith({ lang: 'zh', text: '故乡', reading: 'gù xiāng' });
		expect(r).toHaveBeenCalledWith('blob:natural');
		// On Android too, the server's voice comes before the phone's own.
		expect(synthesize).not.toHaveBeenCalled();
	});

	it('in a browser, where the device voice cannot be had as audio, the natural voice still gives a wave', async () => {
		const { natural } = naturalVoice();
		const load = modelLoader({
			audio: voiceAudio(),
			clips: new ClipCache(),
			ai: null,
			natural,
			read: read(),
			canSynthesize: () => false,
			deviceReady: () => true
		});
		expect(load).toBeDefined();
		expect((await load?.())?.source).toBe('natural');
	});

	it('the AI voice failing: the natural voice, and the AI voice’s notice does not promise the device voice', async () => {
		const { natural } = naturalVoice();
		const { ai, failed } = aiVoice(true);
		const load = modelLoader({
			audio: voiceAudio({ ai: true }),
			clips: new ClipCache(),
			ai,
			natural,
			read: read(),
			canSynthesize: () => false
		});
		expect((await load?.())?.source).toBe('natural');
		expect(failed).toHaveBeenCalledWith(expect.any(Error), false);
	});

	it('the AI voice answering: the natural voice is not asked', async () => {
		const { natural, speak } = naturalVoice();
		const { ai } = aiVoice(false);
		const load = modelLoader({
			audio: voiceAudio({ ai: true }),
			clips: new ClipCache(),
			ai,
			natural,
			read: read(),
			canSynthesize: () => false
		});
		expect((await load?.())?.source).toBe('ai');
		expect(speak).not.toHaveBeenCalled();
	});

	it('the natural voice failing (busy, refused, gone): the device voice spoken into a file in the Android app', async () => {
		const { natural } = naturalVoice(null);
		const synthesize = vi.fn(async () => new Blob(['wav']));
		const load = modelLoader({
			audio: voiceAudio(),
			clips: new ClipCache(),
			ai: null,
			natural,
			read: read(),
			synthesize,
			canSynthesize: () => true,
			deviceReady: () => true
		});
		expect((await load?.())?.source).toBe('device');
		expect(synthesize).toHaveBeenCalledWith('故乡', 'zh');
	});

	it('the natural voice failing in a browser: no model audio (the panel’s note)', async () => {
		const { natural } = naturalVoice(null);
		const load = modelLoader({
			audio: voiceAudio(),
			clips: new ClipCache(),
			ai: null,
			natural,
			read: read(),
			canSynthesize: () => false
		});
		expect(await load?.()).toBeNull();
	});

	it('offline, Device voice only, Spanish or not offered (it may not be asked): never asked, straight to the device voice', async () => {
		const { natural, speak, mayTry } = naturalVoice('blob:natural', false);
		const synthesize = vi.fn(async () => new Blob(['wav']));
		const load = modelLoader({
			audio: voiceAudio({ lang: 'es', speakText: 'hola' }),
			clips: new ClipCache(),
			ai: null,
			natural,
			read: read(),
			synthesize,
			canSynthesize: () => true,
			deviceReady: () => true
		});
		expect((await load?.())?.source).toBe('device');
		expect(mayTry).toHaveBeenCalledWith('es');
		expect(speak).not.toHaveBeenCalled();
		// In a browser that leaves nothing that could give audio: no loader at all.
		expect(
			modelLoader({ audio: voiceAudio(), clips: new ClipCache(), ai: null, natural, canSynthesize: () => false })
		).toBeUndefined();
	});

	it('nothing to say: the natural voice is not asked', () => {
		const { natural, speak } = naturalVoice();
		expect(
			modelLoader({
				audio: voiceAudio({ speakText: '' }),
				clips: new ClipCache(),
				ai: null,
				natural,
				canSynthesize: () => false
			})
		).toBeUndefined();
		expect(speak).not.toHaveBeenCalled();
	});
});

describe('the natural clip’s bytes, never a fetch of its blob: URL (the CSP’s connect-src refuses it)', () => {
	const CLIP = `/api/speech/clips/${'c'.repeat(64)}.wav`;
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

	it('the model wave reads the bytes the clip slot keeps; fetch is never called on the object URL', async () => {
		let n = 0;
		vi.spyOn(URL, 'createObjectURL').mockImplementation(() => `blob:http://127.0.0.1/clip-${++n}`);
		vi.spyOn(URL, 'revokeObjectURL').mockImplementation(() => undefined);
		// As the page's CSP: a blob: URL cannot be fetched.
		const fetchSpy = vi.fn(async (input: unknown) => {
			if (String(input).startsWith('blob:')) throw new TypeError('Refused to connect: connect-src');
			throw new Error(`unexpected fetch ${String(input)}`);
		});
		vi.stubGlobal('fetch', fetchSpy);
		const api = vi.fn(async (_path: string, options: { method?: string } = {}) =>
			(options.method ?? 'GET') === 'GET' ? STATUS : { clip: CLIP, seconds: 0.6 }
		);
		const bytes = new Blob(['RIFF natural'], { type: 'audio/wav' });
		const clips = new ClipCache();
		const natural = new NaturalVoice({
			settings: () => ({ naturalVoice: 'female' }),
			clips,
			online: () => true,
			api: api as unknown as Api,
			clip: async () => bytes
		});
		const load = modelLoader({ audio: voiceAudio(), clips, ai: null, natural, canSynthesize: () => false });
		const got = await load?.();
		expect(got?.source).toBe('natural');
		expect(got?.blob).toBe(bytes);
		expect(fetchSpy).not.toHaveBeenCalled();
		// The object URL stays for <audio> playback: the same clip Play the model plays.
		expect(await natural.speak({ lang: 'zh', text: '故乡' })).toBe('blob:http://127.0.0.1/clip-1');
	});

	it('a clip no longer in the slots falls through to the next source instead of fetching its URL', async () => {
		const fetchSpy = vi.fn(async () => {
			throw new TypeError('Refused to connect: connect-src');
		});
		vi.stubGlobal('fetch', fetchSpy);
		const { natural } = naturalVoice('blob:http://127.0.0.1/gone');
		const synthesize = vi.fn(async () => new Blob(['wav']));
		const load = modelLoader({
			audio: voiceAudio(),
			clips: new ClipCache(),
			ai: null,
			natural,
			synthesize,
			canSynthesize: () => true,
			deviceReady: () => true
		});
		expect((await load?.())?.source).toBe('device');
		expect(fetchSpy).not.toHaveBeenCalled();
	});
});

describe('audible', () => {
	const tone = (n: number, amp: number) => Float32Array.from({ length: n }, (_, k) => amp * Math.sin(k / 5));

	it('a sound is audible', () => {
		expect(audible(tone(1600, 0.3))).toBe(true);
	});

	it('silence, an empty clip and NaN are not (no flat model wave)', () => {
		expect(audible(new Float32Array(1600))).toBe(false);
		expect(audible(tone(1600, 1e-5))).toBe(false);
		expect(audible(new Float32Array(0))).toBe(false);
		expect(audible(new Float32Array(1600).fill(Number.NaN))).toBe(false);
	});

	it('a few non-finite samples (at most 1 %) are tolerated, more are not', () => {
		const few = tone(1000, 0.3);
		for (let k = 0; k < 10; k++) few[k * 100] = Number.NaN;
		expect(audible(few)).toBe(true);
		const many = tone(1000, 0.3);
		for (let k = 0; k < 11; k++) many[k * 90] = Number.POSITIVE_INFINITY;
		expect(audible(many)).toBe(false);
	});
});
