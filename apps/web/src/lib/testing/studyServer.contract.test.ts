// docs/contracts/sync/push-versions.json (contract 159, #455) on the test server: the stand-in the flush tests run
// against follows the server's version-checked push, case by case as the Go tests read them
// (server/internal/sync/contract_versions_test.go). The `invalid` bodies are the server's alone (not modelled here).
import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/sync/push-versions.json';
import type { CardRow } from '#lib/studycore/rows.ts';
import { StudyServer } from './studyServer';

const WS = 7;
const ID = fixture.card.id;

function card(deckIds: string[], updatedAt: string, deleted: boolean, version?: number): Record<string, unknown> {
	return {
		...fixture.card,
		workspaceId: WS,
		deckIds,
		updatedAt,
		...(deleted ? { deletedAt: updatedAt } : {}),
		...(version === undefined ? {} : { version, deletedAt: deleted ? updatedAt : null })
	};
}

describe('docs/contracts/sync/push-versions.json: the test server', () => {
	it('has every case', () => {
		expect(fixture.cases.length).toBeGreaterThanOrEqual(10);
	});

	for (const c of fixture.cases) {
		it(c.name, async () => {
			const server = new StudyServer({ now: () => Date.parse('2026-12-07T13:00:00.000Z') });
			const s = c.stored;
			if (s !== null)
				server.putTyped('cards', card(s.deckIds, s.editedAt, s.deleted, s.version) as unknown as CardRow);
			const body: Record<string, unknown> = { cards: [card(c.push.deckIds, c.push.updatedAt, c.push.deleted)] };
			if ('condition' in c && c.condition !== undefined) {
				body.baseVersions = [{ collection: 'cards', workspaceId: WS, id: ID, version: c.condition.version }];
			}
			const answer = (await (
				await server.fetch('/api/sync/push', { method: 'POST', body: JSON.stringify(body) })
			).json()) as {
				dataAccepted: number;
				dataSkipped: number;
				skipped: unknown[];
			};
			if (c.expect.skipped) {
				expect(answer).toMatchObject({
					dataAccepted: 0,
					dataSkipped: 1,
					skipped: [{ collection: 'cards', id: ID }]
				});
			} else {
				expect(answer).toMatchObject({ dataAccepted: 1, dataSkipped: 0, skipped: [] });
			}
			const stored = server.typedRows('cards', WS)[0] as CardRow | undefined;
			const row = c.expect.row;
			if (row === null) {
				expect(stored).toBeUndefined();
			} else {
				expect({
					version: stored?.version,
					deckIds: stored?.deckIds,
					deleted: stored?.deletedAt !== null
				}).toEqual(row);
			}
		});
	}
});
