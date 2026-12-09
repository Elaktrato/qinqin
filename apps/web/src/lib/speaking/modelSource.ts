// Where the model's wave in Say it comes from (#519): the sound that Play the model plays, when it can be had as
// audio. A recorded clip of the installed packs; else the AI voice's clip (only when the learner switched the AI
// voice on and it plays for this text now: online or already fetched, not cooling down), else the device voice
// spoken into a file on the device (the Android app only). In a browser the page's speech synthesis cannot be
// captured: no model wave, and the panel says why. The AI voice's clip comes from the session's clip slots, so a
// clip already played is not asked for again, and one asked for here is the one Play the model plays.

import type { AiSpeech } from '#lib/audio/aiVoice.svelte.ts';
import type { CardAudio } from '#lib/audio/cue.ts';
import { clipObjectUrl } from '#lib/audio/source.ts';
import type { ClipCache } from '#lib/context/caches.ts';
import { canSynthesizeAudio, synthesizeToAudio, voiceState } from '#lib/native/speech.ts';

/** clip: an audio-pack recording; ai: the AI voice's clip (#301); device: the device voice spoken into a file. */
export type ModelSource = 'clip' | 'ai' | 'device';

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
	/** The device voice may play it (its setting on, a voice for the language) and can be had as audio (the Android app). */
	deviceAudio: boolean;
}

/**
 * modelSources: what the model's audio is taken from, in order, each tried once (a failing step falls through to
 * the next, as a play does: docs/contracts/audio/ai-voice.json `order`). A clip is the model alone: when it cannot
 * be read, the panel says so rather than showing another voice's wave. Empty: no wave for the model.
 */
export function modelSources(i: ModelSourceInput): ModelSource[] {
	if (i.clip) return ['clip'];
	const out: ModelSource[] = [];
	if (i.ai) out.push('ai');
	if (i.deviceAudio) out.push('device');
	return out;
}

export type ModelLoaders = Partial<Record<ModelSource, () => Promise<Blob | null>>>;

/** firstModelAudio: the first source in `order` that gives audio; null when none does. Never rejects. */
export async function firstModelAudio(order: readonly ModelSource[], loaders: ModelLoaders): Promise<ModelAudio | null> {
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
	/** Test seams: the device voice as audio (default the Android app's), whether it can be had, and its voice state. */
	synthesize?: (text: string, lang: string) => Promise<Blob | null>;
	canSynthesize?: () => boolean;
	deviceReady?: (lang: string) => boolean;
	/** Reads an object URL's audio (default fetch). */
	read?: (url: string) => Promise<Blob>;
}

const readUrl = async (url: string): Promise<Blob> => (await fetch(url)).blob();

/**
 * modelLoader: the model's audio for Say it, or undefined when no source could ever give one here (a browser with
 * only the device voice, or no model): the panel then shows the take's wave alone with its note. The order is
 * decided when the audio is first asked for (the AI voice may have cooled down since the card was shown).
 */
export function modelLoader(deps: ModelLoaderDeps): (() => Promise<ModelAudio | null>) | undefined {
	const { audio, clips, ai } = deps;
	const read = deps.read ?? readUrl;
	const synthesize = deps.synthesize ?? synthesizeToAudio;
	const deviceReady = deps.deviceReady ?? ((lang: string) => voiceState(lang) === 'ok');
	const text = audio.speakText;
	const clip = audio.clips[0];
	const deviceAudio = (): boolean => text !== '' && audio.deviceVoice && (deps.canSynthesize ?? canSynthesizeAudio)() && deviceReady(audio.lang);
	const aiOn = (): boolean => text !== '' && audio.ai === true && ai !== null && ai.usable(text, audio.lang);
	if (clip === undefined && !(text !== '' && audio.ai === true && ai !== null) && !deviceAudio()) return undefined;
	const loaders: ModelLoaders = {
		clip: clip === undefined ? undefined : async () => read(await clipObjectUrl(clips, clip.url)),
		ai:
			ai === null
				? undefined
				: async () => {
						try {
							return await read(await ai.clip(text, audio.lang));
						} catch (err) {
							// As a failed play: the AI voice cools down, and the device voice speaks the next plays.
							ai.failed(err, audio.deviceVoice);
							return null;
						}
					},
		device: () => synthesize(text, audio.lang)
	};
	return () => firstModelAudio(modelSources({ clip: clip !== undefined, ai: aiOn(), deviceAudio: deviceAudio() }), loaders);
}
