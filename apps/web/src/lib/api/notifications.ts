// The notification inbox (#365, docs/contracts/notifications/): the caller's items behind the bell, the unread count,
// and marking items read. The server stores the items and decides what each one shows; an item of a kind this client
// does not know yet is left out (a newer server).
import { api } from './client.ts';

export const NOTIFICATION_KINDS = [
	'friendRequest',
	'cheer',
	'upvote',
	'deckComment',
	'deckReply',
	'journalComment',
	'journalCorrection',
	'challenge',
	'announcement',
	'correctionAccepted'
] as const;
export type NotificationKind = (typeof NOTIFICATION_KINDS)[number];
export const NOTIFICATION_LIMITS = { keepDays: 90, keepItems: 200, pageSize: 50 } as const;

export interface NotificationItem {
	id: number;
	kind: NotificationKind;
	/** When it happened (RFC 3339). */
	at: string;
	read: boolean;
	actor: { userId: number; username: string } | null;
	/** A short name: a deck's title, a headword, a challenge's or an announcement's title. */
	subject: string;
	/** A second name: the challenge's group. */
	detail: string;
	ref: number;
	count: number;
	phase: string;
	/** A friend request still open (accept in place); null once answered. */
	request: { id: number } | null;
}

export interface Inbox {
	items: NotificationItem[];
	unread: number;
}

const obj = (v: unknown): Record<string, unknown> =>
	v !== null && typeof v === 'object' ? (v as Record<string, unknown>) : {};
const num = (v: unknown, d = 0): number => (typeof v === 'number' && Number.isFinite(v) ? v : d);
const str = (v: unknown): string => (typeof v === 'string' ? v : '');

function decodeItem(raw: unknown): NotificationItem | null {
	const o = obj(raw);
	if (!NOTIFICATION_KINDS.includes(o.kind as NotificationKind) || typeof o.id !== 'number') return null;
	const actor = obj(o.actor);
	const request = obj(o.request);
	return {
		id: o.id,
		kind: o.kind as NotificationKind,
		at: str(o.at),
		read: o.read === true,
		actor: typeof actor.userId === 'number' ? { userId: actor.userId, username: str(actor.username) } : null,
		subject: str(o.subject),
		detail: str(o.detail),
		ref: num(o.ref),
		count: num(o.count, 1),
		phase: str(o.phase),
		request: typeof request.id === 'number' ? { id: request.id } : null
	};
}

/** decodeInbox reads GET /api/notifications leniently. */
export function decodeInbox(raw: unknown): Inbox {
	const o = obj(raw);
	const items = (Array.isArray(o.items) ? o.items : [])
		.map(decodeItem)
		.filter((i): i is NotificationItem => i !== null);
	return { items, unread: num(o.unread) };
}

/** GET /api/notifications: the person's notification inbox, decoded. */
export async function loadInbox(): Promise<Inbox> {
	return decodeInbox(await api<unknown>('/api/notifications'));
}

/** GET /api/notifications/unread: how many notifications are unread (0 when the answer has none). */
export async function unreadCount(): Promise<number> {
	return num(obj(await api<unknown>('/api/notifications/unread')).unread);
}

/** markRead marks items read: the ids given, or every one. */
export function markRead(which: number[] | 'all'): Promise<void> {
	return api<void, 'POST /api/notifications/read'>('/api/notifications/read', {
		method: 'POST',
		body: which === 'all' ? { all: true } : { ids: which }
	});
}
