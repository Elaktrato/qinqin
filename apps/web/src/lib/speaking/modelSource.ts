// Where the model's wave in Say it comes from (#519): the sound that Play the model plays, when it can be had as
// audio. A recorded clip of the installed packs; else the AI voice's clip (only when the learner switched the AI
// voice on and it plays for this text now: online or already fetched, not cooling down), else the server's natural
// voice (docs/contracts/speech/order.json: offered for the language, the learner's choice not "Device voice only",
// online, not cooling down), else the device voice spoken into a file on the device (the Android app only). The
// order is the same on every platform: on Android the server's voice comes before the phone's own. In a browser the
// page's speech synthesis cannot be captured: no model wave, and the panel says why. The AI voice's and the natural
// voice's clips come from the session's clip slots, so a clip already played is not asked for again, and one asked
// for here is the one Play the model plays (the same request, so the same clip: lib/audio/cue.ts naturalRequest).

import type { AiSpeech } from '#lib/audio/aiVoice.svelte.ts';
import { naturalRequest, type CardAudio } from '#lib/audio/cue.ts';
import type { NaturalSpeech } from '#lib/audio/naturalVoice.svelte.ts';
import { clipBlobOf, clipObjectUrl } from '#lib/audio/source.ts';
import type { ClipCache } from '#lib/context/caches.ts';
import { canSynthesizeAudio, synthesizeToAudio, voiceState } from '#lib/native/speech.ts';

/**
 * clip: an audio-pack recording; ai: the AI voice's clip (#301); natural: the server's natural voice
 * (docs/contracts/speech/); device: the device voice spoken into a file.
 */
export type ModelSource = 'clip' | 'ai' | 'natural' | 'device';

/** The model's audio and where it came from (the wave's label names a voice). */
export interface ModelAudio {
	blob: Blob;
	source: ModelSource;
}

export interface ModelSourceInput {
	/** The model is a recorded clip. */
	clip: boolean;
	/** The AI voice plays this text now: switched on by the learner, a provider chosen, usable (online or fetched, not cooling down). */
	ai: boolean;
	/** The natural voice may give it: offered for the language, chosen (not off), online, not cooling down, text to say. */
	natural?: boolean;
	/** The device voice may play it (its setting on, a voice for the language) and can be had as audio (the Android app). */
	deviceAudio: boolean;
}

/**
 * modelSources: what the model's audio is taken from, in order, each tried once (a failing step falls through to
 * the next, as a play does: docs/contracts/speech/order.json, audio/ai-voice.json `order`). A clip is the model
 * alone: when it cannot be read, the panel says so rather than showing another voice's wave. Empty: no wave for the
 * model.
 */
export function modelSources(i: ModelSourceInput): ModelSource[] {
	if (i.clip) return ['clip'];
	const out: ModelSource[] = [];
	if (i.ai) out.push('ai');
	if (i.natural) out.push('natural');
	if (i.deviceAudio) out.push('device');
	return out;
}

export type ModelLoaders = Partial<Record<ModelSource, () => Promise<Blob | null>>>;

/** firstModelAudio: the first source in `order` that gives audio; null when none does. Never rejects. */
export async function firstModelAudio(
	order: readonly ModelSource[],
	loaders: ModelLoaders
): Promise<ModelAudio | null> {
	for (const source of order) {
		const load = loaders[source];
		if (!load) continue;
		try {
			const blob = await load();
			if (blob && blob.size > 0) return { blob, source };
		} catch {
			// the next source
		}
	}
	return null;
}

export interface ModelLoaderDeps {
	/** The card's or the page's sound (its clips, the text the voices say, the language, the AI voice and device-voice settings). */
	audio: CardAudio;
	/** The session's clip slots (audio-pack clips and the AI voice's clips). */
	clips: ClipCache;
	/** The session's AI voice; null when there is none. */
	ai: AiSpeech | null;
	/** The session's natural voice (the server's); absent or null when there is none. */
	natural?: NaturalSpeech | null;
	/** Test seams: the device voice as audio (default the Android app's), whether it can be had, and its voice state. */
	synthesize?: (text: string, lang: string) => Promise<Blob | null>;
	canSynthesize?: () => boolean;
	deviceReady?: (lang: string) => boolean;
	/** Reads an object URL's audio (default: the bytes its clip slot keeps, clipBlobOf). */
	read?: (url: string) => Promise<Blob>;
}

/**
 * slotReader reads an object URL's audio from the session's clip slots, where clipObjectUrl keeps each clip's bytes
 * beside its URL. Never fetch(): the page's CSP (connect-src 'self') refuses a blob: URL. A clip no longer held (its
 * slot trimmed meanwhile) rejects, and the next source is tried.
 */
const slotReader =
	(clips: ClipCache) =>
	async (url: string): Promise<Blob> => {
		const blob = clipBlobOf(clips, url);
		if (blob === null) throw new Error('model audio: the clip is no longer held');
		return blob;
	};

/**
 * modelLoader: the model's audio for Say it, or undefined when no source could ever give one here (a browser with
 * only the device voice, or no model): the panel then shows the take's wave alone with its note. The order is
 * decided when the audio is first asked for (the AI voice may have cooled down since the card was shown).
 */
export function modelLoader(deps: ModelLoaderDeps): (() => Promise<ModelAudio | null>) | undefined {
	const { audio, clips, ai } = deps;
	const natural = deps.natural ?? null;
	const read = deps.read ?? slotReader(clips);
	const synthesize = deps.synthesize ?? synthesizeToAudio;
	const deviceReady = deps.deviceReady ?? ((lang: string) => voiceState(lang) === 'ok');
	const text = audio.speakText;
	const clip = audio.clips[0];
	const deviceAudio = (): boolean =>
		text !== '' && audio.deviceVoice && (deps.canSynthesize ?? canSynthesizeAudio)() && deviceReady(audio.lang);
	const aiOn = (): boolean => text !== '' && audio.ai === true && ai !== null && ai.usable(text, audio.lang);
	// Whether the server is asked is known only when it answered (GET /api/speech): until then it may be. A clip
	// already fetched this session is in the slots and draws again, also offline.
	const naturalOn = (): boolean =>
		text !== '' &&
		natural !== null &&
		(natural.mayTry(audio.lang) || (natural.cached?.(naturalRequest(audio)) ?? false));
	if (clip === undefined && !(text !== '' && audio.ai === true && ai !== null) && !naturalOn() && !deviceAudio())
		return undefined;
	const loaders: ModelLoaders = {
		clip: clip === undefined ? undefined : async () => read(await clipObjectUrl(clips, clip.url)),
		ai:
			ai === null
				? undefined
				: async () => {
						try {
							return await read(await ai.clip(text, audio.lang));
						} catch (err) {
							// As a failed play: the AI voice cools down, and the next voice speaks the next plays (the notice
							// names the device voice only when it is the next one).
							ai.failed(err, audio.deviceVoice && !naturalOn());
							return null;
						}
					},
		// The same request as the play's natural step (naturalRequest), so the wave and Play the model share one clip.
		// speak never rejects: null (not offered, a refusal, offline) falls through to the device voice.
		natural:
			natural === null
				? undefined
				: async () => {
						const url = await natural.speak(naturalRequest(audio));
						return url === null ? null : read(url);
					},
		device: () => synthesize(text, audio.lang)
	};
	return () =>
		firstModelAudio(
			modelSources({ clip: clip !== undefined, ai: aiOn(), natural: naturalOn(), deviceAudio: deviceAudio() }),
			loaders
		);
}

/** The share of samples that may be non-finite before a clip counts as broken (speech/kokoro.json's guard: ≤ 1 %). */
const MAX_NON_FINITE = 0.01;
/** Below this loudness (RMS) a clip is silence (speech/kokoro.json's guard). */
const MIN_RMS = 1e-4;

/**
 * audible: whether decoded model audio is a sound worth drawing. A clip that is mostly not numbers (NaN) or silent
 * would show as a flat line that looks like a model: the panel shows the take alone with its note instead.
 */
export function audible(samples: Float32Array): boolean {
	if (samples.length === 0) return false;
	let bad = 0;
	let sum = 0;
	for (const x of samples) {
		if (Number.isFinite(x)) sum += x * x;
		else bad++;
	}
	if (bad / samples.length > MAX_NON_FINITE) return false;
	const finite = samples.length - bad;
	return finite > 0 && Math.sqrt(sum / finite) >= MIN_RMS;
}
