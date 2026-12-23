// Problem reports (docs/contracts/problem-reports/): a person's report to this server's administrators and their own
// list, the administrators' inbox with its statuses and Markdown export, and the reader keys an AI uses.
import type { Reauth } from '#lib/admin/reauth.ts';
import { api, apiBlob } from './client';

export const PROBLEM_KINDS = ['bug', 'content', 'idea', 'other'] as const;
export type ProblemKind = (typeof PROBLEM_KINDS)[number];

export const PROBLEM_STATUSES = ['new', 'seen', 'filed', 'closed'] as const;
export type ProblemStatus = (typeof PROBLEM_STATUSES)[number];

/** A list of the inbox: open (new and seen), done (filed and closed), all, or one status. */
export type ProblemFilter = 'open' | 'done' | 'all' | ProblemStatus;

export interface ProblemError {
	at: string;
	route: string;
	name: string;
	message: string;
}

/** The app's facts a person may attach (docs/contracts/problem-reports/README.md, "Diagnostics"). */
export interface ProblemDiagnostics {
	version: string;
	client: 'web' | 'android';
	platform: string;
	screen: string;
	language: string;
	studyLanguage: string;
	online: boolean;
	installed: boolean;
	errors: ProblemError[];
}

export interface ProblemInput {
	kind: ProblemKind;
	summary: string;
	details: string;
	diagnostics: ProblemDiagnostics | null;
}

/** One of the person's own reports. */
export interface OwnProblem {
	id: number;
	kind: string;
	summary: string;
	status: string;
	issueUrl: string | null;
	createdAt: string;
}

/** A report as the administrators see it. */
export interface Problem {
	id: number;
	kind: string;
	summary: string;
	details: string;
	diagnostics: {
		version: string;
		client: string;
		platform: string;
		screen: string;
		language: string;
		studyLanguage: string;
		online: boolean;
		installed: boolean;
		errors: ProblemError[];
	} | null;
	status: string;
	issueUrl: string | null;
	note: string;
	createdAt: string;
	updatedAt: string;
}

export interface InboxProblem {
	report: Problem;
	reporter: { id: number; name: string } | null;
}

export interface ProblemPatch {
	status?: ProblemStatus;
	issueUrl?: string;
	note?: string;
}

export interface ReaderKey {
	id: number;
	name: string;
	hint: string;
	createdAt: string;
	lastUsedAt: string | null;
}

/** sendProblem: sends a problem report to the server's administrators; the answer is the stored report. */
export async function sendProblem(input: ProblemInput): Promise<OwnProblem> {
	const out = await api<{ report: OwnProblem }, 'POST /api/problem-reports'>('/api/problem-reports', {
		method: 'POST',
		body: input
	});
	return out.report;
}

/** myProblems: the reports the signed-in person sent, with their status. */
export async function myProblems(): Promise<OwnProblem[]> {
	return (await api<{ reports: OwnProblem[] }, 'GET /api/problem-reports'>('/api/problem-reports')).reports;
}

function inboxQuery(filter: ProblemFilter, before?: number): string {
	const q = new URLSearchParams({ status: filter });
	if (before !== undefined) q.set('before', String(before));
	return q.toString();
}

/** problemInbox: one page of the administrators' inbox with status `filter`, older than report `before` when given. */
export async function problemInbox(filter: ProblemFilter, before?: number): Promise<InboxProblem[]> {
	const out = await api<{ reports: InboxProblem[] }, 'GET /api/admin/problem-reports'>(
		`/api/admin/problem-reports?${inboxQuery(filter, before)}`
	);
	return out.reports;
}

/** updateProblem: changes a report's status, issue link or note (administrators). */
export async function updateProblem(id: number, patch: ProblemPatch): Promise<InboxProblem> {
	const out = await api<{ report: InboxProblem }, 'PATCH /api/admin/problem-reports/{id}'>(
		`/api/admin/problem-reports/${id}`,
		{ method: 'PATCH', body: patch }
	);
	return out.report;
}

/** deleteProblem: deletes a report for good (administrators). */
export async function deleteProblem(id: number): Promise<void> {
	await api<void, 'DELETE /api/admin/problem-reports/{id}'>(`/api/admin/problem-reports/${id}`, {
		method: 'DELETE'
	});
}

/** The page of `filter` as one Markdown file (no reporters, email addresses replaced). */
export async function exportProblems(filter: ProblemFilter): Promise<Blob> {
	return apiBlob(`/api/admin/problem-reports/export?${inboxQuery(filter)}`);
}

/** readerKeys: the reader keys that let a script read the inbox, each with its hint (the key itself is shown only once). */
export async function readerKeys(): Promise<ReaderKey[]> {
	return (await api<{ keys: ReaderKey[] }, 'GET /api/admin/problem-reports/keys'>('/api/admin/problem-reports/keys'))
		.keys;
}

/** A new reader key: `key` is shown once. The administrator re-authenticates (admin-reauth.json). */
export async function createReaderKey(name: string, reauth: Reauth): Promise<{ key: string; info: ReaderKey }> {
	return api<{ key: string; info: ReaderKey }, 'POST /api/admin/problem-reports/keys'>(
		'/api/admin/problem-reports/keys',
		{ method: 'POST', body: { name, ...reauth } }
	);
}

/** revokeReaderKey: revokes a reader key; a script using it is refused from then on. */
export async function revokeReaderKey(id: number): Promise<void> {
	await api<void, 'DELETE /api/admin/problem-reports/keys/{id}'>(`/api/admin/problem-reports/keys/${id}`, {
		method: 'DELETE'
	});
}
