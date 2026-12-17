import { describe, expect, it } from 'vitest';
import fixture from '../../../../../../../docs/contracts/story/story.json';
import { MAX_STORY_TOPIC, MAX_STORY_WORDS, MAX_STORY_WORD_RUNES, MIN_STORY_WORDS, pickStoryWords } from './pick';

describe('story/story.json pick', () => {
	it('has the limits the server has', () => {
		expect(fixture.limits.minWords).toBe(MIN_STORY_WORDS);
		expect(fixture.limits.maxWords).toBe(MAX_STORY_WORDS);
		expect(fixture.limits.maxTopicRunes).toBe(MAX_STORY_TOPIC);
		expect(fixture.limits.maxWordRunes).toBe(MAX_STORY_WORD_RUNES);
	});

	for (const c of fixture.pick) {
		it(c.name, () => {
			expect(pickStoryWords(c.cards, c.max)).toEqual(c.want);
		});
	}

	it('leaves out a word longer than the server takes', () => {
		const long = 'あ'.repeat(MAX_STORY_WORD_RUNES + 1);
		expect(pickStoryWords([{ written: long, due: '2026-12-01T00:00:00Z' }])).toEqual([]);
	});
});
