// The Markdown of the legal pages (#339, docs/contracts/branding/README.md "Markdown"): an administrator writes the
// terms, the privacy policy and the imprint in a small Markdown, and every client renders it from this tree. The
// tree holds text, never markup: HTML in the source stays text, a link keeps only an http(s), mailto or same-site
// address, and Markdown.svelte draws each node as an element of its own (no {@html}), so nothing the source says
// can run or style the page.
//
// Blocks: ATX headings (`#` to `######`; shown one level down, the page's title is the h1), paragraphs (a line break
// stays a line break, so an address keeps its lines), lists (`-`, `*`, `+`; `1.` or `1)`, one level), block quotes
// (`>`) and rules (`---`, `***`, `___`). Inline: `**strong**`, `__strong__`, `*em*`, `_em_` (not inside a word),
// `` `code` ``, `[text](address)`, `<https://…>` and backslash escapes.

export type Inline =
	| { type: 'text'; text: string }
	| { type: 'strong'; children: Inline[] }
	| { type: 'em'; children: Inline[] }
	| { type: 'code'; text: string }
	| { type: 'link'; href: string; children: Inline[] }
	| { type: 'br' };

export type Block =
	| { type: 'heading'; level: 2 | 3 | 4 | 5 | 6; children: Inline[] }
	| { type: 'paragraph'; children: Inline[] }
	| { type: 'list'; ordered: boolean; start: number; items: Inline[][] }
	| { type: 'quote'; children: Inline[] }
	| { type: 'rule' };

/** How far a closing mark is looked for, so text full of unmatched marks stays linear. */
const SEARCH = 2000;
/** How deep marks nest before the rest is text. */
const MAX_DEPTH = 8;

const HEADING = /^(#{1,6})[ \t]+(.*?)[ \t]*#*[ \t]*$/;
const RULE = /^ {0,3}([-*_])(?:[ \t]*\1){2,}[ \t]*$/;
const BULLET = /^ {0,3}[-*+][ \t]+(.*)$/;
const ORDERED = /^ {0,3}(\d{1,9})[.)][ \t]+(.*)$/;
const QUOTE = /^ {0,3}>[ \t]?(.*)$/;
const ESCAPABLE = '\\`*_{}[]()#+-.!<>|~';

/** safeHref: the address a link may keep (http, https, mailto or a path on this site), or null. */
export function safeHref(raw: string): string | null {
	const href = raw.trim();
	if ([...href].some((c) => /\s/.test(c) || (c.codePointAt(0) ?? 0) < 0x20 || c === '\u007f')) return null;
	if (/^https?:\/\/[^/]/i.test(href) || /^mailto:[^/]/i.test(href)) return href;
	if (href.startsWith('/') && !href.startsWith('//') && !href.includes('\\')) return href;
	return null;
}

/** find: the index of `ch` in s from `from` within SEARCH characters, or -1. */
function find(s: string, ch: string, from: number): number {
	const at = s.slice(from, from + SEARCH).indexOf(ch);
	return at === -1 ? -1 : from + at;
}

function pushText(out: Inline[], text: string): void {
	if (text === '') return;
	const last = out.at(-1);
	if (last?.type === 'text') last.text += text;
	else out.push({ type: 'text', text });
}

function isWordChar(c: string | undefined): boolean {
	return c !== undefined && /[\p{L}\p{N}]/u.test(c);
}

/** closing: the index of `mark` after `from` that closes an emphasis, or -1. */
function closing(s: string, mark: string, from: number): number {
	const limit = Math.min(s.length, from + SEARCH);
	for (let i = from; i < limit; i++) {
		if (s[i] === '\\') {
			i++;
			continue;
		}
		if (s.startsWith(mark, i) && i > from && !/\s/.test(s[i - 1])) {
			// `_` closes only at a word's end; a lone `*` must not be the start of `**`.
			if (mark[0] === '_' && isWordChar(s[i + mark.length])) continue;
			if (mark.length === 1 && s[i + 1] === mark) {
				i++;
				continue;
			}
			return i;
		}
	}
	return -1;
}

/** parseInline reads the inline marks of one block's text. */
export function parseInline(s: string, depth = 0): Inline[] {
	const out: Inline[] = [];
	if (depth > MAX_DEPTH) {
		pushText(out, s);
		return out;
	}
	let i = 0;
	while (i < s.length) {
		const c = s[i];
		if (c === '\\' && i + 1 < s.length && ESCAPABLE.includes(s[i + 1])) {
			pushText(out, s[i + 1]);
			i += 2;
			continue;
		}
		if (c === '\n') {
			out.push({ type: 'br' });
			i++;
			continue;
		}
		if (c === '`') {
			const end = find(s, '`', i + 1);
			if (end > i + 1) {
				out.push({ type: 'code', text: s.slice(i + 1, end) });
				i = end + 1;
				continue;
			}
		}
		if (c === '<') {
			const end = find(s, '>', i + 1);
			const href = end > i ? safeHref(s.slice(i + 1, end)) : null;
			if (href !== null && !href.startsWith('/')) {
				out.push({ type: 'link', href, children: [{ type: 'text', text: href.replace(/^mailto:/i, '') }] });
				i = end + 1;
				continue;
			}
		}
		if (c === '[') {
			const link = parseLink(s, i, depth);
			if (link !== null) {
				if (link.node.type === 'link') out.push(link.node);
				else
					for (const n of link.node.children) {
						if (n.type === 'text') pushText(out, n.text);
						else out.push(n);
					}
				i = link.end;
				continue;
			}
		}
		if (c === '*' || c === '_') {
			const double = s[i + 1] === c;
			const mark = double ? c + c : c;
			const opens = !/\s/.test(s[i + mark.length] ?? ' ') && (c === '*' || !isWordChar(s[i - 1]));
			const end = opens ? closing(s, mark, i + mark.length) : -1;
			if (end !== -1) {
				const children = parseInline(s.slice(i + mark.length, end), depth + 1);
				out.push(double ? { type: 'strong', children } : { type: 'em', children });
				i = end + mark.length;
				continue;
			}
			pushText(out, mark);
			i += mark.length;
			continue;
		}
		pushText(out, c);
		i++;
	}
	return out;
}

/** parseLink reads `[text](address)` at i; an unsafe address keeps the text only. */
function parseLink(
	s: string,
	i: number,
	depth: number
):
	| { node: Inline & { type: 'link' }; end: number }
	| { node: { type: 'plain'; children: Inline[] }; end: number }
	| null {
	let level = 0;
	let close = -1;
	const limit = Math.min(s.length, i + SEARCH);
	for (let j = i; j < limit; j++) {
		if (s[j] === '\\') {
			j++;
			continue;
		}
		if (s[j] === '[') level++;
		if (s[j] === ']' && --level === 0) {
			close = j;
			break;
		}
	}
	if (close === -1 || s[close + 1] !== '(') return null;
	const end = find(s, ')', close + 2);
	if (end === -1) return null;
	const children = parseInline(s.slice(i + 1, close), depth + 1).flatMap((n) =>
		n.type === 'link' ? n.children : [n]
	);
	const href = safeHref(s.slice(close + 2, end).split(/\s+"/)[0]);
	if (href === null) return { node: { type: 'plain', children }, end: end + 1 };
	return { node: { type: 'link', href, children }, end: end + 1 };
}

/** parseMarkdown reads a legal page's text into blocks. */
export function parseMarkdown(source: string): Block[] {
	const lines = source.replace(/\r\n?/g, '\n').split('\n');
	const blocks: Block[] = [];
	let para: string[] = [];
	let quote: string[] = [];
	let list: { ordered: boolean; start: number; items: string[] } | null = null;

	const flush = (): void => {
		if (para.length > 0) blocks.push({ type: 'paragraph', children: parseInline(para.join('\n')) });
		if (quote.length > 0) blocks.push({ type: 'quote', children: parseInline(quote.join('\n')) });
		if (list !== null)
			blocks.push({
				type: 'list',
				ordered: list.ordered,
				start: list.start,
				items: list.items.map((item) => parseInline(item))
			});
		para = [];
		quote = [];
		list = null;
	};

	for (const raw of lines) {
		const line = raw.replace(/\t/g, '    ');
		if (line.trim() === '') {
			flush();
			continue;
		}
		const heading = HEADING.exec(line.trimStart());
		if (heading !== null && line.length - line.trimStart().length <= 3) {
			flush();
			const level = Math.min(heading[1].length + 1, 6) as 2 | 3 | 4 | 5 | 6;
			blocks.push({ type: 'heading', level, children: parseInline(heading[2]) });
			continue;
		}
		if (RULE.test(line)) {
			flush();
			blocks.push({ type: 'rule' });
			continue;
		}
		const bullet = BULLET.exec(line);
		const ordered = bullet === null ? ORDERED.exec(line) : null;
		if (bullet !== null || ordered !== null) {
			const isOrdered = ordered !== null;
			if (list === null || list.ordered !== isOrdered) {
				flush();
				list = { ordered: isOrdered, start: ordered !== null ? Number(ordered[1]) : 1, items: [] };
			}
			list.items.push(bullet !== null ? bullet[1] : (ordered as RegExpExecArray)[2]);
			continue;
		}
		const q = QUOTE.exec(line);
		if (q !== null) {
			if (quote.length === 0) flush();
			quote.push(q[1]);
			continue;
		}
		if (list !== null && /^\s{2,}\S/.test(line)) {
			// An indented line continues the item above it.
			list.items[list.items.length - 1] += '\n' + line.trim();
			continue;
		}
		if (para.length === 0) flush();
		para.push(line.trim());
	}
	flush();
	return blocks;
}
