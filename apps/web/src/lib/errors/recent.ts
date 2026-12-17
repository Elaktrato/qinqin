// The last errors this tab saw (docs/contracts/problem-reports/): every error the client hook catches
// (hooks.client.ts), in the shape of a client error report (report.ts: a route id, the error's name, its scrubbed
// message) with its time. A problem report may attach them when the person agrees (lib/problems/report.ts). They live
// in this tab's sessionStorage, so they survive the Reload of the error page and go with the tab; nothing is sent
// from here.

import { isClientErrorReport, type ClientErrorReport } from './report';

/** The sessionStorage key of the list. */
export const RECENT_ERRORS_KEY = 'qinqin.recentErrors';

/** The most errors kept (and a problem report carries). */
export const MAX_RECENT_ERRORS = 10;

export interface RecentError {
	/** When it happened, RFC 3339 in UTC. */
	at: string;
	route: string;
	name: string;
	message: string;
}

function tabStorage(): Storage | null {
	try {
		return typeof sessionStorage === 'undefined' ? null : sessionStorage;
	} catch {
		return null; // storage switched off
	}
}

function isRecentError(value: unknown): value is RecentError {
	if (typeof value !== 'object' || value === null) return false;
	const { at, route, name, message } = value as Record<string, unknown>;
	return (
		typeof at === 'string' &&
		!Number.isNaN(Date.parse(at)) &&
		isClientErrorReport({ route, name, message, version: 'x', client: 'web' })
	);
}

/** recentErrors: the kept errors, oldest first; an entry out of its form is left out. */
export function recentErrors(storage: Storage | null = tabStorage()): RecentError[] {
	try {
		const raw = storage?.getItem(RECENT_ERRORS_KEY);
		const list: unknown = raw ? JSON.parse(raw) : [];
		return Array.isArray(list) ? list.filter(isRecentError).slice(-MAX_RECENT_ERRORS) : [];
	} catch {
		return [];
	}
}

/** rememberError: keeps a report's error with its time, the newest MAX_RECENT_ERRORS. Never throws. */
export function rememberError(report: ClientErrorReport, at: Date, storage: Storage | null = tabStorage()): void {
	try {
		if (!storage) return;
		const entry: RecentError = {
			at: at.toISOString().replace(/\.\d{3}Z$/, 'Z'),
			route: report.route,
			name: report.name,
			message: report.message
		};
		const list = [...recentErrors(storage), entry].slice(-MAX_RECENT_ERRORS);
		storage.setItem(RECENT_ERRORS_KEY, JSON.stringify(list));
	} catch {
		// Remembering never adds an error of its own (a full storage, a broken list).
	}
}
