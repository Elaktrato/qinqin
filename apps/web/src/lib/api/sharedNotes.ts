// Shared mnemonics and notes on entries (#332, docs/contracts/shared-notes/): a note published to the whole server or
// one of the author's groups, named or anonymous (author null for everyone else), with upvotes. Every route needs the
// `shareNotes` permission; the server answers notes out of reach like unknown ones. Rules live in lib/notes/sharedNotes.ts.
import { api } from './client';

export interface SharedNote {
	id: number;
	entryId: number;
	text: string;
	language: string;
	/** null: the whole server, or all the author's groups (allGroups). */
	group: { id: number; name: string } | null;
	/** Shared with all the author's groups (#361). */
	allGroups: boolean;
	anonymous: boolean;
	/** null for another user's anonymous note. */
	author: { userId: number; username: string } | null;
	mine: boolean;
	votes: number;
	voted: boolean;
	/** a moderator hid it (only on the author's own note). */
	hidden: boolean;
	createdAt: string;
	updatedAt: string;
}

export interface SharedNoteInput {
	text: string;
	language: string;
	groupId?: number;
	/** All the author's groups (#361); never with groupId. */
	allGroups?: boolean;
	anonymous: boolean;
}

export async function loadSharedNotes(entryId: number): Promise<SharedNote[]> {
	return (await api<{ notes?: SharedNote[] }>(`/api/entries/${entryId}/shared-notes`)).notes ?? [];
}

export function publishSharedNote(entryId: number, input: SharedNoteInput): Promise<SharedNote> {
	return api<SharedNote>(`/api/entries/${entryId}/shared-notes`, { method: 'POST', body: input });
}

export function editSharedNote(id: number, input: SharedNoteInput): Promise<SharedNote> {
	return api<SharedNote>(`/api/shared-notes/${id}`, { method: 'PUT', body: input });
}

export function withdrawSharedNote(id: number): Promise<void> {
	return api<void>(`/api/shared-notes/${id}`, { method: 'DELETE' });
}

export function voteSharedNote(id: number, voted: boolean): Promise<{ votes: number; voted: boolean }> {
	return api<{ votes: number; voted: boolean }>(`/api/shared-notes/${id}/vote`, { method: 'PUT', body: { voted } });
}
