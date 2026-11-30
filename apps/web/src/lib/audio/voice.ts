// The speech layer for running text (#232 read aloud): a voice source speaks one utterance at a time at a speed and
// says how it ended. Today the only source is the device voice — the Android shell's text-to-speech (QinqinSpeech)
// or the page's speech synthesis. AI voices (#301) are another source with the same interface; read aloud does not
// care which one speaks. Single words and recordings stay with the shared player (player.ts).
import { nativeSpeech, openVoiceSettings, probeVoice, SPEECH_RATE, type NativeSpeech, type VoiceState } from '../native/speech';
import { deviceVoiceFor } from './player';

/** ok: it can speak the language; missing: no voice for it; unsupported: this platform can't speak at all. */
export type VoiceCheck = 'ok' | 'missing' | 'unsupported';
/** ended: spoken to the end; interrupted: stopped (by us or another sound); failed: the voice broke. */
export type SpeakEnd = 'ended' | 'interrupted' | 'failed';

export interface VoiceSource {
	/** 'device' (the AI voices of #301 add theirs). */
	readonly id: string;
	check(lang: string): Promise<VoiceCheck>;
	/** Speaks the text; a newer speak or a stop interrupts it. Never rejects. */
	speak(text: string, lang: string, rate: number): Promise<SpeakEnd>;
	stop(): void;
	/** The system settings where voices are installed can be opened (the Android shell). */
	readonly canOpenSettings: boolean;
	openSettings(): Promise<void>;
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
				const voice = synth && typeof SpeechSynthesisUtterance !== 'undefined' ? deviceVoiceFor(lang, synth.getVoices()) : null;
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
