import { api } from './client';

/** The sources of the own-content search (#308), in result order. */
export const OWN_SOURCES = ['journal', 'book', 'note', 'sentence'] as const;
export type OwnSource = (typeof OWN_SOURCES)[number];

/** Where a result opens (docs/contracts/search/README.md). */
export type OwnLink =
	| { kind: 'journal'; entryId: string }
	| { kind: 'entry'; entryId: number }
	| { kind: 'book'; bookId: number; chapter: number; paragraph: number | null; start: number; end: number };

export interface OwnResult {
	source: OwnSource;
	ref: string;
	title: string;
	subtitle: string;
	snippet: string;
	/** [start, end) code points of the snippet. */
	highlights: [number, number][];
	hits: number;
	link: OwnLink;
}

export interface OwnExpansion {
	entryId: number;
	written: string;
	reading: { type: string; value: string } | null;
}

export interface OwnAnswer {
	query: string;
	expanded: OwnExpansion[];
	counts: Record<OwnSource, number>;
	total: number;
	results: OwnResult[];
}

export interface OwnSearchOptions {
	source?: OwnSource;
	limit?: number;
	offset?: number;
}

/** searchOwn queries GET /api/search/own: the learner's own content of one workspace. */
export function searchOwn(workspaceId: number, q: string, opts: OwnSearchOptions = {}): Promise<OwnAnswer> {
	const params = new URLSearchParams({ workspace: String(workspaceId), q });
	if (opts.source) params.set('source', opts.source);
	if (opts.limit !== undefined) params.set('limit', String(opts.limit));
	if (opts.offset) params.set('offset', String(opts.offset));
	return api<OwnAnswer, 'GET /api/search/own'>(`/api/search/own?${params.toString()}`);
}
