import { primaryLanguage } from '#lib/languages/primary.ts';
import type { AudioClip } from '../api/audio';
import { nativeSpeech, type NativeSpeech } from '../native/speech';
import type { AiSpeech } from './aiVoice.svelte';
import { NATURAL_VOICE_WAIT_MS, type NaturalSpeech, type SpeakRequest } from './naturalVoice.svelte';

/**
 * Which voices a speak may use (#301, docs/contracts/audio/ai-voice.json `order`): the AI voice first when `ai`, then
 * the server's natural voice whenever it may be asked (unless `natural` is false), then the device voice unless
 * `device` is false.
 */
export interface SpeakVia {
	ai?: boolean;
	device?: boolean;
	/** false: never the natural voice for this speak (docs/contracts/speech/). */
	natural?: boolean;
	/** The pinyin the natural voice reads the text with (a word's reading, lib/audio/cue.ts naturalRequest). */
	reading?: string;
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
	 * Speaks text; false when nothing can speak it. With `via.ai` the AI voice (#301) is tried first; then the server's
	 * natural voice when it may be asked (offered, chosen, online, not cooling down); then the device voice of lang
	 * (unless `via.device` is false). Each that fails hands over to the next. onEnd runs
	 * when the speech ends or is interrupted. `rate` scales the voice's normal rate (0.75: slow playback, #229);
	 * default 1.
	 */
	speak(text: string, lang: string, onEnd?: () => void, rate?: number, via?: SpeakVia): boolean;
	/** Stops whatever is playing, recordings and speech. */
	stop(): void;
	readonly playing: boolean;
}

/**
 * The region whose voice a language prefers when none is asked for: mainland Chinese, Japanese of Japan, and the
 * Portuguese taught, Portugal's (#735, Portuguese plan ruling 8.9: most devices list a Brazilian voice first), the
 * Spanish taught, Spain's (#207), Malaysia's Malay (#210), British English (English plan: an American voice still
 * speaks when the device has no British one, without a hint), Italy's Italian (a Swiss voice speaks it too) and France's
 * French (a Canadian, Belgian or Swiss voice speaks it when the device has none of France).
 */
const PREFERRED_REGION: Readonly<Record<string, string>> = {
	zh: 'cn',
	ja: 'jp',
	pt: 'pt',
	es: 'es',
	ms: 'my',
	en: 'gb',
	it: 'it',
	fr: 'fr'
};
/** The languages whose taught variety is a region's: another region's voice speaks the other variety (pt: Brazil; es: Latin America). */
const TAUGHT_REGION: Readonly<Record<string, string>> = { pt: 'pt', es: 'es' };

/** The region subtag of a language tag (zh-Hant-TW: tw), lower case; undefined when it names none. */
function regionOf(tag: string): string | undefined {
	return tag
		.toLowerCase()
		.split(/[-_]/)
		.slice(1)
		.find((p) => /^([a-z]{2}|\d{3})$/.test(p));
}

/**
 * deviceVoiceFor picks the voice for a language code ("zh", "ja") or a language with a region ("zh-TW", #568): any
 * voice whose language starts with the code, preferring one of the region asked for (zh-TW, zh-Hant-TW), then zh-CN,
 * ja-JP, pt-PT and es-ES; null when the device has none.
 */
export function deviceVoiceFor(lang: string, voices: SpeechSynthesisVoice[]): SpeechSynthesisVoice | null {
	const code = primaryLanguage(lang);
	const region = regionOf(lang);
	const tags = (v: SpeechSynthesisVoice) => v.lang.toLowerCase().split(/[-_]/);
	const matching = voices.filter((v) => tags(v)[0] === code);
	const preferred = PREFERRED_REGION[code] ?? '';
	const inRegion = (r: string | undefined) => (v: SpeechSynthesisVoice) =>
		r !== undefined && r !== '' && tags(v).slice(1).includes(r);
	return matching.find(inRegion(region)) ?? matching.find(inRegion(preferred)) ?? matching[0] ?? null;
}

/** taughtRegion: the region whose variety `lang` teaches (pt: Portugal), undefined for a language that names none. */
export function taughtRegion(lang: string): string | undefined {
	return TAUGHT_REGION[primaryLanguage(lang)];
}

/**
 * otherVariantTag: whether a voice of language tag `tag` speaks another variety than the one taught in `lang` (a
 * Brazilian voice for Portuguese, #735); false when the tag names no region or the language teaches no region's.
 */
export function otherVariantTag(lang: string, tag: string): boolean {
	const taught = taughtRegion(lang);
	const region = regionOf(tag);
	return taught !== undefined && region !== undefined && region !== taught;
}

/**
 * otherVariantVoice: whether the device voice that would speak `lang` is of another variety than the one taught (only
 * a Brazilian voice for Portuguese: Settings → Audio says so, plan ruling 8.9; it still speaks).
 */
export function otherVariantVoice(lang: string, voices: SpeechSynthesisVoice[]): boolean {
	const voice = deviceVoiceFor(lang, voices);
	return voice !== null && otherVariantTag(lang, voice.lang);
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
 * (default: present only in the Android shell); it replaces `synth` there. `ai` is the session's AI voice (#301),
 * `natural` the session's natural voice (the server's, docs/contracts/speech/): its clip comes from the session's
 * slots, so a clip Say it drew as the model's wave is the one Play the model plays.
 */
export function createPlayer(
	make: () => HTMLAudioElement = () => new Audio(),
	synth: SpeechSynthesis | null | undefined = typeof speechSynthesis === 'undefined' ? null : speechSynthesis,
	resolveSrc: (clipUrl: string) => Promise<string> = (url) => Promise.resolve(url),
	readySrc: (clipUrl: string) => string | null = () => null,
	native: NativeSpeech | null = nativeSpeech(),
	ai: AiSpeech | null = null,
	natural: NaturalSpeech | null = null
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
				const src = clip.url.startsWith('blob:')
					? clip.url
					: (readySrc(clip.url) ?? (await resolveSrc(clip.url)));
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

	// The voice speak in progress (the AI voice's or the natural voice's): a newer play, speak or stop clears it, so a
	// late answer neither plays nor falls back.
	let voiceToken: object | null = null;

	/** The step after the one that failed: the natural voice when it may be asked, else the device voice when allowed. */
	type Next = { natural: boolean; run: () => boolean };

	// speakAi fetches the AI voice's clip and plays it on the element (rate × the learner's AI speed); a clip that
	// cannot be had or played cools the AI voice down and hands over to the next step.
	function speakAi(
		voice: AiSpeech,
		text: string,
		lang: string,
		onEnd: (() => void) | undefined,
		rate: number,
		device: boolean,
		next: () => Next
	): void {
		cancel();
		busy = true;
		const mine = {};
		current = mine;
		voiceToken = mine;
		const toNext = (err: unknown) => {
			const after = next();
			// The notice names the device voice only when it is what speaks next.
			voice.failed(err, device && !after.natural);
			if (voiceToken !== mine) return onEnd?.(); // stopped, or something newer plays: do not talk over it
			voiceToken = null;
			if (current === mine) current = null;
			busy = false;
			if (!after.run()) onEnd?.();
		};
		voice.clip(text, lang).then((url) => {
			if (voiceToken !== mine) return onEnd?.();
			return play([aiClip(url)], rate * voice.speed).then(() => {
				if (voiceToken === mine) voiceToken = null;
				onEnd?.();
			}, toNext);
		}, toNext);
	}

	// speakNatural asks the natural voice for its clip (the session's slots first) and plays it on the element; no clip
	// (not offered, a refusal, offline: speak answers null and cools down itself), no clip within NATURAL_VOICE_WAIT_MS
	// (the request goes on and fills the slots for the next play) or one that cannot be played (a cool-down here) hands
	// over to the device voice when allowed.
	function speakNatural(
		voice: NaturalSpeech,
		req: SpeakRequest,
		onEnd: (() => void) | undefined,
		rate: number,
		device: boolean
	): void {
		cancel();
		busy = true;
		const mine = {};
		current = mine;
		voiceToken = mine;
		// Until the clip came or the wait ran out; whichever is first decides, once.
		let waiting = true;
		const toDevice = (): void => {
			if (voiceToken !== mine) return onEnd?.(); // stopped, or something newer plays
			voiceToken = null;
			if (current === mine) current = null;
			busy = false;
			if (!device || !speakDevice(req.text ?? '', req.lang, onEnd, rate)) onEnd?.();
		};
		const timer = setTimeout(() => {
			if (!waiting) return;
			waiting = false;
			toDevice();
		}, NATURAL_VOICE_WAIT_MS);
		void voice.speak(req).then((url) => {
			if (!waiting) return; // too late: the device voice spoke (or the speak was stopped) already
			waiting = false;
			clearTimeout(timer);
			if (voiceToken !== mine) return onEnd?.();
			if (url === null) return toDevice();
			return play([naturalClip(url)], rate).then(
				() => {
					if (voiceToken === mine) voiceToken = null;
					onEnd?.();
				},
				(err: unknown) => {
					voice.failed(err);
					toDevice();
				}
			);
		});
	}

	return {
		get playing() {
			return busy;
		},
		play(clips, rate) {
			voiceToken = null;
			return play(clips, rate);
		},
		speak(text, lang, onEnd, rate = 1, via = {}) {
			voiceToken = null;
			const device = via.device !== false;
			// After the AI voice: the natural voice when it may be asked now, else the device voice.
			const next = (): Next => {
				const voice = natural;
				const req: SpeakRequest = { lang, text, ...(via.reading ? { reading: via.reading } : {}) };
				// A clip already played this session plays again from the slots, also offline.
				if (
					via.natural !== false &&
					voice !== null &&
					text.trim() !== '' &&
					(voice.mayTry(lang) || (voice.cached?.(req) ?? false))
				) {
					return {
						natural: true,
						run: () => {
							speakNatural(voice, req, onEnd, rate, device);
							return true;
						}
					};
				}
				return { natural: false, run: () => device && speakDevice(text, lang, onEnd, rate) };
			};
			if (via.ai && ai !== null && ai.usable(text, lang)) {
				speakAi(ai, text, lang, onEnd, rate, device, next);
				return true;
			}
			return next().run();
		},
		stop() {
			voiceToken = null;
			current = null;
			cancel();
		}
	};
}
