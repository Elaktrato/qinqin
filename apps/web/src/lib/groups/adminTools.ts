// The group admin page's rows (#364 part 2, GroupAdmin board): what needs the group admin (open reports and waiting
// dictionary corrections, with their counts; nothing when nothing waits) and the group's tools, each a page of its own
// under /groups/<id>/. Only group admins reach the page (the server answers 403 to anyone else). Pure.
import type { MessageKey } from '#lib/i18n/index.ts';

export interface AdminRow {
	id: string;
	label: MessageKey;
	sub?: MessageKey;
	href: string;
	count?: number;
}

/** adminNeeds: the reports and corrections waiting in the group, each only when there is one. */
export function adminNeeds(groupId: number, counts: { reports: number; corrections: number }): AdminRow[] {
	const out: AdminRow[] = [];
	if (counts.reports > 0)
		out.push({
			id: 'reports',
			label: 'groups.admin.reports',
			href: `/groups/${groupId}/admin/reports`,
			count: counts.reports
		});
	if (counts.corrections > 0)
		out.push({
			id: 'corrections',
			label: 'groups.admin.corrections',
			href: `/groups/${groupId}/admin/corrections`,
			count: counts.corrections
		});
	return out;
}

/** adminTools: the group's tools in the board's order; the milestones feed only while shareActivity is allowed. */
export function adminTools(groupId: number, allow: { feed: boolean }): AdminRow[] {
	const g = `/groups/${groupId}`;
	const rows: (AdminRow | null)[] = [
		{ id: 'manage', label: 'groups.admin.manage', sub: 'groups.admin.manageSub', href: `${g}/manage` },
		{ id: 'invites', label: 'groups.admin.invites', sub: 'groups.admin.invitesSub', href: `${g}/invites` },
		{
			id: 'announcements',
			label: 'groups.admin.announcements',
			sub: 'groups.admin.announcementsSub',
			href: `${g}/admin/announcements`
		},
		{
			id: 'permissions',
			label: 'groups.admin.permissions',
			sub: 'groups.admin.permissionsSub',
			href: `${g}/admin/permissions`
		},
		{
			id: 'defaults',
			label: 'groups.admin.defaults',
			sub: 'groups.admin.defaultsSub',
			href: `${g}/admin/defaults`
		},
		{
			id: 'dictionaries',
			label: 'groups.admin.dictionaries',
			sub: 'groups.admin.dictionariesSub',
			href: `${g}/admin/dictionaries`
		},
		{ id: 'activity', label: 'groups.admin.activity', sub: 'groups.admin.activitySub', href: `${g}/activity` },
		allow.feed ? { id: 'feed', label: 'groups.admin.feed', sub: 'groups.admin.feedSub', href: `${g}/feed` } : null,
		{ id: 'class', label: 'groups.admin.class', sub: 'groups.admin.classSub', href: `${g}/class` }
	];
	return rows.filter((r): r is AdminRow => r !== null);
}
