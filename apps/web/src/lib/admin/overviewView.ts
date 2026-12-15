// The user overview's view logic (#315, docs/contracts/user-overview/): labels, sort options, the CSV export and the
// 30-day chart. Numbers only; components stay thin.
import type {
	AdminSort,
	GroupSort,
	OverviewActivity,
	OverviewDetail,
	OverviewSecurity,
	OverviewUser
} from '#lib/api/overview.ts';
import { t } from '#lib/i18n/index.ts';
import { formatDay, formatNumber, formatList } from '#lib/i18n/format.ts';

/** The "inactive for N days" choices of the filter. */
export const INACTIVE_CHOICES = [7, 14, 30, 90] as const;

/** The page size the views request; the export walks pages of the server's largest size. */
export const PAGE_SIZE = 50;
export const EXPORT_PAGE_SIZE = 200;

export const ADMIN_SORTS: readonly AdminSort[] = [
	'username',
	'daysSinceActive',
	'reviews7',
	'reviews30',
	'createdAt',
	'storage',
	'lastSignInAt',
	'lastSeenAt'
];
export const GROUP_SORTS: readonly GroupSort[] = ['username', 'daysSinceActive', 'reviews7', 'reviews30', 'joinedAt'];

const SORT_LABELS: Readonly<Record<AdminSort | GroupSort, () => string>> = {
	username: () => t('admin.overview.sort.username'),
	daysSinceActive: () => t('admin.overview.sort.daysSinceActive'),
	reviews7: () => t('admin.overview.sort.reviews7'),
	reviews30: () => t('admin.overview.sort.reviews30'),
	createdAt: () => t('admin.overview.sort.createdAt'),
	storage: () => t('admin.overview.sort.storage'),
	lastSignInAt: () => t('admin.overview.sort.lastSignInAt'),
	lastSeenAt: () => t('admin.overview.sort.lastSeenAt'),
	joinedAt: () => t('admin.overview.sort.joinedAt')
};

/** sortOptions are the options of the sort select. */
export function sortOptions(sorts: readonly (AdminSort | GroupSort)[]): { value: string; label: string }[] {
	return sorts.map((s) => ({ value: s, label: SORT_LABELS[s]() }));
}

/** inactiveOptions are the options of the activity filter ('' is everyone). */
export function inactiveOptions(): { value: string; label: string }[] {
	return [
		{ value: '', label: t('admin.overview.filter.everyone') },
		...INACTIVE_CHOICES.map((n) => ({
			value: String(n),
			label: t('admin.overview.filter.inactiveFor', { count: n })
		}))
	];
}

/** sinceLabel says when someone was last active, in whole days. */
export function sinceLabel(a: OverviewActivity): string {
	if (a.daysSinceActive === null) return t('admin.overview.since.never');
	if (a.daysSinceActive === 0) return t('admin.overview.since.today');
	return t('admin.overview.since.days', { count: a.daysSinceActive });
}

/** reviewsLine is the reviews of the last 7 and 30 days. */
export function reviewsLine(a: OverviewActivity): string {
	return t('admin.overview.reviews', { week: formatNumber(a.reviews7), month: formatNumber(a.reviews30) });
}

/** twoStepLabel names the second factors someone has, or says there is none. */
export function twoStepLabel(s: OverviewSecurity): string {
	if (!s.twoStep) return t('admin.overview.twoStep.none');
	const parts: string[] = [];
	if (s.totp) parts.push(t('admin.overview.twoStep.totp'));
	if (s.emailCode) parts.push(t('admin.overview.twoStep.email'));
	if (s.passkeys > 0) parts.push(t('admin.users.status.passkeys', { count: s.passkeys }));
	return t('admin.overview.twoStep.some', { methods: formatList(parts) });
}

/** The CSV columns: the contract's field names, the same in every interface language. */
export const CSV_COLUMNS = [
	'id',
	'username',
	'email',
	'groups',
	'admin',
	'disabled',
	'mustChangePassword',
	'createdAt',
	'daysSinceActive',
	'reviews7',
	'reviews30',
	'storageBytes',
	'twoStep',
	'totp',
	'emailCode',
	'passkeys',
	'sessions',
	'lastSignInAt',
	'lastSeenAt',
	'tokens',
	'tokenNextExpiry'
] as const;

/**
 * csvCell quotes a value when it needs it (RFC 4180) and defuses text a spreadsheet would run as a formula (a
 * leading =, +, -, @, tab or carriage return gets a leading apostrophe). Numbers and booleans are written plainly.
 */
export function csvCell(value: string | number | boolean | null): string {
	if (value === null) return '';
	if (typeof value !== 'string') return String(value);
	let s = value;
	if (/^[=+\-@\t\r]/.test(s)) s = `'${s}`;
	return /[",\r\n]/.test(s) ? `"${s.replaceAll('"', '""')}"` : s;
}

function csvRow(u: OverviewUser): (string | number | boolean | null)[] {
	const s = u.security;
	return [
		u.id,
		u.username,
		u.email,
		u.groups.map((g) => g.name).join('; '),
		u.admin,
		u.disabled,
		u.mustChangePassword,
		u.createdAt,
		u.activity.daysSinceActive,
		u.activity.reviews7,
		u.activity.reviews30,
		u.storageBytes,
		s.twoStep,
		s.totp,
		s.emailCode,
		s.passkeys,
		s.sessions,
		s.lastSignInAt,
		s.lastSeenAt,
		s.tokens,
		s.tokenNextExpiry
	];
}

/** overviewCsv is the export: a header of field names, one line per user, CRLF line ends. */
export function overviewCsv(users: readonly OverviewUser[]): string {
	const lines = [CSV_COLUMNS.join(','), ...users.map((u) => csvRow(u).map(csvCell).join(','))];
	return lines.join('\r\n') + '\r\n';
}

/** csvFileName is the export's file name on the person's local day (as the recovery codes' file). */
export function csvFileName(now: Date): string {
	const p = (n: number) => String(n).padStart(2, '0');
	return `qinqin-users-${now.getFullYear()}-${p(now.getMonth() + 1)}-${p(now.getDate())}.csv`;
}

/** allPages fetches every page of a paged answer (the export). */
export async function allPages<T>(
	page: (offset: number, limit: number) => Promise<{ total: number; rows: T[] }>
): Promise<T[]> {
	const out: T[] = [];
	for (;;) {
		const p = await page(out.length, EXPORT_PAGE_SIZE);
		out.push(...p.rows);
		if (p.rows.length === 0 || out.length >= p.total) return out;
	}
}

export interface ChartBar {
	day: string;
	reviews: number;
	active: boolean;
	/** 0–1 of the tallest day. */
	height: number;
	/** The day and its reviews, for assistive tech and the tooltip. */
	label: string;
}

/** chartBars turns the detail's days into bars scaled to the busiest day. */
export function chartBars(days: OverviewDetail['days']): ChartBar[] {
	const most = Math.max(1, ...days.map((d) => d.reviews));
	return days.map((d) => ({
		day: d.day,
		reviews: d.reviews,
		active: d.active,
		height: d.reviews / most,
		label: t('admin.overview.detail.dayLine', { day: formatDay(d.day), count: d.reviews })
	}));
}
