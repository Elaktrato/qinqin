// The speech layer for running text (#232 read aloud): a voice source speaks one utterance at a time at a speed and
// says how it ended. The device voice — the Android shell's text-to-speech (QinqinSpeech) or the page's speech
// synthesis —, the AI voice (#301, its clips played on the shared player) and the server's natural voice
// (docs/contracts/speech/, its clips played the same way) are sources with the same interface; withFallback puts the
// AI voice first, the natural voice behind it and the device voice last (audio/ai-voice.json `order`). Read aloud does
// not care which one speaks.
// Single words and recordings stay with the shared player (player.ts).
import {
	nativeSpeech,
	openVoiceSettings,
	probeVoice,
	SPEECH_RATE,
	type NativeSpeech,
	type VoiceState
} from '../native/speech';
import type { AiSpeech } from './aiVoice.svelte';
import { NATURAL_VOICE_WAIT_MS, type NaturalSpeech } from './naturalVoice.svelte';
import { aiClip, deviceVoiceFor, naturalClip, type Player } from './player';

/** ok: it can speak the language; missing: no voice for it; unsupported: this platform can't speak at all. */
export type VoiceCheck = 'ok' | 'missing' | 'unsupported';
/** ended: spoken to the end; interrupted: stopped (by us or another sound); failed: the voice broke. */
export type SpeakEnd = 'ended' | 'interrupted' | 'failed';

export interface VoiceSource {
	/** 'device', 'ai' (#301) or 'natural' (the server's voice). */
	readonly id: string;
	check(lang: string): Promise<VoiceCheck>;
	/**
	 * Speaks the text; a newer speak or a stop interrupts it. Never rejects. `at` is where the text is in the chapter
	 * read aloud: a recording (an audiobook's) plays that place; every other source speaks the text.
	 */
	speak(text: string, lang: string, rate: number, at?: SpeakAt): Promise<SpeakEnd>;
	/** Gets the next utterance ready while one is spoken (the AI voice fetches its clip); optional. */
	prepare?(text: string, lang: string): void;
	stop(): void;
	/** The system settings where voices are installed can be opened (the Android shell). */
	readonly canOpenSettings: boolean;
	openSettings(): Promise<void>;
}

/** A sentence's place in a chapter: paragraph and code-point offsets [start, end). */
export interface SpeakAt {
	p: number;
	start: number;
	end: number;
}

/** How long a browser may take to list its voices before "none" is believed. */
const VOICES_WAIT_MS = 1500;

function waitForVoices(synth: SpeechSynthesis, waitMs: number): Promise<void> {
	if (synth.getVoices().length > 0) return Promise.resolve();
	return new Promise((resolve) => {
		const done = (): void => {
			clearTimeout(timer);
			synth.removeEventListener?.('voiceschanged', done);
			resolve();
		};
		const timer = setTimeout(done, waitMs);
		synth.addEventListener?.('voiceschanged', done);
	});
}

export interface DeviceVoiceDeps {
	/** The page's speech synthesis (default the browser's; null for none). */
	synth?: SpeechSynthesis | null;
	/** The shell's text-to-speech (default: present only in the Android shell); it replaces `synth` there. */
	native?: NativeSpeech | null;
	/** Asks the shell's engine for a language (default probeVoice). */
	probe?: (lang: string) => Promise<VoiceState>;
	/** Waits for the browser's voice list (default: until `voiceschanged`, at most 1.5 s). */
	voicesReady?: (synth: SpeechSynthesis) => Promise<void>;
	/** Opens the system's voice settings (default the shell's). */
	openSettings?: () => Promise<void>;
}

/** deviceVoice: the device's own text-to-speech as a voice source. */
export function deviceVoice(deps: DeviceVoiceDeps = {}): VoiceSource {
	const synth =
		deps.synth !== undefined ? deps.synth : typeof speechSynthesis === 'undefined' ? null : speechSynthesis;
	const native = deps.native !== undefined ? deps.native : nativeSpeech();
	const probe = deps.probe ?? probeVoice;
	const voicesReady = deps.voicesReady ?? ((s: SpeechSynthesis) => waitForVoices(s, VOICES_WAIT_MS));
	// The end of the utterance being spoken: stop() settles it as interrupted at once (some browsers report a
	// cancelled utterance as ended, or not at all).
	let settle: ((end: SpeakEnd) => void) | null = null;
	// A counter of utterances: the shell's answer for an older one is ignored.
	let seq = 0;

	const interruptCurrent = (): void => {
		const s = settle;
		settle = null;
		s?.('interrupted');
	};

	return {
		id: 'device',
		canOpenSettings: native !== null,
		openSettings: deps.openSettings ?? openVoiceSettings,
		async check(lang) {
			if (native !== null) {
				const state = await probe(lang).catch((): VoiceState => 'unknown');
				return state === 'ok' ? 'ok' : 'missing';
			}
			if (synth === null || typeof SpeechSynthesisUtterance === 'undefined') return 'unsupported';
			await voicesReady(synth);
			return deviceVoiceFor(lang, synth.getVoices()) ? 'ok' : 'missing';
		},
		speak(text, lang, rate) {
			interruptCurrent();
			const mine = ++seq;
			return new Promise<SpeakEnd>((resolve) => {
				let done = false;
				const end = (how: SpeakEnd): void => {
					if (done) return;
					done = true;
					if (settle === end) settle = null;
					resolve(how);
				};
				settle = end;
				if (native !== null) {
					// The source's rate is absolute (the browser's utterance rate); NativeSpeech scales the learner rate.
					native.speak(text, lang, rate / SPEECH_RATE).then(
						(spoken) => {
							if (mine !== seq) return end('interrupted');
							end(spoken ? 'ended' : native.state(lang) === 'missing' ? 'failed' : 'interrupted');
						},
						() => end('failed')
					);
					return;
				}
				const voice =
					synth && typeof SpeechSynthesisUtterance !== 'undefined'
						? deviceVoiceFor(lang, synth.getVoices())
						: null;
				if (!synth || !voice) return end('failed');
				const u = new SpeechSynthesisUtterance(text);
				u.voice = voice;
				u.lang = voice.lang;
				u.rate = rate;
				u.onend = () => end('ended');
				u.onerror = (e: SpeechSynthesisErrorEvent) =>
					end(e?.error === 'interrupted' || e?.error === 'canceled' ? 'interrupted' : 'failed');
				// Whatever else the page queued (a word played a moment ago) goes first. Only when there is something:
				// Chrome may drop an utterance spoken right after a needless cancel.
				if (synth.speaking || synth.pending) synth.cancel();
				synth.speak(u);
			});
		},
		stop() {
			seq++;
			interruptCurrent();
			if (native !== null) native.stop();
			else synth?.cancel();
		}
	};
}

/**
 * aiVoiceSource: the AI voice (#301) as a voice source. A sentence's clip is fetched (or found in the session's
 * slots) and played on the shared player at the read-aloud speed × the learner's AI speed; another sound on the
 * player interrupts it. A clip that cannot be had or played cools the AI voice down and answers `failed`, so
 * withFallback hands the sentence to the device voice (read aloud uses it whatever the fallback setting). Fetches run one after the other (the server has one speech
 * call in flight per learner): prepare queues the next sentence behind the current one.
 */
export function aiVoiceSource(ai: AiSpeech, player: Player): VoiceSource {
	let mine: object | null = null;
	let queue: Promise<unknown> = Promise.resolve();
	const fetchClip = (text: string, lang: string): Promise<string> => {
		const next = queue.then(() => ai.clip(text, lang));
		queue = next.catch(() => undefined);
		return next;
	};
	return {
		id: 'ai',
		canOpenSettings: false,
		openSettings: async () => undefined,
		async check(lang) {
			return ai.usable('', lang) ? 'ok' : 'missing';
		},
		prepare(text, lang) {
			if (ai.usable(text, lang)) void fetchClip(text, lang).catch(() => undefined);
		},
		async speak(text, lang, rate) {
			const token = {};
			mine = token;
			if (!ai.usable(text, lang)) return 'failed';
			let url: string;
			try {
				url = await fetchClip(text, lang);
			} catch (err) {
				if (mine !== token) return 'interrupted';
				mine = null;
				ai.failed(err, true);
				return 'failed';
			}
			if (mine !== token) return 'interrupted';
			try {
				const ended = await player.play([aiClip(url)], rate * ai.speed);
				return ended ? 'ended' : 'interrupted';
			} catch (err) {
				ai.failed(err, true);
				return 'failed';
			} finally {
				if (mine === token) mine = null;
			}
		},
		stop() {
			if (mine === null) return;
			mine = null;
			player.stop();
		}
	};
}

/** What read aloud needs of the natural voice: whether it speaks the language now, and its clips. */
export interface NaturalReader extends NaturalSpeech {
	/** Offered for the language, chosen, online, not cooling down (as far as the session knows). */
	usable(lang: string): boolean;
}

/**
 * naturalVoiceSource: the server's natural voice (docs/contracts/speech/) as a voice source. A sentence's clip is
 * asked for (or found in the session's slots) and played on the shared player at the read-aloud speed; another sound
 * on the player interrupts it. No clip (not offered, a refusal, the voice cooling down), no clip within
 * NATURAL_VOICE_WAIT_MS, or one that cannot be played answers `failed`, so withFallback hands the sentence to the
 * device voice. Requests run one after the other (the server has one speech call in flight per learner): prepare
 * queues the next sentence behind the current one. `wait` is a test seam (default the 4 s).
 */
export function naturalVoiceSource(
	natural: NaturalReader,
	player: Player,
	wait: number = NATURAL_VOICE_WAIT_MS
): VoiceSource {
	let mine: object | null = null;
	let queue: Promise<unknown> = Promise.resolve();
	const fetchClip = (text: string, sentenceLang: string): Promise<string | null> => {
		const next = queue.then(() => natural.speak({ lang: sentenceLang, text }));
		queue = next.catch(() => undefined);
		return next;
	};
	const inTime = (clip: Promise<string | null>): Promise<string | null> =>
		new Promise((resolve) => {
			const timer = setTimeout(() => resolve(null), wait);
			void clip.then(
				(url) => {
					clearTimeout(timer);
					resolve(url);
				},
				() => {
					clearTimeout(timer);
					resolve(null);
				}
			);
		});
	return {
		id: 'natural',
		canOpenSettings: false,
		openSettings: async () => undefined,
		async check(lang) {
			return natural.usable(lang) ? 'ok' : 'missing';
		},
		prepare(text, sentenceLang) {
			if (natural.usable(sentenceLang)) void fetchClip(text, sentenceLang);
		},
		async speak(text, sentenceLang, rate) {
			const token = {};
			mine = token;
			if (text.trim() === '' || !natural.usable(sentenceLang)) return 'failed';
			const url = await inTime(fetchClip(text, sentenceLang));
			if (mine !== token) return 'interrupted';
			if (url === null) {
				mine = null;
				return 'failed';
			}
			try {
				const ended = await player.play([naturalClip(url)], rate);
				return ended ? 'ended' : 'interrupted';
			} catch (err) {
				natural.failed(err);
				return 'failed';
			} finally {
				if (mine === token) mine = null;
			}
		},
		stop() {
			if (mine === null) return;
			mine = null;
			player.stop();
		}
	};
}

/**
 * withFallback speaks with `primary` (the AI voice) and hands an utterance it fails on to `fallback` (the device
 * voice); a check passes when either can speak. The system voice settings are the fallback's.
 */
export function withFallback(primary: VoiceSource, fallback: VoiceSource): VoiceSource {
	let seq = 0;
	return {
		id: primary.id,
		get canOpenSettings() {
			return fallback.canOpenSettings;
		},
		openSettings: () => fallback.openSettings(),
		async check(lang) {
			if ((await primary.check(lang)) === 'ok') return 'ok';
			return fallback.check(lang);
		},
		prepare(text, lang) {
			primary.prepare?.(text, lang);
		},
		async speak(text, lang, rate, at) {
			const mine = ++seq;
			// The place goes on only when there is one (a source without a recording never reads it).
			const place: [SpeakAt?] = at === undefined ? [] : [at];
			const end = await primary.speak(text, lang, rate, ...place);
			if (end !== 'failed') return end;
			if (mine !== seq) return 'interrupted';
			return fallback.speak(text, lang, rate, ...place);
		},
		stop() {
			seq++;
			primary.stop();
			fallback.stop();
		}
	};
}
