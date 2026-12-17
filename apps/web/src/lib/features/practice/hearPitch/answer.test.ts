import { describe, expect, it } from 'vitest';
import { checkPitch, choicesOf } from './answer';

describe('choicesOf', () => {
	it('gives every downstep of the mora count with its kind and pattern', () => {
		expect(choicesOf(3)).toEqual([
			{ downstep: 0, kind: 'heiban', pattern: 'LHHH' },
			{ downstep: 1, kind: 'atamadaka', pattern: 'HLLL' },
			{ downstep: 2, kind: 'nakadaka', pattern: 'LHLL' },
			{ downstep: 3, kind: 'odaka', pattern: 'LHHL' }
		]);
	});
});

describe('checkPitch', () => {
	const hashi = { morae: ['は', 'し'], downsteps: [2] }; // 橋: odaka
	it('is right for a downstep the pack gives', () => {
		expect(checkPitch(2, hashi)).toEqual({ chosen: 2, correct: true, alike: false, grade: 3 });
		expect(checkPitch(1, { morae: ['は', 'し'], downsteps: [1, 0] })).toMatchObject({
			correct: true,
			alike: false
		});
	});
	it('counts heiban and odaka for each other, said alone they sound the same', () => {
		expect(checkPitch(0, hashi)).toEqual({ chosen: 0, correct: true, alike: true, grade: 3 });
		expect(checkPitch(2, { morae: ['は', 'し'], downsteps: [0] })).toMatchObject({ correct: true, alike: true });
	});
	it('is Again for any other pattern', () => {
		expect(checkPitch(1, hashi)).toEqual({ chosen: 1, correct: false, alike: false, grade: 1 });
		expect(checkPitch(1, { morae: ['さ', 'く', 'ら'], downsteps: [0] })).toMatchObject({ correct: false });
	});
});
