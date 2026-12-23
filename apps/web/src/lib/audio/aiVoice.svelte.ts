// The session's AI voice (#301): reads the current workspace's `aiVoice` setting, fetches the clip of a text from
// POST /api/ai/speech (the server's cache, or made with the learner's own key) and keeps its object URL in the
// session's clip slots, like recordings. A failure cools the AI voice down so the following plays go straight to
// the device voice (docs/contracts/audio/ai-voice.json `order`).
import { ApiError } from '../api/client';
import { fetchSpeech, type SpeechRequest } from '../api/ai';
import type { ClipCache } from '../context/caches';
import { clipObjectUrl, readyClipUrl } from './source';
import {
	AI_VOICE_BUDGET_COOLDOWN_MS,
	AI_VOICE_COOLDOWN_MS,
	AI_VOICE_MAX_TEXT,
	aiVoiceOn,
	readAiVoice,
	type AiVoiceSettings
} from './aiVoice';

/** What the player and the read-aloud source need of an AI voice. */
export interface AiSpeech {
	/** Whether to try the AI voice for this text now (on, online or already fetched, not cooling down). */
	usable(text: string, lang: string): boolean;
	/** The object URL of the clip; rejects when it cannot be had. */
	clip(text: string, lang: string): Promise<string>;
	/** A clip could not be had or played: cool down. `device`: the device voice takes over this time. */
	failed(err: unknown, device?: boolean): void;
	/** The learner's speed, applied on playback. */
	readonly speed: number;
}

export interface AiVoiceDeps {
	/** The current workspace's settings. */
	settings: () => Record<string, unknown> | null | undefined;
	/** The learner's AI switch (lib/features AI_ID): false keeps the AI voice silent whatever the settings say. */
	allowed?: () => boolean;
	clips: ClipCache;
	online?: () => boolean;
	now?: () => number;
	fetch?: (req: SpeechRequest) => Promise<Blob>;
	/** Says once per cool-down that the AI voice is unavailable, and whether the device voice speaks instead. */
	notify?: (device: boolean) => void;
}

/** The slot name of a clip: what makes it (the server's key adds the defaults; the slot only has to be stable). */
function slotName(s: AiVoiceSettings, text: string, lang: string): string {
	return `ai-voice:${s.provider}|${s.model}|${s.voice}|${lang}|${text}`;
}

/**
 * The session's AI voice (#301): fetches and keeps clips, and cools down after a failure so plays fall back to the
 * device voice.
 */
export class AiVoice implements AiSpeech {
	#deps: AiVoiceDeps;
	#coolUntil = $state(0);

	constructor(deps: AiVoiceDeps) {
		this.#deps = deps;
	}

	#now(): number {
		return (this.#deps.now ?? Date.now)();
	}

	#online(): boolean {
		if (this.#deps.online) return this.#deps.online();
		return typeof navigator === 'undefined' || navigator.onLine !== false;
	}

	get settings(): AiVoiceSettings {
		return readAiVoice(this.#deps.settings());
	}

	/** Switched on with a provider chosen, and the AI switch on. */
	get on(): boolean {
		return (this.#deps.allowed?.() ?? true) && aiVoiceOn(this.settings);
	}

	get speed(): number {
		return this.settings.speed;
	}

	/** Skipped for now after a failure. */
	get cooling(): boolean {
		return this.#now() < this.#coolUntil;
	}

	/** The clip of this text is already in the session's slots. */
	cached(text: string, lang: string): boolean {
		return readyClipUrl(this.#deps.clips, slotName(this.settings, text.trim(), lang)) !== null;
	}

	usable(text: string, lang: string): boolean {
		if (!this.on || this.cooling) return false;
		return this.#online() || this.cached(text, lang);
	}

	clip(text: string, lang: string): Promise<string> {
		return this.clipWith(this.settings, text, lang);
	}

	/** clipWith fetches with the given settings (Settings' Listen previews a choice). */
	clipWith(s: AiVoiceSettings, text: string, lang: string): Promise<string> {
		const said = text.trim();
		if (s.provider === '' || said === '' || [...said].length > AI_VOICE_MAX_TEXT) {
			return Promise.reject(new Error('ai voice: nothing to send'));
		}
		const fetch = this.#deps.fetch ?? fetchSpeech;
		return clipObjectUrl(this.#deps.clips, slotName(s, said, lang), () =>
			fetch({ text: said, lang, provider: s.provider, model: s.model, voice: s.voice })
		);
	}

	failed(err: unknown, device = false): void {
		const wasCooling = this.cooling;
		// A used-up AI budget (#342) asks to wait until next month: cool down for a while only, so a budget the
		// administrator raises is used again without a reload.
		const budget = err instanceof ApiError && err.code === 'budget_exhausted';
		const retry =
			err instanceof ApiError && err.status === 429 && err.retryAfterSeconds !== undefined
				? Math.min(err.retryAfterSeconds * 1000, budget ? AI_VOICE_BUDGET_COOLDOWN_MS : Infinity)
				: 0;
		this.#coolUntil = this.#now() + Math.max(retry, AI_VOICE_COOLDOWN_MS);
		if (!wasCooling) this.#deps.notify?.(device);
	}
}
