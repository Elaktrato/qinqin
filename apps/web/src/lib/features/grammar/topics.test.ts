import { describe, expect, it } from 'vitest';
import openjlpt from '../../../../../../plugins/data/ja-grammar-openjlpt/lessons.json';
import { KNOWN_TOPICS, topicLabel } from './topics';

describe('topic labels (#373)', () => {
	it('label every tag the bundled OpenJLPT grammar pack uses', () => {
		const used = new Set(openjlpt.lessons.flatMap((l: { tags?: string[] }) => l.tags ?? []));
		expect(used.size).toBe(70);
		expect([...used].filter((tag) => !KNOWN_TOPICS.includes(tag))).toEqual([]);
		expect(topicLabel('giving-receiving')).toBe('Giving and receiving');
	});

	it('show an unknown tag by its id', () => {
		expect(topicLabel('some-new-topic')).toBe('some new topic');
	});
});
