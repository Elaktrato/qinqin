// The Sign-ups section (#321): the rows of the waiting sign-ups and the sentences around a decision.
import type { RegistrationRequest } from '#lib/api/registrations.ts';
import { t } from '#lib/i18n/index.ts';
import { formatDate } from '#lib/i18n/format.ts';

export interface RegistrationRow {
	id: number;
	username: string;
	/** The address as typed, or the "no address" text. */
	email: string;
	hasEmail: boolean;
	/** "Asked on 2 Dec 2026 · deleted on 1 Jan 2027 if nobody decides". */
	when: string;
	group: string | null;
}

export function registrationRows(requests: readonly RegistrationRequest[]): RegistrationRow[] {
	return requests.map((r) => ({
		id: r.id,
		username: r.username,
		email: r.email ?? t('admin.signups.noEmail'),
		hasEmail: r.email !== null,
		when: t('admin.signups.when', { asked: formatDate(r.createdAt), expires: formatDate(r.expiresAt) }),
		group: r.group?.name ?? null
	}));
}

/** Why no decision mail goes out, or '' when one will (and the message field is shown). */
export function noMailReason(request: Pick<RegistrationRequest, 'email'>, mailConfigured: boolean): string {
	if (!mailConfigured) return t('admin.signups.noMailServer');
	if (request.email === null) return t('admin.signups.noMailAddress');
	return '';
}

/** The status sentence after a decision. */
export function decidedText(kind: 'approve' | 'deny', username: string, notified: boolean): string {
	if (kind === 'approve')
		return notified ? t('admin.signups.approvedMailed', { username }) : t('admin.signups.approved', { username });
	return notified ? t('admin.signups.deniedMailed', { username }) : t('admin.signups.denied', { username });
}

/** The groups pre-selected on approval: the group of a group admin's invite, when it still exists. */
export function preselectedGroups(request: Pick<RegistrationRequest, 'group'>, groupIds: readonly number[]): number[] {
	return request.group && groupIds.includes(request.group.id) ? [request.group.id] : [];
}

/** The message as the server takes it: at most 500 characters. */
export const MAX_MESSAGE = 500;
