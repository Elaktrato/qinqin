import { describe, expect, it } from 'vitest';
import { frInvariable, frPluralCandidates } from './frenchPlurals';

describe('frPluralCandidates', () => {
	it('offers -x and -s for -eau, -au, -eu and -ou, and the singular as a filler', () => {
		expect(frPluralCandidates('bateau', 'bateaux')).toEqual({
			errors: ['bateaux', 'bateaus'],
			fillers: ['bateau']
		});
		expect(frPluralCandidates('pneu', 'pneus')).toEqual({ errors: ['pneux', 'pneus'], fillers: ['pneu'] });
		expect(frPluralCandidates('bijou', 'bijoux')).toEqual({ errors: ['bijous', 'bijoux'], fillers: ['bijou'] });
	});

	it('offers -aux and -s for -al and -ail', () => {
		expect(frPluralCandidates('cheval', 'chevaux')).toEqual({
			errors: ['chevaux', 'chevals'],
			fillers: ['cheval', 'chevaus']
		});
		expect(frPluralCandidates('travail', 'travaux')?.errors).toEqual(['travaux', 'travails']);
	});

	it('asks a noun in -s, -x or -z only as its own plural', () => {
		expect(frPluralCandidates('bras', 'bras')).toEqual({ errors: ['brases', 'brax'], fillers: [] });
		expect(frPluralCandidates('voix', 'voix')).toEqual({ errors: ['voixs', 'voixes'], fillers: [] });
		expect(frPluralCandidates('nez', 'nez')).toEqual({ errors: ['nezs', 'nezes'], fillers: [] });
		expect(frPluralCandidates('bus', 'buses')).toBeNull();
	});

	it('asks an irregular plural and leaves out a regular -s noun', () => {
		expect(frPluralCandidates('œil', 'yeux')).toEqual({ errors: ['œils', 'œilx'], fillers: ['œil'] });
		expect(frPluralCandidates('chat', 'chats')).toBeNull();
		expect(frPluralCandidates('M.', 'MM.')).toBeNull();
	});

	it('takes a noun in -s, -x or -z listed without a plural as its own plural', () => {
		expect(frInvariable('souris')).toBe(true);
		expect(frInvariable('prix')).toBe(true);
		expect(frInvariable('chat')).toBe(false);
	});
});
