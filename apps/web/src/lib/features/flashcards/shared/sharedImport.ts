// Importing and updating a shared deck (#142, docs/contracts/shared-decks/merge.json): the server resolves the
// deck's words; this plans the copy into the deck `d-shr-<sourceId>` with the add-to-deck plan, keeps what the
// importer took out, flags with a tag what the author removed (never deleting it), and writes the deck row's
// `shared` member (kept in the row's extra) so the next update knows what the last import put in.

import type { ResolvedWord } from '#lib/api/sharedDecks.ts';
import { cardRow, deckRow, settingsRow, studyKey } from '#lib/studycore/rows.ts';
import { extraOf, studyWrite, type StudySnapshot, type StudyWrite } from '#lib/studycore/plan.ts';
import { addTag, hasTag, removeTag } from '#lib/studycore/tags.ts';
import type { Deck, OptInKind, StudyCard } from '#lib/studycore/types.ts';
import type { DeckSettings } from '#lib/studycore/deckSettings.ts';
import { addPlanRows, planAddToDeck, type AddItem } from '../decks/addToDeck';
import { cleanCardTypes, type DeckWord } from './deckFile';

export const SHARED_DECK_PREFIX = 'd-shr-';
export const FLAG_TAG = 'removed-by-author';

/**
 * The deck row's `shared` member: the source, its version, the entries the last import put in, the entries the
 * importer took out that this version no longer has (`keptOut`, so they stay out if the author brings them back)
 * and the entries whose `removed-by-author` tag this copy set (`flagged`); both absent when empty. The tag is per
 * card and one card can be in several shared decks: only the copy that flagged a card clears the tag, and only
 * once no other copy flags it.
 */
export interface SharedLink {
	sourceId: string;
	version: number;
	entryIds: number[];
	keptOut?: number[];
	flagged?: number[];
}

function entryList(v: unknown): number[] {
	return Array.isArray(v) ? v.filter((e): e is number => typeof e === 'number' && Number.isInteger(e) && e > 0) : [];
}

/** The id of the deck a shared deck is imported into, from the shared deck's source id. */
export function sharedDeckId(sourceId: string): string {
	return SHARED_DECK_PREFIX + sourceId;
}

/** sharedLinkOf reads a deck row's `shared` member from its extra; null when absent or malformed. */
export function sharedLinkOf(extra: Record<string, unknown> | undefined): SharedLink | null {
	const s = extra?.shared;
	if (typeof s !== 'object' || s === null) return null;
	const o = s as Record<string, unknown>;
	if (typeof o.sourceId !== 'string' || typeof o.version !== 'number' || !Array.isArray(o.entryIds)) return null;
	const keptOut = entryList(o.keptOut);
	const flagged = entryList(o.flagged);
	return {
		sourceId: o.sourceId,
		version: o.version,
		entryIds: entryList(o.entryIds),
		...(keptOut.length > 0 ? { keptOut } : {}),
		...(flagged.length > 0 ? { flagged } : {})
	};
}

export interface MergeCard {
	entryId: number;
	inDeck: boolean;
	tags: readonly string[];
}

export interface MergeInput {
	deck: { sourceId: string; version: number };
	words: readonly ResolvedWord[];
	previous: SharedLink | null;
	cards: readonly MergeCard[];
	/** The entries another live shared-deck copy lists in its `flagged`: their tag stays. */
	flaggedElsewhere?: readonly number[];
}

export interface MergeResult {
	added: number[];
	already: number[];
	keptOut: number[];
	flagged: number[];
	unflagged: number[];
	skipped: DeckWord[];
	shared: SharedLink;
}

/** planSharedMerge: the sets of merge.json, in deck order. */
export function planSharedMerge(input: MergeInput): MergeResult {
	const same = input.previous?.sourceId === input.deck.sourceId ? input.previous : null;
	const previous = new Set(same?.entryIds ?? []);
	const keptBefore = new Set(same?.keptOut ?? []);
	const flaggedBefore = new Set(same?.flagged ?? []);
	// Every entry an earlier import put in; one not in the deck now was taken out (or deleted) by the importer.
	const remembered = new Set([...previous, ...keptBefore, ...flaggedBefore]);
	const elsewhere = new Set(input.flaggedElsewhere ?? []);
	const inDeck = new Set<number>();
	const tagged = new Set<number>();
	for (const c of input.cards) {
		if (c.inDeck) inDeck.add(c.entryId);
		if (hasTag(c.tags, FLAG_TAG)) tagged.add(c.entryId);
	}
	const out: MergeResult = {
		added: [],
		already: [],
		keptOut: [],
		flagged: [],
		unflagged: [],
		skipped: [],
		shared: { sourceId: input.deck.sourceId, version: input.deck.version, entryIds: [] }
	};
	const matched = new Set<number>();
	for (const w of input.words) {
		if (w.entryId === null) {
			out.skipped.push({ written: w.written, reading: w.reading });
			continue;
		}
		const e = w.entryId;
		if (matched.has(e)) continue;
		matched.add(e);
		out.shared.entryIds.push(e);
		if (inDeck.has(e)) out.already.push(e);
		else if (remembered.has(e)) out.keptOut.push(e);
		else out.added.push(e);
		// Back in this version: this copy's flag goes, the tag too unless another copy still flags the card.
		if (flaggedBefore.has(e) && tagged.has(e) && !elsewhere.has(e)) out.unflagged.push(e);
	}
	const flagged = new Set<number>();
	for (const e of flaggedBefore) if (!matched.has(e)) flagged.add(e);
	for (const e of previous) {
		if (matched.has(e) || !inDeck.has(e) || flaggedBefore.has(e)) continue;
		flagged.add(e);
		// A card another copy tagged already gets no second write.
		if (!tagged.has(e)) out.flagged.push(e);
	}
	// Taken out and not in this version: remembered, so a later version bringing it back keeps it out.
	const keptOut = new Set<number>();
	for (const e of [...previous, ...keptBefore]) if (!matched.has(e) && !inDeck.has(e)) keptOut.add(e);
	if (keptOut.size > 0) out.shared.keptOut = [...keptOut];
	if (flagged.size > 0) out.shared.flagged = [...flagged];
	return out;
}

export interface ImportData {
	decks: Deck[];
	cards: StudyCard[];
	unreadable: Set<string>;
	deckSettings?: Record<string, DeckSettings>;
	knownAt: Map<string, string>;
	stored: StudySnapshot['stored'];
}

export interface ImportPlan {
	merge: MergeResult;
	deckId: string;
	/** True when the importer already has a copy of this source (an update). */
	update: boolean;
	/** The copy's version before this import (null: none). */
	fromVersion: number | null;
	/** The copy's `shared` member this plan started from (null: none, or another source). */
	previous: SharedLink | null;
	/** The deck row comes last: until it lands, the copy's link still names the version before. */
	writes: StudyWrite[];
}

/** What planSharedImport needs of a preview: the deck and its resolved words. */
export interface SharedImportSource {
	deck: { sourceId: string; version: number; name: string; cardTypes: string[] };
	words: readonly ResolvedWord[];
}

/**
 * planSharedImport plans the rows of an import (first or update) from the stored rows `raw`: the deck settings
 * with the deck's card kinds when the copy has none, the added cards (add-to-deck), the flag tags and, last, the
 * deck row with its new `shared` member. `opts.previous` replaces the stored link: a retry after the server applied
 * part of the plan (the deck row among it) plans from the link the first attempt started from, so a word that
 * never arrived is added, not taken for one the learner took out.
 */
export function planSharedImport(
	preview: SharedImportSource,
	raw: ImportData,
	now: Date,
	opts: { previous?: SharedLink | null } = {}
): ImportPlan {
	const deckId = sharedDeckId(preview.deck.sourceId);
	const existing = raw.decks.find((d) => d.id === deckId) ?? null;
	const storedExtra = extraOf(raw, 'decks', deckId);
	const previous = opts.previous !== undefined ? opts.previous : existing === null ? null : sharedLinkOf(storedExtra);
	const vocab = raw.cards.filter((c) => c.kind === 'vocab');
	const flaggedElsewhere: number[] = [];
	for (const d of raw.decks) {
		if (d.id === deckId || !d.id.startsWith(SHARED_DECK_PREFIX)) continue;
		flaggedElsewhere.push(...(sharedLinkOf(extraOf(raw, 'decks', d.id))?.flagged ?? []));
	}
	const merge = planSharedMerge({
		deck: preview.deck,
		words: preview.words,
		previous,
		cards: vocab.map((c) => ({ entryId: c.entryId, inDeck: c.deckIds.includes(deckId), tags: c.tags ?? [] })),
		flaggedElsewhere
	});
	const firstWord = new Map<number, ResolvedWord>();
	for (const w of preview.words) if (w.entryId !== null && !firstWord.has(w.entryId)) firstWord.set(w.entryId, w);
	const items: AddItem[] = merge.added.map((e) => {
		const w = firstWord.get(e)!;
		return {
			entryId: e,
			written: w.written,
			...(w.reading ? { reading: w.reading } : {}),
			...(w.character ? { entryKind: 'character' as const } : {})
		};
	});
	const target = { id: deckId, name: existing?.name ?? preview.deck.name };
	const plan = planAddToDeck({
		items,
		target,
		existingDeck: existing,
		rawCards: raw.cards,
		unreadable: raw.unreadable,
		now
	});
	const writes: StudyWrite[] = [];
	const cardTypes = cleanCardTypes(preview.deck.cardTypes) as OptInKind[];
	if (
		raw.deckSettings?.[deckId] === undefined &&
		cardTypes.length > 0 &&
		!raw.unreadable.has(studyKey('deckSettings', deckId))
	) {
		const w = studyWrite(raw, 'deckSettings', settingsRow({ deckId, cardTypes, extra: {} }));
		if (w !== null) writes.push(w);
	}
	// The cards of the add-to-deck plan (its deck row is written above, with the shared member).
	writes.push(...addPlanRows({ ...plan, deck: null }, raw));
	const flag = new Set(merge.flagged);
	const unflag = new Set(merge.unflagged);
	for (const card of vocab) {
		let tags: string[] | null = null;
		if (flag.has(card.entryId) && card.deckIds.includes(deckId)) tags = addTag(card.tags ?? [], FLAG_TAG);
		else if (unflag.has(card.entryId) && hasTag(card.tags, FLAG_TAG)) tags = removeTag(card.tags ?? [], FLAG_TAG);
		if (tags === null || raw.unreadable.has(studyKey('cards', card.id))) continue;
		const w = studyWrite(raw, 'cards', cardRow({ ...card, tags }, extraOf(raw, 'cards', card.id)));
		if (w !== null) writes.push(w);
	}
	// Last: a push that stops early leaves the link at the version before, so the next import plans the rest.
	if (!raw.unreadable.has(studyKey('decks', deckId))) {
		const deck: Deck = existing ?? { id: deckId, name: target.name, createdAt: now.toISOString() };
		const w = studyWrite(raw, 'decks', deckRow(deck, { ...storedExtra, shared: merge.shared }));
		if (w !== null) writes.push(w);
	}
	const same = previous?.sourceId === preview.deck.sourceId ? previous : null;
	return { merge, deckId, update: same !== null, fromVersion: same?.version ?? null, previous: same, writes };
}
