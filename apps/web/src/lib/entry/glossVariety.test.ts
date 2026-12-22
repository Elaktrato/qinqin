import { describe, expect, it } from 'vitest';
import { glossVariety } from './glossVariety';

// The variety label of one sense (#745): English and German Wiktionary write it as a leading note, which pt-words keeps
// as text (Portuguese plan ruling P2.5); the word page shows it as a label in the interface language.
describe('glossVariety', () => {
	it.each([
		['(Brazil) bus', 'bus'],
		['(Brasilien) Bus', 'Bus'],
		['(Brazil, derogatory) prostitute', '(derogatory) prostitute'],
		['(Brasilien, abwertend) Prostituierte', '(abwertend) Prostituierte'],
		['(Brazilian) train', 'train'],
		['(brasilianisch) Zug', 'Zug'],
		['(Brazil; slang) cool', '(slang) cool']
	])('%s is Brazilian: %s', (gloss, text) => {
		expect(glossVariety(gloss)).toEqual({ brazil: true, text });
	});

	it.each([
		'bus',
		'(Portugal) bus',
		'(Portugal, Lissabon) kleiner, starker Kaffee',
		'Brazil nut',
		'a person from Brazil (Brazil)',
		'(not in Brazil) bus',
		'(colloquial) to come'
	])('%s is left as it is', (gloss) => {
		expect(glossVariety(gloss)).toEqual({ brazil: false, text: gloss });
	});
});
