// The recording as a voice (audiobooks shelf, docs/contracts/audiobooks/README.md): read aloud of a LibriVox book
// plays the reader's own recording of each sentence instead of a machine voice. The server timed every word of the
// text on the recording (GET /api/library/audiobooks/{id}/timing); a sentence plays from its first word's start to
// its last word's end. Sentences that follow each other play on without a stop: the recording is left running for a
// moment after a sentence ends, and the next one goes on from there when it starts where the recording is.
import type { AudiobookChapterTiming } from '#lib/api/types.ts';
import type { SpeakAt, SpeakEnd, VoiceSource } from '#lib/audio/voice.ts';

/** Before a sentence's first word, at most this much of the recording plays too (the breath, the first sound). */
export const LEAD_MS = 120;
/** After its last word, at most this much (the word's fading end). */
export const TAIL_MS = 200;
/**
 * A next sentence that starts at most this far ahead of where the recording is goes on without a seek (the pause
 * between the two plays as the reader made it), and so does one that starts at most JOIN_BACK_MS behind it.
 */
export const JOIN_MS = 1500;
export const JOIN_BACK_MS = 200;
/** How long the recording runs on after a sentence, waiting for the next to go on. */
export const GRACE_MS = 250;
/** How often a playing sentence checks whether it reached its end. */
const TICK_MS = 30;

/** A word's time: [paragraph, start, end, startMs, endMs]. */
type Word = readonly [number, number, number, number, number];

/**
 * spanOf: where a sentence is on the chapter's recording: from its first word (less LEAD_MS, never before the word
 * ahead of it ends) to its last word (plus TAIL_MS, never after the next word starts), in milliseconds. null when no
 * timed word is in it (a heading the reader did not read).
 */
export function spanOf(words: readonly Word[], at: SpeakAt): { startMs: number; endMs: number } | null {
	let first = -1;
	let last = -1;
	for (let i = 0; i < words.length; i++) {
		const w = words[i];
		if (w[0] < at.p || (w[0] === at.p && w[2] <= at.start)) continue;
		if (w[0] > at.p || w[1] >= at.end) break;
		if (first < 0) first = i;
		last = i;
	}
	if (first < 0) return null;
	const before = first > 0 ? words[first - 1][4] : 0;
	const after = last + 1 < words.length ? words[last + 1][3] : Number.POSITIVE_INFINITY;
	const startMs = Math.max(before, words[first][3] - LEAD_MS, 0);
	const endMs = Math.max(startMs, Math.min(after, words[last][4] + TAIL_MS));
	return { startMs, endMs };
}

/** The media element the voice plays on (an HTMLAudioElement; a fake in tests). */
export interface RecordingElement {
	src: string;
	currentTime: number;
	playbackRate: number;
	readonly paused: boolean;
	play(): Promise<void>;
	pause(): void;
	addEventListener(type: 'error', fn: () => void): void;
	removeEventListener(type: 'error', fn: () => void): void;
}

export interface RecordingDeps {
	/** The chapter read aloud's timing, or null when it has none (it loads, or the book has no recording). */
	timing: () => AudiobookChapterTiming | null;
	/**
	 * What the element plays for the chapter read aloud: an object URL of its recording (fetched with the session's
	 * token: an audio element cannot send it). Rejects when the recording cannot be had.
	 */
	audio: () => Promise<string>;
	element?: () => RecordingElement;
	setTimer?: (fn: () => void, ms: number) => unknown;
	clearTimer?: (handle: unknown) => void;
}

/** recordingVoice: a voice source that plays a sentence's place on the book's recording (`at`); 'failed' without one. */
export function recordingVoice(deps: RecordingDeps): VoiceSource {
	const setTimer = deps.setTimer ?? ((fn, ms) => setTimeout(fn, ms));
	const clearTimer = deps.clearTimer ?? ((h) => clearTimeout(h as ReturnType<typeof setTimeout>));
	let el: RecordingElement | null = null;
	let tick: unknown = null;
	let grace: unknown = null;
	// The sentence playing: resolving it ends its speak.
	let current: ((end: SpeakEnd) => void) | null = null;
	// The latest speak (one waiting for the recording is dropped by a newer speak or a stop).
	let asked: object | null = null;

	const media = (): RecordingElement => (el ??= deps.element ? deps.element() : (new Audio() as RecordingElement));
	const stopTimers = (): void => {
		if (tick !== null) clearTimer(tick);
		if (grace !== null) clearTimer(grace);
		tick = null;
		grace = null;
	};
	const finish = (end: SpeakEnd): void => {
		const done = current;
		current = null;
		done?.(end);
	};
	const halt = (): void => {
		stopTimers();
		if (el && !el.paused) el.pause();
	};

	return {
		id: 'recording',
		canOpenSettings: false,
		openSettings: async () => undefined,
		async check() {
			if (!deps.timing()) return 'missing';
			try {
				await deps.audio();
				return 'ok';
			} catch {
				return 'missing';
			}
		},
		async speak(_text, _lang, rate, at) {
			finish('interrupted');
			const timing = deps.timing();
			const span = at && timing ? spanOf(timing.words, at) : null;
			if (!span) {
				halt();
				return 'failed';
			}
			const mine = {};
			asked = mine;
			let url: string;
			try {
				url = await deps.audio();
			} catch {
				return 'failed';
			}
			if (asked !== mine) return 'interrupted';
			const a = media();
			const running = grace !== null && !a.paused && a.src === url;
			if (tick !== null) clearTimer(tick);
			if (grace !== null) clearTimer(grace);
			tick = null;
			grace = null;
			return new Promise<SpeakEnd>((resolve) => {
				current = resolve;
				const onError = (): void => {
					a.removeEventListener('error', onError);
					halt();
					finish('failed');
				};
				a.addEventListener('error', onError);
				const watch = (): void => {
					tick = null;
					if (current !== resolve) return;
					if (a.currentTime * 1000 >= span.endMs) {
						a.removeEventListener('error', onError);
						// Leave it running a moment: a next sentence that starts here goes on without a stop.
						grace = setTimer(() => {
							grace = null;
							if (current === null && !a.paused) a.pause();
						}, GRACE_MS);
						finish('ended');
						return;
					}
					tick = setTimer(watch, TICK_MS);
				};
				a.playbackRate = rate;
				const ahead = span.startMs - a.currentTime * 1000;
				const near = ahead <= JOIN_MS && ahead >= -JOIN_BACK_MS;
				if (!(running && near)) {
					if (a.src !== url) a.src = url;
					a.currentTime = span.startMs / 1000;
				}
				a.play().then(
					() => {
						if (current === resolve) tick = setTimer(watch, TICK_MS);
					},
					() => {
						a.removeEventListener('error', onError);
						if (current !== resolve) return;
						halt();
						finish('failed');
					}
				);
			});
		},
		stop() {
			asked = null;
			halt();
			finish('interrupted');
		}
	};
}
