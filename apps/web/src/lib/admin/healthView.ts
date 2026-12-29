// Pure logic of Settings -> Admin -> Health (#309, docs/contracts/health/): the findings of the quick checks, worded
// from their stable code and params (the server's English line is the fallback), grouped by area.
import { labelRecord, t, type MessageArgs, type MessageKey } from '#lib/i18n/index.ts';
import { formatNumber, formatBytes, formatRelativeFrom } from '#lib/i18n/format.ts';
import type { HealthFinding, HealthLevel, HealthReport, HealthRepair } from '#lib/api/adminHealth.ts';
import { ADMIN_SECTIONS, ADMIN_SECTION_LABELS, adminSectionHref, type AdminSection } from './sections';

export type HealthArea = 'database' | 'packs' | 'packages' | 'search' | 'settings' | 'storage' | 'seed';

export const AREA_LABELS: Readonly<Record<HealthArea, string>> = labelRecord({
	database: 'admin.health.area.database',
	packs: 'admin.health.area.packs',
	packages: 'admin.health.area.packages',
	search: 'admin.health.area.search',
	settings: 'admin.health.area.settings',
	storage: 'admin.health.area.storage',
	seed: 'admin.health.area.seed'
});

export const LEVEL_LABELS: Readonly<Record<HealthLevel, string>> = labelRecord({
	ok: 'admin.health.level.ok',
	warning: 'admin.health.level.warning',
	problem: 'admin.health.level.problem'
});

export const REPAIR_LABELS: Readonly<Record<HealthRepair, string>> = labelRecord({
	checkpoint: 'admin.health.repair.checkpoint',
	rebuildPackages: 'admin.health.repair.rebuildPackages',
	reindexSearch: 'admin.health.repair.reindexSearch'
});

/**
 * The line of each `<check>.<code>` the web can meet. The command line's own codes (`settings.proxy.cliOnly`, the
 * pins of the full checks) are not here: their English line is shown.
 */
export const FINDING_KEYS: Readonly<Record<string, MessageKey>> = {
	'database.integrity.ok': 'admin.health.f.database.integrity.ok',
	'database.integrity.failed': 'admin.health.f.database.integrity.failed',
	'database.foreignKeys.ok': 'admin.health.f.database.foreignKeys.ok',
	'database.foreignKeys.violations': 'admin.health.f.database.foreignKeys.violations',
	'database.migrations.ok': 'admin.health.f.database.migrations.ok',
	'database.migrations.pending': 'admin.health.f.database.migrations.pending',
	'database.migrations.newer': 'admin.health.f.database.migrations.newer',
	'database.wal.ok': 'admin.health.f.database.wal.ok',
	'database.wal.large': 'admin.health.f.database.wal.large',
	'packs.manifest.ok': 'admin.health.f.packs.manifest.ok',
	'packs.manifest.invalid': 'admin.health.f.packs.manifest.invalid',
	'packs.manifest.staleTerms': 'admin.health.f.packs.manifest.staleTerms',
	'packs.licence.ok': 'admin.health.f.packs.licence.ok',
	'packs.licence.missing': 'admin.health.f.packs.licence.missing',
	'packs.files.ok': 'admin.health.f.packs.files.ok',
	'packs.files.damaged': 'admin.health.f.packs.files.damaged',
	'packs.orphans.ok': 'admin.health.f.packs.orphans.ok',
	'packs.orphans.orphans': 'admin.health.f.packs.orphans.orphans',
	'packages.state.ok': 'admin.health.f.packages.state.ok',
	'packages.state.stale': 'admin.health.f.packages.state.stale',
	'packages.state.failed': 'admin.health.f.packages.state.failed',
	'packages.files.ok': 'admin.health.f.packages.files.ok',
	'packages.files.damaged': 'admin.health.f.packages.files.damaged',
	'search.index.ok': 'admin.health.f.search.index.ok',
	'search.index.missing': 'admin.health.f.search.index.missing',
	'search.index.damaged': 'admin.health.f.search.index.damaged',
	'settings.secret.ok': 'admin.health.f.settings.secret.ok',
	'settings.secret.missing': 'admin.health.f.settings.secret.missing',
	'settings.secret.invalid': 'admin.health.f.settings.secret.invalid',
	'settings.secret.unsealable': 'admin.health.f.settings.secret.unsealable',
	'settings.secret.rotationPending': 'admin.health.f.settings.secret.rotationPending',
	'settings.mail.ok': 'admin.health.f.settings.mail.ok',
	'settings.mail.notConfigured': 'admin.health.f.settings.mail.notConfigured',
	'settings.mail.invalid': 'admin.health.f.settings.mail.invalid',
	'settings.push.ok': 'admin.health.f.settings.push.ok',
	'settings.push.notCreated': 'admin.health.f.settings.push.notCreated',
	'settings.push.unavailable': 'admin.health.f.settings.push.unavailable',
	'settings.push.unsealable': 'admin.health.f.settings.push.unsealable',
	'settings.publicUrl.ok': 'admin.health.f.settings.publicUrl.ok',
	'settings.publicUrl.missing': 'admin.health.f.settings.publicUrl.missing',
	'settings.publicUrl.mismatch': 'admin.health.f.settings.publicUrl.mismatch',
	'settings.proxy.ok': 'admin.health.f.settings.proxy.ok',
	'settings.proxy.untrusted': 'admin.health.f.settings.proxy.untrusted',
	'settings.postQuantum.ok': 'admin.health.f.settings.postQuantum.ok',
	'settings.postQuantum.noPublicUrl': 'admin.health.f.settings.postQuantum.noPublicUrl',
	'settings.postQuantum.plainHttp': 'admin.health.f.settings.postQuantum.plainHttp',
	'settings.postQuantum.privateAddress': 'admin.health.f.settings.postQuantum.privateAddress',
	'settings.postQuantum.classical': 'admin.health.f.settings.postQuantum.classical',
	'settings.postQuantum.oldTls': 'admin.health.f.settings.postQuantum.oldTls',
	'settings.postQuantum.unreachable': 'admin.health.f.settings.postQuantum.unreachable',
	'storage.disk.ok': 'admin.health.f.storage.disk.ok',
	'storage.disk.low': 'admin.health.f.storage.disk.low',
	'storage.disk.critical': 'admin.health.f.storage.disk.critical',
	'storage.orphans.ok': 'admin.health.f.storage.orphans.ok',
	'storage.orphans.orphans': 'admin.health.f.storage.orphans.orphans',
	'storage.orphans.strays': 'admin.health.f.storage.orphans.strays',
	'storage.backup.ok': 'admin.health.f.storage.backup.ok',
	'storage.backup.none': 'admin.health.f.storage.backup.none',
	'storage.backup.old': 'admin.health.f.storage.backup.old',
	'seed.missing.ok': 'admin.health.f.seed.missing.ok',
	'seed.missing.noRoots': 'admin.health.f.seed.missing.noRoots',
	'seed.missing.missing': 'admin.health.f.seed.missing.missing',
	'seed.missing.outdated': 'admin.health.f.seed.missing.outdated',
	'seed.missing.unfinished': 'admin.health.f.seed.missing.unfinished',
	'seed.missing.waiting': 'admin.health.f.seed.missing.waiting',
	'seed.pins.skipped': 'admin.health.f.seed.pins.skipped'
};

/** Why the server could not reach its own public address (settings.postQuantum unreachable, #449). */
const PQ_REASONS: Readonly<Record<string, MessageKey>> = {
	blocked: 'admin.health.pqReason.blocked',
	dns: 'admin.health.pqReason.dns',
	refused: 'admin.health.pqReason.refused',
	timeout: 'admin.health.pqReason.timeout',
	certificate: 'admin.health.pqReason.certificate',
	handshake: 'admin.health.pqReason.handshake'
};

/** The project wiki, where a fix's `docs` page lives. */
export const WIKI_BASE = 'https://github.com/Elaktrato/qinqin/wiki/';

/** A wiki page name with an optional anchor, nothing else (never another site or path). */
const DOCS_PAGE = /^[A-Za-z0-9-]+(#[a-z0-9-]+)?$/;

/** The arguments of a finding's line: sizes formatted, counts as numbers (a plural's `#` is formatted by `t`). */
function args(f: HealthFinding): MessageArgs {
	const out: Record<string, string | number> = {};
	for (const [k, v] of Object.entries(f.params)) {
		if (typeof v === 'boolean') continue;
		out[k] = typeof v === 'number' && /bytes$/i.test(k) ? formatBytes(v) : v;
	}
	if (f.check === 'packs.files' && f.code === 'damaged')
		out.count = Number(f.params.missing ?? 0) + Number(f.params.damaged ?? 0);
	if (f.check === 'settings.postQuantum' && f.code === 'unreachable') {
		const key = PQ_REASONS[String(f.params.reason ?? '')];
		if (!key) throw new Error('unknown reason'); // a newer server's reason: its own line
		out.reason = t(key);
	}
	if ('freeBytes' in out) out.free = out.freeBytes;
	if ('totalBytes' in out) out.total = out.totalBytes;
	return out;
}

/** The line of a finding in the interface language; the server's English line for a code without one. */
export function findingText(f: HealthFinding): string {
	if (f.code === 'more' && typeof f.params.count === 'number')
		return t('admin.health.more', { count: f.params.count });
	if (f.code === 'error') return t('admin.health.error', { error: String(f.params.error ?? '') });
	const key = FINDING_KEYS[`${f.check}.${f.code}`];
	if (!key) return f.message;
	try {
		return t(key, args(f));
	} catch {
		return f.message; // a param missing (an older or newer server): its own line
	}
}

/**
 * The fix to show: a command to run on the server, an Admin section to open, a repair, or a wiki page that explains
 * it; none for a passed check.
 */
export function fixOf(f: HealthFinding): {
	command?: string;
	href?: string;
	section?: string;
	repair?: HealthRepair;
	docs?: string;
} {
	if (!f.fix || f.level === 'ok') return {};
	if (f.fix.repair) return { repair: f.fix.repair };
	if (f.fix.command) return { command: f.fix.command };
	if (f.fix.docs && DOCS_PAGE.test(f.fix.docs)) return { docs: WIKI_BASE + f.fix.docs };
	const section = f.fix.settings as AdminSection;
	if ((ADMIN_SECTIONS as readonly string[]).includes(section)) {
		return { href: adminSectionHref(section), section: ADMIN_SECTION_LABELS[section] };
	}
	return {};
}

export interface AreaView {
	id: HealthArea;
	label: string;
	level: HealthLevel;
	attention: HealthFinding[];
	passed: HealthFinding[];
}

const RANK: Record<HealthLevel, number> = { ok: 0, warning: 1, problem: 2 };

/** The findings per area in report order: those that need attention, and the passed checks. */
export function areas(report: HealthReport): AreaView[] {
	const out: AreaView[] = [];
	for (const f of report.findings) {
		const id = f.check.split('.')[0] as HealthArea;
		let a = out.find((x) => x.id === id);
		if (!a) {
			a = { id, label: AREA_LABELS[id] ?? id, level: 'ok', attention: [], passed: [] };
			out.push(a);
		}
		(f.level === 'ok' ? a.passed : a.attention).push(f);
		if (RANK[f.level] > RANK[a.level]) a.level = f.level;
	}
	return out;
}

/** "18 checks passed, 2 warnings, 1 problem". */
export function summaryLine(report: HealthReport): string {
	return t('admin.health.summary', {
		passed: t('admin.health.passed', { count: report.summary.ok }),
		warnings: t('admin.health.warnings', { count: report.summary.warning }),
		problems: t('admin.health.problems', { count: report.summary.problem })
	});
}

/** How long the checks took, in seconds. */
export function tookLine(report: HealthReport): string {
	return t('admin.health.took', { seconds: formatNumber(report.durationMs / 1000, { maximumFractionDigits: 1 }) });
}

/** A kept run older than this is named on the page; a younger one is this load's own run. */
const KEPT_AFTER_MS = 60_000;

/**
 * keptLine: how long ago the slow checks of a full answer ran ("3 hours ago") when the server showed those of an
 * earlier run (`slowCheckedAt` a minute or more before the report's start); "" for this run's own or without a time.
 */
export function keptLine(slowCheckedAt: string, startedAt: string): string {
	const kept = Date.parse(slowCheckedAt);
	const started = Date.parse(startedAt);
	if (!Number.isFinite(kept) || !Number.isFinite(started) || started - kept < KEPT_AFTER_MS) return '';
	return formatRelativeFrom(kept, started);
}
