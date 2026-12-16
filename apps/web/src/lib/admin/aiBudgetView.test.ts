import { describe, expect, it } from 'vitest';
import fx from '../../../../../docs/contracts/ai-server/budget.json';
import {
	BUDGET_KEYS,
	NEAR_SHARE,
	budgetLine,
	budgetNotice,
	effectiveLine,
	meterLevel,
	meterText,
	parseBudget,
	parseBudgets,
	spentLine,
	spentTokens
} from './aiBudgetView';

// docs/contracts/ai-server/budget.json (#342): the keys, the near share and the meter levels the web shows.
describe('docs/contracts/ai-server/budget.json', () => {
	it('has the web keys and near share', () => {
		expect([...BUDGET_KEYS]).toEqual(fx.keys);
		expect(NEAR_SHARE).toBe(fx.nearShare);
		expect(fx.refusal).toMatchObject({ status: 429, code: 'budget_exhausted' });
	});
	it.each(fx.meter)('meter: $name', ({ used, limit, want }) => {
		expect(meterLevel({ used, limit })).toBe(want);
	});
	it('tokens count input and output together', () => {
		const c = fx.check.find((x) => x.name.startsWith('tokens count'))!;
		expect(spentTokens(c.spent)).toBe(c.want!.used);
	});
});

describe('budget fields', () => {
	it('reads empty as not set, 0 as no limit, and refuses fractions and words', () => {
		expect(parseBudget('')).toBeNull();
		expect(parseBudget(' 0 ')).toBe(0);
		expect(parseBudget('1 000')).toBe(1000);
		expect(parseBudget('1.5')).toBeUndefined();
		expect(parseBudget('-3')).toBeUndefined();
		expect(parseBudget('lots')).toBeUndefined();
		expect(parseBudgets({ calls: '100', tokens: '' })).toEqual({ limits: { calls: 100, tokens: null } });
		expect(parseBudgets({ calls: '100', tokens: 'x' })).toEqual({ bad: 'tokens' });
	});
	it('words a budget, a meter and the spending', () => {
		expect(budgetLine({ calls: null, tokens: null })).toBe('Nothing set');
		expect(budgetLine({ calls: 100, tokens: 0 })).toBe('Calls 100 · Tokens no limit');
		expect(meterText('calls', { used: 12, limit: 100 })).toBe('12 of 100 calls');
		expect(meterText('tokens', { used: 9600, limit: 0 })).toBe('9,600 tokens (no limit)');
		expect(spentLine({ calls: 3, inputTokens: 600, outputTokens: 400 })).toBe('3 calls · 1,000 tokens');
		expect(effectiveLine({ calls: 0, tokens: 5000 })).toBe('Limit: no call limit · 5,000 tokens');
	});
	it('notices a used-up budget before a near one', () => {
		const b = {
			month: '2026-12',
			resetsAt: '2027-01-01T00:00:00Z',
			calls: { used: 95, limit: 100 },
			tokens: { used: 0, limit: 0 },
			exhausted: '' as const
		};
		expect(budgetNotice(b)?.level).toBe('near');
		expect(budgetNotice({ ...b, exhausted: 'person' })?.level).toBe('full');
		expect(budgetNotice({ ...b, calls: { used: 1, limit: 100 } })).toBeNull();
	});
});
