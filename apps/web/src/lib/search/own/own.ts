// The rules of docs/contracts/search/results.json the web applies to an
// answer of the own-content search (#308): where a result opens and how a
// snippet is cut at its highlights.

import type { OwnLink, OwnResult, OwnSource } from '#lib/api/ownSearch.ts';
import { journalHref } from '#lib/features/journal/route.ts';
import { bookHref } from '#lib/features/reader/route.ts';

/** ownHref is the page a result opens: the journal entry, the reader at the paragraph, the entry page. */
export function ownHref(link: OwnLink): string {
	switch (link.kind) {
		case 'journal':
			return journalHref({ view: 'entry', id: link.entryId });
		case 'book': {
			const base = bookHref(link.bookId, link.chapter);
			return link.paragraph === null ? base : `${base}?at=${link.paragraph}:${link.start}-${link.end}`;
		}
		case 'entry':
			return `/entry/${link.entryId}`;
	}
}

export interface Segment {
	text: string;
	mark: boolean;
}

/**
 * segments cuts a snippet at its highlights ([start, end) code points): marked and unmarked runs in order,
 * empty runs left out. Highlights that are out of order, empty, overlapping or past the end are all ignored.
 */
export function segments(snippet: string, highlights: readonly [number, number][]): Segment[] {
	const chars = Array.from(snippet);
	let at = 0;
	for (const [start, end] of highlights) {
		if (!Number.isInteger(start) || !Number.isInteger(end) || start < at || end <= start || end > chars.length) {
			return snippet === '' ? [] : [{ text: snippet, mark: false }];
		}
		at = end;
	}
	const out: Segment[] = [];
	at = 0;
	for (const [start, end] of highlights) {
		if (start > at) out.push({ text: chars.slice(at, start).join(''), mark: false });
		out.push({ text: chars.slice(start, end).join(''), mark: true });
		at = end;
	}
	if (at < chars.length) out.push({ text: chars.slice(at).join(''), mark: false });
	return out;
}

export interface Group {
	source: OwnSource;
	results: OwnResult[];
}

/** groups puts consecutive results of one source together (the answer is ordered by source). */
export function groups(results: readonly OwnResult[]): Group[] {
	const out: Group[] = [];
	for (const r of results) {
		const last = out.at(-1);
		if (last && last.source === r.source) last.results.push(r);
		else out.push({ source: r.source, results: [r] });
	}
	return out;
}
