// How the study session loads the entries of its cards and prepares the next one (#486), drops an item that cannot
// be shown and resolves the queue's recordings. Split out of sessionController.svelte.ts (#477); the controller keeps
// the state and calls these with itself.
import { errorText } from '#lib/api/apiErrors.ts';
import { t } from '#lib/i18n/index.ts';
import { resolveAudio } from '#lib/api/audio.ts';
import { getEntryOrOffline } from '#lib/offline/fallback.ts';
import type { Entry } from '#lib/api/types.ts';
import { dropItem, rememberDrop, type FlowItem } from '#lib/features/flashcards/session/cardFlow.ts';
import { removeAt } from '#lib/features/flashcards/session/requeue.ts';
import type { StudySessionController } from './sessionController.svelte.ts';
import type { SessionDeps } from './sessionDeps.ts';
import { hasWordAudio, type Resolved } from './sessionResolve.ts';

/**
 * Loads an entry for the session once (the kept offline copy when the server is out of reach); an answer for an
 * older load is dropped.
 */
export async function loadEntry(c: StudySessionController, d: SessionDeps, entryId: number): Promise<void> {
	if (c.entries[entryId] !== undefined || d.book.pendingEntryId === entryId) return;

	const seq = d.book.requestSeq;
	d.book.pendingEntryId = entryId;
	c.entryError = '';
	try {
		// A word added offline has no saved entry page: the kept dictionaries' copy when the server cannot be reached.
		const entry = await getEntryOrOffline(entryId, (id) => d.session.offlineDictionaries.entry(id, d.session.user));
		if (seq !== d.book.requestSeq) return;
		c.entries = { ...c.entries, [entryId]: entry };
	} catch (err) {
		if (seq !== d.book.requestSeq) return;
		c.entryError = errorText(err, t('study.session.wordFailed'));
	} finally {
		if (seq === d.book.requestSeq && d.book.pendingEntryId === entryId) {
			d.book.pendingEntryId = null;
		}
	}
}

/** prefetchEntry loads the next card's entry ahead (#486), silently: the card's own load shows any error. */
export function prefetchEntry(c: StudySessionController, d: SessionDeps, entryId: number): void {
	if (c.entries[entryId] !== undefined || d.book.prefetching.has(entryId) || d.book.pendingEntryId === entryId)
		return;
	const seq = d.book.requestSeq;
	d.book.prefetching.add(entryId);
	getEntryOrOffline(entryId, (id) => d.session.offlineDictionaries.entry(id, d.session.user))
		.then(
			(entry) => {
				if (seq === d.book.requestSeq && c.entries[entryId] === undefined)
					c.entries = { ...c.entries, [entryId]: entry };
			},
			() => {
				// Loaded again (and its error shown) when the card comes up.
			}
		)
		.finally(() => d.book.prefetching.delete(entryId));
}

/**
 * takePrepared: the card prepared for this item and entry (#486), once; null when there is none, it was dropped
 * as ineligible (resolved again, so the usual path drops it) or the cards changed under a sentence or cloze card
 * (their sentence depends on the cards).
 */
export function takePrepared(
	c: StudySessionController,
	d: SessionDeps,
	item: FlowItem | undefined,
	entry: Entry | undefined
): Resolved | null {
	const prepared = d.book.prepared;
	if (item === undefined || entry === undefined || prepared === null) return null;
	if (prepared.item !== item || prepared.entry !== entry) return null;
	d.book.prepared = null;
	if (prepared.result === null) return null;
	if ((item.kind === 'sentence' || item.kind === 'cloze') && prepared.cards !== c.cards) return null;
	return prepared.result;
}

/**
 * dropIneligible removes an ineligible item (nothing is written); a
 * dropped companion is replaced by the next reserve companion while the
 * session's backfill bound lasts. A non-null `entry` that definitively
 * lacks what the kind needs (see `rememberDrop`) is ruled out in the
 * session's eligibility index: later plans and counts skip the word for
 * that kind. Failures that may be transient (a rejected resolution,
 * missing stroke data) are not.
 */
export function dropIneligible(c: StudySessionController, d: SessionDeps, item: FlowItem, entry: Entry | null): void {
	if (entry !== null && rememberDrop(item, item.written ?? entry.written, entry)) {
		d.session.eligibility.ruleOut(item.kind, item.entryId);
	}
	if (item.reshow !== undefined) {
		// A re-show that cannot be shown again is just skipped.
		c.queue = removeAt(c.queue, c.index);
		c.ensureEntry(c.queue[c.index]);
		return;
	}
	const next = dropItem({ queue: c.queue, reserve: c.reserve, backfillLeft: d.book.backfillLeft }, item.cardId);
	c.queue = next.queue;
	c.reserve = next.reserve;
	d.book.backfillLeft = next.backfillLeft;
	c.ensureEntry(c.queue[c.index]);
}

/**
 * Resolve the recordings of the whole queue once, for signed-in users:
 * one request per 200 entries. A failure only means no recordings; a
 * card never waits on it.
 */
export function prefetchAudio(c: StudySessionController, d: SessionDeps, seq: number): void {
	const ids = [...c.queue, ...c.reserve].filter(hasWordAudio).map((i) => i.entryId);
	if (!d.app.auth.token || ids.length === 0) {
		c.audioSettled = true;
		return;
	}
	void resolveAudio(d.session.caches.audio, ids).then((found) => {
		if (seq !== d.book.requestSeq) return;
		c.audioMap = found;
		c.audioSettled = true;
	});
}
