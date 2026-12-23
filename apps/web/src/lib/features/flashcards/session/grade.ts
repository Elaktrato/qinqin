// The grade step of a study session, kept out of the Svelte page so both
// session modes are covered by tests. A deck session grades a real card
// directly. A level session may be looking at a virtual item: its card
// does not exist until the first grade, so the card is created first and
// the review is recorded against the real id addCard returns. A creation
// failure must leave the queue untouched and record nothing.

import { errorText } from '#lib/api/apiErrors.ts';
import { t } from '#lib/i18n/index.ts';
import { storedWritten } from '#lib/languages/hanScript.ts';
import {
	GENERAL_DECK_ID,
	type AnswerEvent,
	type ReviewGrade,
	type ReviewMeta,
	type StudyCard,
	type StudyCardKind
} from '#lib/studycore/types.ts';

/** One queue item as both session modes represent it. */
export interface GradeableItem {
	cardId: string;
	entryId: number;
	virtual: boolean;
	card: StudyCard | null;
	/** Kind of the card a virtual item creates; vocab when absent. */
	kind?: StudyCardKind;
	/** Sentence a virtual item's card is about; defaults to the entry's first. */
	sentenceId?: number;
	/** Decks a virtual item's card joins; General when absent. */
	deckIds?: string[];
}

/** The entry data a virtual item needs to create its card. */
export interface GradeEntry {
	written: string;
	/** The entry's kind; a 'character' card gets an entryKind snapshot, and a sentence only on its sentence card (no example on the glyph's front). */
	kind?: string;
	sentences?: readonly { id: number }[];
}

/** The store write a virtual item needs; injected so tests stay pure. */
export type AddCard = (
	workspaceId: number,
	entryId: number,
	opts: {
		kind?: StudyCardKind;
		written?: string;
		entryKind?: 'character';
		sentenceId?: number;
		deckIds?: string[];
	}
) => Promise<StudyCard>;

/**
 * The event append a graded item needs; injected for the same reason. It
 * resolves with the recorded event (the session's Back names it, #131).
 */
export type RecordReview = (
	workspaceId: number,
	cardId: string,
	grade: ReviewGrade,
	mode: StudyCardKind,
	meta?: ReviewMeta
) => Promise<AnswerEvent | null | void>;

export interface GradeItemInput {
	item: GradeableItem;
	grade: ReviewGrade;
	workspaceId: number;
	/** Review mode; defaults to the card's (or virtual item's) kind. */
	mode?: StudyCardKind;
	meta?: ReviewMeta;
	/** Writes are workspace-scoped; a switch mid-grade must not happen. */
	currentWorkspaceId?: number | null;
	/** Required for virtual items; null means the entry is still loading. */
	entry?: GradeEntry | null;
	addCard: AddCard;
	recordReview: RecordReview;
}

export type GradeItemResult =
	| {
			ok: true;
			card: StudyCard;
			created: boolean;
			/** The recorded review event; absent when the recorder kept none. */
			review?: AnswerEvent;
	  }
	| { ok: false; error: string };

/**
 * gradeItem performs one grade transaction:
 *
 * - a workspace mismatch refuses before any write;
 * - a virtual item creates its card first (with the entry's written
 *   snapshot, its first sentence, and General as the deck) and records
 *   the review against the returned real id;
 * - a real item records directly;
 * - a creation failure records nothing and reports the error, so the
 *   caller can leave the item in the queue.
 */
export async function gradeItem({
	item,
	grade,
	workspaceId,
	mode,
	meta,
	currentWorkspaceId,
	entry,
	addCard,
	recordReview
}: GradeItemInput): Promise<GradeItemResult> {
	if (currentWorkspaceId !== undefined && currentWorkspaceId !== workspaceId) {
		return {
			ok: false,
			error: t('study.grade.workspaceChanged')
		};
	}

	if (!item.virtual) {
		if (item.card === null) {
			return { ok: false, error: t('study.grade.cardGone') };
		}
		const review = await recordReview(workspaceId, item.card.id, grade, mode ?? item.card.kind, meta);
		return { ok: true, card: item.card, created: false, ...(review ? { review } : {}) };
	}

	if (entry === undefined || entry === null) {
		return { ok: false, error: t('study.grade.stillLoading') };
	}

	const kind = item.kind ?? 'vocab';
	const isCharacter = entry.kind === 'character';
	let card: StudyCard;
	try {
		// The item's workspace (checked above), never the one selected now (#174).
		card = await addCard(workspaceId, item.entryId, {
			kind,
			// The stored form, never the shown one (inHanScript): cards keep what the dictionary stores.
			written: storedWritten(entry),
			...(isCharacter ? { entryKind: 'character' as const } : {}),
			// Only vocab (the example on its front; a character's front is the glyph alone) and sentence cards carry a
			// sentence; writing and tone cards never store one.
			sentenceId:
				kind === 'sentence' || (!isCharacter && kind === 'vocab')
					? (item.sentenceId ?? entry.sentences?.[0]?.id)
					: undefined,
			deckIds: item.deckIds ?? [GENERAL_DECK_ID]
		});
	} catch (err) {
		return {
			ok: false,
			error: errorText(err, t('study.grade.addFailed'))
		};
	}

	const review = await recordReview(workspaceId, card.id, grade, mode ?? kind, meta);
	return { ok: true, card, created: true, ...(review ? { review } : {}) };
}
