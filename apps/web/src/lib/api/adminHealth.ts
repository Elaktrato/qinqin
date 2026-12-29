// The health checks (#309, docs/contracts/health/README.md; server: internal/doctor, handlers_admin_health.go): the
// quick checks of `qinqin doctor`, run on request, and its safe repairs.
import { api } from './client';

export type HealthLevel = 'ok' | 'warning' | 'problem';
export type HealthRepair = 'checkpoint' | 'rebuildPackages' | 'reindexSearch';

export interface HealthFix {
	command: string;
	settings: string;
	repair: HealthRepair | '';
	/** A page of the project wiki with its anchor (#449); absent from an older server. */
	docs?: string;
}

export interface HealthFinding {
	check: string;
	code: string;
	level: HealthLevel;
	params: Record<string, string | number | boolean>;
	message: string;
	fix: HealthFix | null;
}

export interface HealthReport {
	mode: 'full' | 'quick';
	startedAt: string;
	durationMs: number;
	summary: Record<HealthLevel, number>;
	findings: HealthFinding[];
}

/** GET /api/admin/health. */
export interface HealthAnswer {
	report: HealthReport;
	repairing: HealthRepair[];
	/** The slow checks a fast run left out (`?fast=1`); empty after a full run. */
	pending: string[];
	/**
	 * When the slow checks of a full answer ran (RFC 3339): the server shows those of a run of the last day again
	 * unless `fresh` asks for a new run (contract 329); "" in a fast answer and from an older server.
	 */
	slowCheckedAt: string;
}

export interface RepairAnswer {
	repair: HealthRepair;
	count: number;
	running: boolean;
}

/**
 * GET /api/admin/health: the server's health checks; `fast` leaves out the slow ones (seconds on a large server),
 * `fresh` runs them even when the server kept those of a recent run.
 */
export async function getHealth(
	fast = false,
	signal?: AbortSignal,
	opts: { fresh?: boolean } = {}
): Promise<HealthAnswer> {
	const query = fast ? '?fast=1' : opts.fresh ? '?fresh=1' : '';
	const a = await api<HealthAnswer, 'GET /api/admin/health'>(`/api/admin/health${query}`, { signal });
	// A server before contract 300 sends no pending: it ran every check; before 329 no slowCheckedAt.
	return { ...a, pending: a.pending ?? [], slowCheckedAt: a.slowCheckedAt ?? '' };
}

/** POST /api/admin/health/repair: runs one of the offered repairs. */
export function runRepair(repair: HealthRepair): Promise<RepairAnswer> {
	return api<RepairAnswer, 'POST /api/admin/health/repair'>('/api/admin/health/repair', {
		method: 'POST',
		body: { repair }
	});
}
