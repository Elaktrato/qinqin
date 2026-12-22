// The journal list's statuses (#362, design §10 "Journal", JournalList board): what the stored review says of an
// entry — a draft (never reviewed), n corrections (its mistakes; suggestions are not corrections), all correct, or
// changed since the review (the text no longer has the hash the review was made for). Pure: the entries store keeps
// one ReviewSummary per entry it read; undefined means not read (the list reads the newest 40), and shows no status.

import { t } from '#lib/i18n/index.ts';
import { textHash } from './textHash';
import type { JournalEntry, Review } from './types';

export interface ReviewSummary {
	textHash: string;
	mistakes: number;
}

export type EntryStatus =
	{ kind: 'draft' } | { kind: 'corrections'; count: number } | { kind: 'allCorrect' } | { kind: 'changed' };

/** reviewSummary: what the list keeps of a review. A legacy note without a kind is a mistake (types.ts). */
export function reviewSummary(review: Pick<Review, 'textHash' | 'annotations'>): ReviewSummary {
	return { textHash: review.textHash, mistakes: review.annotations.filter((a) => a.kind !== 'suggestion').length };
}

/** entryStatus: null while unknown, a draft without a review, else from the review. */
export function entryStatus(
	entry: Pick<JournalEntry, 'text'>,
	summary: ReviewSummary | null | undefined
): EntryStatus | null {
	if (summary === undefined) return null;
	if (summary === null) return { kind: 'draft' };
	if (summary.textHash !== textHash(entry.text)) return { kind: 'changed' };
	return summary.mistakes > 0 ? { kind: 'corrections', count: summary.mistakes } : { kind: 'allCorrect' };
}

/** The list badge's text for an entry's status. */
export function entryStatusLabel(status: EntryStatus): string {
	switch (status.kind) {
		case 'draft':
			return t('journal.status.draft');
		case 'corrections':
			return t('journal.status.corrections', { count: status.count });
		case 'allCorrect':
			return t('journal.status.allCorrect');
		case 'changed':
			return t('journal.status.changed');
	}
}
