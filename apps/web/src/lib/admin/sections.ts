// The server admin area (#367; v0.11.0 design §10 "Server admin", AdminHome board): its sections, their addresses
// (`/settings?tab=admin&section=…`, so every section can be linked to) and the home's list in six groups, each row
// with a line saying what its page holds (the designer review of 2026-12-29 replaced the icon grid: tiles without a
// line made every place a guess).
// The home shows server totals only: the badges are counts, never a person.

import { t } from '#lib/i18n/index.ts';
import { formatNumber, formatBytes } from '#lib/i18n/format.ts';
import type { IconName } from '#lib/ui/index.ts';

/** Every page of the admin area; `home` is the grid, `user` one account (`&id=`), `user-new` a new account. */
export const ADMIN_SECTIONS = [
	'home',
	'dashboard',
	'audit',
	'users',
	'user',
	'user-new',
	'overview',
	'roles',
	'groups',
	'signups',
	'security',
	'signin',
	'email',
	'backup',
	'updates',
	'health',
	'defaults',
	'storage',
	'reports',
	'problems',
	'announcements',
	'inactivity',
	'branding',
	'packs',
	'languages',
	'ai',
	'speech'
] as const;
export type AdminSection = (typeof ADMIN_SECTIONS)[number];

/** Sections that became part of another one; their old addresses open it. */
const MERGED: Readonly<Record<string, AdminSection>> = {
	invites: 'signups',
	maintenance: 'announcements',
	corrections: 'reports'
};

const LABEL_KEYS = {
	home: 'admin.section.home',
	dashboard: 'admin.section.dashboard',
	audit: 'admin.section.audit',
	users: 'admin.section.users',
	user: 'admin.section.user',
	'user-new': 'admin.section.userNew',
	overview: 'admin.section.overview',
	roles: 'admin.section.roles',
	groups: 'admin.section.groups',
	signups: 'admin.section.signups',
	security: 'admin.section.security',
	signin: 'admin.section.signin',
	email: 'admin.section.email',
	backup: 'admin.section.backup',
	updates: 'admin.section.updates',
	health: 'admin.section.health',
	defaults: 'admin.section.defaults',
	storage: 'admin.section.storage',
	reports: 'admin.section.reports',
	problems: 'admin.section.problems',
	announcements: 'admin.section.announcements',
	inactivity: 'admin.section.inactivity',
	branding: 'admin.section.branding',
	packs: 'admin.home.tile.packs',
	languages: 'admin.home.tile.languages',
	ai: 'admin.home.tile.ai',
	speech: 'admin.home.tile.speech'
} as const;

/** The section names in the interface language (getters: the language can change). */
export const ADMIN_SECTION_LABELS: Readonly<Record<AdminSection, string>> = Object.fromEntries(
	ADMIN_SECTIONS.map((s) => [s, undefined])
) as unknown as Record<AdminSection, string>;
for (const s of ADMIN_SECTIONS)
	Object.defineProperty(ADMIN_SECTION_LABELS, s, { get: () => t(LABEL_KEYS[s]), enumerable: true });

/** parseAdminSection reads `?section=`: missing or unknown is the home, a merged section's old name its new place. */
export function parseAdminSection(value: string | null): AdminSection {
	if (value === null || value === '') return 'home';
	if (Object.hasOwn(MERGED, value)) return MERGED[value];
	return (ADMIN_SECTIONS as readonly string[]).includes(value) ? (value as AdminSection) : 'home';
}

/** The URL of the server admin home. */
export function adminHomeHref(): string {
	return '/settings?tab=admin';
}

/** adminSectionHref is the URL of an admin section. */
export function adminSectionHref(section: AdminSection): string {
	return section === 'home' ? adminHomeHref() : `/settings?tab=admin&section=${section}`;
}

/** One group's page (#367: addressable, so a confirmation can come back to it). */
export function adminGroupHref(id: number): string {
	return `/settings?tab=admin&section=groups&id=${id}`;
}

/** One account's page. */
export function adminUserHref(id: number): string {
	return `/settings?tab=admin&section=user&id=${id}`;
}

/** The places of the home's list: every section but the home itself and one account. */
export type AdminTileId = Exclude<AdminSection, 'home' | 'user' | 'user-new'>;

export interface AdminGroup {
	id: 'people' | 'security' | 'content' | 'server' | 'community' | 'maintenance';
	tiles: AdminTileId[];
}

/** The home's list (the designer review): what an admin comes to do, in six groups. */
export const ADMIN_GROUPS: readonly AdminGroup[] = [
	{ id: 'people', tiles: ['users', 'signups', 'groups', 'roles', 'overview'] },
	{ id: 'security', tiles: ['security', 'signin'] },
	{ id: 'content', tiles: ['languages', 'packs', 'speech', 'defaults'] },
	{ id: 'server', tiles: ['email', 'ai', 'branding', 'storage', 'inactivity'] },
	{ id: 'community', tiles: ['reports', 'problems', 'announcements'] },
	{ id: 'maintenance', tiles: ['health', 'backup', 'updates', 'audit', 'dashboard'] }
];

const GROUP_KEYS = {
	people: 'admin.home.group.people',
	security: 'admin.home.group.security',
	content: 'admin.home.group.content',
	server: 'admin.home.group.server',
	community: 'admin.home.group.community',
	maintenance: 'admin.home.group.maintenance'
} as const;

/** Each place's line on the home: what its page holds, in the words an admin searches for. */
const SUB_KEYS = {
	users: 'admin.home.sub.users',
	signups: 'admin.home.sub.signups',
	groups: 'admin.home.sub.groups',
	roles: 'admin.home.sub.roles',
	overview: 'admin.home.sub.overview',
	security: 'admin.home.sub.security',
	signin: 'admin.home.sub.signin',
	languages: 'admin.home.sub.languages',
	packs: 'admin.home.sub.packs',
	speech: 'admin.home.sub.speech',
	defaults: 'admin.home.sub.defaults',
	email: 'admin.home.sub.email',
	ai: 'admin.home.sub.ai',
	branding: 'admin.home.sub.branding',
	storage: 'admin.home.sub.storage',
	inactivity: 'admin.home.sub.inactivity',
	reports: 'admin.home.sub.reports',
	problems: 'admin.home.sub.problems',
	announcements: 'admin.home.sub.announcements',
	health: 'admin.home.sub.health',
	backup: 'admin.home.sub.backup',
	updates: 'admin.home.sub.updates',
	audit: 'admin.home.sub.audit',
	dashboard: 'admin.home.sub.dashboard'
} as const;

/** adminSectionSub: the line under a place's row (its page's contents), for the home and for Search settings. */
export function adminSectionSub(id: AdminTileId): string {
	return t(SUB_KEYS[id]);
}

const ICONS: Readonly<Record<AdminTileId, IconName>> = {
	users: 'community',
	overview: 'needs-help',
	roles: 'admin',
	groups: 'groups',
	signups: 'user-add',
	security: 'lock',
	signin: 'sign-in',
	packs: 'pack',
	languages: 'workspace',
	ai: 'ai',
	speech: 'sound',
	email: 'mail',
	backup: 'backup',
	updates: 'refresh',
	health: 'health',
	defaults: 'sliders',
	storage: 'database',
	reports: 'flag',
	problems: 'alert',
	announcements: 'announce',
	inactivity: 'user-off',
	branding: 'palette',
	audit: 'log',
	dashboard: 'stats'
};

/** The server's totals the home shows (DashboardAnswer, docs/contracts/dashboard/): counts only. */
export interface AdminTotals {
	people: number;
	waitingSignUps: number;
	openReports: number;
	/** Problem reports nobody has opened yet. */
	newProblems: number;
	/** Health checks with a warning or a problem. */
	healthToCheck: number;
	/** Null before the first storage report. */
	storageBytes: number | null;
}

export interface AdminTile {
	id: AdminTileId;
	label: string;
	sub: string;
	icon: IconName;
	href: string;
	badge?: string;
	badgeLabel?: string;
}

export interface AdminTileGroup {
	id: AdminGroup['id'];
	label: string;
	tiles: AdminTile[];
}

function badgeOf(id: AdminTileId, totals: AdminTotals): Pick<AdminTile, 'badge' | 'badgeLabel'> {
	const count = (
		n: number,
		key:
			| 'admin.home.badge.people'
			| 'admin.home.badge.waiting'
			| 'admin.home.badge.reports'
			| 'admin.home.badge.problems'
			| 'admin.home.badge.health'
	) => (n > 0 ? { badge: formatNumber(n), badgeLabel: t(key, { count: n }) } : {});
	switch (id) {
		case 'users':
			return count(totals.people, 'admin.home.badge.people');
		case 'signups':
			return count(totals.waitingSignUps, 'admin.home.badge.waiting');
		case 'reports':
			return count(totals.openReports, 'admin.home.badge.reports');
		case 'problems':
			return count(totals.newProblems, 'admin.home.badge.problems');
		case 'health':
			return count(totals.healthToCheck, 'admin.home.badge.health');
		case 'storage':
			return totals.storageBytes === null
				? {}
				: {
						badge: formatBytes(totals.storageBytes),
						badgeLabel: t('admin.home.badge.storage', { size: formatBytes(totals.storageBytes) })
					};
		default:
			return {};
	}
}

/** The grid with its labels, links and (once the totals are in) badges. */
export function adminTiles(totals: AdminTotals | null): AdminTileGroup[] {
	return ADMIN_GROUPS.map((g) => ({
		id: g.id,
		label: t(GROUP_KEYS[g.id]),
		tiles: g.tiles.map((id) => ({
			id,
			label: ADMIN_SECTION_LABELS[id],
			sub: adminSectionSub(id),
			icon: ICONS[id],
			href: adminSectionHref(id),
			...(totals ? badgeOf(id, totals) : {})
		}))
	}));
}

/** The document title parts of an admin page, most specific first ("Accounts · Server admin"). */
export function adminTitleParts(section: AdminSection): string[] {
	return section === 'home'
		? [ADMIN_SECTION_LABELS.home]
		: [ADMIN_SECTION_LABELS[section], ADMIN_SECTION_LABELS.home];
}
