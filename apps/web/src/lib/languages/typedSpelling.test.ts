import { describe, expect, it } from 'vitest';
import { spelledOut, typesSpelledOut } from './typedSpelling';

describe('spelledOut', () => {
	it('writes German ä ö ü ß as ae oe ue ss', () => {
		expect(spelledOut('straße', 'de')).toBe('strasse');
		expect(spelledOut('fußgänger', 'de-AT')).toBe('fussgaenger');
		expect(spelledOut('schön', 'de')).toBe('schoen');
		expect(spelledOut('über', 'de')).toBe('ueber');
	});

	it('reads a decomposed umlaut as the letter', () => {
		expect(spelledOut('scho\u0308n', 'de')).toBe('schoen');
	});

	it('leaves other languages as they are', () => {
		expect(spelledOut('über', 'es')).toBe('über');
		expect(spelledOut('nǚ', 'zh')).toBe('nǚ');
		expect(spelledOut('straße', null)).toBe('straße');
		expect([
			typesSpelledOut('de'),
			typesSpelledOut('DE_ch'),
			typesSpelledOut('ja'),
			typesSpelledOut(undefined)
		]).toEqual([true, true, false, false]);
	});
});
