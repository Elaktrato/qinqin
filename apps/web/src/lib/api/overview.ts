// The user overview (#315, docs/contracts/user-overview/README.md; server: handlers_overview.go). Numbers only: no
// answer holds study content, a title or a token's name.
import { api } from './client';

export interface OverviewActivity {
	/** Whole days since the newest study event; null: never active. */
	daysSinceActive: number | null;
	reviews7: number;
	reviews30: number;
}

export interface OverviewSecurity {
	twoStep: boolean;
	totp: boolean;
	emailCode: boolean;
	passkeys: number;
	sessions: number;
	lastSignInAt: string | null;
	lastSeenAt: string | null;
	tokens: number;
	tokenNextExpiry: string | null;
}

/** A row of the server admin's overview. */
export interface OverviewUser {
	id: number;
	username: string;
	email: string | null;
	admin: boolean;
	disabled: boolean;
	mustChangePassword: boolean;
	createdAt: string;
	groups: { id: number; name: string }[];
	activity: OverviewActivity;
	storageBytes: number | null;
	security: OverviewSecurity;
}

/** A row of a group admin's overview. */
export interface OverviewMember {
	id: number;
	username: string;
	role: 'member' | 'groupAdmin';
	joinedAt: string;
	activity: OverviewActivity;
}

export interface OverviewUsersPage {
	computedAt: string;
	storageComputedAt: string | null;
	total: number;
	offset: number;
	limit: number;
	users: OverviewUser[];
}

export interface OverviewDetail {
	computedAt: string;
	storageComputedAt: string | null;
	user: OverviewUser;
	days: { day: string; reviews: number; active: boolean }[];
	activeDays30: number;
	sessions: { device: string; createdAt: string; lastUsedAt: string }[];
	tokens: { scope: 'read' | 'write'; createdAt: string; expiresAt: string; lastUsedAt: string | null }[];
}

export interface OverviewMembersPage {
	computedAt: string;
	total: number;
	offset: number;
	limit: number;
	members: OverviewMember[];
}

export type AdminSort =
	'username' | 'daysSinceActive' | 'reviews7' | 'reviews30' | 'createdAt' | 'storage' | 'lastSignInAt' | 'lastSeenAt';
export type GroupSort = 'username' | 'daysSinceActive' | 'reviews7' | 'reviews30' | 'joinedAt';

export interface OverviewQuery {
	offset?: number;
	limit?: number;
	sort?: string;
	order?: 'asc' | 'desc';
	inactiveDays?: number;
	/** Server admin only. */
	group?: number;
	noTwoStep?: boolean;
	q?: string;
}

/** overviewSearch is the query string of a page request (only the set values). */
export function overviewSearch(q: OverviewQuery): string {
	const p = new URLSearchParams();
	if (q.offset) p.set('offset', String(q.offset));
	if (q.limit) p.set('limit', String(q.limit));
	if (q.sort && q.sort !== 'username') p.set('sort', q.sort);
	if (q.order === 'desc') p.set('order', 'desc');
	if (q.inactiveDays) p.set('inactiveDays', String(q.inactiveDays));
	if (q.group) p.set('group', String(q.group));
	if (q.noTwoStep) p.set('noTwoStep', '1');
	if (q.q && q.q.trim() !== '') p.set('q', q.q.trim());
	const s = p.toString();
	return s === '' ? '' : `?${s}`;
}

/** GET /api/admin/user-overview: a filtered, sorted page of the accounts' activity overview. */
export function getUserOverview(q: OverviewQuery): Promise<OverviewUsersPage> {
	return api<OverviewUsersPage, 'GET /api/admin/user-overview'>(`/api/admin/user-overview${overviewSearch(q)}`);
}

/** GET /api/admin/user-overview/{id}: one account's overview in detail. */
export function getUserOverviewDetail(id: number): Promise<OverviewDetail> {
	return api<OverviewDetail, 'GET /api/admin/user-overview/{id}'>(`/api/admin/user-overview/${id}`);
}

/** GET /api/groups/{id}/overview: a page of a group's members' overview; the admin-only filters are dropped. */
export function getGroupOverview(groupId: number, q: OverviewQuery): Promise<OverviewMembersPage> {
	return api<OverviewMembersPage, 'GET /api/groups/{id}/overview'>(
		`/api/groups/${groupId}/overview${overviewSearch({ ...q, group: undefined, noTwoStep: undefined, q: undefined })}`
	);
}
