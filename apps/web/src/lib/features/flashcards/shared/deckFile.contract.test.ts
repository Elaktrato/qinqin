import { describe, expect, it } from 'vitest';
import fixture from '../../../../../../../docs/contracts/shared-decks/deck-file.json';
import { CARD_TYPES, LICENCES, LIMITS, parseDeckFile } from './deckFile';

describe('shared-decks/deck-file', () => {
	it('has the contract limits, licences and card kinds', () => {
		expect(fixture.rule).toBe('shared-decks/deck-file');
		expect(fixture.limits).toEqual(LIMITS);
		expect(fixture.licences).toEqual([...LICENCES]);
		expect(fixture.cardTypes).toEqual([...CARD_TYPES]);
	});
	for (const c of fixture.cases) {
		it(c.name, () => {
			const got = parseDeckFile(c.file);
			if (c.valid) expect(got).toEqual(c.expect);
			else expect(got).toBeNull();
		});
	}
});
