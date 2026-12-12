import { describe, expect, it } from 'vitest';
import { defaultSetup, type StudySetup } from './setup';
import type { OptInKind } from '#lib/studycore/types.ts';
import {
	chipPatch,
	hiddenTypesText,
	noteText,
	startLength,
	toggleChip,
	visibleChips,
	whatLine
} from './studyModalView';

const none = new Set<OptInKind>();
const reverseOn = new Set<OptInKind>(['reverse']);

describe('visibleChips', () => {
	it('shows only the kinds the language offers', () => {
		expect(visibleChips(defaultSetup(), none, 'es').map((c) => c.id)).toEqual(['vocab', 'sentence']);
		expect(visibleChips(defaultSetup(), none, 'zh').map((c) => c.id)).toEqual([
			'vocab',
			'sentence',
			'writing',
			'tone'
		]);
	});
	it('shows Reverse and Cloze only when a selected deck switches them on, checked unless unchecked', () => {
		const chips = visibleChips(defaultSetup(), reverseOn, 'ja');
		expect(chips.map((c) => c.id)).toEqual(['vocab', 'sentence', 'writing', 'reverse']);
		expect(chips.find((c) => c.id === 'reverse')?.checked).toBe(true);
		const off = visibleChips({ ...defaultSetup(), unchecked: ['reverse'] }, reverseOn, 'ja');
		expect(off.find((c) => c.id === 'reverse')?.checked).toBe(false);
	});
	it('a level session never shows Reverse or Cloze', () => {
		const chips = visibleChips({ ...defaultSetup(), mode: 'levels' }, reverseOn, 'ja');
		expect(chips.map((c) => c.id)).not.toContain('reverse');
	});
	it('shows Read the sentence (#184) only once the plan has such a card, checked unless unchecked', () => {
		expect(visibleChips(defaultSetup(), none, 'ja').map((c) => c.id)).not.toContain('read');
		expect(visibleChips(defaultSetup(), none, 'ja', ['vocab']).map((c) => c.id)).not.toContain('read');
		const chips = visibleChips(defaultSetup(), none, 'ja', ['vocab', 'read']);
		expect(chips.find((c) => c.id === 'read')?.checked).toBe(true);
		expect(chips.find((c) => c.id === 'vocab')?.locked).toBe(false);
		const off = toggleChip(defaultSetup(), 'read', none, 'ja', ['vocab', 'read']);
		expect(off.unchecked).toEqual(['read']);
		expect(off.cardTypes).toEqual(['vocab']);
		expect(chipPatch(defaultSetup(), 'read', none, 'ja', ['vocab', 'read'])).toEqual({ unchecked: ['read'] });
		expect(
			visibleChips({ ...defaultSetup(), mode: 'levels' }, none, 'ja', ['vocab', 'read']).map((c) => c.id)
		).not.toContain('read');
	});
	it('locks the last selected chip, an opt-in one included', () => {
		expect(visibleChips(defaultSetup(), none, 'ja').find((c) => c.id === 'vocab')?.locked).toBe(true);
		expect(visibleChips(defaultSetup(), reverseOn, 'ja').find((c) => c.id === 'vocab')?.locked).toBe(false);
		const onlyReverse: StudySetup = { ...defaultSetup(), cardTypes: [] };
		expect(visibleChips(onlyReverse, reverseOn, 'ja').find((c) => c.id === 'reverse')?.locked).toBe(true);
	});
});

describe('toggleChip', () => {
	it('toggles a kind in the setup', () => {
		expect(toggleChip(defaultSetup(), 'writing', none, 'ja').cardTypes).toEqual(['vocab', 'writing']);
		expect(
			toggleChip({ ...defaultSetup(), cardTypes: ['vocab', 'writing'] }, 'vocab', none, 'ja').cardTypes
		).toEqual(['writing']);
	});
	it('an opt-in chip only changes unchecked', () => {
		const off = toggleChip(defaultSetup(), 'reverse', reverseOn, 'ja');
		expect(off.unchecked).toEqual(['reverse']);
		expect(off.cardTypes).toEqual(['vocab']);
		expect(toggleChip(off, 'reverse', reverseOn, 'ja').unchecked).toEqual([]);
	});
	it('never leaves nothing selected', () => {
		expect(toggleChip(defaultSetup(), 'vocab', none, 'ja')).toEqual(defaultSetup());
	});
});

describe('the lines', () => {
	it('words the What row: the decks chosen of all, every deck, or the level (#358)', () => {
		expect(whatLine({ mode: 'decks', decks: 3, allDecks: 4, scheme: null, level: null })).toBe('My decks · 3 of 4');
		expect(whatLine({ mode: 'decks', decks: 4, allDecks: 4, scheme: null, level: null })).toBe('All my decks');
		expect(whatLine({ mode: 'levels', decks: 1, allDecks: 4, scheme: 'HSK 3.0', level: '3' })).toBe('HSK 3.0 · 3');
		expect(whatLine({ mode: 'levels', decks: 1, allDecks: 4, scheme: null, level: null })).toBe('Choose a level');
	});
	it('offers today’s plan and all of it, each with its count (#358)', () => {
		expect(startLength(20, 64)).toEqual([
			{ value: 'planned', label: 'Today’s plan · 20' },
			{ value: 'all', label: 'All due · 64' }
		]);
	});
	it('says what a repair changed', () => {
		expect(noteText(['levelGone'])).toBe('Your level is no longer installed; studying your decks instead.');
		expect(noteText([])).toBeNull();
	});
});

describe('chipPatch', () => {
	it('is only the member a click changes', () => {
		expect(chipPatch(defaultSetup(), 'writing', none, 'ja')).toEqual({ cardTypes: ['vocab', 'writing'] });
		expect(chipPatch(defaultSetup(), 'reverse', reverseOn, 'ja')).toEqual({ unchecked: ['reverse'] });
		expect(chipPatch(defaultSetup(), 'vocab', none, 'ja')).toEqual({});
	});
});

describe('the card types without cards (#289)', () => {
	it('visibleChips hides a type the plan has nothing of, and keeps its stored choice', () => {
		const setup: StudySetup = { ...defaultSetup(), cardTypes: ['vocab', 'sentence'] };
		const chips = visibleChips(setup, none, 'ja', ['vocab', 'writing']);
		expect(chips.map((c) => c.id)).toEqual(['vocab', 'writing']);
		// Vocab is the only visible checked chip: it cannot be unchecked, the hidden Word Salad does not count.
		expect(chips.find((c) => c.id === 'vocab')?.locked).toBe(true);
		expect(toggleChip(setup, 'vocab', none, 'ja', ['vocab', 'writing'])).toBe(setup);
		// The type comes back, still checked, when it has cards again.
		expect(
			visibleChips(setup, none, 'ja', ['vocab', 'sentence', 'writing']).find((c) => c.id === 'sentence')?.checked
		).toBe(true);
		// Unknown availability (null): every offered type.
		expect(visibleChips(setup, none, 'ja', null).map((c) => c.id)).toEqual(['vocab', 'sentence', 'writing']);
	});

	it('chipPatch keeps hidden kinds in the stored list', () => {
		const setup: StudySetup = { ...defaultSetup(), cardTypes: ['vocab', 'sentence'] };
		expect(chipPatch(setup, 'writing', none, 'ja', ['vocab', 'writing'])).toEqual({
			cardTypes: ['vocab', 'sentence', 'writing']
		});
	});

	it('hiddenTypesText groups the hidden types by reason; the seed hint for an administrator', () => {
		const hidden = [
			{ kind: 'sentence' as const, reason: 'noSentences' as const },
			{ kind: 'cloze' as const, reason: 'noSentences' as const },
			{ kind: 'writing' as const, reason: 'nothingNow' as const }
		];
		expect(hiddenTypesText(hidden, { admin: false })).toEqual([
			'Word Salad and Cloze: no example sentences for these words yet.',
			'Writing: nothing to study right now.'
		]);
		expect(hiddenTypesText(hidden, { admin: true })).toEqual([
			'Word Salad and Cloze: no example sentences for these words yet. Example sentences are installed on the server with qinqin seed.',
			'Writing: nothing to study right now.'
		]);
		expect(hiddenTypesText([], { admin: true })).toEqual([]);
	});
});
