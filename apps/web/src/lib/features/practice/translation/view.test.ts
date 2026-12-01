import { describe, expect, it } from 'vitest';
import { answerProblem, oneLine, tatoebaCredit } from './view';

describe('translation view', () => {
	it('credits a Tatoeba prompt like a pack sentence', () => {
		expect(tatoebaCredit({ id: 101, owner: 'ann', translationId: 201, translationOwner: 'ben' })).toEqual({
			source: 'Tatoeba',
			id: 101,
			owner: 'ann',
			url: 'https://tatoeba.org/en/sentences/show/101',
			translationId: 201,
			translationOwner: 'ben',
			translationUrl: 'https://tatoeba.org/en/sentences/show/201'
		});
		expect(tatoebaCredit({ id: 1, owner: '', translationId: 0, translationOwner: '' }).translationUrl).toBe('');
	});

	it('refuses an empty or too long answer and sends one line', () => {
		expect(answerProblem('  ')).not.toBe('');
		expect(answerProblem('我很好。')).toBe('');
		expect(answerProblem('好'.repeat(501))).not.toBe('');
		expect(oneLine(' 我很好。\n你呢？ ')).toBe('我很好。 你呢？');
	});
});
