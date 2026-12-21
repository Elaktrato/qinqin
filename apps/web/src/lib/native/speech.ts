// The device voice in the shell: Android's own text-to-speech through the QinqinSpeech plugin. In a browser the
// speech synthesis of the page is used instead (lib/audio/player.ts) and nothing here does anything.
import type { VisibilitySource } from '#lib/context/deps.ts';
import { plugin } from './shell';

export interface SpeechPlugin {
	isAvailable(options: { lang: string }): Promise<{ available: boolean; engine?: boolean; tag?: string }>;
	speak(options: { text: string; lang: string; rate: number }): Promise<{ spoken: boolean }>;
	stop(): Promise<void>;
	openVoiceSettings(): Promise<void>;
	/** The text spoken into a WAV file on the device and read back as base64 (#519); the file is deleted at once. */
	synthesize(options: { text: string; lang: string; rate: number }): Promise<{ audio: string; mime?: string }>;
}

/** Learners hear slightly slower speech (Ruling, plan 2026-11-25-native-features). */
export const SPEECH_RATE = 0.9;

/** ok: a voice is installed; missing: the engine answered and has none; unknown: not asked yet or no answer. */
export type VoiceState = 'ok' | 'missing' | 'unknown';

const speech = (): SpeechPlugin | null => plugin<SpeechPlugin>('QinqinSpeech');
/** Per language: what the engine answered, and the locale it speaks it with (pt-BR when it has no pt-PT voice, #735). */
const known = new Map<string, { state: VoiceState; tag?: string }>();
const key = (lang: string): string => lang.trim().toLowerCase().replace('_', '-');

/** resetSpeechCache forgets what was learned (tests, and a return from the voice settings). */
export function resetSpeechCache(): void {
	known.clear();
}

/** voiceTag: the locale the engine speaks a language with, as it answered probeVoice (undefined: not known). */
export function voiceTag(lang: string): string | undefined {
	return known.get(key(lang))?.tag;
}

/** voiceState is what is known about a language's voice, without asking. 'unknown' outside the shell. */
export function voiceState(lang: string): VoiceState {
	return known.get(key(lang))?.state ?? 'unknown';
}

/** probeVoice asks the engine (once per language; a failed ask is not remembered). */
export async function probeVoice(lang: string): Promise<VoiceState> {
	const s = speech();
	if (s === null) return 'unknown';
	const have = known.get(key(lang))?.state;
	if (have !== undefined) return have;
	try {
		const r = await s.isAvailable({ lang });
		const state: VoiceState = r.available ? 'ok' : 'missing';
		known.set(key(lang), r.available && typeof r.tag === 'string' ? { state, tag: r.tag } : { state });
		return state;
	} catch {
		return 'unknown';
	}
}

/** What the audio player needs of the shell's voice. */
export interface NativeSpeech {
	state(lang: string): VoiceState;
	/**
	 * Resolves true when the text was spoken to the end; false when it was interrupted or there is no voice. `rate`
	 * scales the learner rate (0.75 is slow playback, #229).
	 */
	speak(text: string, lang: string, rate?: number): Promise<boolean>;
	stop(): void;
}

/** nativeSpeech is the shell's voice, or null outside the shell. */
export function nativeSpeech(): NativeSpeech | null {
	const s = speech();
	if (s === null) return null;
	return {
		state: voiceState,
		async speak(text, lang, rate = 1) {
			try {
				return (await s.speak({ text, lang, rate: SPEECH_RATE * rate })).spoken;
			} catch {
				known.set(key(lang), { state: 'missing' });
				return false;
			}
		},
		stop() {
			void Promise.resolve(s.stop()).catch(() => undefined);
		}
	};
}

/** The longest text synthesized to audio (#519): a word or a sentence, as the AI voice's limit (lib/audio/aiVoice.ts). */
export const SYNTH_MAX_TEXT = 300;

/** canSynthesizeAudio: the device voice can be had as audio here (the Android app); never in a browser. */
export function canSynthesizeAudio(): boolean {
	return speech() !== null;
}

function base64Blob(data: string, mime: string): Blob | null {
	try {
		const bin = atob(data);
		const bytes = new Uint8Array(bin.length);
		for (let i = 0; i < bin.length; i++) bytes[i] = bin.charCodeAt(i);
		return bytes.length > 0 ? new Blob([bytes], { type: mime }) : null;
	} catch {
		return null;
	}
}

/**
 * synthesizeToAudio: the device voice's speech of `text` as a WAV blob, made on the device at the learner rate
 * (what Play the model sounds like), for the model's wave in Say it (#519). Null when it cannot be had: a browser
 * (the page's speech synthesis cannot be captured), an app without the call, no voice, an engine error, or text
 * that is empty or longer than SYNTH_MAX_TEXT. Nothing leaves the device.
 */
export async function synthesizeToAudio(text: string, lang: string): Promise<Blob | null> {
	const s = speech();
	const said = text.trim();
	if (s === null || said === '' || [...said].length > SYNTH_MAX_TEXT) return null;
	try {
		const r = await s.synthesize({ text: said, lang, rate: SPEECH_RATE });
		if (typeof r?.audio !== 'string' || r.audio === '') return null;
		return base64Blob(r.audio, typeof r.mime === 'string' && r.mime !== '' ? r.mime : 'audio/wav');
	} catch {
		return null;
	}
}

export interface VoiceSettingsReturn {
	/** Where the return is seen (the page visible again); default the page's document. */
	document?: VisibilitySource | null;
	/** Runs once the learner is back, after the cache was reset (a screen asks for the voices again). */
	onReturn?: () => void;
}

/**
 * openVoiceSettings opens Android's text-to-speech settings, where voice packs are installed. When the learner comes
 * back (the page is visible again) what was learned about the voices is forgotten (resetSpeechCache), so a voice
 * installed meanwhile shows without a reload; the shell forgets its own answers on the same return (#594). Then
 * `onReturn` runs. Nothing happens outside the shell or when no settings screen opened.
 */
export async function openVoiceSettings(options: VoiceSettingsReturn = {}): Promise<void> {
	const s = speech();
	if (s === null) return;
	const doc = options.document !== undefined ? options.document : typeof document === 'undefined' ? null : document;
	const back = (): void => {
		if (doc?.visibilityState !== 'visible') return;
		doc.removeEventListener('visibilitychange', back);
		resetSpeechCache();
		options.onReturn?.();
	};
	// Listening before the screen opens: the page may be hidden before the call answers.
	doc?.addEventListener('visibilitychange', back);
	try {
		await s.openVoiceSettings();
	} catch {
		// no settings screen: the hint text still names where to look
		doc?.removeEventListener('visibilitychange', back);
	}
}
