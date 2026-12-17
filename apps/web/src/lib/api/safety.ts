// Safety (#329, docs/contracts/safety/): the caller's blocked list, reports, warnings, and the moderation queues of
// the server administrator and of a group's group admins.
import type { Reauth } from '#lib/admin/reauth.ts';
import { api } from './client';

export interface NameRef {
	id: number;
	name: string;
}

/** A person on the caller's blocked list. */
export interface BlockedPerson {
	userId: number;
	username: string;
	blockedAt: string;
}

/** What a report is about: a person (`user`, the account's id) or a piece of content a social feature registered. */
export interface ReportTarget {
	kind: string;
	id: number;
}

export interface ReportInput {
	target: ReportTarget;
	reason: string;
	note?: string;
	groupId?: number;
}

/** A moderator's warning as the warned person sees it: never who reported. */
export interface Warning {
	id: number;
	source: 'server' | 'group';
	group: NameRef | null;
	reason: string;
	message: string;
	createdAt: string;
}

/** A report in a moderation queue. `reporter` is only in the server administrator's view (null once the account is gone). */
export interface Report {
	id: number;
	target: ReportTarget;
	subject: NameRef;
	reporter?: NameRef | null;
	group: NameRef | null;
	reason: string;
	note: string;
	status: 'open' | 'closed';
	resolution: string | null;
	hidden: boolean;
	/** A hide this queue may lift: in the server's queue any hide, in a group's queue that group's own (#330 review authz-3). */
	hiddenHere: boolean;
	createdAt: string;
	resolvedAt: string | null;
}

/** GET /api/safety/blocks: the people the person blocked. */
export async function listBlocks(): Promise<BlockedPerson[]> {
	const out = await api<{ blocks: BlockedPerson[] }, 'GET /api/safety/blocks'>('/api/safety/blocks');
	return Array.isArray(out?.blocks) ? out.blocks : [];
}

/** POST /api/safety/blocks: blocks a person. */
export function blockPerson(userId: number): Promise<void> {
	return api<void, 'POST /api/safety/blocks'>('/api/safety/blocks', { method: 'POST', body: { userId } });
}

/** DELETE /api/safety/blocks/{userId}: unblocks a person. */
export function unblockPerson(userId: number): Promise<void> {
	return api<void, 'DELETE /api/safety/blocks/{userId}'>(`/api/safety/blocks/${userId}`, { method: 'DELETE' });
}

/** sendReport always answers alike, stored or not: the server never confirms that what was reported exists. */
export async function sendReport(input: ReportInput): Promise<void> {
	await api<void, 'POST /api/safety/reports'>('/api/safety/reports', { method: 'POST', body: input });
}

/** GET /api/safety/warnings: the moderation warnings the person received. */
export async function myWarnings(): Promise<Warning[]> {
	const out = await api<{ warnings: Warning[] }, 'GET /api/safety/warnings'>('/api/safety/warnings');
	return Array.isArray(out?.warnings) ? out.warnings : [];
}

/** POST /api/safety/warnings/{id}/seen: marks a warning as seen. */
export function seeWarning(id: number): Promise<void> {
	return api<void, 'POST /api/safety/warnings/{id}/seen'>(`/api/safety/warnings/${id}/seen`, { method: 'POST' });
}

/** Whose queue: the server administrator's, or one group's (its group admins). */
export type ReportScope = { kind: 'server' } | { kind: 'group'; groupId: number };

/** The open or closed reports to review: server-wide (admin) or in a group. */
export async function listReports(scope: ReportScope, status: 'open' | 'closed'): Promise<Report[]> {
	const out =
		scope.kind === 'server'
			? await api<{ reports: Report[] }, 'GET /api/admin/reports'>(`/api/admin/reports?status=${status}`)
			: await api<{ reports: Report[] }, 'GET /api/groups/{id}/reports'>(
					`/api/groups/${scope.groupId}/reports?status=${status}`
				);
	return Array.isArray(out?.reports) ? out.reports : [];
}

/** Acts on a report; a server admin's suspend carries the re-authentication (#367, admin-reauth.json). */
export async function actOnReport(
	scope: ReportScope,
	id: number,
	action: string,
	message = '',
	reauth?: Reauth
): Promise<Report> {
	const out =
		scope.kind === 'server'
			? await api<{ report: Report }, 'POST /api/admin/reports/{id}/actions'>(
					`/api/admin/reports/${id}/actions`,
					{
						method: 'POST',
						body: reauth ? { action, message, ...reauth } : { action, message }
					}
				)
			: await api<{ report: Report }, 'POST /api/groups/{id}/reports/{reportId}/actions'>(
					`/api/groups/${scope.groupId}/reports/${id}/actions`,
					{ method: 'POST', body: { action, message } }
				);
	return out.report;
}
