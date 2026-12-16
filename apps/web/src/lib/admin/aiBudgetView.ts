// Pure logic of the server AI budgets (#342, docs/contracts/ai-server/budget.json): the admin's budget forms and
// spending tables, and the meters a person sees under Settings -> AI. A limit is null (not set: inherit), 0 (no limit)
// or the most calls or tokens a calendar month (UTC) allows.
import { labelRecord, t } from '#lib/i18n/index.ts';
import { formatDate, formatNumber } from '#lib/i18n/format.ts';
import type { BudgetMeter, BudgetStatus } from '#lib/api/ai.ts';
import type { BudgetLimits, Spent } from '#lib/api/aiServer.ts';

export const BUDGET_KEYS = ['calls', 'tokens'] as const;
export type BudgetKey = (typeof BUDGET_KEYS)[number];

/** The share of a limit from which a meter shows "near" (the server's aibudget.NearShare). */
export const NEAR_SHARE = 0.9;

export const BUDGET_KEY_LABELS: Readonly<Record<BudgetKey, string>> = labelRecord({
	calls: 'admin.aiServer.budget.key.calls',
	tokens: 'admin.aiServer.budget.key.tokens'
});

/** No budget set. */
export const EMPTY_BUDGET: BudgetLimits = { calls: null, tokens: null };

/** Tokens spent: input and output together. */
export const spentTokens = (s: Spent): number => s.inputTokens + s.outputTokens;

/** A limit as a field's text: '' not set, '0' no limit. */
export function budgetText(limit: number | null): string {
	return limit === null ? '' : String(limit);
}

/** A field's text as a limit: '' → null (not set); a whole number of 0 or more → it; anything else → undefined. */
export function parseBudget(text: string): number | null | undefined {
	const s = text.replace(/\s/g, '');
	if (s === '') return null;
	if (!/^\d+$/.test(s)) return undefined;
	const n = Number(s);
	return Number.isSafeInteger(n) ? n : undefined;
}

/** The form's texts as limits, or the first key whose text is not a whole number. */
export function parseBudgets(texts: Record<BudgetKey, string>): { limits: BudgetLimits } | { bad: BudgetKey } {
	const limits = { ...EMPTY_BUDGET };
	for (const k of BUDGET_KEYS) {
		const v = parseBudget(texts[k]);
		if (v === undefined) return { bad: k };
		limits[k] = v;
	}
	return { limits };
}

/** A budget's set limits in one line: "Calls 100 · Tokens no limit"; "Nothing set" when none is. */
export function budgetLine(l: BudgetLimits): string {
	const parts = BUDGET_KEYS.filter((k) => l[k] !== null).map(
		(k) => `${BUDGET_KEY_LABELS[k]} ${l[k] === 0 ? t('admin.aiServer.budget.unlimited') : formatNumber(l[k] ?? 0)}`
	);
	return parts.length > 0 ? parts.join(' · ') : t('admin.aiServer.budget.notSet');
}

export type MeterLevel = 'none' | 'ok' | 'near' | 'full';

/** A meter's level: none without a limit, full at or over it, near from the near share. */
export function meterLevel(m: BudgetMeter, nearShare = NEAR_SHARE): MeterLevel {
	if (m.limit <= 0) return 'none';
	if (m.used >= m.limit) return 'full';
	return m.used >= m.limit * nearShare ? 'near' : 'ok';
}

/** One meter as text: "12 of 100 calls", "9,600 tokens (no limit)". */
export function meterText(key: BudgetKey, m: BudgetMeter): string {
	const used = formatNumber(m.used);
	if (m.limit <= 0) {
		return key === 'calls'
			? t('settings.ai.server.callsNoLimit', { used })
			: t('settings.ai.server.tokensNoLimit', { used });
	}
	const limit = formatNumber(m.limit);
	return key === 'calls'
		? t('settings.ai.server.callsOf', { used, limit })
		: t('settings.ai.server.tokensOf', { used, limit });
}

/** The fraction of a meter used, 0..1 (0 without a limit). */
export function meterShare(m: BudgetMeter): number {
	return m.limit <= 0 ? 0 : Math.min(1, m.used / m.limit);
}

/** The day a budget starts again, as a date. */
export function resetsText(b: Pick<BudgetStatus, 'resetsAt'>): string {
	return t('settings.ai.server.resets', { date: formatDate(b.resetsAt, { timeZone: 'UTC' }) });
}

export interface BudgetNotice {
	level: 'full' | 'near';
	text: string;
}

/** The person's notice under Settings -> AI: used up (theirs or the server's), else near their limit; null otherwise. */
export function budgetNotice(b: BudgetStatus): BudgetNotice | null {
	const date = formatDate(b.resetsAt, { timeZone: 'UTC' });
	if (b.exhausted === 'total') return { level: 'full', text: t('settings.ai.server.totalFull', { date }) };
	if (b.exhausted === 'person') return { level: 'full', text: t('settings.ai.server.full', { date }) };
	if (BUDGET_KEYS.some((k) => meterLevel(b[k]) === 'near')) {
		return { level: 'near', text: t('settings.ai.server.near', { date }) };
	}
	return null;
}

/** A person's spending in one line for the admin table: "30 calls · 31,000 tokens". */
export function spentLine(s: Spent): string {
	return `${t('admin.aiServer.spent.calls', { count: s.calls })} · ${t('admin.aiServer.spent.tokens', { count: spentTokens(s) })}`;
}

/** A person's effective limits for the admin table: "Limit: 100 calls · no token limit". */
export function effectiveLine(l: { calls: number; tokens: number }): string {
	const calls =
		l.calls > 0 ? t('admin.aiServer.spent.calls', { count: l.calls }) : t('admin.aiServer.spent.noCallLimit');
	const tokens =
		l.tokens > 0 ? t('admin.aiServer.spent.tokens', { count: l.tokens }) : t('admin.aiServer.spent.noTokenLimit');
	return t('admin.aiServer.spent.limits', { calls, tokens });
}
