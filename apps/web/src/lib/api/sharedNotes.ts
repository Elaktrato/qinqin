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

/** GET /api/entries/{id}/shared-notes: the notes people shared on a dictionary entry. */
export async function loadSharedNotes(entryId: number): Promise<SharedNote[]> {
	return (
		(
			await api<{ notes?: SharedNote[] }, 'GET /api/entries/{id}/shared-notes'>(
				`/api/entries/${entryId}/shared-notes`
			)
		).notes ?? []
	);
}

/** POST /api/entries/{id}/shared-notes: shares a note on an entry. */
export function publishSharedNote(entryId: number, input: SharedNoteInput): Promise<SharedNote> {
	return api<SharedNote, 'POST /api/entries/{id}/shared-notes'>(`/api/entries/${entryId}/shared-notes`, {
		method: 'POST',
		body: input
	});
}

/** PUT /api/shared-notes/{id}: edits the person's shared note. */
export function editSharedNote(id: number, input: SharedNoteInput): Promise<SharedNote> {
	return api<SharedNote, 'PUT /api/shared-notes/{id}'>(`/api/shared-notes/${id}`, { method: 'PUT', body: input });
}

/** DELETE /api/shared-notes/{id}: withdraws the person's shared note. */
export function withdrawSharedNote(id: number): Promise<void> {
	return api<void, 'DELETE /api/shared-notes/{id}'>(`/api/shared-notes/${id}`, { method: 'DELETE' });
}

/** PUT /api/shared-notes/{id}/vote: votes for a shared note or takes the vote back; returns the new count. */
export function voteSharedNote(id: number, voted: boolean): Promise<{ votes: number; voted: boolean }> {
	return api<{ votes: number; voted: boolean }, 'PUT /api/shared-notes/{id}/vote'>(`/api/shared-notes/${id}/vote`, {
		method: 'PUT',
		body: { voted }
	});
}

/** A note on one of the caller's words (#364 part 2), with the word as their card writes it. */
export interface WordNote extends SharedNote {
	headword: string;
}

/** The most notes GET /api/shared-notes?workspace= answers. */
export const WORD_NOTES_MAX = 20;

/** decodeWordNotes reads GET /api/shared-notes?workspace= leniently: a note without an id is left out. */
export function decodeWordNotes(raw: unknown): WordNote[] {
	const notes = raw !== null && typeof raw === 'object' ? (raw as { notes?: unknown }).notes : undefined;
	if (!Array.isArray(notes)) return [];
	return notes
		.filter(
			(n): n is Record<string, unknown> =>
				n !== null && typeof n === 'object' && typeof (n as { id?: unknown }).id === 'number'
		)
		.map((n) => ({ ...(n as unknown as SharedNote), headword: typeof n.headword === 'string' ? n.headword : '' }));
}

/** loadNotesForWords: the notes other people shared on the caller's words in a workspace (Community → Shared). */
export async function loadNotesForWords(workspace: number): Promise<WordNote[]> {
	return decodeWordNotes(await api<unknown>(`/api/shared-notes?workspace=${workspace}`));
}
