// A pack's attribution as shown: a web address in it becomes a short link named by its site ("hsk.cn-bj.ufileos.com"),
// so a percent-encoded file address does not run to six lines on a phone.

export type CreditPart = { text: string } | { href: string; label: string };

const URL_RE = /https?:\/\/[^\s<>()]+[^\s<>().,;:]/gu;

export function creditParts(text: string): CreditPart[] {
	const parts: CreditPart[] = [];
	let at = 0;
	for (const m of text.matchAll(URL_RE)) {
		const start = m.index ?? 0;
		if (start > at) parts.push({ text: text.slice(at, start) });
		let label = m[0];
		try {
			label = new URL(m[0]).hostname;
		} catch {
			// Not a URL after all: the text as it is.
		}
		parts.push({ href: m[0], label });
		at = start + m[0].length;
	}
	if (at < text.length) parts.push({ text: text.slice(at) });
	return parts;
}
