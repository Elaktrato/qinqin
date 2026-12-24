// The server dashboard (#338, docs/contracts/dashboard/README.md; server: handlers_admin_dashboard.go). Server-wide
// totals only: no answer holds a user, a name or content.
import { api } from './client';
import type { StorageCategory } from './adminStorage';
import { getHealth } from './adminHealth';

export type DashboardDays = 30 | 90;

export interface DashboardDay {
	/** A UTC day, YYYY-MM-DD. */
	day: string;
	activeUsers: number;
	reviews: number;
	signUps: number;
	journalEntries: number;
}

export interface DashboardHealth {
	ok: number;
	warning: number;
	problem: number;
}

export interface DashboardAnswer {
	computedAt: string;
	days: DashboardDays;
	users: { total: number; admins: number; disabled: number; active7: number; active30: number };
	usage: DashboardDay[];
	/** Null before the first storage report. */
	storage: {
		computedAt: string;
		totalBytes: number;
		databaseBytes: number;
		walBytes: number;
		categories: { id: StorageCategory; bytes: number }[];
	} | null;
	/** The counts of a health run of the last five minutes when healthRecent; else zeros, and dashboardHealth runs one. */
	health: DashboardHealth;
	healthRecent: boolean;
	jobs: {
		maintenance: boolean;
		inactivityPolicy: boolean;
		/** Null: mail is not set up. */
		mailQueue: number | null;
		offsite: { status: 'running' | 'ok' | 'failed'; startedAt: string; finishedAt: string | null } | null;
		update: { state: string; requestedAt: string; finishedAt: string | null } | null;
	};
	sinceStart: {
		startedAt: string;
		mailSent: number;
		mailFailed: number;
		mailDropped: number;
		backupsOk: number;
		backupsFailed: number;
		syncErrors: number;
		aiErrors: number;
		updateCheckErrors: number;
		loginFailures: number;
	};
	queues: { openReports: number; waitingSignUps: number; newProblemReports: number };
	adminActions: { action: string; count: number }[];
}

/** GET /api/admin/dashboard?days=. */
export function getDashboard(days: DashboardDays): Promise<DashboardAnswer> {
	return api<DashboardAnswer, 'GET /api/admin/dashboard'>(`/api/admin/dashboard?days=${days}`);
}

/** The dashboard's health counts: its own, else those of a run of the Health checks now (which the next dashboard
 * then reuses for five minutes). */
export async function dashboardHealth(answer: DashboardAnswer, signal?: AbortSignal): Promise<DashboardHealth> {
	return answer.healthRecent ? answer.health : (await getHealth(false, signal)).report.summary;
}

/** A group's dashboard (#382, docs/contracts/dashboard/group.json): totals over its active members, for its admins. */
export interface GroupDashboardAnswer {
	computedAt: string;
	days: DashboardDays;
	members: { total: number; groupAdmins: number; pending: number; active7: number; active30: number };
	/** `hidden`: fewer than four studied that day (or it is not kept yet): 0 and 0, drawn as "too few". */
	usage: { day: string; activeUsers: number; reviews: number; hidden: boolean }[];
	queues: { openReports: number; pendingCorrections: number };
	dictionaryBytes: number;
}

/** GET /api/groups/{id}/dashboard?days=. */
export function getGroupDashboard(groupId: number, days: DashboardDays): Promise<GroupDashboardAnswer> {
	return api<GroupDashboardAnswer, 'GET /api/groups/{id}/dashboard'>(`/api/groups/${groupId}/dashboard?days=${days}`);
}
