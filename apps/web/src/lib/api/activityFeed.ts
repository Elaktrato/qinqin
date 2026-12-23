// The group activity feed (#335, docs/contracts/activity-feed/): members' milestones, opt-in per kind (all off) and
// per group, one reaction (👏), no comments. Every route needs the `shareActivity` permission; the server answers
// people out of reach like unknown ones. Rules live in lib/activityfeed/feed.ts.
import { api } from './client';

export type FeedKind = 'streak' | 'unit' | 'section' | 'level' | 'deck';

export type FeedKinds = Record<FeedKind, boolean>;

export interface FeedSharing {
	kinds: FeedKinds;
	groups: number[];
}

/** A title map from an installed course: language tag → text. */
export type TitleMap = Record<string, string>;

export interface FeedItem {
	id: string;
	userId: number;
	username: string;
	kind: FeedKind;
	/** YYYY-MM-DD, the author's day. */
	day: string;
	language: string;
	streak: number | null;
	course: TitleMap | null;
	/** the unit's or section's title; null for a finished course. */
	part: TitleMap | null;
	level: string | null;
	scheme: string | null;
	deck: { id: number; name: string } | null;
	reactions: number;
	reacted: boolean;
}

/** GET /api/activity/sharing: what the person shares in their groups' activity feeds. */
export async function loadFeedSharing(): Promise<FeedSharing> {
	return (await api<{ sharing: FeedSharing }, 'GET /api/activity/sharing'>('/api/activity/sharing')).sharing;
}

/** PUT /api/activity/sharing: saves the feed sharing choices and returns them as stored. */
export async function saveFeedSharing(sharing: FeedSharing): Promise<FeedSharing> {
	return (
		await api<{ sharing: FeedSharing }, 'PUT /api/activity/sharing'>('/api/activity/sharing', {
			method: 'PUT',
			body: sharing
		})
	).sharing;
}

/** GET /api/groups/{id}/activity: a group's activity feed; none when the answer has no items. */
export async function groupFeed(groupId: number): Promise<FeedItem[]> {
	return (
		(await api<{ items?: FeedItem[] }, 'GET /api/groups/{id}/activity'>(`/api/groups/${groupId}/activity`)).items ??
		[]
	);
}

/** GET /api/groups/{id}/activity/preview: the short feed preview for a group. */
export async function feedPreview(groupId: number): Promise<FeedItem[]> {
	return (
		(
			await api<{ items?: FeedItem[] }, 'GET /api/groups/{id}/activity/preview'>(
				`/api/groups/${groupId}/activity/preview`
			)
		).items ?? []
	);
}

/**
 * PUT /api/groups/{id}/activity/reaction: sets or clears the person's reaction on a feed item; returns the new
 * count.
 */
export function reactToItem(
	groupId: number,
	item: FeedItem,
	reacted: boolean
): Promise<{ reactions: number; reacted: boolean }> {
	return api<{ reactions: number; reacted: boolean }, 'PUT /api/groups/{id}/activity/reaction'>(
		`/api/groups/${groupId}/activity/reaction`,
		{
			method: 'PUT',
			body: { userId: item.userId, item: item.id, reacted }
		}
	);
}
