// The words of the inbox (#365, docs/contracts/notifications/): one line per item, where it opens, and the groups
// Today, This week and Earlier by the device's local day. Pure: the page stays thin.
import type { NotificationItem } from '#lib/api/notifications.ts';
import { t } from '#lib/i18n/index.ts';
import { daysBetweenDates } from '#lib/time/studyDay.ts';

/** itemText is the item's line ("mei cheered you on"). */
export function itemText(it: NotificationItem): string {
	const name = it.actor?.username ?? '';
	switch (it.kind) {
		case 'friendRequest':
			return t('inbox.item.friendRequest', { name });
		case 'cheer':
			return it.phase === 'studyTogether'
				? t('inbox.item.studyTogether', { name })
				: t('inbox.item.cheer', { name });
		case 'upvote':
			return t('inbox.item.upvote', { count: it.count, word: it.subject });
		case 'deckComment':
			return t('inbox.item.deckComment', { count: it.count, name, deck: it.subject });
		case 'deckReply':
			return t('inbox.item.deckReply', { name, deck: it.subject });
		case 'journalComment':
			return t('inbox.item.journalComment', { count: it.count, name });
		case 'journalCorrection':
			return t('inbox.item.journalCorrection', { count: it.count, name });
		case 'challenge':
			if (it.phase === 'lastDay')
				return t('inbox.item.challengeLastDay', { group: it.detail, challenge: it.subject });
			if (it.phase === 'halfway')
				return t('inbox.item.challengeHalfway', { group: it.detail, challenge: it.subject });
			return t('inbox.item.challengeStart', { group: it.detail, challenge: it.subject });
		case 'announcement':
			return t('inbox.item.announcement', { title: it.subject });
		case 'correctionAccepted':
			return t('inbox.item.correctionAccepted', { word: it.subject });
	}
}

/** itemHref is where the item opens. */
export function itemHref(it: NotificationItem): string {
	switch (it.kind) {
		case 'friendRequest':
		case 'cheer':
			return it.actor ? `/people/${it.actor.userId}` : '/notifications';
		case 'upvote':
			return `/entry/${it.ref}`;
		case 'deckComment':
		case 'deckReply':
			return `/flashcards/shared/${it.ref}`;
		case 'journalComment':
		case 'journalCorrection':
			return `/shared-journal/${it.ref}`;
		case 'challenge':
			return `/challenges/${it.ref}`;
		case 'announcement':
			return '/announcements';
		case 'correctionAccepted':
			return '/corrections';
	}
}

export interface ItemGroup {
	id: 'today' | 'week' | 'earlier';
	label: string;
	items: NotificationItem[];
}

/** The device's local calendar day of a date (YYYY-MM-DD): the inbox groups by what the person sees as today. */
const localDay = (d: Date): string =>
	`${String(d.getFullYear()).padStart(4, '0')}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;

/** groupItems puts the items (newest first) under Today, This week (the six days before) and Earlier. */
export function groupItems(items: NotificationItem[], now: Date = new Date()): ItemGroup[] {
	const today = localDay(now);
	const groups: ItemGroup[] = [
		{ id: 'today', label: t('inbox.group.today'), items: [] },
		{ id: 'week', label: t('inbox.group.week'), items: [] },
		{ id: 'earlier', label: t('inbox.group.earlier'), items: [] }
	];
	for (const it of items) {
		const at = new Date(it.at);
		const ago = Number.isNaN(at.getTime()) ? Infinity : daysBetweenDates(localDay(at), today);
		groups[ago <= 0 ? 0 : ago <= 6 ? 1 : 2].items.push(it);
	}
	return groups.filter((g) => g.items.length > 0);
}
