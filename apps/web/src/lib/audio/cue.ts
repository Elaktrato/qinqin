import type { AudioResolution } from '#lib/api/audio.ts';
import type { Entry } from '#lib/api/types.ts';
import { headwordClips } from './button';
import { clipObjectUrl } from './source';
import type { ClipCache } from '#lib/context/caches.ts';
import type { AudioSettings } from './settings';
import type { AudioClip } from '#lib/api/audio.ts';
import type { SpeakRequest } from './naturalVoice.svelte';

/** What a study card can play for its entry. */
export interface CardAudio {
	clips: AudioClip[];
	speakText: string;
	lang: string;
	deviceVoice: boolean;
	/** The AI voice is on (#301): it speaks where there is no clip, before the device voice. */
	ai?: boolean;
	/**
	 * The server's natural voice is known to speak this language now (docs/contracts/speech/: offered, chosen, online,
	 * not cooling down): a play button shows for it without a device voice. A play tries it whenever it may, also
	 * before this is known (lib/audio/player.ts).
	 */
	natural?: boolean;
	/** The pinyin the natural voice reads the text with (a Chinese word); absent for a sentence or a kana language. */
	reading?: string;
}

/**
 * naturalReading: the reading the natural voice gets with a word's text: the pinned pinyin when it is one of the
 * pinyin readings, else the first one; undefined without pinyin (Japanese speaks its kana reading as the text).
 */
export function naturalReading(
	readings: readonly { type: string; value: string }[] | undefined,
	pinned?: string
): string | undefined {
	const pinyin = (readings ?? [])
		.filter((r) => r.type === 'pinyin')
		.map((r) => r.value.trim())
		.filter((v) => v !== '');
	if (pinned !== undefined && pinyin.includes(pinned.trim())) return pinned.trim();
	return pinyin[0];
}

/**
 * naturalRequest: what a play and Say it's model ask the natural voice for: the text the voices say, with its reading
 * when known. Both build it from the same CardAudio, so both get the same clip from the session's slots (one POST).
 */
export function naturalRequest(audio: Pick<CardAudio, 'lang' | 'speakText' | 'reading'>): SpeakRequest {
	return { lang: audio.lang, text: audio.speakText, ...(audio.reading ? { reading: audio.reading } : {}) };
}

/**
 * cardAudio is the audio of a card's entry: its headword clips, with the AI voice (`ai`, #301), the natural voice
 * (`natural`, known to speak the language now) and the device-voice fallback per the settings.
 */
export function cardAudio(
	entry: Entry,
	res: AudioResolution | null | undefined,
	settings: AudioSettings,
	ai = false,
	natural = false
): CardAudio {
	const reading = naturalReading(entry.readings);
	return {
		clips: headwordClips(res ?? null),
		speakText: entry.written,
		lang: entry.language,
		deviceVoice: settings.deviceVoice,
		...(ai ? { ai } : {}),
		...(natural ? { natural } : {}),
		...(reading ? { reading } : {})
	};
}

/**
 * autoplayDue says whether the card should play on its own now: only once
 * the answer is revealed, only when the workspace setting is on, and once
 * per card (`playedFor` is the key of the card already played).
 */
export function autoplayDue(i: {
	done: boolean;
	autoplay: boolean;
	/** The session's recordings have been resolved (or will never be). */
	ready: boolean;
	playedFor: string | null;
	key: string;
}): boolean {
	return i.done && i.autoplay && i.ready && i.playedFor !== i.key;
}

/** preloadClips warms the clip cache of a card that is about to be shown. */
export function preloadClips(clips: ClipCache, audio: CardAudio | null | undefined): void {
	for (const clip of audio?.clips ?? []) void clipObjectUrl(clips, clip.url).catch(() => {});
}
