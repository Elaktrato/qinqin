import { describe, expect, it } from 'vitest';

import rowsFixture from '../../../../../docs/contracts/study/rows.json';
import lwwFixture from '../../../../../docs/contracts/study/lww.json';
import {
	STUDY_COLLECTIONS,
	activeOf,
	activeRow,
	bodyOf,
	cardOf,
	cardRow,
	deckOf,
	deckRow,
	foreignCard,
	identityOf,
	limitsOf,
	limitsRow,
	parseRow,
	sameBody,
	serializeRow,
	setOf,
	setRow,
	settingsOf,
	settingsRow,
	studyKey,
	type CardRow,
	type DeckRow,
	type DeckSettingsRow,
	type FsrsActiveRow,
	type FsrsSetRow,
	type LimitsRow,
	type StudyCollection
} from './rows';

interface RowsCase {
	name: string;
	collection: StudyCollection;
	valid: boolean;
	/** A card of a foreign kind (contract 61): valid on the server, protected and skipped here. */
	foreign?: boolean;
	row: Record<string, unknown>;
}

interface LwwCase {
	name: string;
	collection: StudyCollection;
	stored: { row: Record<string, unknown>; modifiedAt: string; deletedAt: string | null } | null;
	push: { updatedAt: string; deletedAt?: string; row: Record<string, unknown> };
	expect: 'applied' | 'skipped' | 'unchanged';
	storedAfter: { row: Record<string, unknown> } | null;
}

const meta = { workspaceId: 7, version: 1, updatedAt: '2026-11-12T10:00:00Z', deletedAt: null };

describe('study rows contract (docs/contracts/study/rows.json)', () => {
	it('names the six collections in wire order', () => {
		expect(STUDY_COLLECTIONS).toEqual(rowsFixture.collections);
	});

	for (const c of rowsFixture.cases as RowsCase[]) {
		it(`${c.collection}: ${c.name}`, () => {
			const parsed = parseRow(c.collection, structuredClone(c.row));
			if (!c.valid) {
				expect(parsed).toBeNull();
				expect(foreignCard(structuredClone(c.row))).toBe(false);
				return;
			}
			if (c.foreign === true) {
				// A valid row of a kind this version does not study (contract 61): not loaded, protected quietly.
				expect(parsed).toBeNull();
				expect(foreignCard(structuredClone(c.row))).toBe(true);
				return;
			}
			expect(foreignCard(structuredClone(c.row))).toBe(false);
			expect(parsed).not.toBeNull();
			// Encoding back gives the fixture row as JSON values.
			expect(JSON.parse(JSON.stringify(serializeRow(parsed!)))).toEqual(c.row);
			const identity = (rowsFixture.identity as Record<string, string>)[c.collection];
			const want = identity === '' ? '' : ((c.row[identity] as string | null) ?? '');
			expect(identityOf(c.collection, parsed!)).toBe(want);
		});
	}

	it("keeps a newer client's kinds in skipKinds and cardTypes through a read and a write (contract 61)", () => {
		const vocab = (rowsFixture.cases as RowsCase[])[0].row;
		const card = parseRow('cards', { ...vocab, skipKinds: ['tone', 'flash'] }) as CardRow;
		expect(card).not.toBeNull();
		const study = cardOf(card);
		expect(study.skipKinds).toEqual(['tone']);
		expect(study.keptSkipKinds).toEqual(['flash']);
		// An edit of the known kinds writes the foreign one back after them.
		expect(cardRow({ ...study, skipKinds: ['writing', 'tone'] }, card.extra).skipKinds).toEqual([
			'writing',
			'tone',
			'flash'
		]);
		expect(cardRow({ ...study, skipKinds: [] }, card.extra).skipKinds).toEqual(['flash']);
		const ds = (rowsFixture.cases as RowsCase[]).find((c) => c.collection === 'deckSettings' && c.valid)!.row;
		const settings = parseRow('deckSettings', { ...ds, cardTypes: ['cloze', 'flash'] }) as DeckSettingsRow;
		expect(settings).not.toBeNull();
		const s = settingsOf(settings);
		expect(s.cardTypes).toEqual(['cloze']);
		expect(s.keptCardTypes).toEqual(['flash']);
		expect(settingsRow({ ...s, cardTypes: ['reverse', 'cloze'] }).cardTypes).toEqual(['reverse', 'cloze', 'flash']);
		expect(settingsRow({ ...s, cardTypes: [] }).cardTypes).toEqual(['flash']);
	});

	it("a vocab card with a newer client's skip kind, a leech mark (#66) and other extra members loses nothing on write", () => {
		const vocab = (rowsFixture.cases as RowsCase[])[0].row;
		const extra = {
			leech: { at: '2026-11-30T09:00:00Z', lapses: 8 },
			suspended: { at: '2026-11-30T09:00:00Z', reason: 'leech' },
			futureMember: { x: 1 }
		};
		const row = parseRow('cards', { ...vocab, skipKinds: ['listening', 'flash'], extra }) as CardRow;
		expect(row).not.toBeNull();
		const card = cardOf(row);
		expect(card.skipKinds).toEqual(['listening']);
		expect(card.keptSkipKinds).toEqual(['flash']);
		expect(card.leech).toEqual({ at: '2026-11-30T09:00:00Z', lapses: 8 });
		// Moving the card (another deck) writes everything back: the foreign kind after the known ones, the mark,
		// the suspension and the member this version does not know.
		const written = cardRow({ ...card, deckIds: ['general', 'd2'] }, row.extra);
		expect(written.skipKinds).toEqual(['listening', 'flash']);
		expect(written.extra).toEqual(extra);
		expect(parseRow('cards', { ...written, workspaceId: 7, updatedAt: '2026-11-30T10:00:00Z' })).not.toBeNull();
		// Clearing the mark (the card is no leech any more) keeps the foreign kind.
		const cleared = cardRow({ ...card, leech: undefined }, row.extra);
		expect(cleared.skipKinds).toEqual(['listening', 'flash']);
		expect(cleared.extra).not.toHaveProperty('leech');
		expect(cleared.extra).toHaveProperty('futureMember');
	});

	it('never parses a row of an unknown collection', () => {
		expect(parseRow('card' as StudyCollection, (rowsFixture.cases as RowsCase[])[0].row)).toBeNull();
	});

	it('drops extra members a set typed member shadows (the server does too)', () => {
		const row = parseRow('cards', {
			...(rowsFixture.cases as RowsCase[])[0].row,
			extra: { kind: 'tone', written: 'kept while written is null', color: 'red' }
		}) as CardRow;
		expect(row.extra).toEqual({ written: 'kept while written is null', color: 'red' });
	});

	it('puts skipKinds in kind order', () => {
		const row = parseRow('cards', {
			...(rowsFixture.cases as RowsCase[])[0].row,
			skipKinds: ['tone', 'sentence']
		}) as CardRow;
		expect(row.skipKinds).toEqual(['sentence', 'tone']);
	});

	it('accepts a push row without version and deletedAt', () => {
		const { version: _v, deletedAt: _d, ...row } = (rowsFixture.cases as RowsCase[])[0].row;
		void _v;
		void _d;
		expect(parseRow('cards', row)).not.toBeNull();
	});
});

describe('lww.json row bodies', () => {
	for (const c of lwwFixture.cases as LwwCase[]) {
		it(`${c.collection}: ${c.name}`, () => {
			const bodies = [c.push.row, c.stored?.row, c.storedAfter?.row].filter(
				(b): b is Record<string, unknown> => b !== undefined
			);
			for (const body of bodies) {
				expect(parseRow(c.collection, { ...body, ...meta })).not.toBeNull();
			}
		});
	}

	it('sameBody finds the equal-content skips', () => {
		for (const c of lwwFixture.cases as LwwCase[]) {
			if (c.stored === null || c.stored.deletedAt !== null || c.push.deletedAt !== undefined) continue;
			const stored = parseRow(c.collection, { ...c.stored.row, ...meta })!;
			const pushed = parseRow(c.collection, { ...c.push.row, ...meta })!;
			// The server writes nothing for equal content ("unchanged", counted accepted).
			const equalSkip = c.expect === 'unchanged';
			expect(sameBody(stored, pushed), c.name).toBe(equalSkip);
		}
	});
});

describe('typed rows <-> study shapes', () => {
	const card = (rowsFixture.cases as RowsCase[]).find((c) => c.name === 'every optional member set')!;

	it('cardOf keeps only set members and cardRow writes every key', () => {
		const row = parseRow('cards', card.row) as CardRow;
		const study = cardOf(row);
		expect(study).toEqual({
			id: 'c-vocab-1201',
			kind: 'vocab',
			entryId: 1201,
			written: '你好',
			entryKind: 'character',
			skipKinds: ['writing', 'tone'],
			deckIds: ['general', '01JDECK0000000000000000001'],
			createdAt: '2026-11-10T08:00:00Z'
		});
		expect(cardRow(study)).toEqual(bodyOf(row));
		const bare = cardOf(parseRow('cards', (rowsFixture.cases as RowsCase[])[0].row) as CardRow);
		expect(bare).toEqual({
			id: 'c-vocab-1201',
			kind: 'vocab',
			entryId: 1201,
			deckIds: ['general'],
			createdAt: '2026-11-10T08:00:00Z'
		});
		expect(cardRow(bare, { color: 'red' })).toMatchObject({
			written: null,
			sentenceId: null,
			extra: { color: 'red' }
		});
	});

	it('a pinned reading lives in extra.reading (#346, docs/contracts/senses)', () => {
		const base = cardOf(parseRow('cards', (rowsFixture.cases as RowsCase[])[0].row) as CardRow);
		const pinned = cardOf({ ...cardRow(base), extra: { reading: 'māo', color: 'red' } });
		expect(pinned.reading).toBe('māo');
		expect(cardRow(pinned, { reading: 'máo', color: 'red' }).extra).toEqual({ reading: 'māo', color: 'red' });
		expect(cardOf({ ...cardRow(base), extra: { reading: 3 } }).reading).toBeUndefined();
		expect(cardOf({ ...cardRow(base), extra: { reading: '' } }).reading).toBeUndefined();
		expect('reading' in cardOf(cardRow(base))).toBe(false);
		expect(cardRow(base, { reading: 'shé' }).extra).toEqual({ reading: 'shé' });
	});

	it('extra passes through unchanged', () => {
		const withExtra = (rowsFixture.cases as RowsCase[]).find((c) => c.name.startsWith('extra members'))!;
		const row = parseRow('cards', withExtra.row) as CardRow;
		expect(row.extra).toEqual(withExtra.row.extra);
		expect(cardRow(cardOf(row), row.extra)).toEqual(bodyOf(row));
	});

	it('decks round-trip with every source variant', () => {
		for (const c of (rowsFixture.cases as RowsCase[]).filter((x) => x.collection === 'decks' && x.valid)) {
			const row = parseRow('decks', c.row) as DeckRow;
			expect(deckRow(deckOf(row), row.extra)).toEqual(bodyOf(row));
		}
	});

	it('deck settings keep their order and an unreadable one in extra', () => {
		for (const c of (rowsFixture.cases as RowsCase[]).filter((x) => x.collection === 'deckSettings' && x.valid)) {
			const row = parseRow('deckSettings', c.row) as DeckSettingsRow;
			const settings = settingsOf(row);
			expect(settings.extra).toEqual(row.extra);
			expect(settingsRow(settings)).toEqual(bodyOf(row));
		}
	});

	it('limitsOf maps null / {limit: null} / {limit: n} to absent / null / n', () => {
		const at = (n: unknown, r: unknown) =>
			parseRow('limits', { ...meta, deckId: null, new: n, reviews: r, extra: {} }) as LimitsRow;
		expect(limitsOf(at(null, null))).toEqual({});
		expect(limitsOf(at({ limit: null }, null))).toEqual({ new: null });
		expect(limitsOf(at({ limit: 0 }, { limit: 9999 }))).toEqual({ new: 0, reviews: 9999 });
		expect(limitsRow(null, {})).toEqual({ deckId: null, new: null, reviews: null, extra: {} });
		expect(limitsRow('general', { new: null, reviews: 5 })).toEqual({
			deckId: 'general',
			new: { limit: null },
			reviews: { limit: 5 },
			extra: {}
		});
	});

	it('FSRS sets: usable sets read, an unusable one is null; the active row', () => {
		for (const c of (rowsFixture.cases as RowsCase[]).filter((x) => x.collection === 'fsrsSets' && x.valid)) {
			const row = parseRow('fsrsSets', c.row) as FsrsSetRow;
			const set = setOf(row);
			expect(set).not.toBeNull();
			expect(setRow(set!, row.extra)).toEqual(bodyOf(row));
		}
		const valid = (rowsFixture.cases as RowsCase[]).find((x) => x.collection === 'fsrsSets' && x.valid)!;
		const wild = parseRow('fsrsSets', { ...valid.row, w: Array(21).fill(1000) }) as FsrsSetRow;
		expect(wild).not.toBeNull();
		expect(setOf(wild)).toBeNull();
		expect(activeRow('S1', '2026-11-12T10:00:00Z')).toEqual({
			setId: 'S1',
			changedAt: '2026-11-12T10:00:00Z',
			extra: {}
		});
		expect(
			activeOf(parseRow('fsrsActive', { ...meta, setId: null, changedAt: null, extra: {} }) as FsrsActiveRow)
		).toEqual({
			setId: null,
			changedAt: null
		});
	});

	it('studyKey', () => {
		expect(studyKey('cards', 'c-vocab-1')).toBe('cards:c-vocab-1');
		expect(studyKey('fsrsActive', '')).toBe('fsrsActive:');
	});
});
