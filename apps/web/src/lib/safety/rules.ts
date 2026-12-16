// The fixed lists of safety (#329, docs/contracts/safety/rules.json; rules.test.ts keeps them equal) and the pure
// decisions the views make from them.
import { t } from '#lib/i18n/index.ts';
import type { Report, ReportScope } from '#lib/api/safety.ts';

export const REASONS = [
	'spam',
	'harassment',
	'hate',
	'sexual',
	'violence',
	'selfHarm',
	'personalInfo',
	'impersonation',
	'other'
] as const;
export type Reason = (typeof REASONS)[number];

export const ACTIONS = ['dismiss', 'hide', 'unhide', 'warn', 'suspend'] as const;
export type Action = (typeof ACTIONS)[number];

export const GROUP_ADMIN_ACTIONS: readonly Action[] = ['dismiss', 'hide', 'unhide', 'warn'];
export const CONTENT_ONLY_ACTIONS: readonly Action[] = ['hide', 'unhide'];

export const NOTE_MAX = 1000;
export const MESSAGE_MAX = 500;

/** The label of a report reason. */
export function reasonLabel(reason: string): string {
	switch (reason) {
		case 'spam':
			return t('safety.reason.spam');
		case 'harassment':
			return t('safety.reason.harassment');
		case 'hate':
			return t('safety.reason.hate');
		case 'sexual':
			return t('safety.reason.sexual');
		case 'violence':
			return t('safety.reason.violence');
		case 'selfHarm':
			return t('safety.reason.selfHarm');
		case 'personalInfo':
			return t('safety.reason.personalInfo');
		case 'impersonation':
			return t('safety.reason.impersonation');
		default:
			return t('safety.reason.other');
	}
}

/** The label of a moderation action. */
export function actionLabel(action: Action): string {
	switch (action) {
		case 'dismiss':
			return t('safety.action.dismiss');
		case 'hide':
			return t('safety.action.hide');
		case 'unhide':
			return t('safety.action.unhide');
		case 'warn':
			return t('safety.action.warn');
		case 'suspend':
			return t('safety.action.suspend');
	}
}

/** What was done with a closed report, as a short label. */
export function resolutionLabel(resolution: string | null): string {
	switch (resolution) {
		case 'dismiss':
			return t('safety.resolution.dismiss');
		case 'hide':
			return t('safety.resolution.hide');
		case 'unhide':
			return t('safety.resolution.unhide');
		case 'warn':
			return t('safety.resolution.warn');
		case 'suspend':
			return t('safety.resolution.suspend');
		default:
			return t('safety.resolution.open');
	}
}

/** What a report is about, as a short label (a person, or a kind a later feature names). */
export function targetLabel(kind: string): string {
	return kind === 'user' ? t('safety.target.user') : t('safety.target.content');
}

/**
 * The actions a moderator may take on a report: suspending is the server administrator's; hiding is for content
 * (unhide only when hidden by a hide this queue may lift, hide only when not hidden); an open report can be dismissed.
 */
export function actionsFor(
	scope: ReportScope,
	r: Pick<Report, 'target' | 'status' | 'hidden' | 'hiddenHere'>
): Action[] {
	const allowed = scope.kind === 'server' ? ACTIONS : GROUP_ADMIN_ACTIONS;
	return allowed.filter((a) => {
		if (CONTENT_ONLY_ACTIONS.includes(a) && r.target.kind === 'user') return false;
		if (a === 'hide') return !r.hidden;
		// A queue lifts only its own hide (#330 review authz-3): the server's lifts any, a group's only that group's.
		if (a === 'unhide') return r.hiddenHere;
		if (a === 'dismiss') return r.status === 'open';
		return true;
	});
}

// Control characters other than the line break and the tab, and the Unicode line and paragraph separators.
const CONTROL = new RegExp('[\\u0000-\\u0008\\u000b-\\u001f\\u007f-\\u009f\\u2028\\u2029]');

/** textProblem says why a note or a message cannot be sent ('' when it can): too long, or a control character. */
export function textProblem(text: string, max: number): 'long' | 'control' | '' {
	if ([...text].length > max) return 'long';
	if (CONTROL.test(text.replace(/\r\n/g, '\n'))) return 'control';
	return '';
}
