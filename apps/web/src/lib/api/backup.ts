import { api } from './client';
import { uploadWithProgress, type UploadProgress } from './upload';
import type { StageView } from '#lib/account/backupView.ts';
import { apiUrl } from './origin';

export interface TicketReply {
	url: string;
	expiresInSeconds: number;
}

/** Asks for a one-time download link of the caller's own data. */
export function requestExport(): Promise<TicketReply> {
	return api<TicketReply, 'POST /api/account/export'>('/api/account/export', { method: 'POST' });
}

/** Starts the download: the ticket URL needs no bearer token. */
export async function downloadMyData(
	assign: (url: string) => void | Promise<void> = (u) => location.assign(apiUrl(u))
): Promise<void> {
	const t = await requestExport();
	await assign(t.url);
}

/**
 * POST /api/account/restore: uploads a backup zip to stage a restore, reporting progress; returns the staging token.
 */
export function uploadRestore(file: Blob, onProgress?: (p: UploadProgress) => void): Promise<{ token: string }> {
	return uploadWithProgress('/api/account/restore', file, { contentType: 'application/zip', onProgress });
}

/** GET /api/account/restore/{token}: what a staged restore holds and how far it got. */
export function restoreStatus(token: string): Promise<StageView> {
	return api<StageView, 'GET /api/account/restore/{token}'>(`/api/account/restore/${encodeURIComponent(token)}`);
}

export interface ApplyBody {
	confirm: string;
	password?: string;
	code?: string;
	/** Stands for the password and the code (#424). */
	passkeyConfirmation?: string;
	unresolved?: 'drop';
}

/** POST /api/account/restore/{token}: applies a staged restore (confirmed and re-authenticated). */
export function applyRestore(token: string, body: ApplyBody): Promise<{ status: string }> {
	return api<{ status: string }, 'POST /api/account/restore/{token}'>(
		`/api/account/restore/${encodeURIComponent(token)}`,
		{ method: 'POST', body }
	);
}

/** DELETE /api/account/restore/{token}: throws a staged restore away. */
export function discardRestore(token: string): Promise<void> {
	return api<void, 'DELETE /api/account/restore/{token}'>(`/api/account/restore/${encodeURIComponent(token)}`, {
		method: 'DELETE'
	});
}

/** POST /api/account/restore/safety-export: a download ticket for an export of the current data before a restore. */
export function safetyExportTicket(): Promise<TicketReply> {
	return api<TicketReply, 'POST /api/account/restore/safety-export'>('/api/account/restore/safety-export', {
		method: 'POST'
	});
}

export interface ServerBackupBody {
	currentPassword?: string;
	/** Authenticator or recovery code, for an administrator who has two-factor sign-in. */
	code?: string;
	/** A passkey confirmation instead of the password and code. */
	passkeyConfirmation?: string;
	include: string[];
}

/** POST /api/admin/backup: a download ticket for a server backup of the chosen parts; re-authenticated. */
export function createServerBackup(body: ServerBackupBody): Promise<TicketReply & { include: string[] }> {
	return api<TicketReply & { include: string[] }, 'POST /api/admin/backup'>('/api/admin/backup', {
		method: 'POST',
		body
	});
}
