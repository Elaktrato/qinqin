// One "Review" press of the journal editor (#593, split out of EntryEditor): save first, ask for the review, and
// when a proxy cut the answer, poll for the review the server still writes. The editor shows what this reports
// through the callbacks; nothing here reads the editor's state.

import { t } from '#lib/i18n/index.ts';
import { aiErrorView, type AiErrorView } from './aiErrors';
import { isEntryGone } from './editorLogic';
import { pollForReview, type PollOptions } from './reviewPoll';
import type { Review } from './types';

export interface ReviewRunDeps {
	/** Saves the entry first; false: the save failed. */
	flush(): Promise<boolean>;
	/** Asks the server for the review. */
	request(signal: AbortSignal): Promise<Review>;
	/** Reads the stored review (the poll after a cut answer). */
	stored(): Promise<Review | null>;
	/** The createdAt of the review on screen, or '' (the poll waits for a newer one); read once the save is done. */
	since(): string;
	signal: AbortSignal;
	/** The editor was destroyed: report nothing more. */
	destroyed(): boolean;
	/** The editor still shows the entry this run is for. */
	current(): boolean;
	busy(on: boolean): void;
	status(text: string): void;
	failure(view: AiErrorView | null): void;
	apply(review: Review): void;
	/** The entry no longer exists on the server. */
	gone(): void;
	/** Poll timing (tests inject the sleep). */
	poll?: PollOptions;
}

/** The failure shown when the save before a review failed. */
export function notSentView(): AiErrorView {
	return { text: t('journal.editor.notSent'), settingsLink: false, offlineInstead: false, poll: false };
}

/**
 * Runs one Review press: saves, asks for the review, and polls for it when a proxy cut the answer; reports only
 * through the deps.
 */
export async function runEntryReview(d: ReviewRunDeps): Promise<void> {
	d.failure(null);
	d.status('');
	if (!(await d.flush())) {
		d.failure(notSentView());
		return;
	}
	d.busy(true);
	d.status(t('journal.editor.reviewing'));
	const since = d.since();
	try {
		const r = await d.request(d.signal);
		if (d.current()) d.apply(r);
	} catch (err) {
		if (d.destroyed()) return;
		const view = aiErrorView(err, 'review');
		if (isEntryGone(err) && view.text === t('journal.ai.entryGone')) d.gone();
		if (view.poll) {
			d.status(t('journal.editor.stillWaiting'));
			const late = await pollForReview(d.stored, since, { ...d.poll, signal: d.signal });
			if (d.destroyed()) return;
			if (late) {
				if (d.current()) d.apply(late);
				return;
			}
		}
		d.status('');
		if (d.current()) d.failure(view);
	} finally {
		d.busy(false);
	}
}
