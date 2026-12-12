// The Study place's tiles and counts (#358, Study board).
import { describe, expect, it } from 'vitest';
import type { FrameSection } from '#lib/frame/sections.ts';
import type { DrillItemState } from '#lib/studycore/drills.ts';
import { drillsDue, studyAllSub, studyTiles } from './studyHub';

const member = (id: string, label: string): FrameSection => ({
	id,
	label,
	href: `/${id}`,
	icon: 'study',
	match: [`/${id}`],
	parent: 'study'
});

describe('studyTiles', () => {
	it('the members that are on in the Study board order, then the mistakes, each count as a badge', () => {
		const members = [
			member('flashcards', 'Cards'),
			member('journal', 'Journal'),
			member('grammar', 'Grammar'),
			member('practice', 'Drills'),
			member('courses', 'Course')
		];
		const tiles = studyTiles(members, { cards: 48, drills: 6, grammar: 0, mistakes: 9 });
		expect(tiles.map((t) => t.id)).toEqual(['courses', 'flashcards', 'practice', 'grammar', 'journal', 'notebook']);
		expect(tiles.find((t) => t.id === 'flashcards')).toMatchObject({ badge: '48', badgeLabel: '48 due' });
		expect(tiles.find((t) => t.id === 'practice')).toMatchObject({ badge: '6', badgeLabel: '6 due' });
		expect(tiles.find((t) => t.id === 'grammar')?.badge).toBeUndefined();
		expect(tiles.find((t) => t.id === 'notebook')).toMatchObject({
			href: '/notebook',
			badge: '9',
			badgeLabel: '9 to practise'
		});
	});

	it('a hidden feature drops out; unknown counts show no badge; a member the board does not know keeps its place after', () => {
		const tiles = studyTiles(
			[member('scripts', 'Scripts'), member('plugin-x', 'X'), member('flashcards', 'Cards')],
			{ cards: null, drills: null, grammar: null, mistakes: null }
		);
		expect(tiles.map((t) => t.id)).toEqual(['flashcards', 'scripts', 'plugin-x', 'notebook']);
		expect(tiles.every((t) => t.badge === undefined)).toBe(true);
	});
});

describe('drillsDue', () => {
	const state = (drill: string, item: string, due: string): DrillItemState =>
		({ drill, item, due, stability: 3, difficulty: 5, state: 2, answers: 1, fed: 0 }) as DrillItemState;
	it('counts the answered items that are due now, of the drills that apply', () => {
		const states = new Map([
			['a', state('tone-pairs', '1', '2026-01-01T00:00:00Z')],
			['b', state('tone-pairs', '2', '2026-12-01T00:00:00Z')],
			['c', state('counters', '1', '2026-01-01T00:00:00Z')]
		]);
		expect(drillsDue(states, Date.parse('2026-06-01T00:00:00Z'), ['tone-pairs'])).toBe(1);
		expect(drillsDue(states, Date.parse('2026-06-01T00:00:00Z'), ['tone-pairs', 'counters'])).toBe(2);
	});
});

describe('studyAllSub', () => {
	it('what Start plans: the cards, and grammar when it is in the mix', () => {
		expect(studyAllSub({ cards: 48, grammar: 3 })).toBe('48 cards · 3 grammar');
		expect(studyAllSub({ cards: 1, grammar: null })).toBe('1 card');
		expect(studyAllSub({ cards: 0, grammar: 0 })).toBe('Nothing due right now');
		expect(studyAllSub({ cards: null, grammar: null })).toBe('');
	});
});
