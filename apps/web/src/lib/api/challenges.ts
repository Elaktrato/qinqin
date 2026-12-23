// Group challenges (#334, docs/contracts/challenges/): challenges of the caller's groups, each person's own target in
// one of their own workspaces, progress computed by the server from the event log (numbers only), the shared total,
// the ranking of comparable targets and the in-app notices. Every route but the group admins' switch needs the
// `social` permission; the server leaves out people across a block.
import { api } from './client';

export type ChallengeKind =
	| 'reviews'
	| 'readingMinutes'
	| 'lessons'
	| 'grammarPoints'
	| 'journalEntries'
	| 'streakDays'
	| 'courseUnit'
	| 'level';

export type ChallengeNotice = 'met' | 'endsSoon';

export interface KindSpec {
	kind: ChallengeKind;
	max: number;
	/** Counted inside the challenge's days; a shared total may use it. */
	count: boolean;
}

/** The target kinds in display order (docs/contracts/challenges/kinds.json, checked by challenges.test.ts). */
export const KINDS: readonly KindSpec[] = [
	{ kind: 'reviews', max: 100000, count: true },
	{ kind: 'readingMinutes', max: 100000, count: true },
	{ kind: 'lessons', max: 100000, count: true },
	{ kind: 'grammarPoints', max: 100000, count: true },
	{ kind: 'journalEntries', max: 100000, count: true },
	{ kind: 'streakDays', max: 92, count: false },
	{ kind: 'courseUnit', max: 2000, count: false },
	{ kind: 'level', max: 20, count: false }
];

export interface ChallengeTotal {
	kind: ChallengeKind;
	amount: number;
}

/** The caller's own target with their progress. */
export interface MyTarget {
	kind: ChallengeKind;
	workspaceId: number;
	language: string;
	target: number;
	course: string;
	unit: string;
	amount: number;
	met: boolean;
}

export interface Challenge {
	id: number;
	groupId: number;
	groupName: string;
	name: string;
	start: string;
	end: string;
	total: ChallengeTotal | null;
	ranking: boolean;
	mine: boolean;
	canDelete: boolean;
	participants: number;
	me: MyTarget | null;
	notice: ChallengeNotice | null;
}

export interface ChallengeGroup {
	id: number;
	name: string;
	groupAdmin: boolean;
	membersCreate: boolean;
	canCreate: boolean;
}

export interface ChallengesView {
	groups: ChallengeGroup[];
	challenges: Challenge[];
	kinds: KindSpec[];
}

export interface Person {
	userId: number;
	username: string;
	me: boolean;
	kind: ChallengeKind;
	language: string;
	target: number;
	course: string;
	unit: string;
	amount: number;
	met: boolean;
	rank: number | null;
}

export interface TotalProgress {
	kind: ChallengeKind;
	target: number;
	amount: number;
	met: boolean;
}

export interface ChallengeDetail {
	challenge: Challenge;
	total: TotalProgress | null;
	canSeePeople: boolean;
	people: Person[];
}

export interface NewChallenge {
	name: string;
	start: string;
	end: string;
	total: ChallengeTotal | null;
	ranking: boolean;
}

export interface TargetInput {
	workspaceId: number;
	kind: ChallengeKind;
	amount: number;
	course?: string;
	unit?: string;
}

const arr = <T>(v: unknown): T[] => (Array.isArray(v) ? (v as T[]) : []);

function decodeOne(c: Challenge): Challenge {
	return { ...c, total: c.total ?? null, me: c.me ?? null, notice: c.notice ?? null };
}

/** decodeChallenges reads GET /api/challenges leniently: a missing list is empty. */
export function decodeChallenges(raw: unknown): ChallengesView {
	const o = (raw ?? {}) as Partial<ChallengesView>;
	return {
		groups: arr<ChallengeGroup>(o.groups),
		challenges: arr<Challenge>(o.challenges).map(decodeOne),
		kinds: arr<KindSpec>(o.kinds)
	};
}

/** decodeChallenge reads GET /api/challenges/{id}; null without a challenge. */
export function decodeChallenge(raw: unknown): ChallengeDetail | null {
	const o = (raw ?? {}) as Partial<ChallengeDetail>;
	if (!o.challenge) return null;
	return {
		challenge: decodeOne(o.challenge),
		total: o.total ?? null,
		canSeePeople: o.canSeePeople === true,
		people: arr<Person>(o.people).map((p) => ({ ...p, rank: p.rank ?? null }))
	};
}

/** GET /api/challenges: the person's challenges, decoded. */
export async function loadChallenges(): Promise<ChallengesView> {
	return decodeChallenges(await api<unknown>('/api/challenges'));
}

/** GET /api/challenges/{id}: one challenge with its standings; null when the answer holds none. */
export async function loadChallenge(id: number): Promise<ChallengeDetail | null> {
	return decodeChallenge(await api<unknown>(`/api/challenges/${id}`));
}

/** POST /api/groups/{id}/challenges: creates a challenge in a group. */
export async function createChallenge(groupId: number, c: NewChallenge): Promise<Challenge> {
	const out = await api<{ challenge: Challenge }, 'POST /api/groups/{id}/challenges'>(
		`/api/groups/${groupId}/challenges`,
		{ method: 'POST', body: c }
	);
	return decodeOne(out.challenge);
}

/**
 * PUT /api/groups/{id}/challenge-settings: whether members (not only group admins) may create challenges; returns the
 * stored value.
 */
export async function setMembersCreate(groupId: number, membersCreate: boolean): Promise<boolean> {
	const out = await api<{ membersCreate: boolean }, 'PUT /api/groups/{id}/challenge-settings'>(
		`/api/groups/${groupId}/challenge-settings`,
		{
			method: 'PUT',
			body: { membersCreate }
		}
	);
	return out.membersCreate;
}

/** DELETE /api/challenges/{id}: deletes a challenge. */
export function deleteChallenge(id: number): Promise<void> {
	return api<void, 'DELETE /api/challenges/{id}'>(`/api/challenges/${id}`, { method: 'DELETE' });
}

/** PUT /api/challenges/{id}/me: joins a challenge (or changes the target) with the person's target. */
export function joinChallenge(id: number, target: TargetInput): Promise<void> {
	return api<void, 'PUT /api/challenges/{id}/me'>(`/api/challenges/${id}/me`, { method: 'PUT', body: target });
}

/** DELETE /api/challenges/{id}/me: leaves a challenge. */
export function leaveChallenge(id: number): Promise<void> {
	return api<void, 'DELETE /api/challenges/{id}/me'>(`/api/challenges/${id}/me`, { method: 'DELETE' });
}

/** POST /api/challenges/{id}/seen: marks a challenge notice as seen. */
export function seeChallengeNotice(id: number, notice: ChallengeNotice): Promise<void> {
	return api<void, 'POST /api/challenges/{id}/seen'>(`/api/challenges/${id}/seen`, {
		method: 'POST',
		body: { notice }
	});
}
