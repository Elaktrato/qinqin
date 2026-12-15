// Grammar diagrams (#276): an example sentence drawn as blocks, one per part, each with its role in the sentence
// (subject, predicate, object, particle, ...). The parts are hand-written in the grammar pack (an example's `diagram`)
// and cover the sentence exactly, punctuation and white space left out. Each role has a hue (Okabe-Ito, made
// readable in the painted theme) and a line pattern, and every block is labelled with its role's name, so colour
// is never the only cue. Contract: docs/contracts/aids/diagrams.json.

import { t } from '#lib/i18n/index.ts';
import { MIN_GRAPH, MIN_TEXT, ratio } from '#lib/theme/contrast.ts';
import type { ThemeColors } from '#lib/theme/types.ts';
import { mixColor, readableOn } from './tones';

export const DIAGRAM_ROLES = [
	'topic',
	'subject',
	'predicate',
	'auxiliary',
	'object',
	'complement',
	'adverbial',
	'modifier',
	'particle',
	'connector',
	'other'
] as const;
export type DiagramRole = (typeof DIAGRAM_ROLES)[number];

export interface DiagramPart {
	text: string;
	role: DiagramRole;
}

export type RoleLine = 'solid' | 'double' | 'dashed' | 'dotted' | 'none';

/** Each role's starting hue and the line its block is drawn with (the pattern that is not a colour). */
export const ROLE_STYLES: Readonly<Record<DiagramRole, { hue: string; line: RoleLine }>> = {
	topic: { hue: '#56b4e9', line: 'solid' },
	subject: { hue: '#0072b2', line: 'solid' },
	predicate: { hue: '#d55e00', line: 'double' },
	auxiliary: { hue: '#e69f00', line: 'double' },
	object: { hue: '#009e73', line: 'solid' },
	complement: { hue: '#009e73', line: 'dashed' },
	adverbial: { hue: '#cc79a7', line: 'dashed' },
	modifier: { hue: '#f0e442', line: 'dashed' },
	particle: { hue: '#999999', line: 'dotted' },
	connector: { hue: '#999999', line: 'dotted' },
	other: { hue: '#999999', line: 'none' }
};

export const MAX_PARTS = 24;
export const MAX_PART_LENGTH = 40;

const SKIPPED = /[\p{P}\s]/gu;
const isRole = (v: unknown): v is DiagramRole =>
	typeof v === 'string' && (DIAGRAM_ROLES as readonly string[]).includes(v);

/** cover: the text a diagram's parts must join to: the sentence without punctuation and white space. */
const cover = (text: string): string => text.replace(SKIPPED, '');

/**
 * diagramOf: the example's diagram when it is valid for its text (known roles, 1 to 24 parts of 1 to 40 characters
 * without punctuation or white space, joining to the text without its punctuation and white space), else null.
 */
export function diagramOf(text: string, parts: readonly DiagramPart[] | null | undefined): DiagramPart[] | null {
	if (!Array.isArray(parts) || parts.length < 1 || parts.length > MAX_PARTS) return null;
	for (const p of parts) {
		if (typeof p?.text !== 'string' || !isRole(p.role)) return null;
		if (p.text === '' || [...p.text].length > MAX_PART_LENGTH || cover(p.text) !== p.text) return null;
	}
	if (parts.map((p) => p.text).join('') !== cover(text)) return null;
	return parts.map((p) => ({ text: p.text, role: p.role }));
}

/**
 * convertDiagram: the parts in another script. The joined parts are converted in one go (a phrase-level converter
 * can differ from block to block) and cut at the same code-point offsets; a conversion that changes the length gives
 * no diagram (null).
 */
export function convertDiagram(parts: readonly DiagramPart[], convert: (s: string) => string): DiagramPart[] | null {
	const converted = [...convert(parts.map((p) => p.text).join(''))];
	let at = 0;
	const out: DiagramPart[] = [];
	for (const p of parts) {
		const n = [...p.text].length;
		out.push({ text: converted.slice(at, at + n).join(''), role: p.role });
		at += n;
	}
	return at === converted.length ? out : null;
}

/** roleName: the role's name in the interface language, the label under a block. */
export function roleName(role: DiagramRole): string {
	switch (role) {
		case 'topic':
			return t('study.aids.diagram.role.topic');
		case 'subject':
			return t('study.aids.diagram.role.subject');
		case 'predicate':
			return t('study.aids.diagram.role.predicate');
		case 'auxiliary':
			return t('study.aids.diagram.role.auxiliary');
		case 'object':
			return t('study.aids.diagram.role.object');
		case 'complement':
			return t('study.aids.diagram.role.complement');
		case 'adverbial':
			return t('study.aids.diagram.role.adverbial');
		case 'modifier':
			return t('study.aids.diagram.role.modifier');
		case 'particle':
			return t('study.aids.diagram.role.particle');
		case 'connector':
			return t('study.aids.diagram.role.connector');
		default:
			return t('study.aids.diagram.role.other');
	}
}

/** diagramText: the text alternative, each block with its role's name in order ("我 — subject · 想 — auxiliary"). */
export function diagramText(parts: readonly DiagramPart[], roleName: (role: DiagramRole) => string): string {
	return parts.map((p) => `${p.text} — ${roleName(p.role)}`).join(' · ');
}

export interface RoleColor {
	/** The block's background: the hue tinted into the panel, light enough for the theme's text. */
	bg: string;
	/** The block's edge: the hue made visible on the panel (3:1). */
	edge: string;
}

/**
 * roleColors: each role's colours for a theme. The background is the hue mixed into `panel` by 18 %, less in 2 %
 * steps until the theme's `text` reads on it (4.5:1; the panel itself at the end); the edge is the hue moved toward
 * `text` until it reaches 3:1 on `panel`.
 */
export function roleColors(colors: Pick<ThemeColors, 'panel' | 'text'>): Record<DiagramRole, RoleColor> {
	const out = {} as Record<DiagramRole, RoleColor>;
	for (const role of DIAGRAM_ROLES) {
		const { hue } = ROLE_STYLES[role];
		let bg = colors.panel;
		for (let k = 9; k >= 1; k--) {
			const c = mixColor(colors.panel, hue, k * 0.02);
			if (ratio(colors.text, c) >= MIN_TEXT) {
				bg = c;
				break;
			}
		}
		out[role] = { bg, edge: readableOn(hue, colors, MIN_GRAPH) };
	}
	return out;
}

/** roleStyle: the custom properties a diagram's element carries for the painted theme (`--role-subject-bg: ...`). */
export function roleStyle(colors: Pick<ThemeColors, 'panel' | 'text'>): string {
	const all = roleColors(colors);
	return DIAGRAM_ROLES.map((role) => `--role-${role}-bg:${all[role].bg};--role-${role}-edge:${all[role].edge}`).join(
		';'
	);
}
