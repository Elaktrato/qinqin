// The inactive account policy's form and dry run (#341, docs/contracts/inactivity/): the draft's rules (the same as
// the server's, policy.json), whether the shown dry run belongs to the draft, and one line per account.
import type {
	InactivityDraft,
	InactivityPolicy,
	InactivityPreview,
	InactivityPreviewItem
} from '#lib/api/inactivity.ts';
import { t, type MessageKey } from '#lib/i18n/index.ts';
import { formatDate } from '#lib/i18n/format.ts';

export const MAX_MONTHS = 120;
export const MAX_EXEMPT_GROUPS = 100;

export type PolicyRule = 'warn_range' | 'disable_range' | 'delete_range' | 'no_action' | 'order' | 'groups';

/** The first rule a draft breaks, in the server's order; null when it is valid. */
export function policyRule(
	d: Pick<InactivityDraft, 'warnMonths' | 'disableMonths' | 'deleteMonths' | 'exemptGroups'>
): PolicyRule | null {
	const whole = (n: number) => Number.isInteger(n);
	if (!whole(d.warnMonths) || d.warnMonths < 1 || d.warnMonths > MAX_MONTHS) return 'warn_range';
	if (!whole(d.disableMonths) || d.disableMonths < 0 || d.disableMonths > MAX_MONTHS) return 'disable_range';
	if (!whole(d.deleteMonths) || d.deleteMonths < 0 || d.deleteMonths > MAX_MONTHS) return 'delete_range';
	if (d.disableMonths === 0 && d.deleteMonths === 0) return 'no_action';
	if (
		(d.disableMonths > 0 && d.disableMonths <= d.warnMonths) ||
		(d.deleteMonths > 0 && d.deleteMonths <= d.warnMonths) ||
		(d.disableMonths > 0 && d.deleteMonths > 0 && d.deleteMonths <= d.disableMonths)
	)
		return 'order';
	if (
		d.exemptGroups.length > MAX_EXEMPT_GROUPS ||
		new Set(d.exemptGroups).size !== d.exemptGroups.length ||
		d.exemptGroups.some((g) => g <= 0)
	)
		return 'groups';
	return null;
}

const RULE_TEXT: Record<PolicyRule, MessageKey> = {
	warn_range: 'admin.inactivity.rule.warnRange',
	disable_range: 'admin.inactivity.rule.disableRange',
	delete_range: 'admin.inactivity.rule.deleteRange',
	no_action: 'admin.inactivity.rule.noAction',
	order: 'admin.inactivity.rule.order',
	groups: 'admin.inactivity.rule.groups'
};

/** The sentence of a policy rule; the general ordering rule for an unknown one. */
export function ruleText(rule: string | undefined | null): string {
	return rule && Object.hasOwn(RULE_TEXT, rule) ? t(RULE_TEXT[rule as PolicyRule]) : t('admin.inactivity.rule.order');
}

/** The form's state: steps that are off keep their months, so switching one back on restores them. */
export interface InactivityForm {
	enabled: boolean;
	warnMonths: string;
	disableOn: boolean;
	disableMonths: string;
	deleteOn: boolean;
	deleteMonths: string;
	exemptTokenHolders: boolean;
	exemptGroups: number[];
}

/** The policy form for a stored policy; a step that is off gets a suggested value for when it is turned on. */
export function formOf(p: InactivityPolicy, suggested: InactivityPolicy): InactivityForm {
	return {
		enabled: p.enabled,
		warnMonths: String(p.warnMonths),
		disableOn: p.disableMonths > 0,
		disableMonths: String(
			p.disableMonths > 0 ? p.disableMonths : Math.max(p.warnMonths + 1, suggested.warnMonths + 1)
		),
		deleteOn: p.deleteMonths > 0,
		deleteMonths: String(p.deleteMonths > 0 ? p.deleteMonths : suggested.deleteMonths),
		exemptTokenHolders: p.exemptTokenHolders,
		exemptGroups: [...p.exemptGroups]
	};
}

const months = (s: string) => (/^\d{1,3}$/.test(s.trim()) ? Number(s.trim()) : NaN);

/** The policy draft the form describes; a step that is off is 0. */
export function draftOf(f: InactivityForm): InactivityDraft {
	return {
		enabled: f.enabled,
		warnMonths: months(f.warnMonths),
		disableMonths: f.disableOn ? months(f.disableMonths) : 0,
		deleteMonths: f.deleteOn ? months(f.deleteMonths) : 0,
		exemptTokenHolders: f.exemptTokenHolders,
		exemptGroups: [...f.exemptGroups].sort((a, b) => a - b)
	};
}

/** The draft's identity for the dry run: switching on is offered only after a dry run of the same rules. */
export function draftKey(d: InactivityDraft): string {
	return JSON.stringify([
		d.warnMonths,
		d.disableMonths,
		d.deleteMonths,
		d.exemptTokenHolders,
		[...d.exemptGroups].sort((a, b) => a - b)
	]);
}

/** Whether a save needs the strong re-authentication: the policy is on after it. */
export function saveNeedsReauth(d: InactivityDraft): boolean {
	return d.enabled;
}

/** Whether saving is allowed: a valid draft, and a dry run of these rules before switching on. */
export function canSave(d: InactivityDraft, previewed: string | null): boolean {
	return policyRule(d) === null && (!d.enabled || previewed === draftKey(d));
}

const day = (iso: string) => formatDate(iso, { dateStyle: 'medium' });

/** One line for an account of the dry run: what happens next, and when. */
export function stepLine(a: InactivityPreviewItem): string {
	const date = a.at ? day(a.at) : '';
	switch (a.next) {
		case 'warn':
			return a.due ? t('admin.inactivity.step.warnNow') : t('admin.inactivity.step.warnOn', { date });
		case 'notify':
			return t('admin.inactivity.step.notifyNow');
		case 'disable':
			return a.due ? t('admin.inactivity.step.disableNow') : t('admin.inactivity.step.disableOn', { date });
		case 'delete':
			return a.due ? t('admin.inactivity.step.deleteNow') : t('admin.inactivity.step.deleteOn', { date });
		default:
			return '';
	}
}

const REASON_TEXT: Record<string, MessageKey> = {
	admin: 'admin.inactivity.reason.admin',
	groupAdmin: 'admin.inactivity.reason.groupAdmin',
	marked: 'admin.inactivity.reason.marked',
	group: 'admin.inactivity.reason.group',
	token: 'admin.inactivity.reason.token',
	disabledByAdmin: 'admin.inactivity.reason.disabledByAdmin'
};

/** The sentence of a dry-run reason; '' for an unknown one. */
export function reasonText(reason: string | undefined): string {
	return reason && Object.hasOwn(REASON_TEXT, reason) ? t(REASON_TEXT[reason]) : '';
}

/** The account's facts beside the step: when it was last active, and whether a warning can reach it. */
export function accountFacts(a: InactivityPreviewItem): string {
	const last = t('admin.inactivity.lastActive', { date: day(a.lastActiveAt) });
	return a.warnable ? last : `${last} · ${t('admin.inactivity.cannotWarn')}`;
}

/** The dry run's summary sentences. */
export function previewLines(p: InactivityPreview): string[] {
	const c = p.counts;
	const out = [t('admin.inactivity.preview.now', { warn: c.warnNow, disable: c.disableNow, delete: c.deleteNow })];
	out.push(t('admin.inactivity.preview.later', { count: c.later }));
	out.push(t('admin.inactivity.preview.exempt', { count: c.exempt }));
	if (p.truncated) out.push(t('admin.inactivity.preview.truncated'));
	return out;
}
