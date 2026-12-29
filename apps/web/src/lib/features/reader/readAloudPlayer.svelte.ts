// The read-aloud player (#232): speaks a plan of utterances one after the other through a voice source, with
// pause, resume, previous, next, speed and shadowing (the learner's turn after each sentence, readAloud.ts). The
// reader gives it the plan, draws the sentence it names (onSentence) and turns the chapter when it runs out
// (onChapterEnd). Voice, clock, timer and the screen-on hold are injected (tests use fakes).
import type { VoiceCheck, VoiceSource } from '#lib/audio/voice.ts';
import { DEFAULT_RATE, shadowPauseMs, type PlannedUtterance } from './readAloud';

/**
 * idle: nothing; checking: asking for a voice; speaking: plan[index] is being spoken; turn: the learner's turn after
 * plan[index] (shadowing); paused: stopped at plan[index]; turning: the chapter ended, the next one is loading;
 * problem: no voice, no speech at all, the voice failed, or nothing to read.
 */
export type AloudState = 'idle' | 'checking' | 'speaking' | 'turn' | 'paused' | 'turning' | 'problem';
export type AloudProblem = Exclude<VoiceCheck, 'ok'> | 'failed' | 'nothing';
/** How the last reading ended: stopped by the learner, the selection read, the book read to its end. */
export type AloudEnd = 'stopped' | 'selection' | 'book';

export interface AloudDeps {
	/** The voice source to speak with (asked at each start: the source may change, #301). */
	voice: () => VoiceSource;
	now?: () => number;
	setTimer?: (fn: () => void, ms: number) => unknown;
	clearTimer?: (handle: unknown) => void;
	/** Keeps the screen on until the returned function is called (native/awake.ts). */
	keepAwake?: () => () => void;
	/** The sentence to show as current (null: none). */
	onSentence?: (u: PlannedUtterance | null) => void;
	/** An open plan ran out at the chapter's end: true when the next chapter is on its way (continueWith follows). */
	onChapterEnd?: () => boolean;
}

export interface StartOptions {
	lang: string;
	/** The plan runs to the chapter's end (reading goes on into the next chapter); false for a selection. */
	openEnded: boolean;
}

const ACTIVE: ReadonlySet<AloudState> = new Set(['checking', 'speaking', 'turn', 'turning']);

/** Speaks a plan of utterances one after another, with pause, skip, speed and shadowing turns (#232). */
export class ReadAloudPlayer {
	state = $state<AloudState>('idle');
	problem = $state<AloudProblem | null>(null);
	ended = $state<AloudEnd | null>(null);
	plan = $state.raw<readonly PlannedUtterance[]>([]);
	index = $state(0);
	rate = $state(DEFAULT_RATE);
	shadowing = $state(false);
	/** The length of the learner's current turn, ms. */
	turnMs = $state(0);
	/** The voice source in use can open the system's voice settings. */
	canOpenSettings = $state(false);

	#deps: Required<Omit<AloudDeps, 'onSentence' | 'onChapterEnd'>> & Pick<AloudDeps, 'onSentence' | 'onChapterEnd'>;
	#voice: VoiceSource | null = null;
	#lang = '';
	#openEnded = false;
	// Every action takes a new token; an answer for an older one (a voice ending, a timer) is ignored.
	#token = 0;
	#timer: unknown = null;
	#release: (() => void) | null = null;
	#pauseAfterTurn = false;

	constructor(deps: AloudDeps) {
		this.#deps = {
			now: () => Date.now(),
			setTimer: (fn, ms) => setTimeout(fn, ms),
			clearTimer: (h) => clearTimeout(h as ReturnType<typeof setTimeout>),
			keepAwake: () => () => undefined,
			...deps
		};
	}

	/** The utterance at the index, if any. */
	get current(): PlannedUtterance | null {
		return this.plan[this.index] ?? null;
	}

	/** Not idle: the bar is shown. */
	get open(): boolean {
		return this.state !== 'idle';
	}

	#set(state: AloudState): void {
		this.state = state;
		if (ACTIVE.has(state)) this.#release ??= this.#deps.keepAwake();
		else {
			this.#release?.();
			this.#release = null;
		}
	}

	#cancel(): void {
		this.#token++;
		if (this.#timer !== null) this.#deps.clearTimer(this.#timer);
		this.#timer = null;
		if (this.state === 'speaking') this.#voice?.stop();
	}

	#show(): void {
		this.#deps.onSentence?.(this.current);
	}

	/** start reads `plan` from its first utterance, once a voice for `lang` is there. */
	async start(plan: readonly PlannedUtterance[], opts: StartOptions): Promise<void> {
		this.#cancel();
		const mine = this.#token;
		this.#lang = opts.lang;
		this.#openEnded = opts.openEnded;
		this.#pauseAfterTurn = false;
		this.plan = plan;
		this.index = 0;
		this.problem = null;
		this.ended = null;
		this.#deps.onSentence?.(null);
		this.#voice = this.#deps.voice();
		this.canOpenSettings = this.#voice.canOpenSettings;
		this.#set('checking');
		const check = await this.#voice.check(opts.lang);
		if (mine !== this.#token) return;
		if (check !== 'ok') return this.#fail(check);
		if (plan.length === 0) return this.#fail('nothing');
		this.#speak();
	}

	/** continueWith goes on with the next chapter's plan after onChapterEnd answered true. */
	continueWith(plan: readonly PlannedUtterance[]): void {
		if (this.state !== 'turning') return;
		this.#cancel();
		this.plan = plan;
		this.index = 0;
		if (this.#pauseAfterTurn) {
			this.#pauseAfterTurn = false;
			this.#set('paused');
			this.#show();
			return;
		}
		this.#speak();
	}

	#fail(problem: AloudProblem): void {
		this.problem = problem;
		this.#deps.onSentence?.(null);
		this.#set('problem');
	}

	#speak(): void {
		const u = this.current;
		if (!u) return this.#finish();
		const voice = this.#voice;
		if (!voice) return this.#fail('failed');
		this.#token++;
		const mine = this.#token;
		this.#set('speaking');
		this.#show();
		const started = this.#deps.now();
		void voice.speak(u.text, this.#lang, this.rate, u).then((end) => {
			if (mine !== this.#token) return;
			if (end === 'ended') this.#afterSentence(this.#deps.now() - started);
			else if (end === 'interrupted')
				this.#set('paused'); // another sound took the voice
			else this.#fail('failed');
		});
		// The next sentence gets ready while this one is spoken (an AI voice fetches its clip, #301).
		const next = this.plan[this.index + 1];
		if (next) voice.prepare?.(next.text, this.#lang);
	}

	#afterSentence(spokenMs: number): void {
		if (!this.shadowing) {
			this.index++;
			this.#speak();
			return;
		}
		const mine = this.#token;
		this.turnMs = shadowPauseMs(spokenMs);
		this.#set('turn');
		this.#timer = this.#deps.setTimer(() => {
			if (mine !== this.#token) return;
			this.#timer = null;
			this.index++;
			this.#speak();
		}, this.turnMs);
	}

	#finish(): void {
		this.#token++;
		if (this.#openEnded && this.#deps.onChapterEnd?.()) {
			this.#deps.onSentence?.(null);
			this.#set('turning');
			return;
		}
		this.#end(this.#openEnded ? 'book' : 'selection');
	}

	#end(how: AloudEnd): void {
		this.ended = how;
		this.problem = null;
		this.plan = [];
		this.index = 0;
		this.#deps.onSentence?.(null);
		this.#set('idle');
	}

	/** pause: speaking stops (resume says the sentence again); a pause in the learner's turn resumes with the next. */
	pause(): void {
		if (this.state === 'turning') {
			this.#pauseAfterTurn = true;
			return;
		}
		if (this.state !== 'speaking' && this.state !== 'turn') return;
		const wasTurn = this.state === 'turn';
		this.#cancel();
		if (wasTurn) this.index = Math.min(this.index + 1, this.plan.length);
		if (!this.current) return this.#finish();
		this.#set('paused');
		this.#show();
	}

	resume(): void {
		if (this.state === 'paused') this.#speak();
		else if (this.state === 'problem') void this.start(this.plan, { lang: this.#lang, openEnded: this.#openEnded });
	}

	/** toggle: the play/pause key and button (a problem tries again). */
	toggle(): void {
		if (this.state === 'speaking' || this.state === 'turn' || this.state === 'turning') this.pause();
		else this.resume();
	}

	stop(): void {
		if (this.state === 'idle') return;
		this.#cancel();
		this.#pauseAfterTurn = false;
		this.#end('stopped');
	}

	/** close: leaves without the "stopped" message (the reader left the book or the chapter). */
	close(): void {
		this.stop();
		this.ended = null;
	}

	#move(to: number): void {
		if (!['speaking', 'turn', 'paused'].includes(this.state)) return;
		const paused = this.state === 'paused';
		this.#cancel();
		this.index = Math.max(0, Math.min(to, this.plan.length));
		if (!this.current) return this.#finish();
		if (paused) {
			this.#show();
			return;
		}
		this.#speak();
	}

	next(): void {
		this.#move(this.index + 1);
	}

	previous(): void {
		this.#move(this.index - 1);
	}

	/** setRate: a sentence being spoken starts again at the new speed. */
	setRate(rate: number): void {
		if (rate === this.rate) return;
		this.rate = rate;
		if (this.state === 'speaking') {
			this.#cancel();
			this.#speak();
		}
	}

	/** setShadowing: from the next sentence on; switched off in the learner's turn, reading goes on at once. */
	setShadowing(on: boolean): void {
		this.shadowing = on;
		if (!on && this.state === 'turn') {
			this.#cancel();
			this.index++;
			this.#speak();
		}
	}

	/** openSettings opens the system's voice settings (the Android shell), where a missing voice is installed. */
	async openSettings(): Promise<void> {
		await (this.#voice ?? this.#deps.voice()).openSettings();
	}

	/** hidden: the page went out of sight (screen locked, another app or tab): pause where it is. */
	hidden(): void {
		this.pause();
	}
}
