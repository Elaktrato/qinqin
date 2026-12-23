// Journal AI and photo routes (server: handlers_journal*.go). Photos are
// temporary: nothing here stores one.

import { ApiError, api, apiBlob } from '#lib/api/client.ts';
import { parseReview } from './review';
import type { Capabilities, Review, Suggestions } from './types';

/** POST /api/journal/review: asks the AI to review an entry; throws when the answer is not a review. */
export async function requestReview(workspaceId: number, entryId: string, signal?: AbortSignal): Promise<Review> {
	const v = await api<unknown>('/api/journal/review', { body: { workspaceId, entryId }, signal });
	const review = parseReview(v);
	if (review === null) throw new Error('journal: the review reply is not a review');
	return review;
}

/** POST /api/journal/suggestions: asks the AI for new topic ideas. */
export function requestSuggestions(workspaceId: number, signal?: AbortSignal): Promise<Suggestions> {
	return api<Suggestions, 'POST /api/journal/suggestions'>('/api/journal/suggestions', {
		body: { workspaceId },
		signal
	});
}

/** GET /api/journal/capabilities: which AI and offline engines the workspace can use. */
export function getCapabilities(workspaceId: number): Promise<Capabilities> {
	return api<Capabilities, 'GET /api/journal/capabilities'>(`/api/journal/capabilities?workspace=${workspaceId}`);
}

/** POST /api/journal/photos: uploads a photo of handwriting to transcribe; returns its id. */
export function uploadPhoto(workspaceId: number, file: Blob): Promise<{ photoId: string }> {
	const form = new FormData();
	form.set('workspace', String(workspaceId));
	form.set('file', file);
	return api<{ photoId: string }, 'POST /api/journal/photos'>('/api/journal/photos', { body: form });
}

/** The photo as a blob URL (an <img> cannot send the bearer token); the caller revokes it. */
export async function photoObjectUrl(photoId: string): Promise<string> {
	const blob = await apiBlob(`/api/journal/photos/${encodeURIComponent(photoId)}`);
	return URL.createObjectURL(blob);
}

/** Deletes a pending photo; one that is already gone counts as done. */
export async function deletePhoto(photoId: string): Promise<void> {
	try {
		await api<void, 'DELETE /api/journal/photos/{id}'>(`/api/journal/photos/${encodeURIComponent(photoId)}`, {
			method: 'DELETE'
		});
	} catch (err) {
		if (err instanceof ApiError && err.status === 404) return;
		throw err;
	}
}

/** PUT /api/journal/photos/{id}/keepalive: keeps a pending photo from expiring while the draft is open. */
export async function keepPhotoAlive(photoId: string): Promise<void> {
	await api<void, 'PUT /api/journal/photos/{id}/keepalive'>(
		`/api/journal/photos/${encodeURIComponent(photoId)}/keepalive`,
		{ method: 'PUT' }
	);
}

/**
 * POST /api/journal/transcribe: reads an uploaded photo with the AI or the offline engine; `unreadable` when nothing
 * could be read.
 */
export function transcribe(
	workspaceId: number,
	photoId: string,
	engine: 'ai' | 'offline',
	layout?: 'vertical'
): Promise<{ text: string; engine: string; unreadable: boolean }> {
	return api<{ text: string; engine: string; unreadable: boolean }, 'POST /api/journal/transcribe'>(
		'/api/journal/transcribe',
		{ body: { workspaceId, photoId, engine, ...(layout ? { layout } : {}) } }
	);
}
