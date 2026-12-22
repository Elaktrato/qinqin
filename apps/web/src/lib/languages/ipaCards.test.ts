import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/settings/ipa-cards.json';
import {
	IPA_CARDS_DEFAULT,
	IPA_CARDS_KEY,
	IPA_CARDS_MODES,
	cardReadings,
	ipaCardsPatch,
	readIpaCards
} from './ipaCards';

type Settings = Record<string, unknown> | null;

// docs/contracts/settings/ipa-cards.json (#745): Show IPA on cards, one rule for every card.
describe('docs/contracts/settings/ipa-cards.json', () => {
	it('names the key, the modes and the default', () => {
		expect(IPA_CARDS_KEY).toBe(fixture.key);
		expect([...IPA_CARDS_MODES]).toEqual(fixture.modes);
		expect(IPA_CARDS_DEFAULT).toBe(fixture.default);
	});

	it.each(fixture.parse)('parse: $name', ({ settings, expect: want }) => {
		expect(readIpaCards(settings as Settings)).toBe(want);
	});

	it.each(fixture.readings)('readings: $name', ({ language, side, settings, readings, expect: want }) => {
		const given = readings.map((type, i) => ({ type, value: `v${i}` }));
		const shown = cardReadings(given, language, readIpaCards(settings as Settings), side as 'front' | 'back');
		expect(shown.map((r) => r.type)).toEqual(want);
	});

	it('writes one mode as a merge patch', () => {
		expect(ipaCardsPatch('never')).toEqual({ ipaCards: 'never' });
	});
});
