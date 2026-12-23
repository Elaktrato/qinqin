import { describe, expect, it } from 'vitest';
import { pairPartner, type PartnerHit } from './aspectPartners';

const verb = (id: number, written: string, stress: string, aspect: string, partners: string[]): PartnerHit => ({
	id,
	written,
	readings: [{ type: 'stress', value: stress }],
	attrs: { grammar: JSON.stringify({ pos: 'verb', aspect, aspectPartners: partners }) }
});

const HITS: Record<string, PartnerHit[]> = {
	сказать: [
		verb(7, 'сказать', 'сказа́ть', 'perfective', ['говори́ть']),
		verb(8, 'сказаться', 'сказа́ться', 'perfective', ['ска́зываться'])
	],
	говорить: [verb(9, 'говорить', 'говори́ть', 'imperfective', ['сказа́ть', 'поговорить'])],
	мочь: [verb(5, 'мочь', 'мочь', 'imperfective', ['смочь']), verb(6, 'мочь', 'мочь', 'imperfective', [])]
};
const find = async (q: string) => HITS[q] ?? [];

describe('the aspect partner of a verb (#721, R8.2)', () => {
	it('is the first partner, linked to its entry, when that entry lists the verb first in turn', async () => {
		expect(await pairPartner('говори́ть', ['сказа́ть', 'поговорить'], find)).toEqual({
			text: 'сказать',
			stressed: 'сказа́ть',
			href: '/entry/7'
		});
		expect((await pairPartner('сказа́ть', ['говори́ть'], find))?.href).toBe('/entry/9');
	});

	it('is none when the pairing is not mutual: a delimitative по- verb', async () => {
		expect(await pairPartner('поговори́ть', ['говори́ть'], find)).toBeNull();
	});

	it('is none when search finds no verb, several, or fails; or without partners', async () => {
		expect(await pairPartner('пойти́', ['идти́'], find)).toBeNull();
		expect(await pairPartner('смочь', ['мочь'], find)).toBeNull();
		expect(
			await pairPartner('говори́ть', ['сказа́ть'], async () => {
				throw new Error('offline');
			})
		).toBeNull();
		expect(await pairPartner('говори́ть', [], find)).toBeNull();
	});

	it("takes the verb whose stress is the partner's when several share the form", async () => {
		const both = async () => [
			verb(1, 'нарезать', 'наре́зать', 'perfective', ['нареза́ть']),
			verb(2, 'нарезать', 'нареза́ть', 'imperfective', ['наре́зать'])
		];
		expect((await pairPartner('нареза́ть', ['наре́зать'], both))?.href).toBe('/entry/1');
	});
});
