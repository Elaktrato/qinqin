import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/sayings/answer.json';
import { decodeEntrySayings, decodeSayingsPage, sayingsHref, type Saying } from './sayings';

// The fixture writes an entry id as the entry's text; any positive number stands for it here.
const ids = new Map(fixture.entries.map((e, i) => [e.written, i + 1]));
function withIds(v: unknown): unknown {
	if (Array.isArray(v)) return v.map(withIds);
	if (typeof v !== 'object' || v === null) return v;
	return Object.fromEntries(
		Object.entries(v).map(([k, x]) => [
			k,
			k === 'entryId' && typeof x === 'string' ? (ids.get(x) ?? null) : withIds(x)
		])
	);
}

// What the client keeps of a saying of the answer.
function expected(raw: Record<string, unknown>): Saying {
	const source = raw.source as { name: string; license: string };
	return {
		id: raw.id,
		text: raw.text,
		variants: raw.variants,
		reading: raw.reading,
		kind: raw.kind,
		literal: raw.literal,
		meanings: raw.meanings,
		examples: raw.examples,
		origin: raw.origin,
		rude: raw.rude,
		entryId: raw.entryId,
		characters: raw.characters,
		source: source.name,
		license: source.license
	} as Saying;
}

describe('decode (docs/contracts/sayings/answer.json)', () => {
	it.each(fixture.cases.map((c) => [c.name, c] as const))('%s', (_name, c) => {
		const answer = withIds(c.answer) as { sayings: Record<string, unknown>[]; total?: number; kinds?: unknown };
		const want = answer.sayings.map(expected);
		if ('total' in answer) {
			expect(decodeSayingsPage(answer)).toEqual({ total: answer.total, kinds: answer.kinds, sayings: want });
		} else {
			expect(decodeEntrySayings(answer)).toEqual(want);
		}
	});
});

describe('lenient decode', () => {
	it('drops a saying it cannot read and keeps the rest', () => {
		const good = { text: 'nicht die Bohne', kind: 'idiom', meanings: ['not at all'] };
		const got = decodeEntrySayings({
			sayings: [
				good,
				{ text: '', kind: 'idiom', meanings: ['x'] },
				{ text: 'a', kind: 'riddle', meanings: ['x'] },
				{ text: 'b', kind: 'idiom' },
				7
			]
		});
		expect(got.map((s) => s.text)).toEqual(['nicht die Bohne']);
		expect(got[0]).toMatchObject({
			id: 'nicht die Bohne',
			variants: [],
			examples: [],
			characters: [],
			entryId: null,
			rude: false
		});
	});
	it('a malformed answer is no saying', () => {
		expect(decodeEntrySayings(null)).toEqual([]);
		expect(decodeSayingsPage('x')).toEqual({ total: 0, kinds: [], sayings: [] });
	});
	it('drops kinds it does not know and keeps a total no smaller than the page', () => {
		const page = decodeSayingsPage({
			total: 0,
			kinds: [
				{ kind: 'riddle', count: 2 },
				{ kind: 'idiom', count: 1 }
			],
			sayings: [{ text: 'a', kind: 'idiom', meanings: ['b'] }]
		});
		expect(page.total).toBe(1);
		expect(page.kinds).toEqual([{ kind: 'idiom', count: 1 }]);
	});
});

describe('sayingsHref', () => {
	it('links the page, with a search', () => {
		expect(sayingsHref()).toBe('/sayings');
		expect(sayingsHref('画 蛇')).toBe('/sayings?q=%E7%94%BB%20%E8%9B%87');
	});
});
