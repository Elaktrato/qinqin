// Profiles (#364, docs/contracts/profiles/): your own profile and its audience table, what you write on it, a preview
// of what others see, and another person's profile as far as their audiences let you see it. The server decides
// every part; a part you may not see arrives empty (null numbers, no name, no about, no languages).
import { api } from './client.ts';
import type { Shared } from './friends.ts';

export type Audience = 'me' | 'friends' | 'groups' | 'everyone';
export type Relation = 'self' | 'friend' | 'group' | 'requester' | 'none';
export type ProfilePart = 'about' | 'streak' | 'goal' | 'week' | 'course' | 'shared';

export const AUDIENCES: readonly Audience[] = ['me', 'friends', 'groups', 'everyone'];
export const RELATIONS: readonly Relation[] = ['self', 'friend', 'group', 'requester', 'none'];
export const PROFILE_PARTS: readonly ProfilePart[] = ['about', 'streak', 'goal', 'week', 'course', 'shared'];
export const PROFILE_LIMITS = {
	nameMax: 40,
	aboutMax: 160,
	tints: 4,
	languagesMax: 12,
	sharedDecksMax: 10,
	sharedNotesMax: 5
} as const;

export interface Privacy {
	about: Audience;
	streak: Audience;
	goal: Audience;
	week: Audience;
	course: Audience;
	/** The Shared part (#364 part 2): the decks and named mnemonics the person shared. */
	shared: Audience;
	groupRequests: boolean;
}

export const DEFAULT_PRIVACY: Privacy = {
	about: 'me',
	streak: 'me',
	goal: 'me',
	week: 'me',
	course: 'me',
	shared: 'me',
	groupRequests: true
};

/** A shared deck on a profile. */
export interface SharedDeckRef {
	id: number;
	name: string;
	language: string;
	words: number;
	ratingAverage: number;
	ratingCount: number;
}

/** A named shared mnemonic on a profile: the word and its votes (the entry shows the text). */
export interface SharedNoteRef {
	id: number;
	entryId: number;
	headword: string;
	votes: number;
}

/** The Shared part: only what the viewer already sees in the shared lists. */
export interface SharedItems {
	decks: SharedDeckRef[];
	notes: SharedNoteRef[];
	noteCount: number;
}

export interface GroupRef {
	id: number;
	name: string;
}

export interface ProfileView {
	userId: number;
	username: string;
	/** The person's own name ('' when not set or not visible: show the user name). */
	name: string;
	about: string;
	languages: string[];
	tint: number | null;
	avatarUrl: string | null;
	/** The month the account was made (YYYY-MM), '' when not visible. */
	joined: string;
	relation: Relation;
	friendsSince: string | null;
	request: { id: number; incoming: boolean } | null;
	shared: Shared;
	/** null while the Shared part's audience keeps it from the viewer. */
	sharedItems: SharedItems | null;
	groups: GroupRef[];
}

export interface MineView {
	profile: ProfileView;
	privacy: Privacy;
	workspaceLanguages: string[];
}

export interface ProfileFields {
	name: string;
	about: string;
	tint: number | null;
	languages: string[];
}

const arr = <T>(v: unknown): T[] => (Array.isArray(v) ? (v as T[]) : []);
const str = (v: unknown): string => (typeof v === 'string' ? v : '');
const obj = (v: unknown): Record<string, unknown> =>
	v !== null && typeof v === 'object' ? (v as Record<string, unknown>) : {};
const orNull = <T>(v: unknown): T | null => (v !== null && typeof v === 'object' ? (v as T) : null);
const num = (v: unknown): v is number => typeof v === 'number' && Number.isFinite(v);

function decodeSharedItems(raw: unknown): SharedItems | null {
	if (raw === null || typeof raw !== 'object') return null;
	const o = obj(raw);
	const decks = arr<unknown>(o.decks)
		.map(obj)
		.filter((d) => num(d.id) && typeof d.name === 'string')
		.map((d) => ({
			id: d.id as number,
			name: str(d.name),
			language: str(d.language),
			words: num(d.words) ? d.words : 0,
			ratingAverage: num(d.ratingAverage) ? d.ratingAverage : 0,
			ratingCount: num(d.ratingCount) ? d.ratingCount : 0
		}));
	const notes = arr<unknown>(o.notes)
		.map(obj)
		.filter((n) => num(n.id) && num(n.entryId))
		.map((n) => ({
			id: n.id as number,
			entryId: n.entryId as number,
			headword: str(n.headword),
			votes: num(n.votes) ? n.votes : 0
		}));
	return { decks, notes, noteCount: num(o.noteCount) ? Math.max(o.noteCount, notes.length) : notes.length };
}

function decodeView(raw: unknown, fallback: Relation): ProfileView {
	const o = obj(raw);
	const shared = obj(o.shared);
	const relation = RELATIONS.includes(o.relation as Relation) ? (o.relation as Relation) : fallback;
	const req = obj(o.request);
	return {
		userId: typeof o.userId === 'number' ? o.userId : 0,
		username: str(o.username),
		name: str(o.name),
		about: str(o.about),
		languages: arr<unknown>(o.languages).filter((l): l is string => typeof l === 'string'),
		tint: typeof o.tint === 'number' ? o.tint : null,
		avatarUrl: typeof o.avatarUrl === 'string' ? o.avatarUrl : null,
		joined: str(o.joined),
		relation,
		friendsSince: typeof o.friendsSince === 'string' ? o.friendsSince : null,
		request: typeof req.id === 'number' ? { id: req.id, incoming: req.incoming === true } : null,
		shared: {
			streak: orNull(shared.streak),
			goal: orNull(shared.goal),
			week: orNull(shared.week),
			course: orNull(shared.course)
		},
		sharedItems: decodeSharedItems(o.sharedItems),
		groups: arr<GroupRef>(o.groups).filter((g) => typeof g?.id === 'number' && typeof g?.name === 'string')
	};
}

function decodePrivacy(raw: unknown): Privacy {
	const o = obj(raw);
	const out: Privacy = { ...DEFAULT_PRIVACY };
	for (const part of PROFILE_PARTS) {
		if (AUDIENCES.includes(o[part] as Audience)) out[part] = o[part] as Audience;
	}
	if (typeof o.groupRequests === 'boolean') out.groupRequests = o.groupRequests;
	return out;
}

/** decodeMine reads GET /api/profile leniently: a broken answer is your own empty profile with every part private. */
export function decodeMine(raw: unknown): MineView {
	const o = obj(raw);
	return {
		profile: decodeView(o.profile, 'self'),
		privacy: decodePrivacy(o.privacy),
		workspaceLanguages: arr<unknown>(o.workspaceLanguages).filter((l): l is string => typeof l === 'string')
	};
}

/** decodePerson reads GET /api/people/{id} (and the preview): an unknown relation is none. */
export function decodePerson(raw: unknown): ProfileView {
	return decodeView(obj(raw).profile, 'none');
}

/** GET /api/profile: the person's own profile and privacy, decoded. */
export async function loadMyProfile(): Promise<MineView> {
	return decodeMine(await api<unknown>('/api/profile'));
}

/** PUT /api/profile: saves the profile fields; returns the profile as stored. */
export async function saveProfile(f: ProfileFields): Promise<MineView> {
	return decodeMine(await api<unknown>('/api/profile', { method: 'PUT', body: f }));
}

/** PUT /api/profile/privacy: saves who may see what of the profile. */
export async function savePrivacy(p: Privacy): Promise<Privacy> {
	return decodePrivacy(obj(await api<unknown>('/api/profile/privacy', { method: 'PUT', body: p })).privacy);
}

/** GET /api/profile/preview: the person's profile as a friend, a group member or a requester sees it. */
export async function previewProfile(as: 'friend' | 'group' | 'requester'): Promise<ProfileView> {
	return decodePerson(await api<unknown>(`/api/profile/preview?as=${as}`));
}

/** GET /api/people/{id}: another person's profile, as far as they let the person see it. */
export async function loadPerson(id: number): Promise<ProfileView> {
	return decodePerson(await api<unknown>(`/api/people/${id}`));
}
