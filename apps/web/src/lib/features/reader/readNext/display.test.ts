import { describe, expect, it } from 'vitest';
import suggest from '../../../../../../../docs/contracts/readnext/suggest.json';
import { decodeReadNext } from './api';
import { bandText, candidateHref, figuresText, reasonText, whereText } from './display';

describe('read next rows', () => {
	const [book, gradedIn, gradedOut, course, single] = decodeReadNext(suggest.answer).candidates;

	it('figures', () => expect(figuresText({ percent: 94, newWords: 23 })).toBe('94% known · 23 new words'));
	it('one new word', () => expect(figuresText({ percent: 99, newWords: 1 })).toBe('99% known · 1 new word'));

	it('where each kind is from', () => {
		expect(whereText(book)).toBe('四 · chapter 4 of 11');
		expect(whereText(single)).toBe('Chapter 1 of 1');
		expect(whereText(gradedIn)).toBe('Graded reader · ≈ N4');
		expect(whereText(course)).toBe('Course · At the market');
	});

	it('where each opens', () => {
		expect(candidateHref(book)).toBe('/reader/book/12/3');
		expect(candidateHref(gradedIn)).toBe('/reader/book/31/0');
		if (gradedIn.kind !== 'graded') throw new Error('fixture order');
		expect(candidateHref({ ...gradedIn, graded: { ...gradedIn.graded, chapter: 3 } })).toBe('/reader/book/31/3');
		expect(candidateHref(gradedOut)).toBeNull();
		expect(candidateHref(course)).toBe('/courses/play/ja-course/u-market/reading');
	});

	it('the reasoning follows the target', () => {
		expect(reasonText(95)).toContain('one new word in 20');
		expect(reasonText(90)).toContain('one new word in 10');
	});

	it('bands outside the target are named', () => {
		expect(bandText('right')).toBe('');
		expect(bandText('hard')).not.toBe('');
		expect(bandText('easy')).not.toBe('');
	});
});
