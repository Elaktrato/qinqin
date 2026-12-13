import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/reader/sentence-sources.json';
import type { SentenceSource } from '#lib/api/types.ts';
import { sourceLabel, sourceText } from './sentenceSource';

describe('sentence source label (contract reader/sentence-sources.json)', () => {
	it('is version 1 of its rule', () => {
		expect(fixture.version).toBe(1);
		expect(fixture.rule).toBe('reader/sentence-sources');
	});
	for (const c of fixture.label) {
		it(`label: ${c.name}`, () => {
			const got = sourceLabel(c.source as SentenceSource);
			const time = got.time === null ? {} : { time: got.time };
			expect({ title: got.title, chapter: got.chapter, linked: got.href !== null, ...time }).toEqual(c.want);
		});
	}
	it('reads "From title, chapter n"', () => {
		expect(sourceText(fixture.label[0].source as SentenceSource)).toBe('From Book five, chapter 3');
		expect(sourceText(fixture.label[1].source as SentenceSource)).toBe('From an untitled book, chapter 1');
	});
	it('reads "From title, 10:05" for a line of a video (#470)', () => {
		const video = fixture.label.find((c) => 'time' in c.want)!;
		expect(sourceText(video.source as SentenceSource)).toBe('From 第一集, 10:05');
		expect(sourceText({ ...(video.source as SentenceSource), title: ' ' })).toBe('From an untitled text, 10:05');
	});
});
