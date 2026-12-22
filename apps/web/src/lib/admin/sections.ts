// The server admin area (#367; v0.11.0 design §10 "Server admin", AdminHome board): its sections, their addresses
// (`/settings?tab=admin&section=…`, so every section can be linked to) and the home's icon grid in three groups.
// The home shows server totals only: the badges are counts, never a person.

import { t } from '#lib/i18n/index.ts';
import { formatNumber } from '#lib/i18n/format.ts';
import type { IconName } from '#lib/ui/index.ts';
import { formatSize } from './storageView';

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

/** The places of the grid: every section but the home, the totals, the log and one account. */
export type AdminTileId = Exclude<AdminSection, 'home' | 'dashboard' | 'audit' | 'user' | 'user-new'>;

export interface AdminGroup {
	id: 'people' | 'server' | 'content';
	tiles: AdminTileId[];
}

/** The home's grid (AdminHome board): People, Server, Content. */
export const ADMIN_GROUPS: readonly AdminGroup[] = [
	{ id: 'people', tiles: ['users', 'overview', 'roles', 'groups', 'signups'] },
	{
		id: 'server',
		tiles: ['security', 'signin', 'packs', 'languages', 'ai', 'speech', 'email', 'backup', 'updates', 'health']
	},
	{ id: 'content', tiles: ['defaults', 'storage', 'reports', 'problems', 'announcements', 'inactivity', 'branding'] }
];

const GROUP_KEYS = {
	people: 'admin.home.group.people',
	server: 'admin.home.group.server',
	content: 'admin.home.group.content'
} as const;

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
	branding: 'palette'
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
						badge: formatSize(totals.storageBytes),
						badgeLabel: t('admin.home.badge.storage', { size: formatSize(totals.storageBytes) })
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
