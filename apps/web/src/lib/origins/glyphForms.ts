// GET /api/entries/{id}/glyph-forms (#312, contract 190, docs/contracts/glyph-forms/answer.json): the historical
// forms of a character (oracle bone, bronze, seal, clerical script), each drawing with its author, licence and
// Wikimedia Commons file page. The decode is lenient: unknown keys are ignored, a malformed form is dropped.

import type { MessageKey } from '#lib/i18n/index.ts';

/** The scripts, oldest first: the order the forms are shown in. */
export const GLYPH_SCRIPTS = ['oracle', 'bronze', 'seal', 'clerical'] as const;
export type GlyphScript = (typeof GLYPH_SCRIPTS)[number];

export interface GlyphForm {
	script: GlyphScript;
	/** The character the drawing is of: the entry's own, or a variant (马 shows the drawing of 馬). */
	of: string;
	/** The drawing in canonical form; drawn through the picture gate (svgElement), never as markup. */
	svg: string;
	author: string;
	license: string;
	/** The drawing's Wikimedia Commons file page. */
	page: string;
	packId: string;
}

const COMMONS_FILE_PAGE = 'https://commons.wikimedia.org/wiki/File:';

function text(v: unknown): v is string {
	return typeof v === 'string' && v.trim() !== '';
}

function isScript(v: unknown): v is GlyphScript {
	return typeof v === 'string' && (GLYPH_SCRIPTS as readonly string[]).includes(v);
}

function decodeForm(raw: unknown): GlyphForm | null {
	if (typeof raw !== 'object' || raw === null || Array.isArray(raw)) return null;
	const r = raw as Record<string, unknown>;
	if (!isScript(r.script) || typeof r.of !== 'string' || [...r.of].length !== 1 || !/^\p{Script=Han}$/u.test(r.of)) {
		return null;
	}
	if (!text(r.svg) || !text(r.author) || !text(r.license) || !text(r.packId)) return null;
	if (
		typeof r.page !== 'string' ||
		!r.page.startsWith(COMMONS_FILE_PAGE) ||
		r.page.length === COMMONS_FILE_PAGE.length
	) {
		return null;
	}
	return {
		script: r.script,
		of: r.of,
		svg: r.svg,
		author: r.author,
		license: r.license,
		page: r.page,
		packId: r.packId
	};
}

/** decodeGlyphForms returns the answer's well-formed forms, at most one per script, in the answer's order. */
export function decodeGlyphForms(raw: unknown): GlyphForm[] {
	if (typeof raw !== 'object' || raw === null || Array.isArray(raw)) return [];
	const list = (raw as Record<string, unknown>).forms;
	if (!Array.isArray(list)) return [];
	const out: GlyphForm[] = [];
	for (const item of list) {
		const f = decodeForm(item);
		if (f !== null && !out.some((o) => o.script === f.script)) out.push(f);
	}
	return out;
}

/** The label of each script, with its period. */
export const SCRIPT_KEYS: Record<GlyphScript, { name: MessageKey; period: MessageKey }> = {
	oracle: { name: 'entry.origin.script.oracle', period: 'entry.origin.period.oracle' },
	bronze: { name: 'entry.origin.script.bronze', period: 'entry.origin.period.bronze' },
	seal: { name: 'entry.origin.script.seal', period: 'entry.origin.period.seal' },
	clerical: { name: 'entry.origin.script.clerical', period: 'entry.origin.period.clerical' }
};
