import type { AudioResolution } from '#lib/api/audio.ts';
import type { Entry } from '#lib/api/types.ts';
import { headwordClips } from './button';
import { clipObjectUrl } from './source';
import type { ClipCache } from '#lib/context/caches.ts';
import type { AudioSettings } from './settings';
import type { AudioClip } from '#lib/api/audio.ts';

/** What a study card can play for its entry. */
export interface CardAudio {
	clips: AudioClip[];
	speakText: string;
	lang: string;
	deviceVoice: boolean;
	/** The AI voice is on (#301): it speaks where there is no clip, before the device voice. */
	ai?: boolean;
}

/**
 * cardAudio is the audio of a card's entry: its headword clips, with the AI voice (`ai`, #301) and the device-voice
 * fallback per the settings.
 */
export function cardAudio(entry: Entry, res: AudioResolution | null | undefined, settings: AudioSettings, ai = false): CardAudio {
	return { clips: headwordClips(res ?? null), speakText: entry.written, lang: entry.language, deviceVoice: settings.deviceVoice, ...(ai ? { ai } : {}) };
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
