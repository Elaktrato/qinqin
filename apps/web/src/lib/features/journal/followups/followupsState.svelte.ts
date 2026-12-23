// The follow-ups of one entry's review or one conversation (#298), for the
// component that shows them, for its own lifetime: the document, which
// threads are open, the draft question and the pending turn id of each
// thread (so paging the phone sheet or switching notes keeps what was
// typed, and a retry reuses the turn id), and the busy and error state.
// Logic: followups.ts; routes: api.ts.

import { t } from '#lib/i18n/index.ts';
import { ApiError } from '#lib/api/client.ts';
import { aiErrorView } from '../aiErrors';
import type { PollOptions } from '../reviewPoll';
import { runAsk, type AskBody } from './api';
import {
	askableText,
	emptyFollowups,
	followupErrorText,
	lastAnswer,
	questionCount,
	questionsIn,
	threadFor
} from './followups';
import type { Followups, FollowupSource, Thread } from './types';

export interface FollowupsIo {
	load(): Promise<Followups | null>;
	ask(body: AskBody, signal: AbortSignal): Promise<Followups>;
	mark(annotationId: string, notMistake: boolean): Promise<Followups>;
	newTurnId(): string;
	/** Whether the learner hides a romanisation of the workspace language (asked of the model). */
	hideRomanisation(): boolean;
	pollOptions?: PollOptions;
}

export interface ThreadError {
	text: string;
	settingsLink: boolean;
}

/**
 * The follow-up threads of one review or conversation for the component's lifetime: drafts, open threads, busy and
 * error state.
 */
export class FollowupsState {
	doc = $state<Followups>(emptyFollowups('entry', ''));
	status = $state<'loading' | 'ready' | 'error'>('loading');
	/** The threads whose question field is shown, by annotation id. */
	open = $state<Record<string, boolean>>({});
	drafts = $state<Record<string, string>>({});
	busy = $state<Record<string, boolean>>({});
	errors = $state<Record<string, ThreadError | null>>({});
	/** What a screen reader hears when an answer arrives, in the thread last asked. */
	live = $state('');
	lastAsked = $state<string | null>(null);
	#io: FollowupsIo;
	#pending: Record<string, string> = {};
	#aborter = new AbortController();

	constructor(io: FollowupsIo, source: FollowupSource, sourceId: string) {
		this.#io = io;
		this.doc = emptyFollowups(source, sourceId);
	}

	/** load reads the document; a failure keeps the last one. */
	async load(): Promise<void> {
		try {
			const doc = await this.#io.load();
			if (this.#aborter.signal.aborted) return;
			if (doc) this.doc = doc;
			this.status = 'ready';
		} catch {
			if (!this.#aborter.signal.aborted) this.status = 'error';
		}
	}

	/** set takes a document the caller already has (another view's answer). */
	set(doc: Followups): void {
		this.doc = doc;
		this.status = 'ready';
	}

	thread(annotationId: string): Thread {
		return threadFor(this.doc, annotationId);
	}

	isNotMistake(annotationId: string): boolean {
		return this.doc.notMistakes.includes(annotationId);
	}

	threadQuestions(annotationId: string): number {
		return questionsIn(this.thread(annotationId));
	}

	documentQuestions(): number {
		return questionCount(this.doc);
	}

	/** The latest answer judged the learner's original fine. */
	originalOk(annotationId: string): boolean {
		return lastAnswer(this.thread(annotationId))?.originalOk === true;
	}

	toggle(annotationId: string, open?: boolean): void {
		// The field binds to the draft: it exists before the field shows.
		this.drafts[annotationId] ??= '';
		this.open[annotationId] = open ?? !this.open[annotationId];
	}

	/** ask sends the thread's draft; true when it was answered. */
	async ask(annotationId: string): Promise<boolean> {
		const text = askableText(this.drafts[annotationId] ?? '');
		if (text === '' || this.busy[annotationId]) return false;
		this.busy[annotationId] = true;
		this.errors[annotationId] = null;
		this.lastAsked = annotationId;
		this.live = t('journal.followup.thinking');
		const turnId = (this.#pending[annotationId] ??= this.#io.newTurnId());
		const body: AskBody = { annotationId, text, turnId, hideRomanisation: this.#io.hideRomanisation() };
		const signal = this.#aborter.signal;
		const r = await runAsk({ send: () => this.#io.ask(body, signal), reload: () => this.#io.load() }, turnId, {
			...this.#io.pollOptions,
			signal,
			onWaiting: () => (this.live = t('journal.followup.waiting'))
		});
		if (signal.aborted) return false;
		this.busy[annotationId] = false;
		if (r.doc) {
			this.doc = r.doc;
			delete this.#pending[annotationId];
			this.drafts[annotationId] = '';
			const answer = lastAnswer(threadFor(r.doc, annotationId));
			this.live = answer ? t('journal.followup.tutorSaid', { text: answer.text }) : '';
			return true;
		}
		// The turn id stays until the question is answered: a retry of a lost answer finds it stored.
		const code = r.error instanceof ApiError ? r.error.code : undefined;
		const view = aiErrorView(r.error, 'ideas');
		this.errors[annotationId] = { text: followupErrorText(code) ?? view.text, settingsLink: view.settingsLink };
		this.live = '';
		return false;
	}

	/** mark sets or clears "not a mistake"; false when it failed (the error is set). */
	async mark(annotationId: string, notMistake: boolean): Promise<boolean> {
		this.errors[annotationId] = null;
		try {
			this.doc = await this.#io.mark(annotationId, notMistake);
			return true;
		} catch {
			this.errors[annotationId] = { text: t('journal.followup.markFailed'), settingsLink: false };
			return false;
		}
	}

	dispose(): void {
		this.#aborter.abort();
	}
}

/** What the margin and the phone sheet need to show the threads of a source. */
export interface AskContext {
	state: FollowupsState;
	/** The text an annotation's answers are compared with (the entry's text, or the learner message). */
	textOf(annotationId: string): string;
	available: boolean | null;
	banner: string | null;
	providerNames: Map<string, string> | null;
}
