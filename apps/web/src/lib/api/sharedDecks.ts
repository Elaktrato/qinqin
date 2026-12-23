// Shared decks (#142, docs/contracts/shared-decks/): publish a deck as a list of words, browse and preview what
// others shared, import it (the copy is planned here and pushed through sync), the deck file, unpublish, and a
// server administrator's approval queue and takedown.
import type { Reauth } from '#lib/admin/reauth.ts';
import { api } from './client';

export type SharedDeckStatus = 'published' | 'pending' | 'file';

/** A shared deck as the server shows it; `downloads` only for its author and server admins, `id` absent for a file. */
export interface SharedDeck {
	id?: number;
	sourceId: string;
	version: number;
	name: string;
	description: string;
	language: string;
	level: string;
	licence: string;
	author: string;
	cardTypes: string[];
	wordCount: number;
	group: { id: number; name: string } | null;
	status: SharedDeckStatus;
	mine: boolean;
	hidden: boolean;
	downloads?: number;
	updatedAt?: string;
	/** #336: absent for a deck file. */
	rating?: DeckRating;
	imports?: number;
}

/** A deck's ratings (#336): the average (one decimal, 0 with none) and how many. */
export interface DeckRating {
	average: number;
	count: number;
}

/** A word of a preview; `entryId` null when no dictionary on this server has it (the import skips it). */
export interface ResolvedWord {
	written: string;
	reading: string;
	entryId: number | null;
	character?: boolean;
}

export interface SharedPreview {
	deck: SharedDeck;
	words: ResolvedWord[];
	matched: number;
	unmatched: number;
	/** #336, a server deck only: the caller's stars (null: none) and whether they imported it here. */
	myRating?: number | null;
	imported?: boolean;
}

export interface PublishInput {
	workspaceId: number;
	deckId: string;
	name: string;
	description: string;
	level: string;
	licence: string;
	author: string;
	groupId?: number;
}

export type SharedDeckSort = 'newest' | 'rating' | 'imports';

/** GET /api/shared-decks: the published decks, filtered by text and language, newest first unless sorted otherwise. */
export async function listSharedDecks(
	query: { q?: string; language?: string; sort?: SharedDeckSort } = {}
): Promise<SharedDeck[]> {
	const params = new URLSearchParams();
	if (query.q) params.set('q', query.q);
	if (query.language) params.set('language', query.language);
	if (query.sort && query.sort !== 'newest') params.set('sort', query.sort);
	const qs = params.toString();
	const out = await api<{ decks: SharedDeck[] }, 'GET /api/shared-decks'>(`/api/shared-decks${qs ? `?${qs}` : ''}`);
	return Array.isArray(out?.decks) ? out.decks : [];
}

/** GET /api/shared-decks/{id}: a published deck with its words resolved against the dictionary. */
export function getSharedDeck(id: number): Promise<SharedPreview> {
	return api<SharedPreview, 'GET /api/shared-decks/{id}'>(`/api/shared-decks/${id}`);
}

/** importSharedDeck answers the preview again and counts the download; the copy is the caller's to write. */
export function importSharedDeck(id: number): Promise<SharedPreview> {
	return api<SharedPreview, 'POST /api/shared-decks/{id}/import'>(`/api/shared-decks/${id}/import`, {
		method: 'POST'
	});
}

/** sharedDeckFile is the deck file (docs/contracts/shared-decks/deck-file.json) as parsed JSON. */
export function sharedDeckFile(id: number): Promise<unknown> {
	return api<unknown>(`/api/shared-decks/${id}/file`);
}

/** resolveDeckFile reads a deck file on the server (nothing is stored) and answers its preview. */
export function resolveDeckFile(file: unknown): Promise<SharedPreview> {
	return api<SharedPreview, 'POST /api/shared-decks/file'>('/api/shared-decks/file', { method: 'POST', body: file });
}

/** POST /api/shared-decks: publishes a deck (pending until approved when the server requires approval). */
export async function publishDeck(input: PublishInput): Promise<SharedDeck> {
	const out = await api<{ deck: SharedDeck }, 'POST /api/shared-decks'>('/api/shared-decks', {
		method: 'POST',
		body: input
	});
	return out.deck;
}

/** DELETE /api/shared-decks/{id}: takes a published deck down. */
export function unpublishDeck(id: number): Promise<void> {
	return api<void, 'DELETE /api/shared-decks/{id}'>(`/api/shared-decks/${id}`, { method: 'DELETE' });
}

export interface SharedDecksAdmin {
	requireApproval: boolean;
	pending: SharedDeck[];
}

/** GET /api/admin/shared-decks: whether publishing needs approval, and the decks waiting for it. */
export async function sharedDecksAdmin(): Promise<SharedDecksAdmin> {
	const out = await api<SharedDecksAdmin, 'GET /api/admin/shared-decks'>('/api/admin/shared-decks');
	return { requireApproval: out?.requireApproval === true, pending: Array.isArray(out?.pending) ? out.pending : [] };
}

/** PUT /api/admin/shared-decks/settings: turns the approval requirement on or off. */
export function setRequireApproval(requireApproval: boolean): Promise<{ requireApproval: boolean }> {
	return api<{ requireApproval: boolean }, 'PUT /api/admin/shared-decks/settings'>(
		'/api/admin/shared-decks/settings',
		{ method: 'PUT', body: { requireApproval } }
	);
}

/** POST /api/admin/shared-decks/{id}/approve: approves a pending deck. */
export function approveSharedDeck(id: number): Promise<{ deck: SharedDeck }> {
	return api<{ deck: SharedDeck }, 'POST /api/admin/shared-decks/{id}/approve'>(
		`/api/admin/shared-decks/${id}/approve`,
		{ method: 'POST' }
	);
}

/** A server admin takes a deck down; re-authenticated (#367). */
export function takeDownSharedDeck(id: number, reauth: Reauth): Promise<void> {
	return api<void, 'DELETE /api/admin/shared-decks/{id}'>(`/api/admin/shared-decks/${id}`, {
		method: 'DELETE',
		body: { ...reauth }
	});
}

// Ratings and comments (#336, docs/contracts/shared-decks/README.md): only people who imported a deck here rate
// it (one rating each) or comment on it; its author replies.

export interface RatingAnswer {
	rating: DeckRating;
	myRating: number | null;
}

/** PUT /api/shared-decks/{id}/rating: rates a deck in stars; returns the deck's rating and the person's own. */
export function rateSharedDeck(id: number, stars: number): Promise<RatingAnswer> {
	return api<RatingAnswer, 'PUT /api/shared-decks/{id}/rating'>(`/api/shared-decks/${id}/rating`, {
		method: 'PUT',
		body: { stars }
	});
}

/** DELETE /api/shared-decks/{id}/rating: removes the person's rating. */
export function unrateSharedDeck(id: number): Promise<RatingAnswer> {
	return api<RatingAnswer, 'DELETE /api/shared-decks/{id}/rating'>(`/api/shared-decks/${id}/rating`, {
		method: 'DELETE'
	});
}

/** A comment on a shared deck, or (replyTo set) its author's reply; `hidden` only ever on the caller's own. */
export interface DeckComment {
	id: number;
	userId: number;
	username: string;
	replyTo: number | null;
	text: string;
	createdAt: string;
	updatedAt: string;
	hidden: boolean;
	replies?: DeckComment[];
}

/** GET /api/shared-decks/{id}/comments: a published deck's comments. */
export async function deckComments(id: number): Promise<DeckComment[]> {
	const out = await api<{ comments: DeckComment[] }, 'GET /api/shared-decks/{id}/comments'>(
		`/api/shared-decks/${id}/comments`
	);
	return Array.isArray(out?.comments) ? out.comments : [];
}

/** POST /api/shared-decks/{id}/comments: comments on a deck, or replies to a comment. */
export async function addDeckComment(id: number, text: string, replyTo?: number): Promise<DeckComment> {
	const out = await api<{ comment: DeckComment }, 'POST /api/shared-decks/{id}/comments'>(
		`/api/shared-decks/${id}/comments`,
		{
			method: 'POST',
			body: replyTo === undefined ? { text } : { text, replyTo }
		}
	);
	return out.comment;
}

/** PUT /api/shared-decks/{id}/comments/{commentId}: edits the person's comment. */
export async function editDeckComment(id: number, commentId: number, text: string): Promise<DeckComment> {
	const out = await api<{ comment: DeckComment }, 'PUT /api/shared-decks/{id}/comments/{commentId}'>(
		`/api/shared-decks/${id}/comments/${commentId}`,
		{
			method: 'PUT',
			body: { text }
		}
	);
	return out.comment;
}

/** DELETE /api/shared-decks/{id}/comments/{commentId}: deletes a comment. */
export function deleteDeckComment(id: number, commentId: number): Promise<void> {
	return api<void, 'DELETE /api/shared-decks/{id}/comments/{commentId}'>(
		`/api/shared-decks/${id}/comments/${commentId}`,
		{ method: 'DELETE' }
	);
}
