import type { AudioClip } from '../api/audio';
import { nativeSpeech, type NativeSpeech } from '../native/speech';
import type { AiSpeech } from './aiVoice.svelte';

/** Which voices a speak may use (#301): the AI voice first when `ai`, then the device voice unless `device` is false. */
export interface SpeakVia {
	ai?: boolean;
	device?: boolean;
}

export interface Player {
	/**
	 * Plays the clips one after the other. A newer play, speak or stop ends
	 * this one (the promise then resolves false). Resolves true when the last
	 * clip ended. Rejects when a clip cannot be played, so the caller can fall
	 * back to the device voice.
	 * `rate` is the playback rate (0.75: slow playback, #229), the pitch kept; default 1.
	 */
	play(clips: AudioClip[], rate?: number): Promise<boolean>;
	/**
	 * Speaks text; false when nothing can speak it. With `via.ai` the AI voice (#301) is tried first and the device
	 * voice follows when it fails (unless `via.device` is false); without it, the device voice of lang. onEnd runs
	 * when the speech ends or is interrupted. `rate` scales the voice's normal rate (0.75: slow playback, #229);
	 * default 1.
	 */
	speak(text: string, lang: string, onEnd?: () => void, rate?: number, via?: SpeakVia): boolean;
	/** Stops whatever is playing, recordings and speech. */
	stop(): void;
	readonly playing: boolean;
}

/**
 * deviceVoiceFor picks the voice for a language code ("zh", "ja"): any voice
 * whose language starts with it, preferring zh-CN and ja-JP; null when the
 * device has none.
 */
export function deviceVoiceFor(lang: string, voices: SpeechSynthesisVoice[]): SpeechSynthesisVoice | null {
	const code = lang.toLowerCase().split(/[-_]/)[0];
	const norm = (v: SpeechSynthesisVoice) => v.lang.toLowerCase().replace('_', '-');
	const matching = voices.filter((v) => norm(v).split('-')[0] === code);
	const preferred = code === 'zh' ? 'zh-cn' : code === 'ja' ? 'ja-jp' : '';
	return matching.find((v) => norm(v) === preferred) ?? matching[0] ?? null;
}

/**
 * hasDeviceVoice: whether this device can speak `lang`. In the shell the Android engine answers (asked ahead by
 * probeVoice; unknown counts as no, so no button appears that might stay silent); in a browser the page's
 * voices do.
 */
export function hasDeviceVoice(
	lang: string,
	voices: SpeechSynthesisVoice[] = typeof speechSynthesis === 'undefined' ? [] : speechSynthesis.getVoices(),
	native: NativeSpeech | null = nativeSpeech()
): boolean {
	if (native !== null) return native.state(lang) === 'ok';
	return deviceVoiceFor(lang, voices) !== null;
}

/** aiClip is the clip the player plays for an AI voice's object URL (only `url` is read). */
export function aiClip(url: string): AudioClip {
	return { url, packId: '', license: '', attribution: '', source: 'ai' };
}

/** naturalClip is the clip the player plays for a natural-voice object URL (docs/contracts/speech/; only `url` is read). */
export function naturalClip(url: string): AudioClip {
	return { url, packId: '', license: '', attribution: '', source: 'natural' };
}

/**
 * createPlayer makes the shared player: one audio element, so two sounds can
 * never overlap. `make` builds the element (tests pass a fake), `synth` is the
 * speech synthesis to use (default the browser's, null for none).
 * `resolveSrc` turns a clip URL into what the element plays (the app fetches
 * the clip with the bearer token and passes an object URL; the default is
 * the URL itself). `readySrc` returns a source that is already available, or
 * null: when it is, `play` starts the element in the same tick as the call,
 * which Safari on iOS requires (play() must run inside the user's tap); the
 * first clip of a button whose clip was preloaded takes that path. An object
 * URL (`blob:`, an AI voice's clip) is played as it is. `native` is the shell's text-to-speech
 * (default: present only in the Android shell); it replaces `synth` there. `ai` is the session's AI voice (#301).
 */
export function createPlayer(
	make: () => HTMLAudioElement = () => new Audio(),
	synth: SpeechSynthesis | null | undefined = typeof speechSynthesis === 'undefined' ? null : speechSynthesis,
	resolveSrc: (clipUrl: string) => Promise<string> = (url) => Promise.resolve(url),
	readySrc: (clipUrl: string) => string | null = () => null,
	native: NativeSpeech | null = nativeSpeech(),
	ai: AiSpeech | null = null
): Player {
	let el: HTMLAudioElement | null = null;
	let abort: (() => void) | null = null;
	let busy = false;
	// The token of the sequence or utterance that is current; a newer call
	// replaces it, which is how a superseded loop knows to stop.
	let current: object | null = null;

	function cancel() {
		const a = abort;
		abort = null;
		a?.();
		el?.pause();
		synth?.cancel();
		native?.stop();
		busy = false;
	}

	// waitFor resolves when the element fires `ended`, rejects on `error`, and
	// resolves false when the sequence is cancelled.
	function waitFor(audio: HTMLAudioElement): Promise<boolean> {
		return new Promise((resolve, reject) => {
			const done = () => {
				cleanup();
				resolve(true);
			};
			const fail = () => {
				cleanup();
				reject(new Error('audio clip failed to play'));
			};
			const cleanup = () => {
				audio.removeEventListener('ended', done);
				audio.removeEventListener('error', fail);
				abort = null;
			};
			audio.addEventListener('ended', done);
			audio.addEventListener('error', fail);
			abort = () => {
				cleanup();
				resolve(false);
			};
		});
	}

	async function play(clips: AudioClip[], rate = 1): Promise<boolean> {
		cancel();
		if (clips.length === 0) return true;
		el ??= make();
		const audio = el;
		busy = true;
		const mine = {};
		current = mine;
		try {
			for (const clip of clips) {
				const src = clip.url.startsWith('blob:') ? clip.url : (readySrc(clip.url) ?? (await resolveSrc(clip.url)));
				if (current !== mine) return false;
				audio.src = src;
				// A new source resets the rate to the default one, so both are set after it.
				audio.defaultPlaybackRate = rate;
				audio.playbackRate = rate;
				audio.preservesPitch = true;
				const ended = waitFor(audio);
				try {
					await audio.play();
				} catch (e) {
					abort?.();
					await ended;
					throw e;
				}
				if (!(await ended)) return false; // cancelled by a newer call
			}
			return true;
		} finally {
			if (current === mine) {
				current = null;
				busy = false;
			}
		}
	}

	function speakDevice(text: string, lang: string, onEnd: (() => void) | undefined, rate: number): boolean {
		if (native !== null) {
			if (native.state(lang) !== 'ok') return false;
			cancel();
			busy = true;
			const mine = {};
			current = mine;
			const end = () => {
				if (current === mine) {
					current = null;
					busy = false;
				}
				onEnd?.();
			};
			void (rate === 1 ? native.speak(text, lang) : native.speak(text, lang, rate)).then(end, end);
			return true;
		}
		if (!synth || typeof SpeechSynthesisUtterance === 'undefined') return false;
		const voice = deviceVoiceFor(lang, synth.getVoices());
		if (!voice) return false;
		cancel();
		const u = new SpeechSynthesisUtterance(text);
		u.voice = voice;
		u.lang = voice.lang;
		u.rate = rate;
		busy = true;
		const mine = {};
		current = mine;
		const finish = () => {
			if (current === mine) {
				current = null;
				busy = false;
			}
		};
		const end = () => {
			finish();
			onEnd?.();
		};
		u.onend = end;
		u.onerror = end;
		synth.speak(u);
		return true;
	}

	// speakAi fetches the AI voice's clip and plays it on the element (rate × the learner's AI speed); a clip that
	// cannot be had or played cools the AI voice down and hands over to the device voice when allowed.
	// The AI speak in progress: a newer play, speak or stop clears it, so a late answer neither plays nor falls back.
	let aiToken: object | null = null;

	function speakAi(voice: AiSpeech, text: string, lang: string, onEnd: (() => void) | undefined, rate: number, device: boolean): void {
		cancel();
		busy = true;
		const mine = {};
		current = mine;
		aiToken = mine;
		const toDevice = (err: unknown) => {
			voice.failed(err, device);
			if (aiToken !== mine) return onEnd?.(); // stopped, or something newer plays: do not talk over it
			aiToken = null;
			if (current === mine) current = null;
			busy = false;
			if (!device || !speakDevice(text, lang, onEnd, rate)) onEnd?.();
		};
		voice.clip(text, lang).then(
			(url) => {
				if (aiToken !== mine) return onEnd?.();
				return play([aiClip(url)], rate * voice.speed).then(() => {
					if (aiToken === mine) aiToken = null;
					onEnd?.();
				}, toDevice);
			},
			toDevice
		);
	}

	return {
		get playing() {
			return busy;
		},
		play(clips, rate) {
			aiToken = null;
			return play(clips, rate);
		},
		speak(text, lang, onEnd, rate = 1, via = {}) {
			aiToken = null;
			const device = via.device !== false;
			if (via.ai && ai !== null && ai.usable(text, lang)) {
				speakAi(ai, text, lang, onEnd, rate, device);
				return true;
			}
			return device ? speakDevice(text, lang, onEnd, rate) : false;
		},
		stop() {
			aiToken = null;
			current = null;
			cancel();
		}
	};
}
