// The registration approval queue (#321, docs/contracts/auth/registrations.json).
import { api } from './client';
import type { User } from '#lib/auth/auth.svelte.ts';

export interface RegistrationRequest {
	id: number;
	username: string;
	/** As typed at sign-up, unverified; null when none was given. */
	email: string | null;
	createdAt: string;
	/** When the sign-up is deleted if nobody decides (30 days after it was made). */
	expiresAt: string;
	/** The group of a group admin's invite, pre-selected on approval. */
	group: { id: number; name: string } | null;
	/** The sign-in provider of a provider sign-up (#379); null (or missing, before contract 182) for a password one. */
	provider?: { id: number; name: string } | null;
	/** The groups the provider's groups claim maps to, pre-selected on approval. */
	providerGroups?: { id: number; name: string }[];
	/** The claim maps to the admin role, which an approval never gives. */
	providerAdmin?: boolean;
}

export interface RegistrationList {
	requests: RegistrationRequest[];
	/** The queue cap. */
	max: number;
}

/** GET /api/admin/registrations: the open registration requests and the cap on them. */
export async function listRegistrations(): Promise<RegistrationList> {
	const out = await api<RegistrationList, 'GET /api/admin/registrations'>('/api/admin/registrations');
	return { requests: Array.isArray(out?.requests) ? out.requests : [], max: out?.max ?? 0 };
}

/** `notified`: a decision mail was queued (mail is set up and the sign-up gave an address). */
export function approveRegistration(
	id: number,
	body: { groupIds: number[]; message: string }
): Promise<{ user: User; notified: boolean }> {
	return api<{ user: User; notified: boolean }, 'POST /api/admin/registrations/{id}/approve'>(
		`/api/admin/registrations/${id}/approve`,
		{ method: 'POST', body }
	);
}

/** POST /api/admin/registrations/{id}/deny: denies a request with a message; `notified` says whether it was mailed. */
export function denyRegistration(id: number, message: string): Promise<{ notified: boolean }> {
	return api<{ notified: boolean }, 'POST /api/admin/registrations/{id}/deny'>(
		`/api/admin/registrations/${id}/deny`,
		{ method: 'POST', body: { message } }
	);
}
