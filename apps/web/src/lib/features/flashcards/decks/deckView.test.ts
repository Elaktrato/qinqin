import { describe, expect, it } from 'vitest';
import { deckEntryIds, tabQuery, toggleNum } from './deckView';
import type { StudyCard } from '#lib/studycore/types.ts';

describe('one deck page', () => {
	it('lists the entries with a card in the deck once each, in id order', () => {
		const card = (entryId: number, deckIds: string[]) => ({ entryId, deckIds }) as unknown as StudyCard;
		expect(deckEntryIds([card(9, ['d']), card(3, ['d']), card(9, ['d']), card(5, ['e'])], 'd')).toEqual([3, 9]);
	});

	it('makes the rows query of each tab', () => {
		expect(tabQuery('x', 'all', 'all', 'added')).toEqual({
			text: 'x',
			state: 'all',
			kind: 'all',
			dueNow: false,
			sort: 'added',
			suspended: false
		});
		expect(tabQuery('', 'new', 'vocab', 'added')).toMatchObject({ state: 'new', kind: 'vocab' });
		expect(tabQuery('', 'due', 'all', 'added')).toMatchObject({ dueNow: true, suspended: false });
		expect(tabQuery('', 'suspended', 'all', 'added')).toMatchObject({ dueNow: false, suspended: true });
	});

	it('toggles a word in the selection', () => {
		expect(toggleNum([1, 2], 3)).toEqual([1, 2, 3]);
		expect(toggleNum([1, 2], 1)).toEqual([2]);
	});
});
