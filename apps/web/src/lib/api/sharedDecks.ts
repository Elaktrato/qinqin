// Shared decks (#142, docs/contracts/shared-decks/): publish a deck as a list of words, browse and preview what
// others shared, import it (the copy is planned here and pushed through sync), the deck file, unpublish, and a
// server administrator's approval queue and takedown.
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

export async function listSharedDecks(query: { q?: string; language?: string } = {}): Promise<SharedDeck[]> {
	const params = new URLSearchParams();
	if (query.q) params.set('q', query.q);
	if (query.language) params.set('language', query.language);
	const qs = params.toString();
	const out = await api<{ decks: SharedDeck[] }>(`/api/shared-decks${qs ? `?${qs}` : ''}`);
	return Array.isArray(out?.decks) ? out.decks : [];
}

export function getSharedDeck(id: number): Promise<SharedPreview> {
	return api<SharedPreview>(`/api/shared-decks/${id}`);
}

/** importSharedDeck answers the preview again and counts the download; the copy is the caller's to write. */
export function importSharedDeck(id: number): Promise<SharedPreview> {
	return api<SharedPreview>(`/api/shared-decks/${id}/import`, { method: 'POST' });
}

/** sharedDeckFile is the deck file (docs/contracts/shared-decks/deck-file.json) as parsed JSON. */
export function sharedDeckFile(id: number): Promise<unknown> {
	return api<unknown>(`/api/shared-decks/${id}/file`);
}

/** resolveDeckFile reads a deck file on the server (nothing is stored) and answers its preview. */
export function resolveDeckFile(file: unknown): Promise<SharedPreview> {
	return api<SharedPreview>('/api/shared-decks/file', { method: 'POST', body: file });
}

export async function publishDeck(input: PublishInput): Promise<SharedDeck> {
	const out = await api<{ deck: SharedDeck }>('/api/shared-decks', { method: 'POST', body: input });
	return out.deck;
}

export function unpublishDeck(id: number): Promise<void> {
	return api(`/api/shared-decks/${id}`, { method: 'DELETE' });
}

export interface SharedDecksAdmin {
	requireApproval: boolean;
	pending: SharedDeck[];
}

export async function sharedDecksAdmin(): Promise<SharedDecksAdmin> {
	const out = await api<SharedDecksAdmin>('/api/admin/shared-decks');
	return { requireApproval: out?.requireApproval === true, pending: Array.isArray(out?.pending) ? out.pending : [] };
}

export function setRequireApproval(requireApproval: boolean): Promise<{ requireApproval: boolean }> {
	return api('/api/admin/shared-decks/settings', { method: 'PUT', body: { requireApproval } });
}

export function approveSharedDeck(id: number): Promise<{ deck: SharedDeck }> {
	return api(`/api/admin/shared-decks/${id}/approve`, { method: 'POST' });
}

export function takeDownSharedDeck(id: number): Promise<void> {
	return api(`/api/admin/shared-decks/${id}`, { method: 'DELETE' });
}
