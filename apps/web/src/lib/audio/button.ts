import { t } from '../i18n';
import type { AudioClip, AudioResolution } from '../api/audio';
import type { Reading } from '../api/types';
import { hasDeviceVoice, type Player } from './player';
import type { CardAudio } from './cue';

export interface ButtonInput {
	clips: AudioClip[];
	/** What the device voice says when there is no clip (or a clip fails). */
	speakText?: string;
	deviceVoice: boolean;
	/** Whether this device has a voice for the language (known only in the browser). */
	voiceAvailable: boolean;
	/** The AI voice is on (#301): it speaks where there is no clip, before the device voice. */
	ai?: boolean;
	/** The server's natural voice is known to speak the language now (lib/audio/cue.ts CardAudio.natural). */
	natural?: boolean;
	/** The pinyin the natural voice reads the text with. */
	reading?: string;
}

export interface ButtonState {
	visible: boolean;
	mode: 'clips' | 'voice';
	title: string;
}

/** creditLine is the credit of the clips: each distinct "attribution · licence" once, "" for none. */
export function creditLine(clips: AudioClip[]): string {
	const seen: string[] = [];
	for (const c of clips) {
		const credit = c.attribution.includes(c.license) ? c.attribution : `${c.attribution} · ${c.license}`;
		if (!seen.includes(credit)) seen.push(credit);
	}
	return seen.length ? t('common.audio.credit', { credits: seen.join('; ') }) : '';
}

/**
 * buttonState decides whether a play button exists at all. It is visible
 * with at least one clip, or with text to speak and either the AI voice on
 * (#301), the server's natural voice known to speak the language now, or the
 * device voice on with a voice for the language — never a button that cannot
 * make a sound. The title names the first voice that will speak.
 */
export function buttonState(i: ButtonInput): ButtonState {
	if (i.clips.length > 0) return { visible: true, mode: 'clips', title: creditLine(i.clips) };
	if (i.ai && !!i.speakText) return { visible: true, mode: 'voice', title: t('common.audio.aiVoice') };
	if (i.natural && !!i.speakText) return { visible: true, mode: 'voice', title: t('common.audio.naturalVoice') };
	const voice = i.deviceVoice && !!i.speakText && i.voiceAvailable;
	return { visible: voice, mode: 'voice', title: t('common.audio.deviceVoice') };
}

/**
 * activate plays what the button stands for and resolves when it is done
 * (or superseded), in the voice order of docs/contracts/audio/ai-voice.json:
 * the clips, then the AI voice when it is on (#301), then the server's natural
 * voice when it may be asked (the player decides), then the device voice when
 * that is allowed; each step that fails falls through to the next.
 */
export async function activate(
	player: Player,
	i: Pick<ButtonInput, 'clips' | 'speakText' | 'deviceVoice' | 'ai' | 'natural' | 'reading'>,
	lang: string,
	/** The playback rate (0.75: slow playback, #229); absent is the normal rate. */
	rate?: number
): Promise<void> {
	const speakAvailable = (i.deviceVoice || !!i.ai || !!i.natural) && !!i.speakText;
	// The natural voice's request carries the word's reading, so a play asks for the clip Say it drew (one request).
	const natural = { ...(i.reading ? { reading: i.reading } : {}) };
	const speak = () =>
		new Promise<void>((resolve) => {
			const text = i.speakText ?? '';
			const started = i.ai
				? player.speak(text, lang, resolve, rate ?? 1, { ai: true, device: i.deviceVoice, ...natural })
				: i.reading || !i.deviceVoice
					? player.speak(text, lang, resolve, rate ?? 1, { device: i.deviceVoice, ...natural })
					: rate === undefined
						? player.speak(text, lang, resolve)
						: player.speak(text, lang, resolve, rate);
			if (!started) resolve();
		});
	if (i.clips.length > 0) {
		try {
			await (rate === undefined ? player.play(i.clips) : player.play(i.clips, rate));
		} catch {
			if (speakAvailable) await speak();
		}
		return;
	}
	if (speakAvailable) await speak();
}

/** headwordClips is what the headword button plays: the word's recordings, else the first complete syllable sequence. */
export function headwordClips(r: AudioResolution | null): AudioClip[] {
	if (!r) return [];
	if (r.terms.length > 0) return r.terms;
	return r.syllables?.find((s): s is AudioClip[] => s !== null && s.length > 0) ?? [];
}

/**
 * readingClips returns the per-reading lookup for Readings.svelte: the
 * syllable slots of the resolution are aligned with the entry's pinyin
 * readings, so a reading's slot is its index among the pinyin readings.
 * It is null when there are no slots or their count differs from the
 * pinyin readings shown (the caller's edit changed them), so a wrong clip
 * is never offered.
 */
export function readingClips(
	r: AudioResolution | null,
	readings: Reading[]
): ((reading: Reading, index: number) => AudioClip[] | null) | null {
	const slots = r?.syllables;
	if (!slots) return null;
	const ordered = [...readings].sort((a, b) => a.ord - b.ord);
	const pinyin = ordered.filter((x) => x.type === 'pinyin');
	if (pinyin.length !== slots.length) return null;
	return (reading) => {
		const slot = pinyin.indexOf(reading);
		return slot >= 0 ? (slots[slot] ?? null) : null;
	};
}

/** playLabel is the accessible name of a play button: it says what it pronounces. */
export function playLabel(what: string | undefined): string {
	return what ? t('common.audio.playNamed', { what }) : t('common.audio.play');
}

/**
 * canSound says whether pressing play on a card would make a sound: a clip, or
 * text to speak with the AI voice on (#301), the natural voice known to speak
 * it, or the device voice switched on and a voice for the language. `voices`
 * defaults to the browser's.
 */
export function canSound(
	audio: CardAudio | null | undefined,
	voices: SpeechSynthesisVoice[] = typeof speechSynthesis === 'undefined' ? [] : speechSynthesis.getVoices()
): boolean {
	if (!audio) return false;
	if (audio.clips.length > 0) return true;
	if (audio.ai && audio.speakText !== '') return true;
	if (audio.natural && audio.speakText !== '') return true;
	return audio.deviceVoice && audio.speakText !== '' && hasDeviceVoice(audio.lang, voices);
}
