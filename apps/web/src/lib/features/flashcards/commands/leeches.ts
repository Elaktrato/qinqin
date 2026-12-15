// Leech commands (#66, docs/contracts/study/leeches.json): the rule's writes.
// markLeeches acts on given cards (the answer that reached the threshold);
// catchUpLeeches finds every card the rule acts on in a workspace's history
// (answers given offline, another device's failed write, a lowered threshold)
// and acts on them. Both plan against the planning view and act on each card's
// stored rows (the card and its duplicates, rowsOfKeys) only where the rule
// is still due there, so a card another device already marked is not written
// again; writes go in chunks (pushStudy). They return the rows as they were.

import { errorText } from '#lib/api/apiErrors.ts';
import { t } from '#lib/i18n/index.ts';
import { planningView, type StudyState } from '#lib/studycore/data.ts';
import {
	DEFAULT_LEECH_POLICY,
	leechDue,
	markedLeech,
	pendingLeeches,
	type LeechPolicy,
	type LeechTarget
} from '#lib/studycore/leech.ts';
import { extraOf, studyWrite, type StudyWrite } from '#lib/studycore/plan.ts';
import { cardKey } from '#lib/studycore/reviewParse.ts';
import { cardRow } from '#lib/studycore/rows.ts';
import type { ReviewEvent, StudyCard } from '#lib/studycore/types.ts';
import { PartialPushError } from '#lib/sync/push.ts';
import { pushStudy, requireWorkspaceArg } from '#lib/studycore/commands/write.ts';
import { cardFacts } from '../browse/facts';
import { PartialCardsError } from './cards';

/** lapsesByCard: each reviewed card's lapses (the card browser's rule, browse/facts.ts lapsesOf). */
export function lapsesByCard(reviews: readonly ReviewEvent[]): Map<string, number> {
	const out = new Map<string, number>();
	for (const [id, facts] of cardFacts(reviews)) out.set(id, facts.lapses);
	return out;
}

/**
 * markLeeches: the rule acts on each target (tag `leech`, the mark, with
 * `suspend` a leech suspension) on every stored row of its card key where it is
 * still due. Returns the rows it changed as they were (for Back's undo through
 * restoreCards); a failure throws PartialCardsError with the rows that landed.
 */
export async function markLeeches(
	study: StudyState,
	workspaceId: number,
	targets: readonly LeechTarget[],
	policy: LeechPolicy,
	opts: { at?: string } = {}
): Promise<StudyCard[]> {
	requireWorkspaceArg(workspaceId, 'markLeeches');
	if (targets.length === 0 || policy.action === 'off') return [];
	const {
		data: { cards },
		snapshot: snap
	} = await planningView(study, workspaceId);
	const at = opts.at ?? new Date(study.deps.now()).toISOString();
	const keyOf = (card: StudyCard): string => cardKey(card.kind, card.entryId, card.sentenceId);
	const byId = new Map(cards.map((card) => [card.id, card]));
	const lapsesOfKey = new Map<string, number>();
	for (const target of targets) {
		const card = byId.get(target.cardId);
		if (card !== undefined)
			lapsesOfKey.set(keyOf(card), Math.max(target.lapses, lapsesOfKey.get(keyOf(card)) ?? 0));
	}
	const planned: { row: StudyCard; write: StudyWrite }[] = [];
	for (const row of cards) {
		const lapses = lapsesOfKey.get(keyOf(row));
		if (lapses === undefined || !leechDue(policy, row, lapses)) continue;
		const write = studyWrite(
			snap,
			'cards',
			cardRow(markedLeech(policy, row, lapses, at), extraOf(snap, 'cards', row.id))
		);
		if (write !== null) planned.push({ row, write });
	}
	if (planned.length === 0) return [];
	let done = 0;
	try {
		await pushStudy(
			study,
			workspaceId,
			planned.map((p) => p.write),
			{ onProgress: (n) => void (done = n) }
		);
	} catch (err) {
		const landed = err instanceof PartialPushError ? err.done : done;
		throw new PartialCardsError(
			errorText(err, t('study.store.updateFailed')),
			planned.slice(0, landed).map((p) => p.row),
			err
		);
	}
	return planned.map((p) => p.row);
}

/** What the catch-up reads: a workspace's merged cards and review history (loadStudyData) and the policy. */
export interface LeechHistory {
	cards: readonly StudyCard[];
	reviews: readonly ReviewEvent[];
	leechPolicy?: LeechPolicy;
}

/**
 * catchUpLeeches acts on every card of the history the rule is due on and
 * returns those (none: nothing is read or written).
 */
export async function catchUpLeeches(
	study: StudyState,
	workspaceId: number,
	history: LeechHistory,
	opts: { at?: string } = {}
): Promise<LeechTarget[]> {
	const policy = history.leechPolicy ?? DEFAULT_LEECH_POLICY;
	const due = pendingLeeches(policy, history.cards, lapsesByCard(history.reviews));
	if (due.length === 0) return [];
	await markLeeches(study, workspaceId, due, policy, opts);
	return due;
}
