// Rich glosses (#299, docs/contracts/yomitan/README.md, "Structured content"): the sanitised structured content of a
// Yomitan dictionary's senses, as the server stores it in a sense's `rich`. A client renders it through the same
// whitelist again, never as HTML: parseRich keeps only what the contract allows (the fixture's `client` cases).

/** A rich gloss node: a text, or an element of the whitelist. */
export type RichNode = string | RichElement;

export interface RichElement {
	tag: RichTag;
	content?: RichNode[];
	lang?: string;
	title?: string;
	style?: RichStyle[];
	colSpan?: number;
	rowSpan?: number;
	href?: string;
	path?: string;
	width?: number;
	height?: number;
	alt?: string;
}

export const RICH_TAGS = [
	'br',
	'ruby',
	'rt',
	'rp',
	'span',
	'div',
	'ol',
	'ul',
	'li',
	'table',
	'thead',
	'tbody',
	'tfoot',
	'tr',
	'td',
	'th',
	'details',
	'summary',
	'a',
	'img'
] as const;
export type RichTag = (typeof RICH_TAGS)[number];

export const RICH_STYLES = ['bold', 'italic', 'underline', 'line-through'] as const;
export type RichStyle = (typeof RICH_STYLES)[number];

/** One line of a kanji sense's info: on and kun readings, a stat (with its dictionary label) or the frequency. */
export interface RichInfo {
	key: 'onyomi' | 'kunyomi' | 'stat' | 'freq';
	name?: string;
	label?: string;
	value: string;
}

/** A sense's rich column as a client uses it. */
export interface SenseRich {
	/** One element per gloss of the sense; null for a plain gloss. */
	glosses: (RichNode[] | null)[];
	tagNotes: Record<string, string>;
	info: RichInfo[];
}

const LANG = /^[A-Za-z]{2,3}(-[A-Za-z0-9]{1,8})*$/;
const MAX_DEPTH = 24;
const MIN_EM = 0.5;
const MAX_EM = 40;
const MAX_SPAN = 20;

function isObject(v: unknown): v is Record<string, unknown> {
	return typeof v === 'object' && v !== null && !Array.isArray(v);
}

/** cleanPath: a clean relative member path (no "..", no leading "/", no backslash, no empty part). */
export function cleanPath(p: string): boolean {
	if (p === '' || p.startsWith('/') || p.includes('\\') || p.includes('\0')) return false;
	return p.split('/').every((part) => part !== '' && part !== '.' && part !== '..');
}

/** safeHref: an https link or a search:<term> link, else null. */
export function safeHref(href: unknown): string | null {
	if (typeof href !== 'string') return null;
	if (href.startsWith('search:')) return href.length > 'search:'.length ? href : null;
	if (!href.startsWith('https://')) return null;
	try {
		const u = new URL(href);
		return u.protocol === 'https:' && u.hostname !== '' && u.username === '' && u.password === '' ? href : null;
	} catch {
		return null;
	}
}

function em(v: unknown): number | undefined {
	return typeof v === 'number' && Number.isFinite(v) && v >= MIN_EM && v <= MAX_EM ? v : undefined;
}

function span(v: unknown): number | undefined {
	return typeof v === 'number' && Number.isInteger(v) && v >= 1 && v <= MAX_SPAN ? v : undefined;
}

function text(v: unknown): string | undefined {
	return typeof v === 'string' && v !== '' ? v : undefined;
}

function nodes(raw: unknown, depth: number): RichNode[] {
	if (!Array.isArray(raw)) return [];
	const out: RichNode[] = [];
	for (const item of raw) out.push(...node(item, depth));
	return out;
}

function node(raw: unknown, depth: number): RichNode[] {
	if (typeof raw === 'string') return raw === '' ? [] : [raw];
	if (!isObject(raw) || depth > MAX_DEPTH) return [];
	const tag = raw.tag;
	const content = nodes(raw.content, depth + 1);
	if (typeof tag !== 'string' || !(RICH_TAGS as readonly string[]).includes(tag)) return content;
	const el: RichElement = { tag: tag as RichTag };
	if (tag === 'img') {
		const path = typeof raw.path === 'string' ? raw.path : '';
		const alt = text(raw.alt);
		if (!cleanPath(path)) return alt ? [alt] : [];
		el.path = path;
		const width = em(raw.width);
		const height = em(raw.height);
		if (width !== undefined) el.width = width;
		if (height !== undefined) el.height = height;
		if (alt) el.alt = alt;
	} else if (tag !== 'br') {
		if (content.length === 0) return [];
		el.content = content;
	}
	if (tag === 'a') {
		const href = safeHref(raw.href);
		if (href === null) el.tag = 'span';
		else el.href = href;
	}
	if (typeof raw.lang === 'string' && LANG.test(raw.lang)) el.lang = raw.lang;
	const title = text(raw.title);
	if (title) el.title = title;
	if (Array.isArray(raw.style)) {
		const style = RICH_STYLES.filter((s) => (raw.style as unknown[]).includes(s));
		if (style.length > 0) el.style = style;
	}
	if (tag === 'td' || tag === 'th') {
		const c = span(raw.colSpan);
		const r = span(raw.rowSpan);
		if (c !== undefined) el.colSpan = c;
		if (r !== undefined) el.rowSpan = r;
	}
	return [el];
}

/** parseRich: what a client shows of a rich gloss (the contract's client rule); not a list is nothing. */
export function parseRich(raw: unknown): RichNode[] {
	return nodes(raw, 1);
}

/** parseSenseRich: a sense's rich column (absent or malformed: nothing rich). */
export function parseSenseRich(raw: unknown): SenseRich {
	const out: SenseRich = { glosses: [], tagNotes: {}, info: [] };
	if (!isObject(raw)) return out;
	if (Array.isArray(raw.glosses)) {
		out.glosses = raw.glosses.map((g) => {
			const n = Array.isArray(g) ? parseRich(g) : [];
			return n.length > 0 ? n : null;
		});
	}
	if (isObject(raw.tagNotes)) {
		for (const [k, v] of Object.entries(raw.tagNotes)) if (typeof v === 'string') out.tagNotes[k] = v;
	}
	if (Array.isArray(raw.info)) {
		for (const i of raw.info) {
			if (!isObject(i) || typeof i.value !== 'string') continue;
			if (i.key !== 'onyomi' && i.key !== 'kunyomi' && i.key !== 'stat' && i.key !== 'freq') continue;
			const line: RichInfo = { key: i.key, value: i.value };
			if (typeof i.name === 'string') line.name = i.name;
			if (typeof i.label === 'string') line.label = i.label;
			out.info.push(line);
		}
	}
	return out;
}

/**
 * richGlossesFor: the rich trees of the glosses a view shows of a sense (a display unit holds some of the sense's
 * glosses, in order), aligned with shown; null where a gloss is plain.
 */
export function richGlossesFor(
	sense: { glosses: readonly string[]; rich?: unknown },
	shown: readonly string[]
): (RichNode[] | null)[] {
	const rich = parseSenseRich(sense.rich).glosses;
	if (rich.length === 0) return shown.map(() => null);
	const used = new Set<number>();
	return shown.map((g) => {
		const i = sense.glosses.findIndex((x, k) => x === g && !used.has(k));
		if (i < 0) return null;
		used.add(i);
		return rich[i] ?? null;
	});
}

/** mediaUrl: the server route of a picture of a dictionary's structured content (signed-in users). */
export function mediaUrl(dictionaryId: number, path: string): string {
	return `/api/dictionaries/${dictionaryId}/media?path=${encodeURIComponent(path)}`;
}

/** searchUrl: the app's search for a search:<term> link. */
export function searchUrl(href: string): string {
	return `/search?q=${encodeURIComponent(href.slice('search:'.length))}`;
}
