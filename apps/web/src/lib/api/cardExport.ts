// The card export (#141, docs/contracts/export/): POST /api/export/cards
// answers a single-use download link; the browser then navigates to it (a
// navigation cannot send the bearer token, so the ticket is the credential).
import type { ExportRequest } from '#lib/features/flashcards/browse/exportRequest.ts';
import { api } from './client';
import { apiUrl } from './origin';

export interface CardExportReply {
	url: string;
	expiresInSeconds: number;
	cards: number;
	csvOnly: number;
}

/** Asks for a one-time download link of the export. */
export function requestCardExport(body: ExportRequest): Promise<CardExportReply> {
	return api<CardExportReply, 'POST /api/export/cards'>('/api/export/cards', { method: 'POST', body });
}

/** Exports: asks for the link, then starts the download. */
export async function downloadCardExport(
	body: ExportRequest,
	assign: (url: string) => void | Promise<void> = (u) => location.assign(apiUrl(u))
): Promise<CardExportReply> {
	const reply = await requestCardExport(body);
	await assign(reply.url);
	return reply;
}
