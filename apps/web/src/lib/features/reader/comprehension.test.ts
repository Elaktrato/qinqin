import { describe, expect, it } from 'vitest';
import type { ComprehensionQuestion } from '#lib/api/comprehension.ts';
import fixture from '../../../../../../docs/contracts/comprehension/comprehension.json';
import { MAX_ANSWER, MAX_PASSAGE, choiceRight, passageOf, scoreOf } from './comprehension';

describe('passageOf', () => {
	it('joins the runs of each paragraph, a paragraph a line, and skips empty ones', () => {
		expect(
			passageOf([[{ text: '他昨天' }, { text: '去了北京。' }], [{ text: ' ' }], [{ text: '他很高兴。' }]])
		).toBe('他昨天去了北京。\n他很高兴。');
	});

	it('cuts a long chapter at the limit, in code points', () => {
		expect(Array.from(passageOf([[{ text: '𠀀'.repeat(10) }]], 4))).toHaveLength(4);
	});
});

describe('grading', () => {
	const q: ComprehensionQuestion = {
		kind: 'choice',
		question: '他去哪儿了？',
		translation: 'Where did he go?',
		options: ['北京', '上海'],
		correct: 0,
		answer: '',
		quote: '他昨天去了北京。'
	};

	it('grades a choice question on the device', () => {
		expect(choiceRight(q, 0)).toBe(true);
		expect(choiceRight(q, 1)).toBe(false);
		expect(choiceRight({ ...q, kind: 'short', correct: null }, 0)).toBe(false);
	});

	it('counts the right answers of those answered', () => {
		expect(scoreOf([true, false, null, true])).toEqual({ right: 2, answered: 3, total: 4 });
	});
});

describe('the contract', () => {
	it('sends at most the server’s passage limit, and the answers have the client’s shape', () => {
		expect(MAX_PASSAGE).toBe(fixture.limits.passageRunes);
		expect(MAX_ANSWER).toBe(fixture.limits.answerRunes);
		const q: ComprehensionQuestion = fixture.questions.questions[0] as ComprehensionQuestion;
		expect(Object.keys(q).sort()).toEqual([
			'answer',
			'correct',
			'kind',
			'options',
			'question',
			'quote',
			'translation'
		]);
		expect(Object.keys(fixture.verdict).sort()).toEqual(['correct', 'explanation', 'quote']);
	});
});
