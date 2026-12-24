import { describe, expect, it } from 'vitest';
import { particleChoices, particleItems } from './items';

describe('particle items', () => {
	it('offers the right particle, its other form and the other functions that fit the noun', () => {
		expect(particleChoices('object', '사과')).toEqual(['를', '을', '가', '는']);
		expect(particleChoices('object', '물')).toEqual(['을', '를', '이', '은']);
		expect(particleChoices('subject', '책')).toEqual(['이', '가', '은', '을']);
		expect(particleChoices('topic', '친구')).toEqual(['는', '은', '가', '를']);
	});

	it('offers 에 in place of a function the frame allows too (오늘은 시간은 없어요)', () => {
		expect(particleChoices('subject', '시간', ['topic'])).toEqual(['이', '가', '에', '을']);
		expect(particleChoices('subject', '의사', ['topic'])).toEqual(['가', '이', '에', '를']);
	});

	it('builds items frame by frame in passes, the noun before the blank', () => {
		const data = {
			particles: [
				{
					id: 'eat',
					role: 'object' as const,
					before: '뭐 먹어요? — ',
					after: ' 먹어요.',
					notOffered: [],
					nouns: ['밥', '사과']
				},
				{
					id: 'who-came',
					role: 'subject' as const,
					before: '누가 왔어요? — ',
					after: ' 왔어요.',
					notOffered: [],
					nouns: ['친구']
				}
			]
		};
		const items = particleItems(data);
		expect(items.map((i) => i.key)).toEqual(['eat:밥', 'who-came:친구', 'eat:사과']);
		expect(items[0].data).toMatchObject({ noun: '밥', answer: '을', after: ' 먹어요.' });
		expect(items[1].data?.answer).toBe('가');
		expect([...items[2].data!.choices].sort()).toEqual(['가', '는', '를', '을']);
	});
});
