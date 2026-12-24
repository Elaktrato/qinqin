// Word families (docs/contracts/families/answer.json): GET /api/entries/{id}/families, the words made from the same
// root as the entry (Fahrer, Abfahrt, Fahrt from fahren). The decode is lenient: unknown keys are ignored, a word
// without an entry or a family without a root word is dropped, and anything malformed is no family.

/** One word of a family: its spelling, its entry (null: no dictionary has it) and the entry's first gloss. */
export interface FamilyWord {
	word: string;
	entryId: number | null;
	gloss: string;
}

/** One family: its root, the words shown (each with an entry), the family's size and the pack's credit. */
export interface WordFamily {
	root: FamilyWord;
	words: FamilyWord[];
	total: number;
	source: string;
	license: string;
}

const record = (v: unknown): Record<string, unknown> | null =>
	typeof v === 'object' && v !== null && !Array.isArray(v) ? (v as Record<string, unknown>) : null;

const text = (v: unknown): v is string => typeof v === 'string' && v.trim() !== '';

function decodeWord(raw: unknown): FamilyWord | null {
	const r = record(raw);
	if (r === null || !text(r.word)) return null;
	const entry = record(r.entry);
	const id = entry?.id;
	if (entry === null || typeof id !== 'number' || !Number.isInteger(id) || id <= 0) {
		return { word: r.word, entryId: null, gloss: '' };
	}
	const first = Array.isArray(entry.glosses) ? record(entry.glosses[0]) : null;
	return { word: r.word, entryId: id, gloss: text(first?.gloss) ? first.gloss : '' };
}

function decodeFamily(raw: unknown): WordFamily | null {
	const r = record(raw);
	if (r === null) return null;
	const root = decodeWord(r.root);
	if (root === null) return null;
	const words = (Array.isArray(r.words) ? r.words : [])
		.map(decodeWord)
		.filter((w): w is FamilyWord => w !== null && w.entryId !== null);
	const source = record(r.source);
	const total =
		typeof r.total === 'number' && Number.isInteger(r.total) ? Math.max(r.total, words.length) : words.length;
	return {
		root,
		words,
		total,
		source: text(source?.name) ? source.name : text(source?.packId) ? source.packId : '',
		license: text(source?.license) ? source.license : ''
	};
}

/** decodeFamilies is the answer's families, in its order; [] for none or a malformed answer. */
export function decodeFamilies(raw: unknown): WordFamily[] {
	const list = record(raw)?.families;
	if (!Array.isArray(list)) return [];
	return list.map(decodeFamily).filter((f): f is WordFamily => f !== null);
}

/** FAMILY_WORDS_FIRST is how many words a family shows before "Show more". */
export const FAMILY_WORDS_FIRST = 8;
