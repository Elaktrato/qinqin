// Client error reports (#490, docs/contracts/client-errors/): an error SvelteKit caught in the browser (a load or a
// component that threw while a page rendered) leaves one line in the server log, so "Something went wrong" on a
// phone is no longer invisible. A report says what broke and where, never who or what they were studying: the route
// id (`/grammar/[...rest]`, never the address with its ids and query), the error's name, its message scrubbed
// (scrubMessage) and the app's version and client. Only while signed in (the route needs a session), at most
// MAX_PER_PAGE a page load and the same error once; a report that fails is dropped.

import { api, getToken } from '#lib/api/client.ts';

/** The most characters of a message a report carries (docs/contracts/client-errors/scrub.json maxMessage). */
export const MAX_MESSAGE = 300;

/** The most reports one page load sends (the server allows 20 an hour an account). */
export const MAX_PER_PAGE = 5;

export interface ClientErrorReport {
	route: string;
	name: string;
	message: string;
	version: string;
	client: 'web' | 'android';
}

/** A route id the server takes; anything else (no route matched, an odd id) is this. */
export const UNKNOWN_ROUTE = '/[unknown]';

const ROUTE_ID = /^\/[A-Za-z0-9_\-/[\]().=]{0,199}$/;
const ERROR_NAME = /^[A-Za-z][A-Za-z0-9_]{0,63}$/;
const VERSION = /^[A-Za-z0-9._+-]{1,64}$/;

const URL_RE = /\b[a-z][a-z0-9+.-]*:\/\/\S*/gi;
const EMAIL_RE = /[^\s@<>()"']+@[^\s@<>()"']+\.[^\s@<>()"']+/g;
const DIGITS_RE = /[0-9]+/g;

/**
 * scrubMessage: what a message may say. Addresses become <url>, email addresses <email>, every run of digits #, every
 * run of characters outside printable ASCII one … (the learner's text: a sentence, a name), white space one space;
 * trimmed, at most MAX_MESSAGE characters. The same rule as the server's (Go clienterror.Scrub), on the same cases
 * (scrub.json).
 */
export function scrubMessage(raw: string): string {
	// Bounded before the expressions run: a message can be any length.
	let s = raw
		.slice(0, 4 * MAX_MESSAGE)
		.replace(URL_RE, '<url>')
		.replace(EMAIL_RE, '<email>')
		.replace(DIGITS_RE, '#');
	let out = '';
	let other = false;
	for (const ch of s) {
		const code = ch.codePointAt(0) ?? 0;
		if (ch === '\t' || ch === '\n' || ch === '\r') {
			out += ' ';
			other = false;
		} else if (code >= 0x20 && code < 0x7f) {
			out += ch;
			other = false;
		} else {
			if (!other) out += '…';
			other = true;
		}
	}
	s = out.replace(/\s+/g, ' ').trim();
	return Array.from(s).slice(0, MAX_MESSAGE).join('').trim();
}

/** isClientErrorReport: whether every field of a report is in its form (the server's Valid). */
export function isClientErrorReport(r: Record<string, unknown>): boolean {
	return (
		typeof r.route === 'string' &&
		ROUTE_ID.test(r.route) &&
		typeof r.name === 'string' &&
		ERROR_NAME.test(r.name) &&
		typeof r.message === 'string' &&
		Array.from(r.message).length <= MAX_MESSAGE &&
		typeof r.version === 'string' &&
		VERSION.test(r.version) &&
		(r.client === 'web' || r.client === 'android')
	);
}

function errorParts(error: unknown): { name: string; message: string } {
	if (error instanceof Error) return { name: error.name, message: error.message };
	if (typeof error === 'object' && error !== null) {
		const { name, message } = error as { name?: unknown; message?: unknown };
		return { name: typeof name === 'string' ? name : 'Error', message: typeof message === 'string' ? message : '' };
	}
	// A thrown string or number: what it says may be anything, so only that it was not an Error.
	return { name: 'NonError', message: '' };
}

/** buildReport: the report of an error on a route (its id, null when none matched); every field in its form. */
export function buildReport(
	error: unknown,
	routeId: string | null | undefined,
	version: string,
	client: 'web' | 'android'
): ClientErrorReport {
	const { name, message } = errorParts(error);
	return {
		route: typeof routeId === 'string' && ROUTE_ID.test(routeId) ? routeId : UNKNOWN_ROUTE,
		name: ERROR_NAME.test(name) ? name : 'Error',
		message: scrubMessage(message),
		version: typeof version === 'string' && VERSION.test(version) ? version : 'unknown',
		client
	};
}

export interface ReporterDeps {
	/** Whether this tab is signed in (a session to send the report with). */
	signedIn: () => boolean;
	send: (report: ClientErrorReport) => Promise<unknown>;
	version: string;
	client: () => 'web' | 'android';
	/** Keeps every error caught, sent or not, for a problem report (lib/errors/recent.ts). */
	remember?: (report: ClientErrorReport) => void;
}

/**
 * createReporter: report(error, routeId) remembers the error and sends one report, or nothing (signed out, a repeat,
 * over the page's cap).
 */
export function createReporter(deps: ReporterDeps): (error: unknown, routeId: string | null | undefined) => boolean {
	const seen = new Set<string>();
	return (error, routeId) => {
		try {
			const report = buildReport(error, routeId, deps.version, deps.client());
			deps.remember?.(report);
			if (!deps.signedIn() || seen.size >= MAX_PER_PAGE) return false;
			const key = `${report.route} ${report.name} ${report.message}`;
			if (seen.has(key)) return false;
			seen.add(key);
			void deps.send(report).catch(() => undefined);
			return true;
		} catch {
			// Reporting never adds an error of its own.
			return false;
		}
	};
}

/** The app's reporter: the session of this tab, POST /api/client-errors. */
export function appReporter(
	version: string,
	client: () => 'web' | 'android',
	remember?: (report: ClientErrorReport) => void
): (error: unknown, routeId: string | null | undefined) => boolean {
	return createReporter({
		signedIn: () => getToken() !== null,
		send: (report) =>
			api<void, 'POST /api/client-errors'>('/api/client-errors', {
				method: 'POST',
				body: report,
				keepalive: true
			}),
		version,
		client,
		remember
	});
}
