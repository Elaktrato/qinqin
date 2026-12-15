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

export async function myAnnouncements(): Promise<AnnouncementItem[]> {
	const out = await api<{ announcements: AnnouncementItem[] }, 'GET /api/announcements'>('/api/announcements');
	return Array.isArray(out?.announcements) ? out.announcements : [];
}

export async function publicAnnouncements(): Promise<PublicAnnouncement[]> {
	const out = await api<{ announcements: PublicAnnouncement[] }, 'GET /api/announcements/public'>(
		'/api/announcements/public'
	);
	return Array.isArray(out?.announcements) ? out.announcements : [];
}

export function dismissAnnouncement(id: number): Promise<void> {
	return api<void, 'POST /api/announcements/{id}/dismiss'>(`/api/announcements/${id}/dismiss`, { method: 'POST' });
}

/** Where an editor manages announcements: the server administrator's routes, or one group's. */
export type AnnouncementScope = { kind: 'server' } | { kind: 'group'; groupId: number };

const base = (s: AnnouncementScope) =>
	s.kind === 'server' ? '/api/admin/announcements' : `/api/groups/${s.groupId}/announcements`;

export async function managedAnnouncements(
	scope: AnnouncementScope
): Promise<{ announcements: Announcement[]; mail: boolean }> {
	const out = await api<{ announcements: Announcement[]; mail?: boolean }>(base(scope));
	return { announcements: Array.isArray(out?.announcements) ? out.announcements : [], mail: out?.mail === true };
}

export function createAnnouncement(
	scope: AnnouncementScope,
	input: AnnouncementInput
): Promise<{ announcement: Announcement }> {
	return api(base(scope), { method: 'POST', body: input });
}

export function updateAnnouncement(
	scope: AnnouncementScope,
	id: number,
	input: Partial<AnnouncementInput>
): Promise<{ announcement: Announcement }> {
	return api(`${base(scope)}/${id}`, { method: 'PATCH', body: input });
}

export function deleteAnnouncement(scope: AnnouncementScope, id: number): Promise<void> {
	return api(`${base(scope)}/${id}`, { method: 'DELETE' });
}
