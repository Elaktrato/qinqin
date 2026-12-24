import { describe, expect, it } from 'vitest';
import type { KoreanVerb } from '../grammarData/korean';
import { politeChoices, politeFormItems } from './items';

const verb = (v: string, cls: KoreanVerb['class'], present: string, past: string): KoreanVerb => ({
	verb: v,
	class: cls,
	kind: 'verb',
	present,
	past
});

describe('polite-form items', () => {
	it('offers the right form, two mistakes and the other tense', () => {
		expect(politeChoices(verb('덥다', 'ㅂ', '더워요', '더웠어요'), 'present')).toEqual([
			'더워요',
			'덥어요',
			'더와요',
			'더웠어요'
		]);
		expect(politeChoices(verb('되다', 'regular', '돼요', '됐어요'), 'past')).toEqual([
			'됐어요',
			'됬어요',
			'됐요',
			'돼요'
		]);
		expect(politeChoices(verb('가다', 'regular', '가요', '갔어요'), 'present')).toEqual([
			'가요',
			'가아요',
			'갔어요'
		]);
	});

	it("never offers another verb's real form (나요 of 나다 for 낫다, 졌어요 of 지다 for 짓다, 달아요 of 달다 for 닫다)", () => {
		const others = ['나요', '났어요', '져요', '졌어요'];
		expect(politeChoices(verb('낫다', 'ㅅ', '나아요', '나았어요'), 'present', others)).toEqual([
			'나아요',
			'낫아요',
			'나어요',
			'나았어요'
		]);
		expect(politeChoices(verb('낫다', 'ㅅ', '나아요', '나았어요'), 'past', others)).toEqual([
			'나았어요',
			'낫았어요',
			'나었어요',
			'나아요'
		]);
		expect(politeChoices(verb('짓다', 'ㅅ', '지어요', '지었어요'), 'past', others)).not.toContain('졌어요');
		// 달아요, 달았어요: 달다 ("sweet; hang").
		const withDal = [...others, '달아요', '달았어요'];
		expect(politeChoices(verb('닫다', 'regular', '닫아요', '닫았어요'), 'present', withDal)).toEqual([
			'닫아요',
			'닫어요',
			'닫요',
			'닫았어요'
		]);
		expect(politeChoices(verb('닫다', 'regular', '닫아요', '닫았어요'), 'past', withDal)).toEqual([
			'닫았어요',
			'닫었어요',
			'닫았요',
			'닫아요'
		]);
	});

	it('asks each verb in both tenses, alternating in two passes', () => {
		const items = politeFormItems({
			verbs: [verb('먹다', 'regular', '먹어요', '먹었어요'), verb('듣다', 'ㄷ', '들어요', '들었어요')]
		});
		expect(items.map((i) => i.key)).toEqual(['먹다:present', '듣다:past', '먹다:past', '듣다:present']);
		expect(items[1].data).toMatchObject({ verb: '듣다', tense: 'past', answer: '들었어요' });
		expect(items[1].data!.choices).toContain('듣었어요');
	});
});
