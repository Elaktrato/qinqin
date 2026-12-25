// Words that go together (docs/contracts/collocations/answer.json): GET /api/entries/{id}/collocations, the entry's
// typical phrases (eine Entscheidung treffen, 打电话) with the partner of each. The decode is lenient: unknown keys
// are ignored, a phrase without its partner (or whose partner it does not hold) is dropped, a missing reading or
// meaning reads as empty, and anything malformed is no phrases.

/** One phrase: the phrase, the part of it that goes with the word, its reading and meaning (both may be empty). */
export interface Collocation {
	phrase: string;
	partner: string;
	reading: string;
	meaning: string;
}

/** The pack a phrase list comes from. */
export interface CollocationSource {
	packId: string;
	name: string;
	license: string;
}

/** The entry's phrases, how many the pack has in all, and the pack's credit (null: none). */
export interface Collocations {
	collocations: Collocation[];
	total: number;
	source: CollocationSource | null;
}

const record = (v: unknown): Record<string, unknown> | null =>
	typeof v === 'object' && v !== null && !Array.isArray(v) ? (v as Record<string, unknown>) : null;

const text = (v: unknown): v is string => typeof v === 'string' && v.trim() !== '';

const str = (v: unknown): string => (typeof v === 'string' ? v : '');

/** decodeCollocation is one phrase, or null when it has no partner it holds. */
export function decodeCollocation(raw: unknown): Collocation | null {
	const r = record(raw);
	if (r === null || !text(r.phrase) || !text(r.partner) || !r.phrase.includes(r.partner)) return null;
	return { phrase: r.phrase, partner: r.partner, reading: str(r.reading), meaning: str(r.meaning) };
}

function decodeSource(raw: unknown): CollocationSource | null {
	const r = record(raw);
	if (r === null || !text(r.packId)) return null;
	return { packId: r.packId, name: text(r.name) ? r.name : r.packId, license: str(r.license) };
}

/** decodeCollocations is the answer's phrases in its order; none for a malformed answer. */
export function decodeCollocations(raw: unknown): Collocations {
	const r = record(raw);
	if (r === null || !Array.isArray(r.collocations)) return { collocations: [], total: 0, source: null };
	const collocations = r.collocations.map(decodeCollocation).filter((c): c is Collocation => c !== null);
	const total =
		typeof r.total === 'number' && Number.isInteger(r.total)
			? Math.max(r.total, collocations.length)
			: collocations.length;
	return { collocations, total, source: decodeSource(r.source) };
}

/** splitAtPartner cuts a phrase around its partner's first occurrence: [before, partner, after]. */
export function splitAtPartner(c: Collocation): [string, string, string] {
	const at = c.phrase.indexOf(c.partner);
	if (at < 0) return [c.phrase, '', ''];
	return [c.phrase.slice(0, at), c.partner, c.phrase.slice(at + c.partner.length)];
}

/** COLLOCATIONS_FIRST is how many phrases the entry page shows before "Show more". */
export const COLLOCATIONS_FIRST = 12;
