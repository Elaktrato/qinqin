import { describe, expect, it } from 'vitest';
import type { NotebookItem } from '#lib/studycore/notebook.ts';
import { card } from '#lib/testing/study.ts';
import { correctionsByCategory, weeklyCoach, type CoachInput } from './coach';
import { coachLine } from './coachText';

function item(key: string, group: NotebookItem['group']): NotebookItem {
	return {
		key,
		group,
		since: '2026-12-10T10:00:00Z',
		last: '2026-12-10T10:00:00Z',
		mistakes: 1,
		right: 0,
		ref: { source: 'grammar', point: key },
		wrong: {}
	};
}

const base: CoachInput = { plan: null, active: 3, cards: [], notebook: [], corrections: null };

describe('weeklyCoach', () => {
	it('without a plan, nothing else to say: study days, one more than this week, at least three', () => {
		expect(weeklyCoach(base)).toEqual([{ kind: 'days', active: 3, target: 4 }]);
		expect(weeklyCoach({ ...base, active: 0 })).toEqual([{ kind: 'days', active: 0, target: 3 }]);
		expect(weeklyCoach({ ...base, active: 6 })).toEqual([{ kind: 'days', active: 6, target: 7 }]);
		expect(weeklyCoach({ ...base, active: 7 })).toEqual([{ kind: 'days', active: 7, target: 7 }]);
	});

	it('a plan with a target gives the pace instead; a reached, passed or unknown plan does not', () => {
		const plan = { status: 'behind' as const, perDay: 12, level: 'HSK 4', date: '2027-03-01' };
		expect(weeklyCoach({ ...base, plan })[0]).toEqual({ kind: 'plan', ...plan });
		expect(weeklyCoach({ ...base, plan: { ...plan, status: 'ahead' } })[0].kind).toBe('plan');
		for (const status of ['reached', 'passed', 'unknown'] as const) {
			expect(weeklyCoach({ ...base, plan: { ...plan, status } })[0].kind).toBe('days');
		}
		expect(weeklyCoach({ ...base, plan: { ...plan, perDay: null } })[0].kind).toBe('days');
	});

	it('leeches named by up to three distinct words, the notebook with its biggest group, the top journal category', () => {
		const leech = (id: string, written: string | undefined, tags = ['leech']) =>
			card({ id, written, tags, entryId: id.length });
		const cards = [
			leech('a', '学习'),
			leech('b', '学习'),
			leech('c', undefined),
			leech('d', '认识'),
			leech('e', '已经'),
			leech('f', '知道'),
			leech('g', '不', [])
		];
		const notebook = [item('1', 'words'), item('2', 'grammar'), item('3', 'grammar')];
		const corrections = new Map([
			['spelling', 2],
			['grammar', 2],
			['style', 1]
		]);
		expect(weeklyCoach({ ...base, cards, notebook, corrections })).toEqual([
			{ kind: 'days', active: 3, target: 4 },
			{ kind: 'leeches', count: 6, words: ['学习', '认识', '已经'] },
			{ kind: 'notebook', count: 3, group: 'grammar', inGroup: 2 },
			{ kind: 'journal', category: 'grammar', count: 2 }
		]);
	});

	it('a long leech word is cut', () => {
		const long = 'あ'.repeat(30);
		const [, leeches] = weeklyCoach({ ...base, cards: [card({ id: 'a', written: long, tags: ['leech'] })] });
		expect(leeches).toEqual({ kind: 'leeches', count: 1, words: [`${'あ'.repeat(24)}…`] });
	});

	it('no journal point without mistakes or with the journal off', () => {
		expect(weeklyCoach({ ...base, corrections: new Map() })).toHaveLength(1);
		expect(weeklyCoach({ ...base, corrections: new Map([['grammar', 0]]) })).toHaveLength(1);
	});
});

describe('correctionsByCategory', () => {
	it('counts mistakes as the journal does: not suggestions, marked or gone ones; categories folded', () => {
		const a = (id: string, kind: 'mistake' | 'suggestion', category: string, quote = '我') => ({
			id,
			kind,
			category,
			quote
		});
		expect(
			correctionsByCategory([
				{
					text: '我去学校。',
					annotations: [
						a('1', 'mistake', 'grammar'),
						a('2', 'suggestion', 'style'),
						a('3', 'mistake', 'spelling')
					],
					notMistakes: ['3']
				},
				{
					text: '我很好。',
					annotations: [
						a('4', 'mistake', ''),
						a('5', 'mistake', ' Grammar '),
						a('6', 'mistake', 'grammar', '他')
					],
					notMistakes: []
				}
			])
		).toEqual(
			new Map([
				['grammar', 2],
				['other', 1]
			])
		);
	});
});

describe('coachLine', () => {
	it('says each point with where to act on it', () => {
		expect(coachLine({ kind: 'plan', status: 'behind', perDay: 12, level: 'HSK 4', date: '2027-03-01' })).toEqual({
			key: 'plan',
			text: 'Start 12 new words a day to reach HSK 4 by 1 Mar 2027.',
			link: { href: '/plan', label: 'Open the plan' }
		});
		expect(coachLine({ kind: 'days', active: 2, target: 3 }).text).toBe(
			'Aim for 3 study days next week (this week: 2).'
		);
		expect(coachLine({ kind: 'days', active: 6, target: 7 }).text).toBe(
			'Aim for 7 study days next week (this week: 6).'
		);
		expect(coachLine({ kind: 'days', active: 7, target: 7 })).toEqual({
			key: 'days',
			text: 'Keep studying every day.'
		});
		expect(coachLine({ kind: 'leeches', count: 4, words: ['学习', '认识'] })).toEqual({
			key: 'leeches',
			text: 'Rework your 4 leeches, starting with 学习 and 认识.',
			link: { href: '/flashcards/cards?leech=1', label: 'Show the leeches' }
		});
		expect(coachLine({ kind: 'leeches', count: 1, words: [] }).text).toBe('Rework your leech.');
		expect(coachLine({ kind: 'notebook', count: 5, group: 'tones', inGroup: 3 }).text).toBe(
			'Practise the 5 items in your mistake notebook, 3 of them Tones.'
		);
		expect(coachLine({ kind: 'journal', category: 'word choice', count: 3 })).toEqual({
			key: 'journal',
			text: 'Your most frequent journal mistake this week: Word choice (3). Try it again in your next entry.',
			link: { href: '/journal', label: 'Open the journal' }
		});
	});
});
