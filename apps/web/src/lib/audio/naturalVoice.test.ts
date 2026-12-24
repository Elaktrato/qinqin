import { afterEach, describe, expect, it, vi } from 'vitest';
import aiVoiceFx from '../../../../../docs/contracts/audio/ai-voice.json';
import { ApiError } from '../api/client';
import { ClipCache } from '../context/caches';
import type { Api } from '../context/deps';
import { NATURAL_VOICE_COOLDOWN_MS, NaturalVoice } from './naturalVoice.svelte';

// The session's natural voice (docs/contracts/speech/): the status read once per session, the learner's choice,
// what a request sends (the text in the body only), the cool-down after a failure, offline without a request, and
// one more POST when the server evicted the clip.

const KEY = 'a'.repeat(64);
const CLIP = `/api/speech/clips/${KEY}.wav`;
const STATUS = {
	enabled: true,
	languages: [
		{
			lang: 'zh',
			voices: ['female', 'male'],
			pack: { id: 'kokoro-zh', version: '1.1-zh-6cc0f0d2', licence: 'Apache-2.0', attribution: 'Kokoro' },
			packs: {
				female: { id: 'kokoro-zh', version: '1.1-zh-6cc0f0d2', licence: 'Apache-2.0', attribution: 'Kokoro' },
				male: { id: 'kokoro-zh', version: '1.1-zh-6cc0f0d2', licence: 'Apache-2.0', attribution: 'Kokoro' }
			}
		}
	],
	maxTextRunes: 200
};
const OFF = { enabled: false, languages: [], maxTextRunes: 200 };

const refusal = (status: number, code: string, retry?: number) =>
	new ApiError(status, JSON.stringify({ error: code, message: 'x' }), retry);

interface Options {
	settings?: Record<string, unknown>;
	online?: boolean;
	/** The GET answers in order (the last repeats); an Error is thrown. */
	status?: unknown[];
	post?: (body: unknown) => unknown;
	clip?: (path: string) => Promise<Blob>;
}

function setup(opts: Options = {}) {
	let now = 1_000;
	let online = opts.online ?? true;
	let n = 0;
	let gets = 0;
	vi.spyOn(URL, 'createObjectURL').mockImplementation(() => `blob:clip-${++n}`);
	vi.spyOn(URL, 'revokeObjectURL').mockImplementation(() => undefined);
	const answers = opts.status ?? [STATUS];
	const api = vi.fn(async (path: string, options: { method?: string; body?: unknown } = {}) => {
		if (path !== '/api/speech') throw refusal(404, 'not_found');
		if ((options.method ?? 'GET') === 'GET') {
			const s = answers[Math.min(gets++, answers.length - 1)];
			if (s instanceof Error) throw s;
			return s;
		}
		return (opts.post ?? (() => ({ clip: CLIP, seconds: 0.5 })))(options.body);
	});
	const clip = vi.fn(opts.clip ?? (async () => new Blob(['RIFF'])));
	const voice = new NaturalVoice({
		settings: () => opts.settings ?? {},
		clips: new ClipCache(),
		online: () => online,
		now: () => now,
		api: api as unknown as Api,
		clip
	});
	return {
		voice,
		api,
		clip,
		gets: () => api.mock.calls.filter(([, o]) => (o?.method ?? 'GET') === 'GET').length,
		posts: () => api.mock.calls.filter(([, o]) => o?.method === 'POST').map(([, o]) => o?.body),
		advance: (ms: number) => void (now += ms),
		setOnline: (v: boolean) => void (online = v)
	};
}

afterEach(() => {
	vi.restoreAllMocks();
});

describe('NaturalVoice: the status', () => {
	it('credits the pack of the voice that speaks: its own, else the language first pack', async () => {
		const kerstin = { id: 'piper-de-kerstin', version: '1', licence: 'CC0-1.0 AND CC-BY-4.0', attribution: 'K' };
		const thorsten = { id: 'piper-de-thorsten', version: '1', licence: 'CC0-1.0', attribution: 'T' };
		const de = {
			lang: 'de',
			voices: ['female', 'male'],
			pack: kerstin,
			packs: { female: kerstin, male: thorsten }
		};
		const en = { lang: 'en', voices: ['female'], pack: kerstin, packs: { female: kerstin } };
		const s = setup({ status: [{ enabled: true, languages: [de, en], maxTextRunes: 200 }] });
		await s.voice.getSpeechStatus();
		expect(s.voice.pack('de', 'male')?.id).toBe('piper-de-thorsten');
		expect(s.voice.pack('de', 'female')?.id).toBe('piper-de-kerstin');
		expect(s.voice.pack('en', 'male')?.id).toBe('piper-de-kerstin');
		expect(s.voice.pack('de')?.id).toBe('piper-de-kerstin');
	});

	it('is read once per session, also when asked twice at once, and offers only the listed languages', async () => {
		const s = setup();
		await Promise.all([s.voice.getSpeechStatus(), s.voice.getSpeechStatus()]);
		await s.voice.getSpeechStatus();
		expect(s.gets()).toBe(1);
		expect(s.voice.available('zh')).toBe(true);
		expect(s.voice.available('zh-TW')).toBe(true);
		expect(s.voice.available('ja')).toBe(false);
		expect(s.voice.available('es')).toBe(false);
		expect(s.voice.pack('zh')?.licence).toBe('Apache-2.0');
	});

	it('an older server without the route offers nothing', async () => {
		const s = setup({ status: [refusal(404, 'not_found')] });
		expect(await s.voice.getSpeechStatus()).toEqual(OFF);
		expect(s.voice.available('zh')).toBe(false);
	});

	it('offline the status stays unknown and is asked for again later', async () => {
		const s = setup({ status: [new TypeError('Failed to fetch'), STATUS] });
		expect(await s.voice.getSpeechStatus()).toBeNull();
		expect(s.voice.available('zh')).toBe(false);
		expect(await s.voice.getSpeechStatus()).toEqual(STATUS);
		expect(s.gets()).toBe(2);
	});

	it('a reconnect sends nothing; the next need reads the status again, until the watch ends', async () => {
		const s = setup({ status: [STATUS, OFF, STATUS] });
		await s.voice.getSpeechStatus();
		const target = new EventTarget();
		const stop = s.voice.watch(target);
		target.dispatchEvent(new Event('online'));
		await Promise.resolve();
		expect(s.gets()).toBe(1); // the event itself: no request
		expect(s.voice.available('zh')).toBe(true);
		expect(await s.voice.getSpeechStatus()).toEqual(OFF); // the next need reads again
		expect(s.voice.available('zh')).toBe(false);
		expect(await s.voice.getSpeechStatus()).toEqual(OFF); // once only
		expect(s.gets()).toBe(2);
		stop();
		target.dispatchEvent(new Event('online'));
		expect(await s.voice.getSpeechStatus()).toEqual(OFF);
		expect(s.gets()).toBe(2);
	});
});

describe('NaturalVoice: speak', () => {
	it("sends the text in the body only, with the learner's voice and the reading", async () => {
		const s = setup({ settings: { naturalVoice: 'male' } });
		expect(await s.voice.speak({ lang: 'zh', text: ' 学校\n', reading: 'xuéxiào' })).toBe('blob:clip-1');
		expect(s.posts()).toEqual([{ lang: 'zh', text: '学校', reading: 'xuéxiào', voice: 'male' }]);
		expect(s.api.mock.calls.every(([path]) => path === '/api/speech')).toBe(true);
		expect(s.clip).toHaveBeenCalledWith(CLIP);
	});

	it('an entry goes alone, without text; a voice of its own overrides the choice', async () => {
		const s = setup();
		await s.voice.speak({ lang: 'zh', entryId: 7 });
		await s.voice.speak({ lang: 'zh', text: '你好', voice: 'male' });
		expect(s.posts()).toEqual([
			{ lang: 'zh', entryId: 7, voice: 'female' },
			{ lang: 'zh', text: '你好', voice: 'male' }
		]);
	});

	it('the same request is fetched once in a session', async () => {
		const s = setup();
		const first = await s.voice.speak({ lang: 'zh', text: '学校' });
		expect(await s.voice.speak({ lang: 'zh', text: '学校' })).toBe(first);
		expect(s.posts()).toHaveLength(1);
		expect(s.clip).toHaveBeenCalledTimes(1);
	});

	it('Device voice only: null without a request', async () => {
		const s = setup({ settings: { naturalVoice: 'off' } });
		expect(s.voice.choice).toBe('off');
		expect(await s.voice.speak({ lang: 'zh', text: '学校' })).toBeNull();
		expect(s.voice.usable('zh')).toBe(false);
		expect(s.api).not.toHaveBeenCalled();
	});

	it('refuses what cannot be valid without asking the server', async () => {
		const s = setup();
		await s.voice.getSpeechStatus();
		for (const req of [
			{ lang: 'zh', text: ' \n ' },
			{ lang: 'zh' },
			{ lang: 'zh', text: '学校', entryId: 1 },
			{ lang: 'zh', entryId: 0 },
			{ lang: 'zh', entryId: 1.5 },
			{ lang: 'zh', text: '你'.repeat(201) },
			{ lang: 'es', text: 'hola' }
		]) {
			expect(await s.voice.speak(req), JSON.stringify(req)).toBeNull();
		}
		expect(s.posts()).toEqual([]);
		expect(await s.voice.speak({ lang: 'zh', text: '你'.repeat(200) })).not.toBeNull();
	});
});

describe('NaturalVoice: offline', () => {
	it('gives null without any request', async () => {
		const s = setup({ online: false });
		expect(await s.voice.speak({ lang: 'zh', text: '学校' })).toBeNull();
		expect(s.voice.usable('zh')).toBe(false);
		expect(s.api).not.toHaveBeenCalled();
	});

	it('a clip already fetched this session still plays; another text is null without a request', async () => {
		const s = setup();
		const url = await s.voice.speak({ lang: 'zh', text: '学校' });
		s.setOnline(false);
		expect(await s.voice.speak({ lang: 'zh', text: '学校' })).toBe(url);
		expect(await s.voice.speak({ lang: 'zh', text: '老师' })).toBeNull();
		expect(s.posts()).toHaveLength(1);
	});
});

describe('NaturalVoice: the cool-down', () => {
	it("lasts a minute after a failure, the contract's cooldownMs", async () => {
		expect(NATURAL_VOICE_COOLDOWN_MS).toBe(aiVoiceFx.limits.cooldownMs);
		const s = setup({
			post: () => {
				throw refusal(502, 'speech_failed');
			}
		});
		expect(await s.voice.speak({ lang: 'zh', text: '学校' })).toBeNull();
		expect(s.voice.cooling).toBe(true);
		expect(s.voice.usable('zh')).toBe(false);
		expect(await s.voice.speak({ lang: 'zh', text: '老师' })).toBeNull();
		expect(s.posts()).toHaveLength(1);
		s.advance(NATURAL_VOICE_COOLDOWN_MS - 1);
		expect(s.voice.cooling).toBe(true);
		s.advance(1);
		expect(s.voice.usable('zh')).toBe(true);
	});

	it('a busy server (503) cools it down for its Retry-After, then it asks again', async () => {
		let busy = true;
		const s = setup({
			post: () => {
				if (busy) throw refusal(503, 'speech_busy', 5);
				return { clip: CLIP, seconds: 0.5 };
			}
		});
		expect(await s.voice.speak({ lang: 'zh', text: '学校' })).toBeNull();
		s.advance(4_999);
		expect(await s.voice.speak({ lang: 'zh', text: '学校' })).toBeNull();
		expect(s.posts()).toHaveLength(1);
		s.advance(1);
		busy = false;
		expect(await s.voice.speak({ lang: 'zh', text: '学校' })).toBe('blob:clip-1');
		expect(s.posts()).toHaveLength(2);
	});

	it('a rate limit (429) cools it down for its Retry-After', async () => {
		const s = setup({
			post: () => {
				throw refusal(429, 'rate_limited', 600);
			}
		});
		await s.voice.speak({ lang: 'zh', text: '学校' });
		s.advance(599_999);
		expect(s.voice.cooling).toBe(true);
		s.advance(1);
		expect(s.voice.cooling).toBe(false);
	});

	it('a network failure cools it down too', async () => {
		const s = setup({
			post: () => {
				throw new TypeError('Failed to fetch');
			}
		});
		expect(await s.voice.speak({ lang: 'zh', text: '学校' })).toBeNull();
		expect(s.voice.cooling).toBe(true);
	});

	it('a text it cannot read, or one too long, is null for that text only', async () => {
		const codes: [number, string][] = [
			[422, 'speech_no_reading'],
			[413, 'speech_too_long'],
			[404, 'not_found']
		];
		for (const [status, code] of codes) {
			const s = setup({
				post: () => {
					throw refusal(status, code);
				}
			});
			expect(await s.voice.speak({ lang: 'zh', text: '𠀀' }), code).toBeNull();
			expect(s.voice.cooling, code).toBe(false);
		}
	});

	it('speech_unavailable reads the status again: the voice is gone', async () => {
		const s = setup({
			status: [STATUS, OFF],
			post: () => {
				throw refusal(404, 'speech_unavailable');
			}
		});
		expect(await s.voice.speak({ lang: 'zh', text: '学校' })).toBeNull();
		await vi.waitFor(() => expect(s.voice.available('zh')).toBe(false));
		expect(s.gets()).toBe(2);
	});
});

describe('NaturalVoice: an evicted clip', () => {
	it('asks once more with POST and plays the new clip', async () => {
		let fetched = 0;
		const s = setup({
			clip: async () => {
				if (fetched++ === 0) throw refusal(404, 'speech_clip_gone');
				return new Blob(['RIFF']);
			}
		});
		expect(await s.voice.speak({ lang: 'zh', text: '学校' })).toBe('blob:clip-1');
		expect(s.posts()).toHaveLength(2);
		expect(s.clip).toHaveBeenCalledTimes(2);
		expect(s.voice.cooling).toBe(false);
	});

	it('gone again: null after the one retry, and a cool-down', async () => {
		const s = setup({
			clip: async () => {
				throw refusal(404, 'speech_clip_gone');
			}
		});
		expect(await s.voice.speak({ lang: 'zh', text: '学校' })).toBeNull();
		expect(s.posts()).toHaveLength(2);
		expect(s.clip).toHaveBeenCalledTimes(2);
		expect(s.voice.cooling).toBe(true);
	});
});
