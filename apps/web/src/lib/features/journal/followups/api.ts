// The follow-up routes (docs/contracts/journal/README.md#follow-up-questions):
// the same three for an entry's review and a conversation. Every answer is
// decoded leniently (followups.json `reads`).

import { ApiError, api } from '#lib/api/client.ts';
import { aiErrorView } from '../aiErrors';
import { pollUntil, sendRetryingInFlight, type PollOptions } from '../reviewPoll';
import { parseFollowups } from './followups';
import type { Followups, FollowupSource } from './types';

function path(workspaceId: number, source: FollowupSource, id: string, tail = ''): string {
	if (source === 'exercise')
		return `/api/translation/exercises/${encodeURIComponent(id)}/followups${tail}?workspace=${workspaceId}`;
	const base = source === 'conversation' ? 'conversations' : 'entries';
	return `/api/journal/${base}/${encodeURIComponent(id)}/followups${tail}?workspace=${workspaceId}`;
}

function documentOf(answer: unknown): Followups {
	const doc = parseFollowups(answer);
	if (doc === null) throw new Error('journal: the answer is not a follow-ups document');
	return doc;
}

/** The follow-ups of an entry's review or a conversation; null when the source is gone. */
export async function getFollowups(workspaceId: number, source: FollowupSource, id: string): Promise<Followups | null> {
	try {
		return documentOf(await api<unknown>(path(workspaceId, source, id)));
	} catch (err) {
		if (err instanceof ApiError && err.status === 404 && err.code === 'not_found') return null;
		throw err;
	}
}

export interface AskBody {
	annotationId: string;
	text: string;
	turnId: string;
	hideRomanisation: boolean;
}

/** One question (one AI call); a retry with the same turnId answers the stored document. */
export async function askFollowup(
	workspaceId: number,
	source: FollowupSource,
	id: string,
	body: AskBody,
	signal?: AbortSignal
): Promise<Followups> {
	return documentOf(await api<unknown>(path(workspaceId, source, id, '/ask'), { body, signal }));
}

/** Marks a mistake as not a mistake, or clears the mark. */
export async function markNotMistake(
	workspaceId: number,
	source: FollowupSource,
	id: string,
	annotationId: string,
	notMistake: boolean
): Promise<Followups> {
	return documentOf(
		await api<unknown>(path(workspaceId, source, id, '/marks'), {
			method: 'PUT',
			body: { annotationId, notMistake }
		})
	);
}

/**
 * runAsk sends one question. `in_flight` (another call held the AI slot; the
 * question never ran) sends it again after a bounded backoff. When the answer
 * was lost on the way (the server finishes a paid call anyway), the document
 * is polled until it holds THIS question (its turn id). `onWaiting` is called
 * once when the polling starts.
 */
export async function runAsk(
	io: { send(): Promise<Followups>; reload(): Promise<Followups | null> },
	turnId: string,
	opts: PollOptions & { onWaiting?: () => void } = {}
): Promise<{ doc: Followups | null; error: unknown }> {
	try {
		return { doc: await sendRetryingInFlight(io.send, opts), error: null };
	} catch (err) {
		const inFlight = err instanceof ApiError && err.code === 'in_flight';
		if (inFlight || !aiErrorView(err, 'ideas').poll) return { doc: null, error: err };
		opts.onWaiting?.();
		const late = await pollUntil(
			io.reload,
			(doc) => doc.threads.some((th) => th.messages.some((m) => m.turnId === turnId)),
			opts
		);
		return late ? { doc: late, error: null } : { doc: null, error: err };
	}
}
