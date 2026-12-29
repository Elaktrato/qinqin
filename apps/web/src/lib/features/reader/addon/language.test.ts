import { describe, expect, it } from 'vitest';
import { addonLanguage } from './language';

// The add-on's pages speak the browser's language when qinqin has a catalogue for it (#372).
describe('addonLanguage', () => {
	it('takes the first of the browser’s languages with a catalogue, else English', () => {
		expect(addonLanguage(['de-AT', 'en'])).toBe('de');
		expect(addonLanguage(['ja-JP'])).toBe('ja');
		expect(addonLanguage(['nl-NL', 'ja'])).toBe('ja');
		expect(addonLanguage(['nl-NL'])).toBe('en');
		expect(addonLanguage(['fr-FR', 'ja'])).toBe('fr');
		expect(addonLanguage([])).toBe('en');
	});
});
