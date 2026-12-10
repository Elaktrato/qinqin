// Listening cards (#135, docs/contracts/cards/listening.json): the front plays the word, the learner recalls its
// meaning. What the device voice says, what the front can play, and why it cannot play anything.

import type { AudioResolution } from '#lib/api/audio.ts';
import type { Entry } from '#lib/api/types.ts';
import { headwordClips } from '#lib/audio/button.ts';
import { naturalReading, type CardAudio } from '#lib/audio/cue.ts';
import { hasDeviceVoice } from '#lib/audio/player.ts';
import type { AudioSettings } from '#lib/audio/settings.ts';
import { profileOf } from '#lib/languages/profiles.ts';
import { nativeSpeech, probeVoice } from '#lib/native/speech.ts';

/**
 * listeningSpeakText: what the device voice says. Japanese speaks the card's pinned reading when it is one of the
 * kana readings, else the first kana reading (a voice may read kanji with another reading), else the written form;
 * other languages speak the written form.
 */
export function listeningSpeakText(
	entry: Pick<Entry, 'written' | 'language'> & { readings: readonly { type: string; value: string }[] },
	pinned?: string
): string {
	if (profileOf(entry.language).kana) {
		const kana = entry.readings.filter((reading) => reading.type === 'kana').map((reading) => reading.value);
		if (pinned !== undefined && kana.includes(pinned)) return pinned;
		if (kana.length > 0) return kana[0];
	}
	return entry.written;
}

/** listeningAudio: the card's sound — the headword clips of the installed packs, else the device voice's text. */
export function listeningAudio(
	entry: Pick<Entry, 'written' | 'language' | 'readings'>,
	res: AudioResolution | null | undefined,
	settings: AudioSettings,
	pinned?: string,
	/** The AI voice is on (#301). */
	ai = false,
	/** The server's natural voice is known to speak the language now (docs/contracts/speech/). */
	natural = false
): CardAudio {
	// The natural voice reads a Chinese word with its pinyin (a kana language speaks its reading as the text).
	const reading = profileOf(entry.language).kana ? undefined : naturalReading(entry.readings, pinned);
	return {
		clips: headwordClips(res ?? null),
		speakText: listeningSpeakText(entry, pinned),
		lang: entry.language,
		deviceVoice: settings.deviceVoice,
		...(ai ? { ai } : {}),
		...(natural ? { natural } : {}),
		...(reading ? { reading } : {})
	};
}

/** What the front can play: a recording, the device voice, or nothing. */
export type ListeningSound = 'clip' | 'voice' | 'none';

/**
 * listeningSound: a clip first, else a voice: the AI voice when it is on (#301), the server's natural voice when it
 * is known to speak the language now, or the device voice when it is on and the device has one; each needs text.
 */
export function listeningSound(audio: CardAudio, voice: boolean): ListeningSound {
	if (audio.clips.length > 0) return 'clip';
	if (audio.speakText === '') return 'none';
	return audio.ai || audio.natural || (audio.deviceVoice && voice) ? 'voice' : 'none';
}

/** Why a card has no sound: no recording (or offline, where recordings are not played), and the voice off or missing. */
export interface NoSound {
	offline: boolean;
	voiceOff: boolean;
}

/**
 * voiceReady waits until this device's voices for `lang` are known, then says whether there is one: the Android
 * engine is asked once (QinqinSpeech), a browser's voices load by themselves (at most `waitMs`).
 */
export async function voiceReady(lang: string, waitMs = 1500): Promise<boolean> {
	if (nativeSpeech() !== null) {
		await probeVoice(lang).catch(() => undefined);
		return hasDeviceVoice(lang);
	}
	if (typeof speechSynthesis === 'undefined') return false;
	if (speechSynthesis.getVoices().length === 0) {
		await new Promise<void>((resolve) => {
			const done = () => {
				clearTimeout(timer);
				speechSynthesis.removeEventListener?.('voiceschanged', done);
				resolve();
			};
			const timer = setTimeout(done, waitMs);
			speechSynthesis.addEventListener?.('voiceschanged', done);
		});
	}
	return hasDeviceVoice(lang, speechSynthesis.getVoices());
}
