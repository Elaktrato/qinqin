import { describe, expect, it } from 'vitest';

import {
	focusRequestOf,
	parsePracticeConfig,
	practiceRequestOf,
	practiceSessionConfig,
	recordsPractice,
	type PracticeConfig
} from './practiceSession';
import { loadConfig, saveConfig, type StudySessionConfig } from './session';

const base: StudySessionConfig = {
	mode: 'decks',
	schemeId: null,
	levelName: null,
	deckIds: ['d1'],
	newLimit: 20,
	reviewLimit: 100,
	cardTypes: ['vocab', 'sentence']
};

describe('parsePracticeConfig', () => {
	it('reads review ahead with its days, size and the real-reviews switch', () => {
		expect(parsePracticeConfig({ type: 'ahead', days: 3, size: 20, real: true })).toEqual({
			type: 'ahead',
			days: 3,
			size: 20,
			real: true
		});
	});
	it('real is off unless it is exactly true', () => {
		expect(parsePracticeConfig({ type: 'ahead', days: 1, size: null, real: 'yes' })).toEqual({
			type: 'ahead',
			days: 1,
			size: null,
			real: false
		});
	});
	it('reads cram sources; failed needs days', () => {
		expect(parsePracticeConfig({ type: 'cram', source: 'setup', size: 50 })).toEqual({
			type: 'cram',
			source: 'setup',
			size: 50
		});
		expect(parsePracticeConfig({ type: 'cram', source: 'failed', days: 7, size: null })).toEqual({
			type: 'cram',
			source: 'failed',
			days: 7,
			size: null
		});
		expect(parsePracticeConfig({ type: 'cram', source: 'failed', size: 10 })).toBeNull();
		expect(parsePracticeConfig({ type: 'cram', source: 'cards', size: 10 })).toEqual({
			type: 'cram',
			source: 'cards',
			size: 10
		});
	});
	it('refuses what it cannot read', () => {
		expect(parsePracticeConfig(null)).toBeNull();
		expect(parsePracticeConfig({ type: 'exam', size: 10 })).toBeNull();
		expect(parsePracticeConfig({ type: 'ahead', days: 0, size: 10 })).toBeNull();
		expect(parsePracticeConfig({ type: 'ahead', days: 366, size: 10 })).toBeNull();
		expect(parsePracticeConfig({ type: 'ahead', days: 2.5, size: 10 })).toBeNull();
		expect(parsePracticeConfig({ type: 'ahead', days: 3, size: 0 })).toBeNull();
		expect(parsePracticeConfig({ type: 'ahead', days: 3 })).toBeNull();
		expect(parsePracticeConfig({ type: 'cram', source: 'tag', size: 10 })).toBeNull();
	});
});

describe('recordsPractice', () => {
	it('every practice session records practice events, except review ahead counted as real reviews', () => {
		expect(recordsPractice({ type: 'ahead', days: 1, size: 10, real: false })).toBe(true);
		expect(recordsPractice({ type: 'ahead', days: 1, size: 10, real: true })).toBe(false);
		expect(recordsPractice({ type: 'cram', source: 'setup', size: 10 })).toBe(true);
	});
});

describe('practiceRequestOf', () => {
	const levelEntries = [5, 6];
	it('a deck session covers its decks and kinds', () => {
		const practice: PracticeConfig = { type: 'ahead', days: 3, size: 20, real: false };
		expect(practiceRequestOf({ ...base, practice }, levelEntries)).toEqual({
			type: 'ahead',
			days: 3,
			scope: { deckIds: ['d1'] },
			kinds: ['vocab', 'sentence'],
			size: 20
		});
	});
	it('a level session covers its level entries', () => {
		const practice: PracticeConfig = { type: 'cram', source: 'failed', days: 7, size: null };
		expect(
			practiceRequestOf({ ...base, mode: 'levels', schemeId: 1, levelName: 'HSK 1', practice }, levelEntries)
		).toEqual({
			type: 'cram',
			source: 'failed',
			days: 7,
			scope: { entryIds: [5, 6] },
			kinds: ['vocab', 'sentence'],
			size: null
		});
	});
	it('a list of cards is the card ids of the session', () => {
		const practice: PracticeConfig = { type: 'cram', source: 'cards', size: 10 };
		expect(practiceRequestOf({ ...base, cardIds: ['c1', 'c2'], practice }, [])).toEqual({
			type: 'cram',
			source: 'cards',
			cardIds: ['c1', 'c2'],
			size: 10
		});
	});
	it('no practice: null', () => {
		expect(practiceRequestOf(base, [])).toBeNull();
	});
});

describe('focus sessions (#76)', () => {
	it('reads a focus session: its source and an offered size; leeches may take all', () => {
		expect(parsePracticeConfig({ type: 'focus', source: 'weak', size: 20 })).toEqual({
			type: 'focus',
			source: 'weak',
			size: 20
		});
		expect(parsePracticeConfig({ type: 'focus', source: 'leeches', size: null })).toEqual({
			type: 'focus',
			source: 'leeches',
			size: null
		});
	});
	it('refuses an unknown source, a size not offered and weak characters without a size', () => {
		expect(parsePracticeConfig({ type: 'focus', source: 'slow', size: 20 })).toBeNull();
		expect(parsePracticeConfig({ type: 'focus', source: 'weak', size: 30 })).toBeNull();
		expect(parsePracticeConfig({ type: 'focus', source: 'weak', size: null })).toBeNull();
		expect(parsePracticeConfig({ type: 'focus', source: 'weak' })).toBeNull();
	});
	it('records ordinary reviews', () => {
		expect(recordsPractice({ type: 'focus', source: 'weak', size: 20 })).toBe(false);
		expect(recordsPractice({ type: 'focus', source: 'leeches', size: null })).toBe(false);
	});
	it('asks the focus planner, not the practice planner, for the setup card types from every deck', () => {
		const practice: PracticeConfig = { type: 'focus', source: 'weak', size: 20 };
		expect(practiceRequestOf({ ...base, practice }, [])).toBeNull();
		expect(focusRequestOf({ ...base, cardTypes: ['sentence', 'vocab', 'nope'], practice })).toEqual({
			source: 'weak',
			kinds: ['vocab', 'sentence'],
			size: 20
		});
		expect(focusRequestOf(base)).toBeNull();
		expect(focusRequestOf({ ...base, practice: { type: 'cram', source: 'setup', size: 10 } })).toBeNull();
	});
});

describe('practiceSessionConfig (the card browser, #305)', () => {
	it('crams the given cards, all of them by default', () => {
		const config = practiceSessionConfig(['c1', 'c2'], '/flashcards', 42);
		expect(config.practice).toEqual({ type: 'cram', source: 'cards', size: null });
		expect(config.cardIds).toEqual(['c1', 'c2']);
		expect(config.seed).toBe(42);
		expect(config.from).toBe('/flashcards');
	});
});

describe('the session config keeps a practice member through sessionStorage', () => {
	it('round-trips, and drops an unreadable one with the setup', () => {
		const store = new Map<string, string>();
		const fake = {
			getItem: (k: string) => store.get(k) ?? null,
			setItem: (k: string, v: string) => void store.set(k, v),
			removeItem: (k: string) => void store.delete(k)
		};
		const original = globalThis.sessionStorage;
		Object.defineProperty(globalThis, 'sessionStorage', { value: fake, configurable: true });
		try {
			const practice: PracticeConfig = { type: 'ahead', days: 7, size: 50, real: false };
			saveConfig({ ...base, practice });
			expect(loadConfig().practice).toEqual(practice);
			// A focus session (#76) too.
			const focus: PracticeConfig = { type: 'focus', source: 'leeches', size: null };
			saveConfig({ ...base, practice: focus, seed: 9 });
			expect(loadConfig().practice).toEqual(focus);
			saveConfig({ ...base, practice: { type: 'nope' } as unknown as PracticeConfig });
			expect(loadConfig().practice).toBeUndefined();
			expect(loadConfig().deckIds).toEqual(['general']);
		} finally {
			Object.defineProperty(globalThis, 'sessionStorage', { value: original, configurable: true });
		}
	});
});
