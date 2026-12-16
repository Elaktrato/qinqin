// The shared reading library (#322, docs/contracts/library-sharing/): a library book shared with groups; members
// read it through a linked copy of their own (an ordinary library book with source "shared"). Group highlights are
// off by default: the sharer allows them per group, and each reader chooses to show their own. Every route but the
// group admin's removal needs the `shareTexts` permission; the server answers books out of reach like unknown ones.
import { api } from './client';
import type { Book, HighlightColor } from './types';

/** The source of a member's linked copy (api.json linkedSource). */
export const LINKED_SOURCE = 'shared';

export const LIBRARY_SHARE_LIMITS = { maxGroups: 20 } as const;

export interface Person {
	userId: number;
	username: string;
}

export interface BookShareGroup {
	id: number;
	name: string;
	highlights: boolean;
}

export interface BookShare {
	bookId: number;
	groups: BookShareGroup[];
}

export interface ShareChoice {
	id: number;
	highlights: boolean;
}

export interface ListedBook {
	bookId: number;
	title: string;
	author: string;
	language: string;
	chapterCount: number;
	attribution: string;
	licenseNote: string;
	owner: Person;
	mine: boolean;
	groups: (BookShareGroup & { admin: boolean })[];
	copies: { id: number; workspaceId: number }[];
	sharedAt: string;
}

export interface SharedBooks {
	withMe: ListedBook[];
	mine: ListedBook[];
}

export interface AuthoredHighlight {
	author: Person;
	chapter: number;
	paragraph: number;
	start: number;
	end: number;
	text: string;
	color: HighlightColor;
	note: string;
}

export interface GroupHighlights {
	enabled: boolean;
	show: boolean;
	highlights: AuthoredHighlight[];
}

/** isLinkedCopy: the book is a member's copy of a book someone shared. */
export function isLinkedCopy(book: Pick<Book, 'source'>): boolean {
	return book.source === LINKED_SOURCE;
}

/** GET /api/library/books/{id}/share: who a book is shared with; null when it is not shared. */
export async function getBookShare(bookId: number): Promise<BookShare | null> {
	return (
		await api<{ share: BookShare | null }, 'GET /api/library/books/{id}/share'>(
			`/api/library/books/${bookId}/share`
		)
	).share;
}

/** putBookShare shares the book with exactly these groups; an empty list stops sharing (null). */
export async function putBookShare(bookId: number, groups: ShareChoice[]): Promise<BookShare | null> {
	const body = { groups: groups.map(({ id, highlights }) => ({ id, highlights })) };
	return (
		await api<{ share: BookShare | null }, 'PUT /api/library/books/{id}/share'>(
			`/api/library/books/${bookId}/share`,
			{ method: 'PUT', body }
		)
	).share;
}

/** DELETE /api/library/books/{id}/share: stops sharing a book. */
export function stopSharingBook(bookId: number): Promise<void> {
	return api<void, 'DELETE /api/library/books/{id}/share'>(`/api/library/books/${bookId}/share`, {
		method: 'DELETE'
	});
}

/** GET /api/library/shared: the books shared with the person and the ones they share. */
export async function loadSharedBooks(): Promise<SharedBooks> {
	const out = await api<Partial<SharedBooks>, 'GET /api/library/shared'>('/api/library/shared');
	return { withMe: out.withMe ?? [], mine: out.mine ?? [] };
}

/** openSharedBook answers the caller's linked copy in the workspace (made once). */
export function openSharedBook(bookId: number, workspace: number): Promise<Book> {
	return api<Book, 'POST /api/library/shared/{id}/open'>(`/api/library/shared/${bookId}/open`, {
		method: 'POST',
		body: { workspace }
	});
}

/** GET /api/library/books/{id}/shared-highlights: the highlights others share on a book. */
export function loadGroupHighlights(bookId: number): Promise<GroupHighlights> {
	return api<GroupHighlights, 'GET /api/library/books/{id}/shared-highlights'>(
		`/api/library/books/${bookId}/shared-highlights`
	);
}

/** PUT /api/library/books/{id}/shared-highlights: shows or hides the person's own highlights to the others. */
export function showMyHighlights(bookId: number, show: boolean): Promise<GroupHighlights> {
	return api<GroupHighlights, 'PUT /api/library/books/{id}/shared-highlights'>(
		`/api/library/books/${bookId}/shared-highlights`,
		{ method: 'PUT', body: { show } }
	);
}

/** DELETE /api/groups/{id}/shared-books/{bookId}: a group admin removes a book shared with a group. */
export function removeGroupBook(groupId: number, bookId: number): Promise<void> {
	return api<void, 'DELETE /api/groups/{id}/shared-books/{bookId}'>(`/api/groups/${groupId}/shared-books/${bookId}`, {
		method: 'DELETE'
	});
}
