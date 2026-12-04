// Japanese pitch accent (#182, contract 128, docs/contracts/pitch/): the rules a client
// draws pitch lines from (#281) — morae, the reading key, the H/L pattern of a downstep
// and the accents column of the pitch data package. The same rules as Go internal/pitch.

/** The kind of a pattern (patterns.json). */
export type PitchKind = 'heiban' | 'atamadaka' | 'nakadaka' | 'odaka';

/** One accent of a reading: its downstep and the source's part-of-speech tag, if any. */
export interface Accent {
	downstep: number;
	tag?: string;
}

const isKana = (c: number) => (c >= 0x3041 && c <= 0x3096) || (c >= 0x30a1 && c <= 0x30fa) || c === 0x30fc;
const joins = new Set([...'ぁぃぅぇぉゃゅょゎァィゥェォャュョヮ']);

/** splitMorae splits a kana reading into morae (morae.json); null when it is not a reading. */
export function splitMorae(reading: string): string[] | null {
	if (reading === '') return null;
	const out: string[] = [];
	for (const ch of reading) {
		if (!isKana(ch.codePointAt(0) ?? 0)) return null;
		if (joins.has(ch) && out.length > 0) out[out.length - 1] += ch;
		else out.push(ch);
	}
	return out;
}

/** readingKey is a reading's lookup key: katakana U+30A1-U+30F6 as hiragana. */
export function readingKey(reading: string): string {
	return reading.replace(/[ァ-ヶ]/g, (c) => String.fromCharCode(c.charCodeAt(0) - 0x60));
}

/**
 * pattern is the H/L letters of a word of `morae` morae with `downstep`: one per mora and one
 * for a following particle, and its kind (patterns.json); null outside 0..morae or for no morae.
 */
export function pattern(morae: number, downstep: number): { pattern: string; kind: PitchKind } | null {
	if (!Number.isInteger(morae) || !Number.isInteger(downstep) || morae < 1 || downstep < 0 || downstep > morae) {
		return null;
	}
	let p = '';
	for (let pos = 1; pos <= morae + 1; pos++) {
		if (downstep === 0) p += pos === 1 ? 'L' : 'H';
		else if (downstep === 1) p += pos === 1 ? 'H' : 'L';
		else p += pos >= 2 && pos <= downstep ? 'H' : 'L';
	}
	const kind: PitchKind =
		downstep === 0 ? 'heiban' : downstep === 1 ? 'atamadaka' : downstep === morae ? 'odaka' : 'nakadaka';
	return { pattern: p, kind };
}

const MAX_ACCENTS = 16;
const MAX_TAG = 16;

function validTag(t: string): boolean {
	// eslint-disable-next-line no-control-regex
	return t !== '' && [...t].length <= MAX_TAG && !/[(),\t\u0000-\u001f\u007f-\u009f]/.test(t);
}

/** parseAccents reads an accents column (accents.json); null when it is malformed. */
export function parseAccents(s: string): Accent[] | null {
	const items = s.split(',');
	if (items.length > MAX_ACCENTS) return null;
	const out: Accent[] = [];
	let tag = '';
	for (let item of items) {
		if (item === '') return null;
		if (item.startsWith('(')) {
			const end = item.indexOf(')');
			if (end < 0) return null;
			const t = item.slice(1, end);
			if (!validTag(t)) return null;
			tag = t;
			item = item.slice(end + 1);
		}
		if (!/^(0|[1-9][0-9]?)$/.test(item)) return null;
		const a: Accent = tag ? { downstep: Number(item), tag } : { downstep: Number(item) };
		if (!out.some((x) => x.downstep === a.downstep && x.tag === a.tag)) out.push(a);
	}
	return out;
}

/** formatAccents writes accents in canonical form: a tag only where it differs from the item before. */
export function formatAccents(list: Accent[]): string {
	let prev = '';
	return list
		.map((a) => {
			const tag = a.tag ?? '';
			const s = (tag !== '' && tag !== prev ? `(${tag})` : '') + String(a.downstep);
			prev = tag;
			return s;
		})
		.join(',');
}
