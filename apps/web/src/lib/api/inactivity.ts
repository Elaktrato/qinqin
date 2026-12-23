// The inactive account policy (#341, docs/contracts/inactivity/): the administrators' settings, the dry run and
// per-account exemptions.
import type { Reauth } from '#lib/admin/reauth.ts';
import { api, ApiError } from './client';

export interface InactivityPolicy {
	enabled: boolean;
	warnMonths: number;
	/** 0: the step is off. */
	disableMonths: number;
	/** 0: the step is off. */
	deleteMonths: number;
	exemptTokenHolders: boolean;
	exemptGroups: number[];
	/** When it was last switched on (read-only). */
	enabledAt: string | null;
}

/** What the form edits and the dry run reads. */
export type InactivityDraft = Omit<InactivityPolicy, 'enabledAt'>;

export interface ExemptAccount {
	userId: number;
	username: string;
}

export interface InactivityView {
	policy: InactivityPolicy;
	suggested: InactivityPolicy;
	/** Whether a warning can reach anyone (mail is set up and the email policy is on). */
	mail: boolean;
	exemptAccounts: ExemptAccount[];
}

export type InactivityStage = 'active' | 'warned' | 'disabled' | 'exempt' | 'skipped';
export type InactivityStep = 'none' | 'warn' | 'notify' | 'disable' | 'delete' | 'clear';

export interface InactivityPreviewItem {
	userId: number;
	username: string;
	lastActiveAt: string;
	stage: InactivityStage;
	reason?: string;
	next: InactivityStep;
	at: string | null;
	due: boolean;
	warnable: boolean;
}

export interface InactivityPreview {
	accounts: InactivityPreviewItem[];
	exempt: InactivityPreviewItem[];
	counts: { warnNow: number; disableNow: number; deleteNow: number; later: number; exempt: number };
	truncated: boolean;
	mail: boolean;
}

/** The strong re-authentication switching the policy on needs (#316's, as the bulk actions). */
export type InactivityProof = Reauth | Record<string, never>;

/** GET /api/admin/inactivity: the inactive-account policy. */
export function getInactivity(): Promise<InactivityView> {
	return api<InactivityView, 'GET /api/admin/inactivity'>('/api/admin/inactivity');
}

/** PUT /api/admin/inactivity: saves the inactive-account policy; re-authenticated. */
export function saveInactivity(draft: InactivityDraft, proof: InactivityProof): Promise<InactivityView> {
	return api<InactivityView, 'PUT /api/admin/inactivity'>('/api/admin/inactivity', {
		method: 'PUT',
		body: { ...draft, ...proof }
	});
}

/** POST /api/admin/inactivity/preview: the accounts a draft policy would act on. */
export function previewInactivity(draft: InactivityDraft): Promise<InactivityPreview> {
	return api<InactivityPreview, 'POST /api/admin/inactivity/preview'>('/api/admin/inactivity/preview', {
		method: 'POST',
		body: draft
	});
}

/**
 * PUT /api/admin/users/{id}/inactivity-exempt: exempts an account from the inactivity policy, or stops exempting it.
 */
export function setInactivityExempt(userId: number, exempt: boolean): Promise<{ userId: number; exempt: boolean }> {
	return api<{ userId: number; exempt: boolean }, 'PUT /api/admin/users/{id}/inactivity-exempt'>(
		`/api/admin/users/${userId}/inactivity-exempt`,
		{ method: 'PUT', body: { exempt } }
	);
}

/** The rule a refused draft breaks (422 invalid_inactivity_policy carries it), else null. */
export function inactivityRule(err: unknown): string | null {
	if (!(err instanceof ApiError) || err.code !== 'invalid_inactivity_policy') return null;
	const rule = (err.body as { rule?: unknown } | undefined)?.rule;
	return typeof rule === 'string' ? rule : null;
}
