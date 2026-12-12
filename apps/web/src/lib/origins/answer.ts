// GET /api/entries/{id}/origin (contract 74, docs/contracts/origins/answer.json): an entry's character origin
// with its components' entries and its source, and the view the origin section draws from it. The decode is
// lenient: unknown keys are ignored, and anything malformed is no origin (the page then shows nothing).

import type { MessageKey } from '#lib/i18n/index.ts';
import { decodeOrigin, originPageUrl, type CharacterOrigin, type OriginKind, type OriginRole } from './origin';

export interface OriginSource {
	packId: string;
	name: string;
	language: string;
	license: string;
	section: string;
}

export interface EntryOriginComponent {
	char: string;
	role: OriginRole;
	gloss?: string;
	entryId?: number;
}

/** An entry's origin: the record (of the headword or of a variant, `char`) and the pack it comes from. */
export interface EntryOrigin extends Omit<CharacterOrigin, 'components'> {
	components?: EntryOriginComponent[];
	source: OriginSource;
}

function text(v: unknown): v is string {
	return typeof v === 'string' && v.trim() !== '';
}

function decodeSource(raw: unknown): OriginSource | null {
	if (typeof raw !== 'object' || raw === null || Array.isArray(raw)) return null;
	const r = raw as Record<string, unknown>;
	if (!text(r.packId) || !text(r.license) || !text(r.section) || !text(r.language)) return null;
	if (!/^[A-Za-z][A-Za-z ]*$/.test(r.section)) return null;
	return {
		packId: r.packId,
		name: text(r.name) ? r.name : r.packId,
		language: r.language,
		license: r.license,
		section: r.section
	};
}

/** decodeOriginAnswer returns the answer's origin, or null for none or a malformed one. */
export function decodeOriginAnswer(raw: unknown): EntryOrigin | null {
	if (typeof raw !== 'object' || raw === null || Array.isArray(raw)) return null;
	const o = (raw as Record<string, unknown>).origin;
	if (typeof o !== 'object' || o === null || Array.isArray(o)) return null;
	const r = o as Record<string, unknown>;
	const record = decodeOrigin(r);
	const source = decodeSource(r.source);
	if (record === null || source === null) return null;
	const out: EntryOrigin = { char: record.char, kind: record.kind, text: record.text, source };
	if (record.components !== undefined) {
		const raws = r.components as Record<string, unknown>[];
		const comps: EntryOriginComponent[] = [];
		for (const [i, c] of record.components.entries()) {
			const id = raws[i].entryId;
			const comp: EntryOriginComponent = { ...c };
			if (id !== undefined) {
				if (typeof id !== 'number' || !Number.isSafeInteger(id) || id <= 0) return null;
				comp.entryId = id;
			}
			comps.push(comp);
		}
		out.components = comps;
	}
	return out;
}

const KIND_KEYS: Record<OriginKind, MessageKey> = {
	pictogram: 'entry.origin.kind.pictogram',
	ideogram: 'entry.origin.kind.ideogram',
	'ideogrammic-compound': 'entry.origin.kind.ideogrammicCompound',
	'phono-semantic-compound': 'entry.origin.kind.phonoSemanticCompound',
	'phonetic-loan': 'entry.origin.kind.phoneticLoan',
	'derivative-cognate': 'entry.origin.kind.derivativeCognate',
	simplified: 'entry.origin.kind.simplified',
	other: 'entry.origin.kind.other'
};

const ROLE_KEYS: Record<OriginRole, MessageKey> = {
	semantic: 'entry.origin.role.semantic',
	phonetic: 'entry.origin.role.phonetic',
	part: 'entry.origin.role.part'
};

export interface OriginView {
	kindKey: MessageKey;
	components: { char: string; roleKey: MessageKey; gloss: string | undefined; href: string | null }[];
	text: string;
	/** The variant whose origin stands in for the headword, else null. */
	shownFor: string | null;
	/** The language of the entry the explanation was written for, when it is not the shown entry's, else null. */
	otherLanguage: string | null;
	/** The Wiktionary page to credit and link. */
	page: string;
	license: string;
}

function primary(language: string): string {
	return language.trim().toLowerCase().split(/[-_]/)[0] ?? '';
}

/**
 * originView is what the origin section shows for `origin` on the entry `entry` (its headword and language).
 * `links: false` leaves the component links out (a course card stays in its lesson).
 */
export function originView(
	origin: EntryOrigin,
	entry: { written: string; language: string },
	opts: { links?: boolean } = {}
): OriginView {
	const links = opts.links ?? true;
	return {
		kindKey: KIND_KEYS[origin.kind],
		components: (origin.components ?? []).map((c) => ({
			char: c.char,
			roleKey: ROLE_KEYS[c.role],
			gloss: c.gloss,
			href: links && c.entryId !== undefined ? `/entry/${c.entryId}` : null
		})),
		text: origin.text,
		shownFor: origin.char !== entry.written ? origin.char : null,
		otherLanguage:
			primary(origin.source.language) !== primary(entry.language) ? primary(origin.source.language) : null,
		page: originPageUrl(origin.char, origin.source.section),
		license: origin.source.license
	};
}

/** mayHaveOrigin: only an entry whose headword is one Han character has an origin (the route answers null else). */
export function mayHaveOrigin(written: string): boolean {
	return /^\p{Script=Han}$/u.test(written);
}
