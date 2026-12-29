import { describe, expect, it, vi } from 'vitest';
import { memoryStorage } from '#lib/testing/context.ts';
import { FLASHCARDS_ID, GRAMMAR_ID, JOURNAL_ID, READER_ID, STATS_ID } from '#lib/features/index.ts';
import type { FeatureSwitch } from '#lib/features/switches.svelte.ts';
import { DEV_DRILLS_KEY } from '#lib/features/practice/applies.ts';
import { currentSection, frameSections, homeSection, iconOf, membersOf, placeOf, topSections } from './sections';

function state(id: string, enabled = true): FeatureSwitch {
	return { id, enabled };
}
const ready = (list: FeatureSwitch[]) => ({ list, status: 'ready' as const });
const all = ready([state(FLASHCARDS_ID), state(READER_ID), state(JOURNAL_ID), state(GRAMMAR_ID)]);

describe('frameSections', () => {
	it('shows only Dictionary before the switches are ready (nothing switched off flashes in, #295)', () => {
		for (const status of ['idle', 'loading', 'error'] as const) {
			expect(frameSections({ list: [], status }).map((s) => s.id)).toEqual(['search']);
		}
	});

	it('leaves Community out while its switch is off (the designer review)', () => {
		const off = ready([state(FLASHCARDS_ID), { id: 'community', enabled: false, updatedAt: null }]);
		expect(frameSections(off).map((s) => s.id)).not.toContain('community');
		expect(frameSections(ready([state(FLASHCARDS_ID)])).map((s) => s.id)).toContain('community');
	});

	it('leaves Progress out while Stats is switched off (#295)', () => {
		const sections = frameSections(ready([...all.list, state(STATS_ID, false)]));
		expect(sections.map((s) => s.id)).toEqual([
			'study',
			'reader',
			'search',
			'community',
			'flashcards',
			'journal',
			'grammar',
			'courses'
		]);
		expect(currentSection('/stats/week', sections)).toBeNull();
		expect(frameSections(ready([state(STATS_ID)])).find((s) => s.id === 'stats')).toMatchObject({
			label: 'Progress',
			href: '/stats',
			icon: 'stats',
			match: ['/stats', '/plan']
		});
	});

	it("the five places first, then the members of Study in the features' fixed order", () => {
		const sections = frameSections(all);
		expect(sections.map((s) => s.id)).toEqual([
			'study',
			'reader',
			'search',
			'stats',
			'community',
			'flashcards',
			'journal',
			'grammar',
			'courses'
		]);
		expect(sections.map((s) => s.icon)).toEqual([
			'study',
			'reader',
			'search',
			'stats',
			'community',
			'study',
			'journal',
			'grammar',
			'map'
		]);
		expect(sections.map((s) => s.label)).toEqual([
			'Study',
			'Read',
			'Dictionary',
			'Progress',
			'Community',
			'Decks',
			'Journal',
			'Grammar',
			'Courses'
		]);
		expect(sections.map((s) => s.href)).toEqual([
			'/study',
			'/reader',
			'/search',
			'/stats',
			'/community',
			'/flashcards',
			'/journal',
			'/grammar',
			'/courses'
		]);
		expect(sections.map((s) => s.parent)).toEqual([
			undefined,
			undefined,
			undefined,
			undefined,
			undefined,
			'study',
			'study',
			'study',
			'study'
		]);
		// A feature without a switch row is on.
		expect(frameSections(ready([])).map((s) => s.id)).toEqual(sections.map((s) => s.id));
	});

	it('leaves out a switched-off feature; Read goes with the reader', () => {
		const sections = frameSections(ready([state(READER_ID, false), state(JOURNAL_ID, false)]));
		expect(sections.map((s) => s.id)).toEqual([
			'study',
			'search',
			'stats',
			'community',
			'flashcards',
			'grammar',
			'courses'
		]);
	});

	it('Study goes when none of its members is on', () => {
		const off = ['flashcards', 'journal', 'grammar', 'scripts', 'practice', 'courses'].map((id) =>
			state(id, false)
		);
		expect(frameSections(ready(off), 'ja').map((s) => s.id)).toEqual(['reader', 'search', 'stats', 'community']);
	});

	it('topSections and membersOf split the places from the members', () => {
		const sections = frameSections(all);
		expect(topSections(sections).map((s) => s.id)).toEqual(['study', 'reader', 'search', 'stats', 'community']);
		expect(membersOf('study', sections).map((s) => s.id)).toEqual(['flashcards', 'journal', 'grammar', 'courses']);
		expect(membersOf('reader', sections)).toEqual([]);
	});

	it('shows Scripts only for a language whose profile has a writing system (#204)', () => {
		const withScripts = ready([...all.list, state('scripts')]);
		const ids = (language: string | null) => frameSections(withScripts, language).map((s) => s.id);
		expect(ids('ja')).toEqual([
			'study',
			'reader',
			'search',
			'stats',
			'community',
			'flashcards',
			'journal',
			'grammar',
			'scripts',
			'practice',
			'courses'
		]);
		expect(ids('ko')).toContain('scripts');
		expect(ids('ru-RU')).toContain('scripts');
		expect(ids('zh')).toContain('scripts');
		expect(ids('es')).not.toContain('scripts');
		expect(ids(null)).not.toContain('scripts');
		expect(frameSections(ready([...all.list, state('scripts', false)]), 'ja').map((s) => s.id)).not.toContain(
			'scripts'
		);
		expect(frameSections(withScripts, 'ja').find((s) => s.id === 'scripts')).toMatchObject({
			label: 'Scripts',
			href: '/scripts',
			icon: 'words',
			parent: 'study'
		});
	});

	it('lists Courses for every language and leaves it out while switched off (#222)', () => {
		for (const language of ['zh', 'ja', 'de', null])
			expect(frameSections(all, language).map((s) => s.id)).toContain('courses');
		expect(frameSections(ready([...all.list, state('courses', false)])).map((s) => s.id)).not.toContain('courses');
		const sections = frameSections(all);
		expect(currentSection('/courses', sections)).toBe('courses');
		expect(currentSection('/courses/play/zh-course/hello/words-1', sections)).toBe('courses');
	});

	it('shows Practice only while a drill applies to the language (tone pairs: Chinese, conjugation: Japanese, sentence dictation: every profiled language; the sample drill behind its flag)', () => {
		const ids = (language: string | null) => frameSections(all, language).map((s) => s.id);
		expect(ids('ja')).toContain('practice');
		expect(ids('zh')).toContain('practice');
		expect(ids('ko')).toContain('practice');
		expect(ids('nl')).not.toContain('practice');
		const store = memoryStorage();
		store.setItem(DEV_DRILLS_KEY, 'sample');
		vi.stubGlobal('localStorage', store);
		try {
			expect(ids('nl')).toContain('practice');
			expect(frameSections(all, 'zh').find((s) => s.id === 'practice')).toMatchObject({
				label: 'Practice',
				href: '/practice',
				icon: 'repeat'
			});
			expect(currentSection('/practice/weakest', frameSections(all, 'zh'))).toBe('practice');
			expect(frameSections(ready([...all.list, state('practice', false)]), 'zh').map((s) => s.id)).not.toContain(
				'practice'
			);
		} finally {
			vi.unstubAllGlobals();
		}
	});

	it('every id is unique', () => {
		const ids = [homeSection(), ...frameSections(all)].map((s) => s.id);
		expect(new Set(ids).size).toBe(ids.length);
	});
});

describe('iconOf', () => {
	it('maps a known name to itself and anything else to plugin', () => {
		expect(iconOf('journal')).toBe('journal');
		expect(iconOf('Journal')).toBe('plugin');
		expect(iconOf(undefined)).toBe('plugin');
		expect(iconOf('constructor')).toBe('plugin');
	});
});

describe('homeSection', () => {
	it('is Home at / with the home icon', () => {
		expect(homeSection()).toEqual(expect.objectContaining({ id: 'home', label: 'Home', href: '/', icon: 'home' }));
	});
});

describe('currentSection', () => {
	const sections = frameSections(all);
	const at = (path: string) => currentSection(path, sections);

	it('/ is Home only', () => {
		expect(at('/')).toBe('home');
	});

	it('nested routes belong to their section; a member before its place', () => {
		expect(at('/flashcards')).toBe('flashcards');
		expect(at('/flashcards/decks/3')).toBe('flashcards');
		expect(at('/study/session')).toBe('study');
		expect(at('/study')).toBe('study');
		expect(at('/notebook/all')).toBe('study');
		expect(at('/reader/12')).toBe('reader');
		expect(at('/journal')).toBe('journal');
		expect(at('/journal/2026-11-17')).toBe('journal');
		expect(at('/stats/week')).toBe('stats');
		expect(at('/plan')).toBe('stats');
		expect(at('/entry/5')).toBe('search');
		expect(at('/lookups')).toBe('search');
		expect(at('/search/parts')).toBe('search');
		expect(at('/community')).toBe('community');
		expect(at('/groups/4')).toBe('community');
		expect(at('/friends')).toBe('community');
		expect(at('/announcements')).toBe('community');
	});

	it("a switched-off member's page belongs to its place", () => {
		const sections = frameSections(ready([state(GRAMMAR_ID, false)]));
		expect(currentSection('/grammar/3', sections)).toBe('study');
	});

	it('the account pages belong to no section; a prefix must end at a segment', () => {
		expect(at('/settings')).toBeNull();
		expect(at('/sources')).toBeNull();
		expect(at('/statsx')).toBeNull();
		expect(at('/journalx')).toBeNull();
	});

	it('a switched-off place is never current', () => {
		const off = ['flashcards', 'journal', 'grammar', 'scripts', 'practice', 'courses'].map((id) =>
			state(id, false)
		);
		expect(currentSection('/study/session', frameSections(ready(off)))).toBeNull();
	});
});

describe('placeOf', () => {
	it('is the parent of a member, the section itself otherwise, null for unknown ids', () => {
		const sections = [homeSection(), ...frameSections(all)];
		expect(placeOf('grammar', sections)).toBe('study');
		expect(placeOf('reader', sections)).toBe('reader');
		expect(placeOf('home', sections)).toBe('home');
		expect(placeOf('gone', sections)).toBeNull();
		expect(placeOf(null, sections)).toBeNull();
	});
});
