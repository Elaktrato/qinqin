import { describe, expect, it } from 'vitest';
import api from '../../../../../docs/contracts/shared-notes/api.json';
import { decodeWordNotes, WORD_NOTES_MAX } from './sharedNotes.ts';

// docs/contracts/shared-notes/api.json forWords (#364 part 2; compared with the server by contract_shared_notes_test.go).
describe('notes for your words', () => {
	it('decodes the answer unchanged and knows the cap', () => {
		expect(decodeWordNotes(api.forWords.answer)).toEqual(api.forWords.answer.notes);
		expect(WORD_NOTES_MAX).toBe(api.limits.maxForWords);
	});
	it('leaves out what is broken', () => {
		expect(decodeWordNotes(null)).toEqual([]);
		expect(decodeWordNotes({ notes: [{ id: 'x' }, null, { ...api.forWords.answer.notes[0], headword: 3 }] })).toEqual([
			{ ...api.forWords.answer.notes[0], headword: '' }
		]);
	});
});
