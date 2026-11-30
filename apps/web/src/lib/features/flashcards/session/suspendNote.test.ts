import { describe, expect, it } from 'vitest';
import { suspendedNote } from './suspendNote';

// The note after a suspend names the learner's Back key (#302, #306), not a fixed Z.
describe('suspendedNote', () => {
	it('names the default Back key', () => {
		expect(suspendedNote(['Z'])).toBe('Card suspended. Go Back (Z) to unsuspend it.');
	});

	it('names the learner’s own Back key', () => {
		expect(suspendedNote(['X'])).toBe('Card suspended. Go Back (X) to unsuspend it.');
	});

	it('leaves the key part out when Back has no key', () => {
		expect(suspendedNote([])).toBe('Card suspended. Go Back to unsuspend it.');
	});
});
