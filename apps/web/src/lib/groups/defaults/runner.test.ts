import { describe, expect, it } from 'vitest';
import { DeckUnavailable, runDefaultDecks, type DeckRunnerDeps, type PendingDeck } from './runner';

// The deck grants of defaults (#314): the client copies each pending deck with the ordinary add-to-deck plan and
// says it is done; a deck that cannot exist here (no such pack, no Starter set) is given up; a failure stays pending.

function deps(pending: PendingDeck[], over: Partial<DeckRunnerDeps> = {}) {
	const calls: string[] = [];
	const d: DeckRunnerDeps = {
		list: async () => pending,
		done: async (ws, key) => void calls.push(`done ${ws} ${key}`),
		workspaces: () => [
			{ id: 7, language: 'zh' },
			{ id: 9, language: 'ja' }
		],
		addLevel: async (ws, language, deck) => void calls.push(`level ${ws} ${language} ${deck.packId}/${deck.level}`),
		addStarter: async (ws, language) => void calls.push(`starter ${ws} ${language}`),
		alive: () => true,
		...over
	};
	return { d, calls };
}

describe('runDefaultDecks', () => {
	it('copies every pending deck into its workspace and marks it done', async () => {
		const { d, calls } = deps([
			{ workspaceId: 7, key: 'starter', deck: { type: 'starter' } },
			{ workspaceId: 9, key: 'level:jlpt-kanji:N5', deck: { type: 'level', packId: 'jlpt-kanji', level: 'N5' } }
		]);
		expect(await runDefaultDecks(d)).toBe(2);
		expect(calls).toEqual([
			'starter 7 zh',
			'done 7 starter',
			'level 9 ja jlpt-kanji/N5',
			'done 9 level:jlpt-kanji:N5'
		]);
	});

	it('gives up a deck that cannot exist here, and keeps one that failed for the next time', async () => {
		const { d, calls } = deps(
			[
				{ workspaceId: 7, key: 'level:gone:1', deck: { type: 'level', packId: 'gone', level: '1' } },
				{ workspaceId: 9, key: 'starter', deck: { type: 'starter' } }
			],
			{
				addLevel: async () => {
					throw new DeckUnavailable();
				},
				addStarter: async () => {
					throw new Error('offline');
				}
			}
		);
		expect(await runDefaultDecks(d)).toBe(0);
		expect(calls).toEqual(['done 7 level:gone:1']);
	});

	it('leaves a grant of a workspace this device does not list, and stops when the session ends', async () => {
		let alive = true;
		const { d, calls } = deps(
			[
				{ workspaceId: 42, key: 'starter', deck: { type: 'starter' } },
				{ workspaceId: 7, key: 'starter', deck: { type: 'starter' } },
				{ workspaceId: 9, key: 'starter', deck: { type: 'starter' } }
			],
			{ alive: () => alive }
		);
		const add = d.addStarter;
		d.addStarter = async (ws, language) => {
			await add(ws, language);
			alive = false;
		};
		expect(await runDefaultDecks(d)).toBe(0);
		expect(calls).toEqual(['starter 7 zh']);
	});

	it('does nothing when the list cannot be read', async () => {
		const { d, calls } = deps([], {
			list: async () => {
				throw new Error('offline');
			}
		});
		expect(await runDefaultDecks(d)).toBe(0);
		expect(calls).toEqual([]);
	});
});
