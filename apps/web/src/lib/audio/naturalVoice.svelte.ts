// The session's natural voice (docs/contracts/speech/, README.md): the voice the qinqin server makes itself. It
// knows whether the server offers it (GET /api/speech, read lazily: when Settings or a play first needs it, and again
// on the next need after the device came back online; never on the reconnect itself, which belongs to the sync), the
// learner's choice (the workspace setting `naturalVoice`) and whether it is cooling down after a
// failure; `speak` turns a request into a playable object URL, kept in the session's clip slots like recordings. It
// never rejects: anything that keeps the voice from sounding is null, and the caller uses its next voice (the device
// voice). The text goes in the POST body only, never in a URL (api.json); nothing runs in the browser but playback.
import { primaryLanguage } from '#lib/languages/primary.ts';
import { ApiError, api as moduleApi } from '../api/client';
import {
	fetchSpeechClip,
	fetchSpeechStatus,
	requestSpeech,
	isVoice,
	SPEECH_MAX_TEXT_RUNES,
	speechOff,
	type SpeakBody,
	type SpeechLanguage,
	type SpeechStatus,
	type SpeechVoice
} from '../api/speech';
import type { ClipCache } from '../context/caches';
import type { Api, EventSource } from '../context/deps';
import { clipObjectUrl, readyClipUrl } from './source';
import { readNaturalVoice, type NaturalVoiceChoice } from './settings';

/** How long the natural voice is skipped after a failure (audio/ai-voice.json limits.cooldownMs; a 429 or 503: its Retry-After instead). */
export const NATURAL_VOICE_COOLDOWN_MS = 60_000;

/**
 * How long a play waits for a natural-voice clip before the device voice speaks instead (plan task E3). The request
 * goes on: its clip lands in the session's slots, so the next play of the word has it at once.
 */
export const NATURAL_VOICE_WAIT_MS = 4_000;

/** What a play asks the natural voice for: a text (with its reading when known) or an entry; the voice defaults to the learner's. */
export interface SpeakRequest {
	lang: string;
	text?: string;
	entryId?: number;
	/** The card's pinyin or kana, sent with `text` only. */
	reading?: string;
	/** A voice to use instead of the learner's choice (Settings' sample of a choice not saved yet). */
	voice?: SpeechVoice;
}

/** What a play, Say it's model and read aloud need of the natural voice (the session's NaturalVoice; tests pass fakes). */
export interface NaturalSpeech {
	/**
	 * mayTry: a play may ask for `lang` now: chosen (not off), online, not cooling down, and offered as far as the
	 * session knows (before GET /api/speech answered it may be: `speak` then reads the status first).
	 */
	mayTry(lang: string): boolean;
	/** The object URL of the clip, or null when the natural voice cannot give it now. Never rejects. */
	speak(req: SpeakRequest): Promise<string | null>;
	/** The clip of `req` was fetched this session and is still in the slots: it plays again, also offline. */
	cached?(req: SpeakRequest): boolean;
	/** A clip that could not be played: cool down. */
	failed(err: unknown): void;
}

export interface NaturalVoiceDeps {
	/** The current workspace's settings (its `naturalVoice`). */
	settings: () => Record<string, unknown> | null | undefined;
	clips: ClipCache;
	/** Whether the device is online (the app's connectivity). */
	online: () => boolean;
	now?: () => number;
	/** The JSON API (GET and POST /api/speech); default the module's. */
	api?: Api;
	/** Fetches a clip's audio; default GET with the session's credentials. */
	clip?: (path: string) => Promise<Blob>;
}

/** The status's language row of `lang` ("zh", "ja"; a region tag reads as its language), when the server speaks it. */
function languageOf(status: SpeechStatus | null, lang: string): SpeechLanguage | null {
	if (status === null || !status.enabled) return null;
	const code = primaryLanguage(lang);
	return status.languages.find((l) => l.lang === code) ?? null;
}

/** The answers that say the voice is off or busy: worth a cool-down (contract: Retry-After of a 429 or 503, else cooldownMs). */
function coolsDown(err: unknown): boolean {
	if (!(err instanceof ApiError)) return true; // a network failure, a bad answer
	return (
		err.status === 429 ||
		err.status === 503 ||
		err.status === 502 ||
		(err.status === 404 && err.code === 'speech_clip_gone')
	);
}

/**
 * The session's natural voice made by the server: whether it is offered, the learner's choice and a cool-down after
 * failures.
 */
export class NaturalVoice implements NaturalSpeech {
	#deps: NaturalVoiceDeps;
	/** What GET /api/speech said this session; null until it answered. */
	status = $state.raw<SpeechStatus | null>(null);
	#coolUntil = $state(0);
	#loading: Promise<SpeechStatus | null> | null = null;
	// The device came back online since the status was read: the next need reads it again (no request on the event).
	#stale = false;
	// The clip path of each request answered this session, so a clip already fetched plays again offline. Held by the
	// session object only (record 0009); the session's end drops it with the clip slots.
	readonly #answered = new Map<string, string>();

	constructor(deps: NaturalVoiceDeps) {
		this.#deps = deps;
	}

	#now(): number {
		return (this.#deps.now ?? Date.now)();
	}

	get #api(): Api {
		return this.#deps.api ?? moduleApi;
	}

	/** Whether the device is online now. */
	get online(): boolean {
		return this.#deps.online();
	}

	/** The learner's choice in the current workspace: female, male or off (Device voice only). */
	get choice(): NaturalVoiceChoice {
		return readNaturalVoice(this.#deps.settings());
	}

	/** Skipped for now after a failure. */
	get cooling(): boolean {
		return this.#now() < this.#coolUntil;
	}

	/**
	 * getSpeechStatus: the server's answer, read once per session (a second call waits for the same request) and once
	 * more after a reconnect (watch); null while it cannot be read (offline). An answer that is not a status (an older
	 * server's 404) is nothing offered.
	 */
	getSpeechStatus(): Promise<SpeechStatus | null> {
		if (this.status !== null && !this.#stale) return Promise.resolve(this.status);
		return this.refresh();
	}

	/** refresh reads GET /api/speech again (the device is back online, or the server said the voice is gone). */
	refresh(): Promise<SpeechStatus | null> {
		this.#loading ??= fetchSpeechStatus(this.#api)
			.then(
				(s) => {
					this.#stale = false;
					return (this.status = s);
				},
				(err: unknown) => {
					// The server answered (an older server without the route, a refusal): nothing is offered. Without an
					// answer (offline) the last status stays and the next call asks again.
					if (err instanceof ApiError) {
						this.#stale = false;
						this.status = speechOff();
					}
					return this.status;
				}
			)
			.finally(() => (this.#loading = null));
		return this.#loading;
	}

	/** available: the server offers the natural voice for `lang` (as far as this session knows). */
	available(lang: string): boolean {
		return languageOf(this.status, lang) !== null;
	}

	/** The pack that speaks `voice` in `lang` (for the credit): the voice's own, else the language's first; or null. */
	pack(lang: string, voice?: SpeechVoice): SpeechLanguage['pack'] | null {
		const language = languageOf(this.status, lang);
		if (language === null) return null;
		return (voice === undefined ? undefined : language.packs?.[voice]) ?? language.pack;
	}

	/** usable: a play may try the natural voice for `lang` now (offered, chosen, online, not cooling down). */
	usable(lang: string): boolean {
		return this.available(lang) && this.choice !== 'off' && this.online && !this.cooling;
	}

	/**
	 * mayTry: a play may ask the natural voice for `lang` now (chosen, online, not cooling down); before the status is
	 * known (or after a reconnect made it stale) it may, and `speak` reads it first. Known and not offered: no.
	 */
	mayTry(lang: string): boolean {
		if (this.choice === 'off' || !this.online || this.cooling) return false;
		return this.status === null || this.#stale || this.available(lang);
	}

	/** cached: the clip of `req` (in the learner's voice) was fetched this session and is still in the slots. */
	cached(req: SpeakRequest): boolean {
		const voice = req.voice ?? this.choice;
		if (voice === 'off') return false;
		const body = this.#body(req, voice);
		const known = body === null ? undefined : this.#answered.get(JSON.stringify(body));
		return known !== undefined && readyClipUrl(this.#deps.clips, known) !== null;
	}

	/** failed cools the voice down: Retry-After of a 429 or 503, else a minute. */
	failed(err: unknown): void {
		const retry =
			err instanceof ApiError && (err.status === 429 || err.status === 503) ? err.retryAfterSeconds : undefined;
		this.#coolUntil = this.#now() + (retry !== undefined ? retry * 1000 : NATURAL_VOICE_COOLDOWN_MS);
	}

	/**
	 * speak: the object URL of the clip for `req`, or null when the natural voice cannot give it now (not offered for
	 * the language, Device voice only, offline, cooling down, a text it cannot read, any server refusal). Never rejects.
	 * A clip the server evicted meanwhile (speech_clip_gone) is asked for once more with POST.
	 */
	async speak(req: SpeakRequest): Promise<string | null> {
		const voice = req.voice ?? this.choice;
		if (voice === 'off') return null;
		const body = this.#body(req, voice);
		if (body === null) return null;
		const key = JSON.stringify(body);
		const known = this.#answered.get(key);
		const ready = known === undefined ? null : readyClipUrl(this.#deps.clips, known);
		if (ready !== null) return ready;
		if (!this.online || this.cooling) return null;
		const status = await this.getSpeechStatus();
		const language = languageOf(status, req.lang);
		// A language without the voice asked for (a Piper language with one voice installed) speaks with the server's
		// pick, its first voice: the natural voice still beats the device's.
		if (language === null || language.voices.length === 0 || !isVoice(voice)) return null;
		if (body.text !== undefined && [...body.text].length > (status?.maxTextRunes ?? SPEECH_MAX_TEXT_RUNES))
			return null;
		for (let attempt = 0; attempt < 2; attempt++) {
			try {
				const answer = await requestSpeech(body, this.#api);
				this.#answered.set(key, answer.clip);
				const load = this.#deps.clip ?? fetchSpeechClip;
				return await clipObjectUrl(this.#deps.clips, answer.clip, () => load(answer.clip));
			} catch (err) {
				if (attempt === 0 && err instanceof ApiError && err.status === 404 && err.code === 'speech_clip_gone')
					continue;
				this.#refused(err);
				return null;
			}
		}
		return null;
	}

	#refused(err: unknown): void {
		if (err instanceof ApiError && err.status === 404 && err.code === 'speech_unavailable') {
			// The server no longer offers it (switched off, the pack removed): read the status again.
			void this.refresh();
			return;
		}
		if (coolsDown(err)) this.failed(err);
	}

	/** The POST body of a request: exactly one of text and entryId (api.json); null for a request that cannot be valid. */
	#body(req: SpeakRequest, voice: SpeechVoice): SpeakBody | null {
		const lang = primaryLanguage(req.lang);
		if (lang === '') return null;
		const text = typeof req.text === 'string' ? req.text.normalize('NFC').trim().replace(/\s+/g, ' ') : '';
		const hasEntry = req.entryId !== undefined;
		if (hasEntry === (text !== '')) return null;
		if (hasEntry)
			return Number.isInteger(req.entryId) && (req.entryId as number) > 0
				? { lang, entryId: req.entryId, voice }
				: null;
		const reading = typeof req.reading === 'string' ? req.reading.trim() : '';
		return reading === '' ? { lang, text, voice } : { lang, text, reading, voice };
	}

	/**
	 * watch marks the status stale whenever the device comes back online, so the next need reads it again; the event
	 * itself sends nothing (the reconnect's requests are the sync's). Returns the unsubscribe.
	 */
	watch(target: EventSource | null): () => void {
		if (target === null) return () => undefined;
		const online = (): void => {
			this.#stale = true;
		};
		target.addEventListener('online', online);
		return () => target.removeEventListener('online', online);
	}
}
