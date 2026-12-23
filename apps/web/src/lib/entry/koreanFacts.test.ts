import { describe, expect, it } from 'vitest';
import type { Entry } from '#lib/api/types.ts';
import { entryTags } from './entryLabels';
import { dictionaryLevel, hanjaOf, isGrammarExpression, koreanForms, koreanOrigin, koreanRelated } from './koreanFacts';

// The attrs as the ko-words pack writes them (server/tools/koreanpacks/words.go).
describe('koreanFacts (plan K8)', () => {
	it('splits a Hanja origin into its characters, and Hanja with Hangul into characters and text', () => {
		expect(koreanOrigin({ origin: '學校', originKind: 'hanja' })).toEqual({
			kind: 'hanja',
			parts: [
				{ text: '學', han: true },
				{ text: '校', han: true }
			]
		});
		expect(koreanOrigin({ origin: '加減하다', originKind: 'hanja-mixed' })).toEqual({
			kind: 'hanja',
			parts: [
				{ text: '加', han: true },
				{ text: '減', han: true },
				{ text: '하다', han: false }
			]
		});
		expect(hanjaOf(koreanOrigin({ origin: '學學', originKind: 'hanja' }))).toEqual(['學']);
	});

	it("keeps a loanword's source form whole, and has no origin without one or with an unknown kind", () => {
		expect(koreanOrigin({ origin: 'guard-rail', originKind: 'loan' })).toEqual({
			kind: 'loan',
			parts: [{ text: 'guard-rail', han: false }]
		});
		expect(hanjaOf(koreanOrigin({ origin: 'television', originKind: 'loan' }))).toEqual([]);
		expect(koreanOrigin({})).toBeNull();
		expect(koreanOrigin({ origin: '學校', originKind: 'other' })).toBeNull();
		expect(koreanOrigin(undefined)).toBeNull();
	});

	it("reads the dictionary's own level and nothing else", () => {
		expect([dictionaryLevel({ level: 'beginner' }), dictionaryLevel({ level: 'advanced' })]).toEqual([
			'beginner',
			'advanced'
		]);
		expect([dictionaryLevel({ level: 'TOPIK 1' }), dictionaryLevel({})]).toEqual([null, null]);
	});

	it('lists the sample forms once, with a pronunciation only where it differs (ruling 8.4)', () => {
		const forms = JSON.stringify([
			{ w: '가객이', p: '가개기' },
			{ w: '가객도', p: '가객또' },
			{ w: '가객이', p: '가개기' },
			{ w: '가객과', p: '가객과' },
			{ w: '가객' },
			{ p: '가' }
		]);
		expect(koreanForms({ forms })).toEqual([
			{ written: '가객이', pron: '가개기' },
			{ written: '가객도', pron: '가객또' },
			{ written: '가객과', pron: null },
			{ written: '가객', pron: null }
		]);
		expect(koreanForms({ forms: 'not json' })).toEqual([]);
		expect(koreanForms({ forms: '{}' })).toEqual([]);
	});

	it('groups the related words in the page order, each once, never the headword, unknown types left out', () => {
		const related = JSON.stringify([
			{ type: 'see', key: 'krdict:1', word: '이' },
			{ type: 'synonym', key: 'krdict:2', word: '학원' },
			{ type: 'small', key: 'krdict:3', word: '반짝반짝' },
			{ type: 'strong', key: 'krdict:4', word: '빤짝빤짝' },
			{ type: 'synonym', key: 'krdict:5', word: '이' },
			{ type: 'antonym', key: 'krdict:6', word: '학교' },
			{ type: 'mystery', key: 'krdict:7', word: '뭐' }
		]);
		expect(koreanRelated({ related }, '학교')).toEqual([
			{ group: 'synonym', words: ['학원'] },
			{ group: 'variant', words: ['반짝반짝', '빤짝빤짝'] },
			{ group: 'see', words: ['이'] }
		]);
		expect(koreanRelated({}, '학교')).toEqual([]);
	});

	it('knows a grammar expression by its unit', () => {
		expect([isGrammarExpression({ unit: 'grammar' }), isGrammarExpression({ unit: 'idiom' })]).toEqual([
			true,
			false
		]);
	});
});

describe('entryTags: the Basic Korean Dictionary level (plan K8)', () => {
	const entry = (over: Partial<Entry>): Entry =>
		({
			id: 1,
			language: 'ko',
			kind: 'word',
			written: '학교',
			readings: [],
			attrs: { level: 'beginner' },
			radicalId: null,
			badges: [],
			variants: [],
			sentences: [],
			senses: [],
			...over
		}) as Entry;
	const levels = (e: Entry) =>
		entryTags(e, null, 0)
			.filter((x) => x.kind === 'level')
			.map((x) => x.label);

	it("names the dictionary's level, never as TOPIK", () => {
		expect(levels(entry({}))).toEqual(['Basic Korean Dictionary: beginner']);
	});

	it('gives way to a levels pack badge, and is only Korean', () => {
		const badge = { schemeId: 3, schemeName: 'Korean levels', levelName: 'Beginner', derived: false };
		expect(levels(entry({ badges: [badge] }))).toEqual(['Korean levels Beginner']);
		expect(levels(entry({ language: 'zh' }))).toEqual([]);
	});
});
