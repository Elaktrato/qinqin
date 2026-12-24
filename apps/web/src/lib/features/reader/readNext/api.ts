// POST /api/library/read-next (#183; docs/contracts/readnext/README.md): the counted candidates of a workspace with
// their figures against the known entries the client posts, and how many are still being counted. A strict decoder:
// an answer that breaks the contract is refused whole.
import { api } from '#lib/api/client.ts';

interface Base {
	key: string;
	language: string;
	/** The book's, the graded text's or the unit text's title, in the text's language. */
	title: string;
	tokens: number;
	known: number;
	percent: number;
	newWords: number;
	/** Only the start of a long chapter was counted. */
	sampled: boolean;
}

export type ReadNextCandidate =
	| (Base & { kind: 'book'; book: { id: number; chapter: number; chapters: number; chapterTitle: string } })
	| (Base & {
			kind: 'graded';
			graded: { id: string; level: number; levelName: string; bookId: number | null; chapter: number };
	  })
	| (Base & { kind: 'course'; course: { id: string; unit: string; unitTitle: Record<string, string> } });

export interface ReadNextAnswer {
	candidates: ReadNextCandidate[];
	pending: number;
	/** Seconds after which asking again finds more counted; 0 when nothing is pending. */
	retryAfter: number;
}

type Obj = Record<string, unknown>;
const isObj = (v: unknown): v is Obj => typeof v === 'object' && v !== null && !Array.isArray(v);
const isStr = (v: unknown): v is string => typeof v === 'string';
const isCount = (v: unknown): v is number => typeof v === 'number' && Number.isInteger(v) && v >= 0;
const isId = (v: unknown): v is number => isCount(v) && v > 0;

function need(ok: boolean, what: string): asserts ok {
	if (!ok) throw new Error(`read next: malformed answer (${what})`);
}

function decodeCandidate(v: unknown): ReadNextCandidate {
	need(isObj(v), 'candidate');
	need(isStr(v.key) && isStr(v.language) && isStr(v.title) && typeof v.sampled === 'boolean', 'candidate members');
	need(isCount(v.tokens) && v.tokens > 0 && isCount(v.known) && v.known <= v.tokens && isCount(v.newWords), 'counts');
	need(v.percent === Math.floor((100 * v.known) / v.tokens), 'percent');
	const base: Base = {
		key: v.key,
		language: v.language,
		title: v.title,
		tokens: v.tokens,
		known: v.known,
		percent: v.percent as number,
		newWords: v.newWords,
		sampled: v.sampled
	};
	switch (v.kind) {
		case 'book': {
			const b = v.book;
			need(
				isObj(b) &&
					isId(b.id) &&
					isCount(b.chapter) &&
					isId(b.chapters) &&
					b.chapter < b.chapters &&
					isStr(b.chapterTitle),
				'book'
			);
			return {
				...base,
				kind: 'book',
				book: { id: b.id, chapter: b.chapter, chapters: b.chapters, chapterTitle: b.chapterTitle }
			};
		}
		case 'graded': {
			const g = v.graded;
			need(
				isObj(g) &&
					isStr(g.id) &&
					isCount(g.level) &&
					isStr(g.levelName) &&
					(g.bookId === null || isId(g.bookId)) &&
					isCount(g.chapter),
				'graded'
			);
			return {
				...base,
				kind: 'graded',
				graded: {
					id: g.id,
					level: g.level,
					levelName: g.levelName,
					bookId: g.bookId as number | null,
					chapter: g.chapter
				}
			};
		}
		case 'course': {
			const c = v.course;
			need(
				isObj(c) &&
					isStr(c.id) &&
					isStr(c.unit) &&
					isObj(c.unitTitle) &&
					Object.values(c.unitTitle).every(isStr),
				'course'
			);
			return {
				...base,
				kind: 'course',
				course: { id: c.id, unit: c.unit, unitTitle: { ...(c.unitTitle as Record<string, string>) } }
			};
		}
		default:
			throw new Error('read next: malformed answer (kind)');
	}
}

/** decodeReadNext reads an answer; throws when it breaks the contract. */
export function decodeReadNext(body: unknown): ReadNextAnswer {
	need(isObj(body) && Array.isArray(body.candidates) && isCount(body.pending) && isCount(body.retryAfter), 'answer');
	return { candidates: body.candidates.map(decodeCandidate), pending: body.pending, retryAfter: body.retryAfter };
}

/** fetchReadNext asks for a workspace's candidates against the known entry ids. */
export async function fetchReadNext(workspace: number, known: readonly number[]): Promise<ReadNextAnswer> {
	return decodeReadNext(await api<unknown>('/api/library/read-next', { method: 'POST', body: { workspace, known } }));
}
