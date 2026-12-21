import { describe, expect, it } from 'vitest';

import fixture from '../../../../../../../docs/contracts/decks/system-deck-ids.json';
import type { DeckPack } from '#lib/api/deckPacks.ts';
import { ownedThemeDeckId, themeDecks, themeTarget, themeText } from './themeDecks';
import { copiedFrom } from './systemDecks';
import { flashcardsHref, parseFlashcardsRoute } from '../route';

const pack: DeckPack = {
	packId: 'ru-decks',
	name: 'Russian theme decks',
	version: '1',
	language: 'ru',
	license: 'CC BY 4.0',
	attribution: 'qinqin contributors',
	notice: '',
	decks: [
		{ id: 'numbers', title: { en: 'Numbers', de: 'Zahlen' }, note: {}, size: 55 },
		{ id: 'ff-de', title: { en: 'False friends for German speakers' }, note: { en: 'N' }, size: 29 }
	]
};

describe('theme deck ids contract (decks/system-deck-ids.json, kind theme)', () => {
	const cases = (fixture.cases as { kind: string; packId: string; deck?: string; id: string }[]).filter(
		(c) => c.kind === 'theme'
	);
	it('has theme cases', () => expect(cases.length).toBeGreaterThan(0));
	for (const c of cases) {
		it(`${c.packId} / ${c.deck}`, () => expect(ownedThemeDeckId(c.packId, c.deck ?? '')).toBe(c.id));
	}
});

describe('themeDecks', () => {
	it('lists the decks of the packs of the language, in pack order', () => {
		const decks = themeDecks([pack, { ...pack, packId: 'de-decks', language: 'de' }], 'ru');
		expect(decks.map((d) => d.deckId)).toEqual(['numbers', 'ff-de']);
		expect(decks[0]).toMatchObject({
			packId: 'ru-decks',
			packName: 'Russian theme decks',
			license: 'CC BY 4.0',
			size: 55
		});
	});

	it('shows the interface language title, else English', () => {
		expect(themeText({ en: 'Numbers', de: 'Zahlen' }, 'de')).toBe('Zahlen');
		expect(themeText({ en: 'Numbers', de: 'Zahlen' }, 'ja')).toBe('Numbers');
		expect(themeText({}, 'ja')).toBe('');
	});

	it('copies to an owned deck that names where it came from', () => {
		const [deck] = themeDecks([pack], 'ru');
		const target = themeTarget(deck, 'de');
		expect(target.id).toBe(ownedThemeDeckId('ru-decks', 'numbers'));
		expect(target.name).toBe('Zahlen · Russian theme decks');
		expect(target.source).toEqual({ type: 'level', packId: 'ru-decks', level: 'Numbers' });
		expect(copiedFrom(target.source)).toBe('ru-decks · Numbers');
	});
});

describe('the theme deck route', () => {
	it('round-trips', () => {
		const route = { view: 'system-theme' as const, packId: 'ru-decks', deckId: 'ff-de' };
		expect(flashcardsHref(route)).toBe('/flashcards/system/theme/ru-decks/ff-de');
		expect(parseFlashcardsRoute('system/theme/ru-decks/ff-de')).toEqual(route);
	});
});
