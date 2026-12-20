import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/languages/stress.json';
import { foldStressYo, markStress, stripStress } from './stress';

// docs/contracts/languages/stress.json (#709): the Russian stress marks; the Go side (server/internal/lang/stress.go)
// reads the same cases.
describe('docs/contracts/languages/stress.json', () => {
	it.each(fixture.mark)('marks $in as $out, and leaves that as it is', ({ in: input, out }) => {
		expect(markStress(input)).toBe(out);
		expect(markStress(out)).toBe(out);
	});

	it.each(fixture.strip)('strips $in to $out', ({ in: input, out }) => {
		expect(stripStress(input)).toBe(out);
	});

	it.each(fixture.fold)('folds $in to $out', ({ in: input, out }) => {
		expect(foldStressYo(input)).toBe(out);
	});
});
