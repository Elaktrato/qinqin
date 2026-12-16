import { describe, expect, it } from 'vitest';
import type { SearchHit } from '#lib/api/types.ts';
import { firstGloss, firstGlossOf } from './rowText';

function hit(over: Partial<SearchHit> = {}): SearchHit {
	return {
		id: 1,
		language: 'zh',
		kind: 'word',
		written: '勤奋',
		readings: [],
		attrs: {},
		radicalId: null,
		source: 'written',
		glosses: [
			{ dictionaryId: 1, gloss: 'diligent' },
			{ dictionaryId: 2, gloss: 'hard-working' }
		],
		levels: [{ scheme: 'HSK', level: '5' }],
		...over
	};
}

describe('rowText (#104)', () => {
	it('firstGloss skips hidden dictionaries and returns "" when all are hidden', () => {
		expect(firstGloss(hit(), new Set())).toBe('diligent');
		expect(firstGloss(hit(), new Set([1]))).toBe('hard-working');
		expect(firstGloss(hit(), new Set([1, 2]))).toBe('');
		expect(firstGloss(hit({ glosses: [] }), new Set())).toBe('');
	});
});

describe('rowText: the dictionary order', () => {
	it('firstGloss follows the order: a Spanish dictionary first gives the Spanish meaning', () => {
		const h = hit({
			glosses: [
				{ dictionaryId: 1, gloss: 'school' },
				{ dictionaryId: 2, gloss: 'escuela' }
			]
		});
		expect(firstGloss(h, new Set(), [2, 1])).toBe('escuela');
		expect(firstGloss(h, new Set([2]), [2, 1])).toBe('school');
		expect(firstGlossOf(h, new Set(), [2])?.dictionaryId).toBe(2);
		expect(firstGloss(h, new Set())).toBe('school');
	});
});
