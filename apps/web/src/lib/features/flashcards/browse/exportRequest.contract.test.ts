// docs/contracts/export/cards.json (#141): what the card browser sends per
// card when it exports, the Anki kinds and the card limit.
import { describe, expect, it } from 'vitest';

import fixture from '../../../../../../../docs/contracts/export/cards.json';
import type { StudyCard } from '#lib/studycore/types.ts';
import { makeRow } from './browseRows';
import { APKG_KINDS, MAX_EXPORT_CARDS, csvOnlyKinds, exportBody, exportItem } from './exportRequest';

type FixtureRow = (typeof fixture.request)[number]['row'];

function rowOf(raw: FixtureRow, kind: StudyCard['kind'] = 'vocab') {
	const card: StudyCard = {
		id: raw.id,
		kind,
		entryId: 1201,
		deckIds: ['general'],
		createdAt: '2026-11-01T10:00:00Z'
	};
	return makeRow({
		card,
		base: null,
		schedule: raw.schedule,
		lastMs: raw.last === null ? null : Date.parse(raw.last),
		lapses: raw.lapses,
		reviews: raw.reviews,
		buried: false
	});
}

describe('export request (export/cards.json)', () => {
	for (const c of fixture.request) {
		it(c.name, () => {
			expect(exportItem(rowOf(c.row), c.scheduling)).toEqual(c.expect);
		});
	}

	it('the Anki kinds and the card limit are the contract’s', () => {
		expect([...APKG_KINDS]).toEqual(fixture.apkgKinds);
		expect(MAX_EXPORT_CARDS).toBe(fixture.limits.maxCards);
	});

	it('the body carries the workspace, format, switch and the client’s name of the general deck', () => {
		const rows = [rowOf(fixture.request[0].row)];
		expect(
			exportBody(rows, { workspaceId: 7, format: 'apkg', scheduling: true, generalDeck: 'Allgemein' })
		).toEqual({
			workspaceId: 7,
			format: 'apkg',
			scheduling: true,
			generalDeck: 'Allgemein',
			cards: [fixture.request[0].expect]
		});
	});

	it('csvOnlyKinds lists the kinds an Anki file leaves out, in kind order, with their count', () => {
		const rows = [
			rowOf({ ...fixture.request[1].row, id: 'c-tone-1' }, 'tone'),
			rowOf({ ...fixture.request[1].row, id: 'c-vocab-1' }, 'vocab'),
			rowOf({ ...fixture.request[1].row, id: 'c-writing-1' }, 'writing'),
			rowOf({ ...fixture.request[1].row, id: 'c-tone-2' }, 'tone'),
			rowOf({ ...fixture.request[1].row, id: 'c-cloze-1' }, 'cloze')
		];
		expect(csvOnlyKinds(rows)).toEqual({ count: 3, kinds: ['writing', 'tone'] });
	});
});
