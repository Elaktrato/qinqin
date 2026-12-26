// The hands-free listening loop (/flashcards/listen): for each word of the playlist it says the word, waits the
// answer pause (the learner answers in their head), says the meaning, then optionally the word again and an example
// sentence with its translation, and goes on to the next word after a short gap. A new word's introduction has no
// answer pause: the word, its meaning, the word again. Pause stops the sound and holds the place; play starts the
// current word again from its beginning. Skip and Back move one word. Nothing is graded: hearing a word is not
// recalling it. A word played to its end is told to the page (heard), which leaves a new word as a new card.
//
// Every wait and every sound goes through the deps, so tests drive the loop with fake timers and a fake voice.

import type { AudioClip } from '#lib/api/audio.ts';
import type { ListenItem } from './playlist';
import type { SpokenMeaning, SpokenSentence } from './spoken';

/** The answer pauses the page offers, in seconds; the first is the default. */
export const ANSWER_PAUSES: readonly number[] = [3, 5, 8];
/** The gap between two words, and between a sentence and its translation, in milliseconds. */
export const GAP_MS = 1500;
/** A shorter gap between the meaning and what follows it. */
export const SHORT_GAP_MS = 700;

/** A word made ready to be read: what is shown, and what each step says. */
export interface PreparedWord {
	item: ListenItem;
	/** The written form shown on the page. */
	written: string;
	/** What the word step says, in the study language; its recordings play first when there are any. */
	word: { text: string; lang: string; clips: AudioClip[]; reading?: string };
	meaning: SpokenMeaning | null;
	sentence: SpokenSentence | null;
}

/** One thing to say: a text in a language, with the word's recordings and reading for the word step. */
export interface SayRequest {
	text: string;
	lang: string;
	clips?: AudioClip[];
	reading?: string;
}

export interface ListenOptions {
	/** The answer pause, in seconds. */
	pause: number;
	/** Say the word once more after its meaning. */
	repeatWord: boolean;
	/** Read an example sentence and its translation when the word has one. */
	sentences: boolean;
}

export interface ListenDeps {
	/** Makes a word ready (its entry, recordings and meaning); null when it cannot be read (it is skipped). */
	prepare(item: ListenItem): Promise<PreparedWord | null>;
	/** Says one thing; resolves when it ended or was stopped. */
	say(request: SayRequest): Promise<void>;
	/** Stops whatever is being said. */
	silence(): void;
	/** Resolves after ms, or at once when the signal aborts. */
	sleep(ms: number, signal: AbortSignal): Promise<void>;
	/** A word was played to its end (a skipped or paused one is not). */
	heard?(item: ListenItem): void;
}

export type ListenStatus = 'idle' | 'loading' | 'playing' | 'paused' | 'done';
/** The step of the current word: what is being said, or the answer pause. */
export type ListenPhase = 'word' | 'answer' | 'meaning' | 'again' | 'sentence' | 'translation' | 'gap';

export class ListenRunner {
	status = $state<ListenStatus>('idle');
	/** The index of the current word in the playlist. */
	index = $state(0);
	phase = $state<ListenPhase>('word');
	/** The current word once it is ready; null while it loads. */
	current = $state<PreparedWord | null>(null);
	/** How many words were played to their end (skipped ones not counted; a new word heard twice counts once). */
	heard = $state(0);

	readonly items: readonly ListenItem[];
	#deps: ListenDeps;
	#options: () => ListenOptions;
	#abort: AbortController | null = null;
	#prepared = new Map<number, Promise<PreparedWord | null>>();
	#heardEntries = new Set<number>();
	/** The index of a word played to its end whose gap before the next word was cut short by a pause. */
	#finished: number | null = null;

	constructor(items: readonly ListenItem[], deps: ListenDeps, options: () => ListenOptions) {
		this.items = items;
		this.#deps = deps;
		this.#options = options;
	}

	/** play starts the session, or the current word again after a pause. */
	play(): void {
		// A headset's play while playing must not start the word again.
		if (this.items.length === 0 || this.status === 'playing' || this.status === 'loading') return;
		if (this.status === 'done') {
			this.index = 0;
			this.heard = 0;
			this.#heardEntries.clear();
		}
		this.#start();
	}

	/** pause stops the sound and holds the current word. */
	pause(): void {
		if (this.status !== 'playing' && this.status !== 'loading') return;
		this.#halt();
		this.status = 'paused';
		// Paused while the word was loading: show it once it is ready.
		if (this.current === null) this.#showWhenReady(this.index);
	}

	/** toggle: pause while playing, play otherwise. */
	toggle(): void {
		if (this.status === 'playing' || this.status === 'loading') this.pause();
		else this.play();
	}

	/** next moves to the next word (and keeps playing if it was). */
	next(): void {
		this.#move(this.index + 1);
	}

	/** previous moves to the word before (the first word starts again). */
	previous(): void {
		this.#move(Math.max(0, this.index - 1));
	}

	/** stop ends the session where it is; the page is left. */
	stop(): void {
		this.#halt();
		this.status = this.status === 'done' ? 'done' : 'paused';
	}

	#move(to: number): void {
		// A finished session starts again only from Listen again (play), never from a headset's next or previous.
		if (this.status === 'done') return;
		const wasPlaying = this.status === 'playing' || this.status === 'loading';
		this.#halt();
		this.#finished = null;
		if (to >= this.items.length) {
			this.index = this.items.length - 1;
			this.status = 'done';
			return;
		}
		this.index = to;
		this.current = null;
		this.phase = 'word';
		if (wasPlaying) this.#start();
		else {
			this.status = 'paused';
			this.#showWhenReady(to);
		}
	}

	/** #showWhenReady shows the word at i once it is ready, if the session is still paused on it. */
	#showWhenReady(i: number): void {
		void this.#ready(i).then((word) => {
			if (this.index === i && this.current === null && this.status === 'paused') this.current = word;
		});
	}

	#halt(): void {
		this.#abort?.abort();
		this.#abort = null;
		this.#deps.silence();
	}

	#start(): void {
		this.#halt();
		if (this.#finished === this.index) this.index += 1;
		this.#finished = null;
		const abort = new AbortController();
		this.#abort = abort;
		void this.#run(abort.signal);
	}

	/** #ready: the word at i made ready once (the next one is asked ahead while the current one plays). */
	#ready(i: number): Promise<PreparedWord | null> {
		let p = this.#prepared.get(i);
		if (p === undefined) {
			const item = this.items[i];
			p = item === undefined ? Promise.resolve(null) : this.#deps.prepare(item).catch(() => null);
			this.#prepared.set(i, p);
			// A word that could not be made ready (offline for a moment) is asked again the next time.
			void p.then((word) => {
				if (word === null && this.#prepared.get(i) === p) this.#prepared.delete(i);
			});
		}
		return p;
	}

	async #run(signal: AbortSignal): Promise<void> {
		while (!signal.aborted) {
			const i = this.index;
			if (i >= this.items.length) {
				this.status = 'done';
				this.#abort = null;
				return;
			}
			this.status = 'loading';
			// The page never shows the last word, or its meaning, under the next one's number.
			if (this.current?.item !== this.items[i]) this.current = null;
			this.phase = 'word';
			const word = await this.#ready(i);
			if (signal.aborted) return;
			void this.#ready(i + 1);
			if (word === null) {
				this.index = i + 1;
				continue;
			}
			this.current = word;
			this.status = 'playing';
			if (!(await this.#playWord(word, signal))) return;
			this.#deps.heard?.(word.item);
			// Counted before the gap, and marked finished, so a pause in the gap resumes on the next word.
			this.#heardEntries.add(word.item.entryId);
			this.heard = this.#heardEntries.size;
			if (i + 1 >= this.items.length) {
				this.status = 'done';
				this.#abort = null;
				return;
			}
			this.#finished = i;
			this.phase = 'gap';
			await this.#deps.sleep(GAP_MS, signal);
			if (signal.aborted) return;
			this.#finished = null;
			this.index = i + 1;
		}
	}

	/** #playWord says one word's steps; false when the session was paused or moved on meanwhile. */
	async #playWord(word: PreparedWord, signal: AbortSignal): Promise<boolean> {
		const options = this.#options();
		const step = async (phase: ListenPhase, run: () => Promise<void>): Promise<boolean> => {
			this.phase = phase;
			await run();
			return !signal.aborted;
		};
		const say = (request: SayRequest) => () => this.#deps.say(request);
		const wait = (ms: number) => () => this.#deps.sleep(ms, signal);
		// A short pause inside the word keeps the step before it on the page ('gap' means the next word comes).
		const hold = async (ms: number): Promise<boolean> => {
			await this.#deps.sleep(ms, signal);
			return !signal.aborted;
		};
		const wordRequest: SayRequest = {
			text: word.word.text,
			lang: word.word.lang,
			clips: word.word.clips,
			...(word.word.reading ? { reading: word.word.reading } : {})
		};
		const intro = word.item.fresh?.step === 'intro';
		if (!(await step('word', say(wordRequest)))) return false;
		// A new word is not known yet: its meaning follows at once, and the word is always said again.
		if (intro) {
			if (!(await hold(SHORT_GAP_MS))) return false;
		} else if (!(await step('answer', wait(options.pause * 1000)))) return false;
		if (word.meaning !== null) {
			if (!(await step('meaning', say({ text: word.meaning.text, lang: word.meaning.lang })))) return false;
		}
		if (options.repeatWord || intro) {
			if (!(await hold(SHORT_GAP_MS))) return false;
			if (!(await step('again', say(wordRequest)))) return false;
		}
		const sentence = options.sentences ? word.sentence : null;
		if (sentence !== null) {
			if (!(await hold(SHORT_GAP_MS))) return false;
			if (!(await step('sentence', say({ text: sentence.text, lang: word.word.lang })))) return false;
			if (sentence.translation !== '') {
				if (!(await hold(SHORT_GAP_MS))) return false;
				const translation = { text: sentence.translation, lang: sentence.translationLang };
				if (!(await step('translation', say(translation)))) return false;
			}
		}
		return true;
	}
}
