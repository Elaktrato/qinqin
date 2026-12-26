// The natural voice routes (docs/contracts/speech/api.json, README.md): the server makes speech itself (Kokoro or Piper
// in a sidecar) and the web plays an ordinary WAV from its own server; no engine runs in the browser. The text travels only
// in the POST body, never in a URL. The session's NaturalVoice (lib/audio/naturalVoice.svelte.ts) caches the status,
// cools down after a failure and turns a request into a playable object URL.
import { api, apiBlob } from './client';

type Api = typeof api;

/** A voice of a language: a Kokoro pack has both; a Piper language has the voices of its installed packs. */
export type SpeechVoice = 'female' | 'male';

/** The pack behind a language's voice, for the credit (api.json status.packKeys). */
export interface SpeechPack {
	id: string;
	version: string;
	licence: string;
	attribution: string;
}

/** One language the server speaks (api.json status.languageKeys). */
export interface SpeechLanguage {
	lang: string;
	voices: SpeechVoice[];
	/** The language's first pack: it speaks a voice that is not installed. */
	pack: SpeechPack;
	/** Each listed voice's pack (api.json status.packs), for the credit of the voice that speaks; absent: `pack`. */
	packs?: Partial<Record<SpeechVoice, SpeechPack>>;
}

/** GET /api/speech: whether the server offers the natural voice, and for which languages. */
export interface SpeechStatus {
	enabled: boolean;
	languages: SpeechLanguage[];
	maxTextRunes: number;
}

/** The POST body: exactly one of text and entryId; reading only with text. */
export interface SpeakBody {
	lang: string;
	voice: SpeechVoice;
	text?: string;
	entryId?: number;
	reading?: string;
}

/** The POST answer: the clip's path under /api/speech/clips/ and its length in seconds. */
export interface SpeakAnswer {
	clip: string;
	seconds: number;
}

/** api.json limits.maxTextRunes: the longest text, in code points after normalising. */
export const SPEECH_MAX_TEXT_RUNES = 200;

/** speechOff: nothing offered, what a client assumes when the server says nothing usable (an older server, a bad answer). */
export function speechOff(): SpeechStatus {
	return { enabled: false, languages: [], maxTextRunes: SPEECH_MAX_TEXT_RUNES };
}

// A clip path the server may answer, exactly api.json's clipPattern: the 64-hex cache key and `.wav` (a later format
// changes the contract and this pattern together). Anything else is never fetched.
const CLIP_PATH = /^\/api\/speech\/clips\/[0-9a-f]{64}\.wav$/;

/** isClipPath: whether `path` is a clip path of this server's natural voice. */
export function isClipPath(path: unknown): path is string {
	return typeof path === 'string' && CLIP_PATH.test(path);
}

export const isVoice = (v: unknown): v is SpeechVoice => v === 'female' || v === 'male';
const str = (v: unknown): string => (typeof v === 'string' ? v : '');

function readLanguage(raw: unknown): SpeechLanguage | null {
	if (raw === null || typeof raw !== 'object') return null;
	const o = raw as Record<string, unknown>;
	if (typeof o.lang !== 'string' || o.lang === '') return null;
	const voices = Array.isArray(o.voices) ? o.voices.filter(isVoice) : [];
	if (voices.length === 0) return null;
	const readPack = (raw: unknown): SpeechPack => {
		const p = raw !== null && typeof raw === 'object' ? (raw as Record<string, unknown>) : {};
		return { id: str(p.id), version: str(p.version), licence: str(p.licence), attribution: str(p.attribution) };
	};
	const rawPacks = o.packs !== null && typeof o.packs === 'object' ? (o.packs as Record<string, unknown>) : {};
	const packs: Partial<Record<SpeechVoice, SpeechPack>> = {};
	for (const v of voices) if (rawPacks[v] !== undefined) packs[v] = readPack(rawPacks[v]);
	return { lang: o.lang, voices, pack: readPack(o.pack), packs };
}

/**
 * readSpeechStatus reads a GET /api/speech answer member by member; anything that is not a status (an older server's
 * 404 page, a saved copy of something else) reads as nothing offered, so a client never shows a voice it cannot have.
 */
export function readSpeechStatus(raw: unknown): SpeechStatus {
	if (raw === null || typeof raw !== 'object' || Array.isArray(raw)) return speechOff();
	const o = raw as Record<string, unknown>;
	if (o.enabled !== true) return speechOff();
	const languages = (Array.isArray(o.languages) ? o.languages : [])
		.map(readLanguage)
		.filter((l): l is SpeechLanguage => l !== null);
	const max =
		typeof o.maxTextRunes === 'number' && Number.isInteger(o.maxTextRunes) && o.maxTextRunes > 0
			? o.maxTextRunes
			: SPEECH_MAX_TEXT_RUNES;
	return { enabled: languages.length > 0, languages, maxTextRunes: max };
}

/** fetchSpeechStatus asks GET /api/speech (signed in; read tokens allowed). */
export async function fetchSpeechStatus(call: Api = api): Promise<SpeechStatus> {
	return readSpeechStatus(await call<unknown>('/api/speech'));
}

/** requestSpeech asks POST /api/speech for a clip; the text goes in the body only. Throws the server's refusal. */
export async function requestSpeech(body: SpeakBody, call: Api = api): Promise<SpeakAnswer> {
	const answer = await call<SpeakAnswer, 'POST /api/speech'>('/api/speech', { method: 'POST', body });
	if (!isClipPath(answer?.clip)) throw new Error('speech: the answer has no clip path');
	return { clip: answer.clip, seconds: typeof answer.seconds === 'number' ? answer.seconds : 0 };
}

/** fetchSpeechClip fetches a clip (GET /api/speech/clips/{key}.wav) with the session's credentials. */
export function fetchSpeechClip(path: string): Promise<Blob> {
	if (!isClipPath(path)) return Promise.reject(new Error('speech: not a clip path'));
	return apiBlob(path);
}
