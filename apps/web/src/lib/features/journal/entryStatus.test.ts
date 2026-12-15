// The journal list's statuses (#362, JournalList board): from the stored review only — its annotations and the hash of
// the text it reviewed — never guessed.
import { describe, expect, it } from 'vitest';
import { entryStatus, entryStatusLabel, reviewSummary } from './entryStatus';
import { textHash } from './textHash';
import type { Annotation, Review } from './types';

const note = (kind?: Annotation['kind']): Annotation =>
	({
		id: 'n',
		quote: 'x',
		prefix: '',
		suffix: '',
		correction: 'y',
		explanation: '',
		category: '',
		kind
	}) as Annotation;
const review = (text: string, annotations: Annotation[]): Review =>
	({ textHash: textHash(text), annotations }) as Review;
const entry = (text: string) => ({ text });

describe('reviewSummary', () => {
	it('counts the mistakes (a legacy note without a kind is one), not the suggestions', () => {
		expect(reviewSummary(review('a', [note('mistake'), note(), note('suggestion')]))).toEqual({
			textHash: textHash('a'),
			mistakes: 2
		});
	});
});

describe('entryStatus', () => {
	it('unknown while the review was not read (past the newest 40): no status', () => {
		expect(entryStatus(entry('a'), undefined)).toBeNull();
	});

	it('a draft: never reviewed', () => {
		expect(entryStatus(entry('a'), null)).toEqual({ kind: 'draft' });
	});

	it('n corrections, all correct, changed since the review', () => {
		expect(entryStatus(entry('a'), reviewSummary(review('a', [note('mistake'), note('mistake')])))).toEqual({
			kind: 'corrections',
			count: 2
		});
		expect(entryStatus(entry('a'), reviewSummary(review('a', [note('suggestion')])))).toEqual({
			kind: 'allCorrect'
		});
		expect(entryStatus(entry('ab'), reviewSummary(review('a', [note('mistake')])))).toEqual({ kind: 'changed' });
	});

	it('labels in words', () => {
		expect(entryStatusLabel({ kind: 'draft' })).toBe('Draft');
		expect(entryStatusLabel({ kind: 'corrections', count: 1 })).toBe('1 correction');
		expect(entryStatusLabel({ kind: 'corrections', count: 3 })).toBe('3 corrections');
		expect(entryStatusLabel({ kind: 'allCorrect' })).toBe('All correct');
		expect(entryStatusLabel({ kind: 'changed' })).toBe('Changed since the review');
	});
});
