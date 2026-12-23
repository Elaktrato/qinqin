// Friends (#236, docs/contracts/friends/): requests, friendships, the caller's sharing switches, what each friend
// shares (computed by the server on request), nudges and the shared goal of a pair. Every route needs the `social`
// permission; the server answers people out of reach like unknown ones.
import { api } from './client';

export interface Sharing {
	streak: boolean;
	goal: boolean;
	week: boolean;
	course: boolean;
}

export type SharingItem = keyof Sharing;

/** A text in the interface languages, keyed by language code (a course's own titles). */
export type Title = Record<string, string>;

export interface GoalToday {
	language: string;
	metric: string;
	target: number;
	amount: number;
	unit: 'count' | 'minutes';
	met: boolean;
}

/** What a friend shares: an item they do not share is null. */
export interface Shared {
	streak: { current: number; todayDone: boolean } | null;
	goal: { workspaces: GoalToday[] } | null;
	week: { from: string; daysActive: number; reviews: number; studyMinutes: number } | null;
	course: { title: Title | null; section: Title | null; level: number | null } | null;
}

export interface PairGoal {
	minutes: number;
	week: string;
	proposedByMe: boolean;
	accepted: boolean;
	me: { days: number } | null;
	friend: { days: number } | null;
}

export interface Friend {
	userId: number;
	username: string;
	muted: boolean;
	since: string;
	shared: Shared;
	goal: PairGoal | null;
}

export interface Incoming {
	id: number;
	userId: number;
	username: string;
	createdAt: string;
}

export interface Outgoing {
	id: number;
	label: string;
	createdAt: string;
}

export interface FriendsView {
	sharing: Sharing;
	friends: Friend[];
	incoming: Incoming[];
	outgoing: Outgoing[];
}

export interface Candidate {
	userId: number;
	username: string;
}

export type NudgeKind = 'keepGoing' | 'studyTogether';

export interface Nudge {
	id: number;
	userId: number;
	username: string;
	kind: NudgeKind;
	createdAt: string;
}

export const NUDGE_KINDS: readonly NudgeKind[] = ['keepGoing', 'studyTogether'];
export const GOAL_MINUTES = { min: 5, max: 240 } as const;

const NO_SHARING: Sharing = { streak: false, goal: false, week: false, course: false };
const arr = <T>(v: unknown): T[] => (Array.isArray(v) ? (v as T[]) : []);

/** decodeFriends reads GET /api/friends leniently: a missing list is empty, missing switches are off. */
export function decodeFriends(raw: unknown): FriendsView {
	const o = (raw ?? {}) as Partial<FriendsView>;
	const s = (o.sharing ?? {}) as Partial<Sharing>;
	return {
		sharing: { ...NO_SHARING, ...Object.fromEntries(Object.entries(s).filter(([, v]) => typeof v === 'boolean')) },
		friends: arr<Friend>(o.friends).map((f) => ({
			...f,
			shared: {
				streak: f.shared?.streak ?? null,
				goal: f.shared?.goal ?? null,
				week: f.shared?.week ?? null,
				course: f.shared?.course ?? null
			},
			goal: f.goal ?? null
		})),
		incoming: arr<Incoming>(o.incoming),
		outgoing: arr<Outgoing>(o.outgoing)
	};
}

/** GET /api/friends: friends, requests and sharing, decoded. */
export async function loadFriends(): Promise<FriendsView> {
	return decodeFriends(await api<unknown>('/api/friends'));
}

/** PUT /api/friends/sharing: saves what the person shares with friends. */
export async function saveSharing(s: Sharing): Promise<Sharing> {
	const out = await api<{ sharing: Sharing }, 'PUT /api/friends/sharing'>('/api/friends/sharing', {
		method: 'PUT',
		body: s
	});
	return out.sharing;
}

/** GET /api/friends/candidates: people the person could add as a friend. */
export async function loadCandidates(): Promise<Candidate[]> {
	const out = await api<{ candidates: Candidate[] }, 'GET /api/friends/candidates'>('/api/friends/candidates');
	return arr<Candidate>(out?.candidates);
}

/** askFriend answers alike whether or not anyone was reached: the server never says whether an account exists. */
export async function askFriend(to: { name: string } | { userId: number }): Promise<void> {
	await api<void, 'POST /api/friend-requests'>('/api/friend-requests', { method: 'POST', body: to });
}

/** POST /api/friend-requests/{id}/accept: accepts a friend request. */
export function acceptRequest(id: number): Promise<void> {
	return api<void, 'POST /api/friend-requests/{id}/accept'>(`/api/friend-requests/${id}/accept`, { method: 'POST' });
}

/** DELETE /api/friend-requests/{id}: declines a received request or withdraws a sent one. */
export function deleteRequest(id: number): Promise<void> {
	return api<void, 'DELETE /api/friend-requests/{id}'>(`/api/friend-requests/${id}`, { method: 'DELETE' });
}

/** DELETE /api/friends/{userId}: ends a friendship. */
export function removeFriend(userId: number): Promise<void> {
	return api<void, 'DELETE /api/friends/{userId}'>(`/api/friends/${userId}`, { method: 'DELETE' });
}

/** PUT /api/friends/{userId}/mute: mutes or unmutes a friend. */
export function muteFriend(userId: number, muted: boolean): Promise<void> {
	return api<void, 'PUT /api/friends/{userId}/mute'>(`/api/friends/${userId}/mute`, {
		method: 'PUT',
		body: { muted }
	});
}

/** POST /api/friends/{userId}/nudges: sends a friend a nudge. */
export function nudgeFriend(userId: number, kind: NudgeKind): Promise<void> {
	return api<void, 'POST /api/friends/{userId}/nudges'>(`/api/friends/${userId}/nudges`, {
		method: 'POST',
		body: { kind }
	});
}

/** GET /api/friends/nudges: the nudges the person received. */
export async function myNudges(): Promise<Nudge[]> {
	const out = await api<{ nudges: Nudge[] }, 'GET /api/friends/nudges'>('/api/friends/nudges');
	return arr<Nudge>(out?.nudges);
}

/** POST /api/friends/nudges/{id}/seen: marks a nudge as seen. */
export function seeNudge(id: number): Promise<void> {
	return api<void, 'POST /api/friends/nudges/{id}/seen'>(`/api/friends/nudges/${id}/seen`, { method: 'POST' });
}

/** PUT /api/friends/{userId}/goal: proposes (or accepts) a weekly shared goal with a friend, in minutes. */
export function setPairGoal(userId: number, minutes: number): Promise<void> {
	return api<void, 'PUT /api/friends/{userId}/goal'>(`/api/friends/${userId}/goal`, {
		method: 'PUT',
		body: { minutes }
	});
}

/** DELETE /api/friends/{userId}/goal: ends the shared goal with a friend. */
export function endPairGoal(userId: number): Promise<void> {
	return api<void, 'DELETE /api/friends/{userId}/goal'>(`/api/friends/${userId}/goal`, { method: 'DELETE' });
}
