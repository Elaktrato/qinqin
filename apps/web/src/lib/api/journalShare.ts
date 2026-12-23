// Journal sharing (#59, docs/contracts/journal-sharing/): one entry shared with friends and groups, comments with
// replies, peer corrections in the review's annotation shape, and notices. Every route needs the `shareJournal`
// permission; the server answers people and shares out of reach like unknown ones.
import { api } from './client';
import { parseAnnotation } from '#lib/features/journal/review.ts';
import type { Annotation } from '#lib/features/journal/types.ts';

export interface Person {
	userId: number;
	username: string;
}

export interface EntryShare {
	id: number;
	entryId: string;
	createdAt: string;
	people: Person[];
	groups: { id: number; name: string }[];
}

export interface ListedShare {
	id: number;
	owner: Person;
	title: string;
	date: string;
	updatedAt: string;
	comments: number;
	sharedAt: string;
}

export type CorrectionStatus = 'open' | 'accepted' | 'dismissed';

export interface ShareComment {
	id: number;
	author: Person;
	kind: 'comment' | 'correction';
	text: string;
	replyTo: number | null;
	/** Only a correction: the review's annotation shape. */
	annotation?: Annotation;
	/** Only a correction. */
	status?: CorrectionStatus;
	createdAt: string;
	updatedAt: string;
	replies?: ShareComment[];
}

export interface SharedEntry {
	id: number;
	owner: Person;
	mine: boolean;
	title: string;
	date: string;
	text: string;
	textHash: string;
	updatedAt: string;
	corrections: ShareComment[];
	comments: ShareComment[];
}

export type NoticeWhat = 'shared' | 'comment' | 'correction' | 'reply' | 'accepted' | 'dismissed';

export interface ShareNotice {
	id: number;
	shareId: number;
	what: NoticeWhat;
	username: string;
	title: string;
	createdAt: string;
}

export interface CorrectionInput {
	start: number;
	end: number;
	textHash: string;
	correction: string;
	explanation: string;
	kind: 'mistake' | 'suggestion';
}

export const SHARE_LIMITS = { maxPeople: 50, maxGroups: 20, commentRunes: 2000, fieldRunes: 1000 } as const;
export const NOTICE_KINDS: readonly NoticeWhat[] = [
	'shared',
	'comment',
	'correction',
	'reply',
	'accepted',
	'dismissed'
];

const arr = <T>(v: unknown): T[] => (Array.isArray(v) ? (v as T[]) : []);
const STATUSES: readonly string[] = ['open', 'accepted', 'dismissed'];

function decodeComment(raw: unknown): ShareComment | null {
	if (typeof raw !== 'object' || raw === null) return null;
	const o = raw as Record<string, unknown>;
	if (typeof o.id !== 'number' || typeof o.text !== 'string') return null;
	const author = (o.author ?? {}) as Partial<Person>;
	const c: ShareComment = {
		id: o.id,
		author: { userId: Number(author.userId) || 0, username: String(author.username ?? '') },
		kind: o.kind === 'correction' ? 'correction' : 'comment',
		text: o.text,
		replyTo: typeof o.replyTo === 'number' ? o.replyTo : null,
		createdAt: String(o.createdAt ?? ''),
		updatedAt: String(o.updatedAt ?? '')
	};
	if (c.kind === 'correction') {
		const a = parseAnnotation(o.annotation);
		if (!a) return null; // a correction without a usable annotation is malformed
		c.annotation = a;
		c.status = STATUSES.includes(o.status as string) ? (o.status as CorrectionStatus) : 'open';
	}
	if (Array.isArray(o.replies)) c.replies = o.replies.map(decodeComment).filter((r): r is ShareComment => r !== null);
	return c;
}

/** decodeSharedEntry reads GET /api/journal/shared/{id} leniently: malformed comments are dropped. */
export function decodeSharedEntry(raw: unknown): SharedEntry {
	const o = (raw ?? {}) as Record<string, unknown>;
	const owner = (o.owner ?? {}) as Partial<Person>;
	const list = (v: unknown) =>
		arr<unknown>(v)
			.map(decodeComment)
			.filter((c): c is ShareComment => c !== null);
	return {
		id: Number(o.id) || 0,
		owner: { userId: Number(owner.userId) || 0, username: String(owner.username ?? '') },
		mine: o.mine === true,
		title: String(o.title ?? ''),
		date: String(o.date ?? ''),
		text: String(o.text ?? ''),
		textHash: String(o.textHash ?? ''),
		updatedAt: String(o.updatedAt ?? ''),
		corrections: list(o.corrections),
		comments: list(o.comments)
	};
}

/** GET /api/journal/entries/{id}/share: who a journal entry is shared with; null when it is not shared. */
export async function getEntryShare(ws: number, entryId: string): Promise<EntryShare | null> {
	const out = await api<{ share: EntryShare | null }, 'GET /api/journal/entries/{id}/share'>(
		`/api/journal/entries/${encodeURIComponent(entryId)}/share?workspace=${ws}`
	);
	return out?.share ?? null;
}

/** PUT /api/journal/entries/{id}/share: shares a journal entry with the given people and groups. */
export async function putEntryShare(
	ws: number,
	entryId: string,
	people: number[],
	groups: number[]
): Promise<EntryShare | null> {
	const out = await api<{ share: EntryShare | null }, 'PUT /api/journal/entries/{id}/share'>(
		`/api/journal/entries/${encodeURIComponent(entryId)}/share?workspace=${ws}`,
		{ method: 'PUT', body: { people, groups } }
	);
	return out?.share ?? null;
}

/** DELETE /api/journal/entries/{id}/share: stops sharing a journal entry. */
export function stopSharing(ws: number, entryId: string): Promise<void> {
	return api<void, 'DELETE /api/journal/entries/{id}/share'>(
		`/api/journal/entries/${encodeURIComponent(entryId)}/share?workspace=${ws}`,
		{ method: 'DELETE' }
	);
}

/** GET /api/journal/shared: the entries shared with the person and the ones they share. */
export async function sharedJournal(): Promise<{ withMe: ListedShare[]; mine: ListedShare[] }> {
	const out = await api<{ withMe: ListedShare[]; mine: ListedShare[] }, 'GET /api/journal/shared'>(
		'/api/journal/shared'
	);
	return { withMe: arr<ListedShare>(out?.withMe), mine: arr<ListedShare>(out?.mine) };
}

/** GET /api/journal/shared/{id}: a shared entry with its comments, decoded. */
export async function sharedEntry(id: number): Promise<SharedEntry> {
	return decodeSharedEntry(await api<unknown>(`/api/journal/shared/${id}`));
}

/** POST /api/journal/shared/{id}/comments: comments on a shared entry, or replies to a comment. */
export function addComment(id: number, text: string, replyTo?: number): Promise<ShareComment> {
	return api<ShareComment, 'POST /api/journal/shared/{id}/comments'>(`/api/journal/shared/${id}/comments`, {
		method: 'POST',
		body: replyTo ? { text, replyTo } : { text }
	});
}

/** POST /api/journal/shared/{id}/corrections: suggests a correction on a shared entry. */
export function addCorrection(id: number, input: CorrectionInput): Promise<ShareComment> {
	return api<ShareComment, 'POST /api/journal/shared/{id}/corrections'>(`/api/journal/shared/${id}/corrections`, {
		method: 'POST',
		body: input
	});
}

/** PUT /api/journal/shared/{id}/corrections/{commentId}: the author accepts or rejects a suggested correction. */
export function decideCorrection(id: number, commentId: number, status: CorrectionStatus): Promise<ShareComment> {
	return api<ShareComment, 'PUT /api/journal/shared/{id}/corrections/{commentId}'>(
		`/api/journal/shared/${id}/corrections/${commentId}`,
		{ method: 'PUT', body: { status } }
	);
}

/** DELETE /api/journal/shared/{id}/comments/{commentId}: deletes a comment. */
export function deleteComment(id: number, commentId: number): Promise<void> {
	return api<void, 'DELETE /api/journal/shared/{id}/comments/{commentId}'>(
		`/api/journal/shared/${id}/comments/${commentId}`,
		{ method: 'DELETE' }
	);
}

/** GET /api/journal/shared/notices: unseen notices about shared entries (new comments, corrections). */
export async function shareNotices(): Promise<ShareNotice[]> {
	const out = await api<{ notices: ShareNotice[] }, 'GET /api/journal/shared/notices'>('/api/journal/shared/notices');
	return arr<ShareNotice>(out?.notices);
}

/** POST /api/journal/shared/notices/seen: marks the given notices seen, or all of them when no ids are given. */
export function seeShareNotices(ids?: number[]): Promise<void> {
	return api<void, 'POST /api/journal/shared/notices/seen'>('/api/journal/shared/notices/seen', {
		method: 'POST',
		body: ids ? { ids } : {}
	});
}
