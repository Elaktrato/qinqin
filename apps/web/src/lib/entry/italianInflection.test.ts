import { describe, expect, it } from 'vitest';
import { negationOf } from './inflection';
import { tenseLabel } from './tenseLabels';

describe('Italian tables on the word page (Italian plan I6)', () => {
	it('negates the imperative with non and only for Italian', () => {
		expect(negationOf('it')).toBe('non');
		expect(negationOf('es')).toBe('');
	});

	it('names the tenses with their Italian names', () => {
		expect(tenseLabel('it', 'preterite')).toContain('passato remoto');
		expect(tenseLabel('it', 'future')).toContain('futuro');
		expect(tenseLabel('it', 'past')).toBe(tenseLabel('es', 'past'));
	});
});
