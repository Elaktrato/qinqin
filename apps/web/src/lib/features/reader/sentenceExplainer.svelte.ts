// Explain this sentence (docs/contracts/explain/README.md): the Reader's state for one explanation at a time. The
// selection bar and the lookup open it on the sentence around the selection or the word; ExplainSheet shows it. The
// answer is the learner's AI provider's, saved on the server, so opening the same sentence again costs nothing.
import { errorText } from '#lib/api/apiErrors.ts';
import { getAiStatus } from '#lib/api/ai.ts';
import { explainSentence, type SentenceExplanation } from '#lib/api/explain.ts';
import { getJournalSettings } from '#lib/features/journal/store.ts';
import { t } from '#lib/i18n/index.ts';

export interface ExplainerOptions {
	/** The sentence's language (the book's). */
	language: () => string;
	/** The lang attribute of the book's text (zh-Hans/zh-Hant select glyphs). */
	textLang?: () => string;
	/** The workspace whose journal explanation language the answer is written in; null is English. */
	workspaceId: () => number | null;
	/** The calls it makes (injected for tests). */
	ask?: typeof explainSentence;
	status?: typeof getAiStatus;
	settings?: typeof getJournalSettings;
}

export class SentenceExplainer {
	/** The sentence being explained; null while closed. */
	sentence = $state<string | null>(null);
	/** The lang attribute of the sentence's text, as the reader text has it. */
	textLang = $state('');
	/** The sentence's language, kept from the open: Ask again stays in it. */
	language = $state('');
	answer = $state.raw<SentenceExplanation | null>(null);
	busy = $state(false);
	error = $state('');
	/** Whether the learner's AI can answer (the AI status says available); the action shows only then. */
	available = $state(false);
	#opts: ExplainerOptions;
	/** Bumped on every open and close: an answer for an older request is dropped. */
	#asked = 0;
	/** Whether the last request asked anew: Try again repeats it as it was (a failed open never spends a call). */
	#lastAgain = false;

	constructor(opts: ExplainerOptions) {
		this.#opts = opts;
	}

	/** Reads the AI status once (signed out, offline or an old server: not available). */
	async check(): Promise<void> {
		try {
			this.available = (await (this.#opts.status ?? getAiStatus)()).available;
		} catch {
			this.available = false;
		}
	}

	open(sentence: string): void {
		const text = sentence.replace(/\s+/gu, ' ').trim();
		if (!text) return;
		this.sentence = text;
		this.textLang = this.#opts.textLang?.() ?? '';
		this.language = this.#opts.language();
		void this.#run(false);
	}

	/** Asks the provider anew (the saved answer is replaced). */
	again(): void {
		if (this.sentence !== null) void this.#run(true);
	}

	/** Repeats the last request after a failure: the saved answer is used when it was an open. */
	retry(): void {
		if (this.sentence !== null) void this.#run(this.#lastAgain);
	}

	close(): void {
		this.#asked++;
		this.sentence = null;
		this.answer = null;
		this.busy = false;
		this.error = '';
	}

	async #explanationLanguage(): Promise<string> {
		const ws = this.#opts.workspaceId();
		if (ws === null) return 'en';
		// A failed read is an error, not English: an answer in the wrong language would be paid for and saved.
		return (await (this.#opts.settings ?? getJournalSettings)(ws)).explanationLanguage;
	}

	async #run(again: boolean): Promise<void> {
		const mine = ++this.#asked;
		this.#lastAgain = again;
		const sentence = this.sentence;
		if (sentence === null) return;
		this.busy = true;
		this.error = '';
		if (!again) this.answer = null;
		try {
			const lang = await this.#explanationLanguage();
			const answer = await (this.#opts.ask ?? explainSentence)(this.language, sentence, lang, again);
			if (mine === this.#asked) this.answer = answer;
		} catch (err) {
			if (mine === this.#asked) this.error = errorText(err, t('reader.explain.failed'));
		} finally {
			if (mine === this.#asked) this.busy = false;
		}
	}
}
