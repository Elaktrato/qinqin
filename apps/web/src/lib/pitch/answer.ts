// GET /api/entries/{id}/pitch (#182, contract 128, docs/contracts/pitch/answer.json): the
// pitch accent of an entry's readings, decoded leniently. Readings are kana; the answer
// carries no romanisation.
import { pattern, splitMorae, type PitchKind } from './pitch';
import type { PitchAccentPattern } from '#lib/speaking/japanese.ts';

/** One served accent of a reading. */
export interface PitchAccent {
	downstep: number;
	kind: PitchKind;
	pattern: string;
	tag?: string;
}

/** The pack a reading's accents come from; credit it with its licence wherever a line is drawn. */
export interface PitchSource {
	packId: string;
	name: string;
	license: string;
}

/** The pitch of one reading. */
export interface ReadingPitch {
	reading: string;
	morae: string[];
	accents: PitchAccent[];
	source: PitchSource;
}

const isObject = (v: unknown): v is Record<string, unknown> => typeof v === 'object' && v !== null && !Array.isArray(v);
const nonEmpty = (v: unknown): v is string => typeof v === 'string' && v !== '';

function decodeAccent(raw: unknown, morae: number): PitchAccent | null {
	if (!isObject(raw) || typeof raw.downstep !== 'number') return null;
	const want = pattern(morae, raw.downstep);
	if (want === null || raw.kind !== want.kind || raw.pattern !== want.pattern) return null;
	if (raw.tag !== undefined && !nonEmpty(raw.tag)) return null;
	const a: PitchAccent = { downstep: raw.downstep, kind: want.kind, pattern: want.pattern };
	if (raw.tag !== undefined) a.tag = raw.tag as string;
	return a;
}

function decodeReading(raw: unknown): ReadingPitch | null {
	if (!isObject(raw) || !nonEmpty(raw.reading) || !Array.isArray(raw.morae) || !Array.isArray(raw.accents))
		return null;
	const morae = splitMorae(raw.reading);
	const served: unknown[] = raw.morae;
	if (morae === null || morae.length !== served.length || morae.some((m, i) => m !== served[i])) return null;
	const s = raw.source;
	if (!isObject(s) || !nonEmpty(s.packId) || !nonEmpty(s.name) || !nonEmpty(s.license)) return null;
	const accents: PitchAccent[] = [];
	for (const a of raw.accents) {
		const got = decodeAccent(a, morae.length);
		if (got === null) return null;
		accents.push(got);
	}
	if (accents.length === 0) return null;
	return { reading: raw.reading, morae, accents, source: { packId: s.packId, name: s.name, license: s.license } };
}

/**
 * decodePitchAnswer decodes the route's answer: the readings that keep to the contract (a
 * reading breaking it is dropped), or null when the answer is not an object with a pitch list.
 */
export function decodePitchAnswer(raw: unknown): ReadingPitch[] | null {
	if (!isObject(raw) || !Array.isArray(raw.pitch)) return null;
	const out: ReadingPitch[] = [];
	for (const r of raw.pitch) {
		const got = decodeReading(r);
		if (got !== null) out.push(got);
	}
	return out;
}

/**
 * accentPatterns gives a reading's accents in the shape the speaking feedback compares against (#213,
 * lib/speaking/japanese.ts): the word's morae and the downstep, the same numbering (0 heiban, n after the n-th mora).
 */
export function accentPatterns(r: ReadingPitch): PitchAccentPattern[] {
	return r.accents.map((a) => ({ morae: r.morae.length, downstep: a.downstep }));
}
