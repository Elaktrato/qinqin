import { describe, expect, it, vi } from 'vitest';
import type { StudyCard } from '#lib/studycore/types.ts';
import { removeOwnSentence, sentenceCardIds, type RemoveDeps } from './removeSentence';

const card = (over: Partial<StudyCard>): StudyCard => ({
	id: 'x',
	kind: 'sentence',
	entryId: 7,
	deckIds: ['general'],
	createdAt: '2026-11-01T00:00:00Z',
	...over
});

describe('sentenceCardIds (#279)', () => {
	it('picks the pinned sentence cards and read cards of that sentence only', () => {
		const later = '2026-11-02T00:00:00Z';
		const cards = [
			card({ id: 'first', sentenceId: 3 }),
			card({ id: 'a', sentenceId: 3, createdAt: later }),
			card({ id: 'b', sentenceId: 4, createdAt: later }),
			card({ id: 'c', kind: 'vocab', sentenceId: 3 }),
			card({ id: 'd', entryId: 8, sentenceId: 3 }),
			card({ id: 'e', kind: 'cloze', sentenceId: 3 }),
			card({ id: 'f', kind: 'read', sentenceId: 3 }),
			card({ id: 'g', kind: 'read', sentenceId: 4 })
		];
		// Read the sentence cards (#184) of that sentence go with it too; the word's first sentence card rotates
		// through its sentences, so it stays and the sentence just leaves its rotation.
		expect(sentenceCardIds(cards, 7, 3)).toEqual(['a', 'f']);
	});

	it("keeps the word's rotating card even when it is the only one", () => {
		expect(sentenceCardIds([card({ id: 'only', sentenceId: 3 })], 7, 3)).toEqual([]);
	});
});

describe('removeOwnSentence (#279)', () => {
	// The word's rotating card, then one pinned to sentence 3 (made per saved sentence before the cards rotated).
	const workspaceOne = [
		card({ id: 'rotating', sentenceId: 3 }),
		card({ id: 's1', sentenceId: 3, createdAt: '2026-11-02T00:00:00Z' })
	];
	function deps(over: Partial<RemoveDeps> = {}): RemoveDeps {
		return {
			remove: vi.fn(async () => {}),
			workspaces: [1, 2],
			cards: vi.fn(async (ws: number) => (ws === 1 ? workspaceOne : [card({ id: 'other', sentenceId: 9 })])),
			deleteCards: vi.fn(async () => {}),
			...over
		};
	}

	it('deletes the sentence, then its cards in each workspace that has one', async () => {
		const d = deps();
		expect(await removeOwnSentence(d, 7, 3)).toEqual({ cardsLeft: false });
		expect(d.remove).toHaveBeenCalledWith(7, 3);
		expect(d.deleteCards).toHaveBeenCalledOnce();
		expect(d.deleteCards).toHaveBeenCalledWith(1, ['s1']);
	});

	it('a failed delete of the sentence touches no card', async () => {
		const d = deps({ remove: vi.fn(async () => Promise.reject(new Error('offline'))) });
		await expect(removeOwnSentence(d, 7, 3)).rejects.toThrow('offline');
		expect(d.cards).not.toHaveBeenCalled();
	});

	it('a workspace that fails reports cards left and the others go on', async () => {
		const d = deps({
			workspaces: [2, 1],
			cards: vi.fn(async (ws: number) => {
				if (ws === 2) throw new Error('offline');
				return workspaceOne;
			})
		});
		expect(await removeOwnSentence(d, 7, 3)).toEqual({ cardsLeft: true });
		expect(d.deleteCards).toHaveBeenCalledWith(1, ['s1']);
	});
});
