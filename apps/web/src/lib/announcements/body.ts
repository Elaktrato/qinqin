// The body of an announcement (#320, docs/contracts/announcements/body.json): plain text in which http(s)
// addresses become links. The result is data the component renders as text nodes and <a> elements; nothing is ever
// inserted as HTML (#326's CSP and Trusted Types).

export type BodySegment = { text: string } | { link: string };

const MAX_LINK = 2048;
const SCHEME = /https?:\/\//iy;
const WORD = /[A-Za-z0-9]/;
// Printable ASCII that may sit in an address: not whitespace, not < > " ` { } | \ ^.
const URL_CHAR = /[!#$%&'()*+,\-./0-9:;=?@A-Z[\]_a-z~]/;
const TRAILING = new Set(['.', ',', ':', ';', '!', '?', "'"]);

function count(s: string, c: string): number {
	let n = 0;
	for (const ch of s) if (ch === c) n++;
	return n;
}

/** linkEnd: the end of an address starting at `at` (its scheme matched), or -1 when it is not a link. */
function linkEnd(text: string, at: number, schemeLen: number): number {
	let end = at + schemeLen;
	while (end < text.length && URL_CHAR.test(text[end])) end++;
	// Trailing punctuation stays text; so does a closing bracket without its opening one.
	for (;;) {
		const last = text[end - 1];
		const url = text.slice(at, end);
		if (TRAILING.has(last)) end--;
		else if (last === ')' && count(url, '(') < count(url, ')')) end--;
		else if (last === ']' && count(url, '[') < count(url, ']')) end--;
		else break;
	}
	const host = text.slice(at + schemeLen, end);
	if (host === '' || host.startsWith('/') || end - at > MAX_LINK) return -1;
	return end;
}

/** splitBody: the body's text runs and links, in order; adjacent text is merged. */
export function splitBody(text: string): BodySegment[] {
	const out: BodySegment[] = [];
	const push = (s: string) => {
		if (s === '') return;
		const last = out[out.length - 1];
		if (last && 'text' in last) last.text += s;
		else out.push({ text: s });
	};
	let from = 0;
	let i = 0;
	while (i < text.length) {
		SCHEME.lastIndex = i;
		const m =
			(text[i] === 'h' || text[i] === 'H') && (i === 0 || !WORD.test(text[i - 1])) ? SCHEME.exec(text) : null;
		if (m) {
			const end = linkEnd(text, i, m[0].length);
			if (end > 0) {
				push(text.slice(from, i));
				out.push({ link: text.slice(i, end) });
				i = from = end;
				continue;
			}
		}
		i++;
	}
	push(text.slice(from));
	return out;
}
