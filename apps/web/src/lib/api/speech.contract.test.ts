import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import fx from '../../../../../docs/contracts/speech/api.json';
import { NaturalVoice } from '#lib/audio/naturalVoice.svelte.ts';
import { ClipCache } from '#lib/context/caches.ts';
import { keys, members, type Wire } from '#lib/testing/contract.ts';
import {
	SPEECH_MAX_TEXT_RUNES,
	fetchSpeechStatus,
	isClipPath,
	readSpeechStatus,
	requestSpeech,
	type SpeakAnswer,
	type SpeakBody,
	type SpeechLanguage,
	type SpeechPack,
	type SpeechStatus,
	type SpeechVoice
} from './speech';

// docs/contracts/speech/api.json (#419): the status, the POST body and its answer, the clip path. The server's own
// test (server/internal/api, the speech routes) answers the same fixture.

const STATUS = { enabled: true, languages: true, maxTextRunes: true } as const;
const LANGUAGE = { lang: true, voices: true, pack: true, packs: true } as const;
const PACK = { id: true, version: true, licence: true, attribution: true } as const;

const on: Wire<SpeechStatus> = fx.status.answers[0].answer;
const off: Wire<SpeechStatus> = fx.status.answers[1].answer;

/** "$repeat:<s>:<n>" is s repeated n times (api.json speak._repeat). */
const expand = (v: unknown): unknown => {
	if (typeof v !== 'string' || !v.startsWith('$repeat:')) return v;
	const [, s = '', n = '0'] = /^\$repeat:(.*):(\d+)$/s.exec(v) ?? [];
	return s.repeat(Number(n));
};
const expanded = (body: Record<string, unknown>): Record<string, unknown> =>
	Object.fromEntries(Object.entries(body).map(([k, v]) => [k, expand(v)]));

interface Call {
	method: string;
	url: URL;
	body: unknown;
}

/** Stubs fetch: POST /api/speech answers `post`, GET of a clip path a WAV, GET /api/speech the full status. */
function serve(post: (body: unknown) => Response) {
	const calls: Call[] = [];
	vi.stubGlobal(
		'fetch',
		vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
			const url = new URL(String(input), 'http://localhost');
			const raw = init?.body;
			const call = { method: init?.method ?? 'GET', url, body: typeof raw === 'string' ? JSON.parse(raw) : raw };
			calls.push(call);
			if (url.pathname === '/api/speech' && call.method === 'POST') return post(call.body);
			if (url.pathname === '/api/speech') return json(on);
			if (isClipPath(url.pathname))
				return new Response(new Uint8Array([82, 73, 70, 70]), {
					status: 200,
					headers: { 'content-type': 'audio/wav' }
				});
			return json({ error: 'not_found', message: 'x' }, 404);
		})
	);
	return calls;
}

const json = (body: unknown, status = 200) =>
	new Response(JSON.stringify(body), { status, headers: { 'content-type': 'application/json' } });

function voice(): NaturalVoice {
	const v = new NaturalVoice({ settings: () => ({}), clips: new ClipCache(), online: () => true });
	v.status = readSpeechStatus(on);
	return v;
}

beforeEach(() => {
	vi.spyOn(URL, 'createObjectURL').mockImplementation(() => 'blob:clip');
	vi.spyOn(URL, 'revokeObjectURL').mockImplementation(() => undefined);
});
afterEach(() => {
	vi.unstubAllGlobals();
	vi.restoreAllMocks();
});

describe('speech api.json: the status', () => {
	it('fetchSpeechStatus() reads both answers unchanged', async () => {
		vi.stubGlobal(
			'fetch',
			vi.fn(async () => json(on))
		);
		expect(await fetchSpeechStatus()).toEqual(on);
		vi.stubGlobal(
			'fetch',
			vi.fn(async () => json(off))
		);
		expect(await fetchSpeechStatus()).toEqual(off);
		for (const a of [on, off]) {
			expect(keys(a)).toEqual(members<SpeechStatus>(STATUS));
			expect(keys(a).sort()).toEqual([...fx.status.keys].sort());
			expect(a.maxTextRunes).toBe(fx.limits.maxTextRunes);
		}
		for (const l of on.languages) {
			expect(keys(l)).toEqual(members<SpeechLanguage>(LANGUAGE));
			expect(keys(l).sort()).toEqual([...fx.status.languageKeys].sort());
			expect(keys(l.pack)).toEqual(members<SpeechPack>(PACK));
			expect(keys(l.pack).sort()).toEqual([...fx.status.packKeys].sort());
			expect(l.voices).toEqual(['female', 'male']);
			expect(Object.keys(l.packs ?? {})).toEqual(l.voices);
			for (const v of l.voices) expect(l.packs?.[v as SpeechVoice]).toEqual(l.pack);
		}
	});

	it("the client limit is the contract's", () => {
		expect(SPEECH_MAX_TEXT_RUNES).toBe(fx.limits.maxTextRunes);
	});

	it('anything that is not a status offers nothing', () => {
		for (const raw of [
			null,
			[],
			'x',
			{},
			{ enabled: 'yes', languages: on.languages },
			{ enabled: true, languages: [] },
			{ enabled: true, languages: [{ lang: 'zh', voices: [] }] }
		])
			expect(readSpeechStatus(raw)).toEqual(off);
	});
});

describe('speech api.json: speak', () => {
	it.each(fx.speak.valid.map((c) => [c.name, c] as const))('valid: %s', async (_, c) => {
		const body = expanded(c.body) as Wire<SpeakBody> & Record<string, unknown>;
		const answer: Wire<SpeakAnswer> = c.answer ?? { clip: `/api/speech/clips/${'0'.repeat(64)}.wav`, seconds: 0.5 };
		expect(keys(answer)).toEqual(members<SpeakAnswer>({ clip: true, seconds: true }));
		expect(keys(answer).sort()).toEqual([...fx.speak.answerKeys].sort());
		expect(answer.clip).toMatch(new RegExp(fx.speak.clipPattern));
		expect(isClipPath(answer.clip)).toBe(true);

		// The wire call alone.
		const calls = serve(() => json(answer));
		expect(await requestSpeech(body as SpeakBody)).toEqual(answer);
		expect(calls[0]).toMatchObject({ method: 'POST', body });

		// The session's voice: the same body, the text in the body only, then the clip.
		const v = voice();
		const url = await v.speak({
			lang: body.lang,
			voice: body.voice as SpeechVoice,
			...(body.text !== undefined ? { text: body.text } : {}),
			...(body.entryId !== undefined ? { entryId: body.entryId } : {}),
			...(body.reading !== undefined ? { reading: body.reading } : {})
		});
		expect(url).toBe('blob:clip');
		const post = calls.filter((x) => x.method === 'POST');
		expect(post).toHaveLength(2);
		expect(post[1].body).toEqual(body);
		expect(post[1].url.pathname).toBe('/api/speech');
		expect(post[1].url.search).toBe('');
		expect(calls.at(-1)).toMatchObject({ method: 'GET' });
		expect(calls.at(-1)?.url.pathname).toBe(answer.clip);
	});

	// What the client can tell before sending: never sent. The rest is sent and the refusal is null.
	const local = new Set([
		'neither text nor entryId',
		'both text and entryId',
		'an unknown voice',
		'text that is only white space',
		'an entry id that is not a positive integer',
		'201 code points',
		'a language without a pack (Spanish)'
	]);
	const sent = new Set([
		'more than 400 token ids (150 × 你 with its reading: 3 ids a syllable, 450)',
		'an entry the caller cannot see',
		'Chinese text without a reading that the dictionaries cannot read'
	]);

	it('every invalid case is either refused before sending or sent and answered null', () => {
		const handled = new Set([...local, ...sent, 'no voice', 'an unknown member']);
		expect(fx.speak.invalid.map((c) => c.name).filter((n) => !handled.has(n))).toEqual([]);
	});

	it.each(fx.speak.invalid.map((c) => [c.name, c] as const))('invalid: %s', async (name, c) => {
		const body = expanded(c.body) as Record<string, unknown>;
		const calls = serve(() => json({ error: c.error, message: 'x' }, c.status));
		const v = voice();
		const url = await v.speak({
			lang: String(body.lang),
			...(typeof body.voice === 'string' ? { voice: body.voice as SpeechVoice } : {}),
			...(body.text !== undefined ? { text: String(body.text) } : {}),
			...(body.entryId !== undefined ? { entryId: Number(body.entryId) } : {}),
			...(body.reading !== undefined ? { reading: String(body.reading) } : {})
		});
		const posts = calls.filter((x) => x.method === 'POST');
		if (name === 'no voice') {
			// The learner's choice fills it in (female by default): a valid body.
			expect(posts.map((x) => x.body)).toEqual([{ ...body, voice: 'female' }]);
			return;
		}
		expect(url).toBeNull();
		if (local.has(name)) expect(posts).toEqual([]);
		else expect(posts).toHaveLength(1);
		for (const p of posts)
			expect(
				keys(p.body as object).every((k) => ['lang', 'text', 'entryId', 'reading', 'voice'].includes(k))
			).toBe(true);
	});

	it('a member the contract does not know is never sent', async () => {
		const c = fx.speak.invalid.find((x) => x.name === 'an unknown member')!;
		const calls = serve(() => json({ clip: `/api/speech/clips/${'0'.repeat(64)}.wav`, seconds: 0.5 }));
		await voice().speak({ ...(expanded(c.body) as { lang: string; text: string; voice: SpeechVoice }) });
		expect(calls.filter((x) => x.method === 'POST').map((x) => keys(x.body as object))).toEqual([
			['lang', 'text', 'voice']
		]);
	});
});

describe('speech api.json: the clip path', () => {
	it('accepts the valid paths and the evicted key, nothing else', () => {
		for (const p of fx.clip.valid) expect(isClipPath(p), p).toBe(true);
		for (const c of fx.clip.invalid) expect(isClipPath(c.path), c.name).toBe(c.error === 'speech_clip_gone');
		expect(fx.clip.keyPattern).toBe('^[0-9a-f]{64}$');
	});
});
