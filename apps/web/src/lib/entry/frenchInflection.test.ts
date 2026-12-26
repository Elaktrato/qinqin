import { describe, expect, it } from 'vitest';
import { pronounsOf } from './inflection';
import { tenseLabel } from './tenseLabels';

describe('French tables on the word page', () => {
	it('names the persons with the French pronouns, je and j’ together', () => {
		expect(pronounsOf('fr')['1s']).toBe("je/j'");
		expect(pronounsOf('fr-FR')['3p']).toBe('ils/elles');
	});

	it('names the tenses with their French names', () => {
		expect(tenseLabel('fr', 'preterite')).toContain('passé simple');
		expect(tenseLabel('fr', 'future')).toContain('futur simple');
		expect(tenseLabel('fr', 'present-subjunctive')).toContain('subjonctif présent');
		expect(tenseLabel('fr', 'past')).toBe(tenseLabel('es', 'past'));
	});
});
