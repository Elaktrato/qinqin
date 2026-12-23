// Announcements (#320, docs/contracts/announcements/): what the caller sees, the sign-in page's, a group's own for
// its group admins and every one for the server administrator.
import { api } from './client';

export type Severity = 'info' | 'important';
export type Audience = 'all' | 'groups';

export interface AnnouncementText {
	lang: string;
	title: string;
	body: string;
}

/** An announcement as a reader sees it: where it comes from (a group, or null for the server), never the author. */
export interface AnnouncementItem {
	id: number;
	group: { id: number; name: string } | null;
	severity: Severity;
	lang: string;
	title: string;
	body: string;
	translations: AnnouncementText[];
	startsAt: string;
	endsAt: string | null;
	active: boolean;
	dismissed: boolean;
}

/** An announcement on the sign-in page: active, important, to everyone. */
export interface PublicAnnouncement {
	id: number;
	severity: Severity;
	lang: string;
	title: string;
	body: string;
	translations: AnnouncementText[];
	startsAt: string;
	endsAt: string | null;
}

/** The full record as its managers see it (the server administrator, or the group's group admins). */
export interface Announcement {
	id: number;
	group: { id: number; name: string } | null;
	audience: Audience;
	groups: { id: number; name: string }[];
	severity: Severity;
	lang: string;
	title: string;
	body: string;
	translations: AnnouncementText[];
	startsAt: string;
	endsAt: string | null;
	email: boolean;
	mailDone: boolean;
	author: { id: number; name: string } | null;
	createdAt: string;
	updatedAt: string;
}

/** What the editor sends: a new announcement, or (PATCH) the whole editable state again. */
export interface AnnouncementInput {
	audience?: Audience;
	groupIds?: number[];
	severity: Severity;
	lang: string;
	title: string;
	body: string;
	translations: AnnouncementText[];
	startsAt?: string;
	/** "" removes the end on a PATCH. */
	endsAt?: string;
	email?: boolean;
}

/** GET /api/announcements: the announcements shown to the signed-in person; none when the answer has no list. */
export async function myAnnouncements(): Promise<AnnouncementItem[]> {
	const out = await api<{ announcements: AnnouncementItem[] }, 'GET /api/announcements'>('/api/announcements');
	return Array.isArray(out?.announcements) ? out.announcements : [];
}

/** GET /api/announcements/public: the announcements shown before sign-in. */
export async function publicAnnouncements(): Promise<PublicAnnouncement[]> {
	const out = await api<{ announcements: PublicAnnouncement[] }, 'GET /api/announcements/public'>(
		'/api/announcements/public'
	);
	return Array.isArray(out?.announcements) ? out.announcements : [];
}

/** POST /api/announcements/{id}/dismiss: hides an announcement for the person. */
export function dismissAnnouncement(id: number): Promise<void> {
	return api<void, 'POST /api/announcements/{id}/dismiss'>(`/api/announcements/${id}/dismiss`, { method: 'POST' });
}

/** Where an editor manages announcements: the server administrator's routes, or one group's. */
export type AnnouncementScope = { kind: 'server' } | { kind: 'group'; groupId: number };

/**
 * The announcements an administrator (GET /api/admin/announcements) or a group admin (GET
 * /api/groups/{id}/announcements) manages, and whether mail is set up.
 */
export async function managedAnnouncements(
	scope: AnnouncementScope
): Promise<{ announcements: Announcement[]; mail: boolean }> {
	type Out = { announcements: Announcement[]; mail?: boolean };
	const out =
		scope.kind === 'server'
			? await api<Out, 'GET /api/admin/announcements'>('/api/admin/announcements')
			: await api<Out, 'GET /api/groups/{id}/announcements'>(`/api/groups/${scope.groupId}/announcements`);
	return { announcements: Array.isArray(out?.announcements) ? out.announcements : [], mail: out?.mail === true };
}

/** POST /api/admin/announcements or /api/groups/{id}/announcements, by scope: creates an announcement. */
export function createAnnouncement(
	scope: AnnouncementScope,
	input: AnnouncementInput
): Promise<{ announcement: Announcement }> {
	type Out = { announcement: Announcement };
	return scope.kind === 'server'
		? api<Out, 'POST /api/admin/announcements'>('/api/admin/announcements', { method: 'POST', body: input })
		: api<Out, 'POST /api/groups/{id}/announcements'>(`/api/groups/${scope.groupId}/announcements`, {
				method: 'POST',
				body: input
			});
}

/** PATCH an announcement on the server or group route, by scope; returns it as stored. */
export function updateAnnouncement(
	scope: AnnouncementScope,
	id: number,
	input: Partial<AnnouncementInput>
): Promise<{ announcement: Announcement }> {
	type Out = { announcement: Announcement };
	return scope.kind === 'server'
		? api<Out, 'PATCH /api/admin/announcements/{id}'>(`/api/admin/announcements/${id}`, {
				method: 'PATCH',
				body: input
			})
		: api<Out, 'PATCH /api/groups/{id}/announcements/{announcementId}'>(
				`/api/groups/${scope.groupId}/announcements/${id}`,
				{ method: 'PATCH', body: input }
			);
}

/** DELETE an announcement on the server or group route, by scope. */
export function deleteAnnouncement(scope: AnnouncementScope, id: number): Promise<void> {
	return scope.kind === 'server'
		? api<void, 'DELETE /api/admin/announcements/{id}'>(`/api/admin/announcements/${id}`, { method: 'DELETE' })
		: api<void, 'DELETE /api/groups/{id}/announcements/{announcementId}'>(
				`/api/groups/${scope.groupId}/announcements/${id}`,
				{ method: 'DELETE' }
			);
}
