// A problem report's form and diagnostics (docs/contracts/problem-reports/): what the person writes, and the app's
// facts they may attach. The diagnostics say what runs where, never who or what they were studying: the build id,
// web or Android, the browser and system in a few words (never the user agent string), the window size, the interface
// and study language, online and installed, and the last errors this tab saw (lib/errors/recent.ts, already in the
// scrubbed form of a client error report). Every field is in the form the server checks.

import type { ProblemDiagnostics, ProblemError, ProblemInput, ProblemKind } from '#lib/api/problems.ts';
import { MAX_RECENT_ERRORS } from '#lib/errors/recent.ts';

/** The limits of the texts, in characters (reports.json `limits`). */
export const MAX_SUMMARY = 120;
export const MAX_DETAILS = 4000;
export const MAX_NOTE = 1000;
export const MAX_ISSUE_URL = 300;

const VERSION = /^[A-Za-z0-9._+-]{1,64}$/;
const PLATFORM = /^[A-Za-z0-9 ._()/-]{0,64}$/;
const LANGUAGE = /^([a-z]{2,3}(-[A-Za-z0-9]{2,8}){0,2})?$/;

const BROWSERS: readonly [RegExp, string][] = [
	[/\bEdg(?:e|A|iOS)?\/(\d+)/, 'Edge'],
	[/\bSamsungBrowser\/(\d+)/, 'SamsungBrowser'],
	[/\bOPR\/(\d+)/, 'Opera'],
	[/\bFirefox\/(\d+)/, 'Firefox'],
	[/\bFxiOS\/(\d+)/, 'Firefox'],
	[/\bCriOS\/(\d+)/, 'Chrome'],
	[/\bChrome\/(\d+)/, 'Chrome'],
	[/\bVersion\/(\d+)[.\d]* (?:Mobile\/\S+ )?Safari\//, 'Safari']
];

const SYSTEMS: readonly [RegExp, string][] = [
	[/\bAndroid\b/, 'Android'],
	[/\b(?:iPhone|iPad|iPod)\b/, 'iOS'],
	[/\bCrOS\b/, 'ChromeOS'],
	[/\bWindows\b/, 'Windows'],
	[/\bMac OS X\b|\bMacintosh\b/, 'macOS'],
	[/\bLinux\b/, 'Linux']
];

/**
 * platformOf: the browser with its major version and the system, from a user agent ("Chrome 131 / Android");
 * "" when neither is known. Only these words leave the device, never the user agent string.
 */
export function platformOf(userAgent: string): string {
	let browser = '';
	for (const [re, name] of BROWSERS) {
		const m = re.exec(userAgent);
		if (m) {
			browser = `${name} ${m[1]}`;
			break;
		}
	}
	const system = SYSTEMS.find(([re]) => re.test(userAgent))?.[1] ?? '';
	const out = [browser, system].filter(Boolean).join(' / ');
	return PLATFORM.test(out) ? out : '';
}

/** screenOf: the window's size in whole CSS pixels ("390x844"); "" for a size that cannot be one. */
export function screenOf(width: number, height: number): string {
	const ok = (n: number) => Number.isFinite(n) && n > 0 && n < 100000;
	return ok(width) && ok(height) ? `${Math.round(width)}x${Math.round(height)}` : '';
}

export interface DiagnosticsEnv {
	version: string;
	client: 'web' | 'android';
	userAgent: string;
	width: number;
	height: number;
	language: string;
	studyLanguage: string | null;
	online: boolean;
	installed: boolean;
	errors: readonly ProblemError[];
}

/** buildDiagnostics: the app's facts in the server's forms; a value out of its form becomes its "unknown". */
export function buildDiagnostics(env: DiagnosticsEnv): ProblemDiagnostics {
	const language = LANGUAGE.test(env.language) && env.language !== '' ? env.language : 'en';
	const study = env.studyLanguage && LANGUAGE.test(env.studyLanguage) ? env.studyLanguage : '';
	return {
		version: typeof env.version === 'string' && VERSION.test(env.version) ? env.version : 'unknown',
		client: env.client,
		platform: platformOf(env.userAgent),
		screen: screenOf(env.width, env.height),
		language,
		studyLanguage: study,
		online: env.online,
		installed: env.installed,
		errors: env.errors.slice(-MAX_RECENT_ERRORS).map((e) => ({ ...e }))
	};
}

export interface ProblemDraft {
	kind: ProblemKind;
	summary: string;
	details: string;
	attach: boolean;
}

/** problemInput: the body of a draft; null while the summary is empty or a text is too long. */
/** dropControls: s without the control characters the server refuses (line breaks become \n; tabs stay). */
function dropControls(s: string): string {
	return s.replace(/\r\n?/g, '\n').replace(/[\u0000-\u0008\u000b-\u001f\u007f-\u009f\u2028\u2029]/g, '');
}

export function problemInput(draft: ProblemDraft, diagnostics: () => ProblemDiagnostics): ProblemInput | null {
	const summary = dropControls(draft.summary).replace(/\s+/g, ' ').trim();
	const details = dropControls(draft.details).trim();
	if (summary === '' || Array.from(summary).length > MAX_SUMMARY || Array.from(details).length > MAX_DETAILS) {
		return null;
	}
	return { kind: draft.kind, summary, details, diagnostics: draft.attach ? diagnostics() : null };
}

/** isIssueUrl: whether an issue's address is one the server takes (https, a host, no user part, no characters that break Markdown or HTML); "" clears it. */
export function isIssueUrl(raw: string): boolean {
	const s = raw.trim();
	if (s === '') return true;
	if (s.length > MAX_ISSUE_URL || /[\s\u0000-\u001f\u007f<>"'`[\](){}|^\\]/.test(s)) return false;
	try {
		const u = new URL(s);
		return u.protocol === 'https:' && u.hostname !== '' && u.username === '' && u.password === '';
	} catch {
		return false;
	}
}
