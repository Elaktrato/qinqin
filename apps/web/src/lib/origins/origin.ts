// The character-origin record (contract 74, docs/contracts/origins/): what a
// Han character's shape comes from, from English Wiktionary's "Glyph origin"
// sections. The server reads origins packs strictly (Go internal/origins);
// a client decodes what a route serves with decodeOrigin, which refuses a
// malformed record and ignores unknown keys.

export const ORIGIN_KINDS = [
	'pictogram',
	'ideogram',
	'ideogrammic-compound',
	'phono-semantic-compound',
	'phonetic-loan',
	'derivative-cognate',
	'simplified',
	'other'
] as const;
export type OriginKind = (typeof ORIGIN_KINDS)[number];

export const ORIGIN_ROLES = ['semantic', 'phonetic', 'part'] as const;
export type OriginRole = (typeof ORIGIN_ROLES)[number];

export const ORIGIN_LIMITS = { textBytes: 1000, glossBytes: 200, components: 16 } as const;

export interface OriginComponent {
	char: string;
	role: OriginRole;
	gloss?: string;
}

export interface CharacterOrigin {
	char: string;
	kind: OriginKind;
	components?: OriginComponent[];
	text: string;
}

const HAN = /^\p{Script=Han}$/u;
const BIDI_OR_CONTROL = /[\p{Cc}‪-‮⁦-⁩]/u;
const encoder = new TextEncoder();

function oneCodePoint(s: string): number | null {
	const cps = [...s];
	return cps.length === 1 ? cps[0].codePointAt(0)! : null;
}

/** One Han character, not a radical form (Go lexicon.IsHan). */
function isHanChar(s: unknown): s is string {
	if (typeof s !== 'string') return false;
	const cp = oneCodePoint(s);
	if (cp === null || !HAN.test(s)) return false;
	return !((cp >= 0x2e80 && cp <= 0x2fdf) || cp === 0x303b || (cp >= 0x16fe0 && cp <= 0x16fff));
}

/** A component: one Han code point (radical forms included) or a CJK stroke. */
function isComponentChar(s: unknown): s is string {
	if (typeof s !== 'string') return false;
	const cp = oneCodePoint(s);
	return cp !== null && (HAN.test(s) || (cp >= 0x31c0 && cp <= 0x31ef));
}

function isText(s: unknown, maxBytes: number): s is string {
	return (
		typeof s === 'string' &&
		s.trim() !== '' &&
		s.trim() === s &&
		encoder.encode(s).length <= maxBytes &&
		!BIDI_OR_CONTROL.test(s)
	);
}

/** decodeOrigin returns the record, or null when it breaks a contract rule. */
export function decodeOrigin(raw: unknown): CharacterOrigin | null {
	if (typeof raw !== 'object' || raw === null || Array.isArray(raw)) return null;
	const r = raw as Record<string, unknown>;
	if (!isHanChar(r.char)) return null;
	if (!ORIGIN_KINDS.includes(r.kind as OriginKind)) return null;
	if (!isText(r.text, ORIGIN_LIMITS.textBytes)) return null;
	const out: CharacterOrigin = { char: r.char, kind: r.kind as OriginKind, text: r.text };
	if (r.components !== undefined) {
		if (!Array.isArray(r.components) || r.components.length === 0) return null;
		if (r.components.length > ORIGIN_LIMITS.components) return null;
		const comps: OriginComponent[] = [];
		for (const c of r.components as unknown[]) {
			if (typeof c !== 'object' || c === null) return null;
			const cc = c as Record<string, unknown>;
			if (!isComponentChar(cc.char)) return null;
			if (!ORIGIN_ROLES.includes(cc.role as OriginRole)) return null;
			const comp: OriginComponent = { char: cc.char, role: cc.role as OriginRole };
			if (cc.gloss !== undefined) {
				if (!isText(cc.gloss, ORIGIN_LIMITS.glossBytes)) return null;
				comp.gloss = cc.gloss;
			}
			comps.push(comp);
		}
		out.components = comps;
	}
	return out;
}

/** The Wiktionary page a record credits: https://en.wiktionary.org/wiki/<char>#<section>. */
export function originPageUrl(char: string, section: string): string {
	return 'https://en.wiktionary.org/wiki/' + encodeURIComponent(char) + '#' + section;
}
