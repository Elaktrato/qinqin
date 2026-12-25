import { describe, expect, it } from 'vitest';
import pack from '../../../../../../../docs/contracts/phrasebooks/pack.json';
import situations from '../../../../../../../docs/contracts/phrasebooks/situations.json';
import { SITUATIONS, parsePhrasebook } from './data';

// The fixtures Go and web both pass (docs/contracts/phrasebooks/README.md). The server refuses a file that breaks a
// rule; the app reads what the server serves leniently, so here every file the format accepts reads whole.

const info = { packId: 'es-phrasebook', name: 'Spanish phrasebook', hash: 'h', license: 'CC-BY-SA-4.0' };

describe('phrasebooks contract', () => {
	it('names the situations in the order the app shows them', () => {
		expect([...SITUATIONS]).toEqual(situations.situations);
	});

	it.each(pack.cases.filter((c) => c.valid))('reads $name with every phrase', (c) => {
		const file = c.file as { situations: unknown[] };
		const book = parsePhrasebook({ ...info, ...file, phrases: c.phrases });
		expect(book).not.toBeNull();
		expect(book!.situations.reduce((n, s) => n + s.phrases.length, 0)).toBe(c.phrases);
	});
});
