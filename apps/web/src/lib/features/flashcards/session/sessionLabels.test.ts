// sessionLabels (#477, split out of the session controller): the labels read at setup, the practice tag and the
// deck and level tags of a card (#286).
import { describe, expect, it } from 'vitest';
import type { Entry } from '#lib/api/types.ts';
import { t } from '#lib/i18n/index.ts';
import { CARD_KINDS } from '#lib/studycore/types.ts';
import * as build from '#lib/testing/study.ts';
import { fromCard, type FlowItem } from './cardFlow';
import type { StudySessionController } from './sessionController.svelte';
import { deckAndLevel, practiceLabelOf, sessionLabels } from './sessionLabels';

describe('sessionLabels', () => {
	it('names the four grades, the three tiers and the keys of every kind', () => {
		const labels = sessionLabels();
		expect(labels.gradeNames).toEqual({
			1: t('study.grade.again'),
			2: t('study.grade.hard'),
			3: t('study.grade.good'),
			4: t('study.grade.easy')
		});
		expect(Object.keys(labels.tierLabels)).toEqual(['0', '1', '2']);
		expect(Object.keys(labels.keyHints).sort()).toEqual([...CARD_KINDS].sort());
		expect(labels.keyHints.cloze).toBe(t('study.session.keys.cloze'));
	});
});

describe('practiceLabelOf', () => {
	it('tags a focus, review-ahead or cram session, and no ordinary one', () => {
		expect(practiceLabelOf(null)).toBeNull();
		expect(practiceLabelOf(undefined)).toBeNull();
		expect(practiceLabelOf({ type: 'focus', source: 'leeches', size: 10 })).toBe(t('study.focus.tag'));
		expect(practiceLabelOf({ type: 'ahead', days: 3, size: null, real: false })).toBe(t('study.practice.ahead'));
		expect(practiceLabelOf({ type: 'cram', source: 'cards', size: null })).toBe(t('study.practice.cram'));
	});
});

describe('deckAndLevel', () => {
	function controller(over: { sessionLevel?: string; entries?: Record<number, Partial<Entry>> } = {}) {
		return {
			deckNames: new Map([['d1', 'Kitchen']]),
			entries: over.entries ?? {},
			sessionLevel: over.sessionLevel ?? ''
		} as unknown as StudySessionController;
	}
	const itemIn = (deckIds: string[]): FlowItem => fromCard(build.card({ deckIds }));

	it("names the card's first deck, General for general", () => {
		expect(deckAndLevel(controller(), itemIn(['d1', 'general'])).deck).toBe('Kitchen');
		expect(deckAndLevel(controller(), itemIn(['general', 'd1'])).deck).toBe(t('flashcards.deck.general'));
	});

	it('has no deck tag for an unknown deck or none', () => {
		expect(deckAndLevel(controller(), itemIn(['gone'])).deck).toBeNull();
		expect(deckAndLevel(controller(), itemIn([])).deck).toBeNull();
	});

	it("takes a virtual item's decks", () => {
		const virtual: FlowItem = {
			cardId: 'x',
			kind: 'vocab',
			entryId: 1,
			virtual: true,
			card: null,
			deckIds: ['d1']
		};
		expect(deckAndLevel(controller(), virtual).deck).toBe('Kitchen');
	});

	it("names the session's level, else the entry's first level badge, else none", () => {
		const item = itemIn(['general']);
		const badge = { schemeName: 'JLPT', levelName: 'N5' };
		const entries = { 1: { badges: [badge] } as unknown as Partial<Entry> };
		expect(deckAndLevel(controller({ sessionLevel: 'HSK 1', entries }), item).level).toBe('HSK 1');
		expect(deckAndLevel(controller({ entries }), item).level).toBe(
			t('study.session.levelName', { scheme: 'JLPT', level: 'N5' })
		);
		expect(deckAndLevel(controller(), item).level).toBeNull();
	});
});
