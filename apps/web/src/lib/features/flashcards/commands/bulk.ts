// Bulk card commands of the card browser (#305): one change applied to many
// cards. Each plans every row against the workspace's view once and pushes the
// writes in chunks of 200 (pushStudy), so 20,000 cards are 100 requests. They
// act on exactly the chosen cards and their stored duplicates (rowsOfKeys),
// never on a word's companions, and return the rows as they were for one undo
// (bulkRestore). A failure half way throws PartialCardsError with the rows
// that landed, so that part stays undoable.

import { errorText } from '#lib/api/apiErrors.ts';
import { t, type MessageKey } from '#lib/i18n/index.ts';
import { planningView, type StudyState } from '#lib/studycore/data.ts';
import { extraOf, studyDelete, studyWrite, type StudyWrite } from '#lib/studycore/plan.ts';
import { cardRow } from '#lib/studycore/rows.ts';
import { withSuspension } from '#lib/studycore/suspend.ts';
import { addTag, normalizeTag, removeTag } from '#lib/studycore/tags.ts';
import { GENERAL_DECK_ID, type StudyCard } from '#lib/studycore/types.ts';
import { PartialPushError } from '#lib/sync/push.ts';
import { pushStudy, requireWorkspaceArg } from '#lib/studycore/commands/write.ts';
import { PartialCardsError, rowsOfKeys } from './cards';
import { rescuedCard, type RescueChange } from '../rescue/rescue';

/**
 * The changes the bulk bar offers, and the card panel's leech rescues (`rest`, `restart`; rescue/rescue.ts). #303 adds
 * its cram session beside them (not a row write).
 */
export type BulkChange =
	| RescueChange
	| { type: 'move'; deckId: string }
	| { type: 'suspend'; at?: string }
	| { type: 'unsuspend' }
	| { type: 'reset'; at?: string }
	| { type: 'tag'; tag: string }
	| { type: 'untag'; tag: string }
	| { type: 'delete' };

export interface BulkOptions {
	/** Rows written so far and in all, after each chunk. */
	onProgress?: (done: number, total: number) => void;
}

const FAILED: Record<BulkChange['type'], MessageKey> = {
	move: 'study.store.moveFailed',
	suspend: 'study.store.updateFailed',
	unsuspend: 'study.store.updateFailed',
	reset: 'study.store.updateFailed',
	tag: 'study.store.updateFailed',
	untag: 'study.store.updateFailed',
	delete: 'study.store.deleteFailed',
	rest: 'study.store.updateFailed',
	restart: 'study.store.updateFailed'
};

function withTags(row: StudyCard, tags: string[]): StudyCard {
	const { tags: _old, ...rest } = row;
	void _old;
	return tags.length === 0 ? rest : { ...rest, tags };
}

/** nextOf: the row after the change, or null when it would not change. */
function nextOf(change: BulkChange, row: StudyCard, now: string): StudyCard | null {
	switch (change.type) {
		case 'move':
			return row.deckIds.length === 1 && row.deckIds[0] === change.deckId
				? null
				: { ...row, deckIds: [change.deckId] };
		case 'suspend':
			return row.suspended !== undefined ? null : withSuspension(row, { at: change.at ?? now, reason: 'manual' });
		case 'unsuspend':
			return row.suspended === undefined ? null : withSuspension(row, null);
		case 'reset':
			return { ...row, reset: { at: change.at ?? now } };
		case 'tag': {
			const tags = addTag(row.tags ?? [], change.tag);
			return tags.length === (row.tags ?? []).length ? null : withTags(row, tags);
		}
		case 'untag': {
			const tags = removeTag(row.tags ?? [], change.tag);
			return tags.length === (row.tags ?? []).length ? null : withTags(row, tags);
		}
		case 'delete':
			return row;
		case 'rest':
		case 'restart':
			return rescuedCard(row, change);
	}
}

/** push writes the planned rows in chunks; a failure keeps the rows that landed. */
async function pushPlanned(
	study: StudyState,
	workspaceId: number,
	planned: readonly { row: StudyCard; write: StudyWrite }[],
	failed: MessageKey,
	opts: BulkOptions
): Promise<void> {
	let done = 0;
	try {
		await pushStudy(
			study,
			workspaceId,
			planned.map((p) => p.write),
			{
				onProgress: (n, total) => {
					done = n;
					opts.onProgress?.(n, total);
				}
			}
		);
	} catch (err) {
		const landed = err instanceof PartialPushError ? err.done : done;
		throw new PartialCardsError(
			errorText(err, t(failed)),
			planned.slice(0, landed).map((p) => p.row),
			err
		);
	}
}

/**
 * bulkCards applies one change to the chosen cards (and their stored
 * duplicates) and returns the rows it changed as they were. Rows the change
 * would leave as they are are not written. A move needs General or a stored
 * deck; a tag must be one word (normalizeTag).
 */
export async function bulkCards(
	study: StudyState,
	workspaceId: number,
	ids: readonly string[],
	change: BulkChange,
	opts: BulkOptions = {}
): Promise<StudyCard[]> {
	requireWorkspaceArg(workspaceId, 'bulkCards');
	if ((change.type === 'tag' || change.type === 'untag') && normalizeTag(change.tag) === null) {
		throw new Error(`"${change.tag}" is not a tag`);
	}
	if (ids.length === 0) return [];
	const {
		data: { cards, decks },
		snapshot: snap
	} = await planningView(study, workspaceId);
	if (change.type === 'move' && change.deckId !== GENERAL_DECK_ID && !decks.some((d) => d.id === change.deckId)) {
		throw new Error(`deck "${change.deckId}" not found`);
	}
	const now = new Date(study.deps.now()).toISOString();
	const planned: { row: StudyCard; write: StudyWrite }[] = [];
	for (const row of rowsOfKeys(cards, ids)) {
		const next = nextOf(change, row, now);
		if (next === null) continue;
		const write =
			change.type === 'delete'
				? studyDelete(snap, 'cards', row.id)
				: studyWrite(snap, 'cards', cardRow(next, extraOf(snap, 'cards', row.id)));
		if (write !== null) planned.push({ row, write });
	}
	if (planned.length === 0) return [];
	await pushPlanned(study, workspaceId, planned, FAILED[change.type], opts);
	return planned.map((p) => p.row);
}

/**
 * bulkRestore writes rows back as they were (the toast's Undo), in chunks.
 * `revive` (the undo of a delete) brings tombstoned cards back; otherwise a
 * card deleted since is left deleted. A failure throws PartialCardsError
 * whose rows are the ones written.
 */
export async function bulkRestore(
	study: StudyState,
	workspaceId: number,
	rows: readonly StudyCard[],
	opts: { revive: boolean } & BulkOptions
): Promise<void> {
	requireWorkspaceArg(workspaceId, 'bulkRestore');
	if (rows.length === 0) return;
	let view;
	try {
		view = await planningView(study, workspaceId);
	} catch (err) {
		throw new PartialCardsError(errorText(err, t('study.store.undoFailed')), [], err);
	}
	const { snapshot: snap } = view;
	const live = new Set(view.data.cards.map((card) => card.id));
	const planned: { row: StudyCard; write: StudyWrite }[] = [];
	for (const row of rows) {
		if (!opts.revive && !live.has(row.id)) continue;
		const write = studyWrite(snap, 'cards', cardRow(row, extraOf(snap, 'cards', row.id)));
		if (write !== null) planned.push({ row, write });
	}
	if (planned.length === 0) return;
	await pushPlanned(study, workspaceId, planned, 'study.store.undoFailed', opts);
}
