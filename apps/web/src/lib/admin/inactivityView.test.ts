import { describe, expect, it } from 'vitest';
import policyFx from '../../../../../docs/contracts/inactivity/policy.json';
import fx from '../../../../../docs/contracts/inactivity/inactivity.json';
import type { InactivityPolicy, InactivityPreview, InactivityPreviewItem } from '#lib/api/inactivity.ts';
import {
	canSave,
	draftKey,
	draftOf,
	formOf,
	policyRule,
	previewLines,
	reasonText,
	ruleText,
	saveNeedsReauth,
	stepLine
} from './inactivityView';

describe('policy.json: the form checks a draft like the server', () => {
	for (const c of policyFx.cases) {
		it(c.name, () => {
			expect(policyRule({ ...c.policy })).toBe(c.rule);
			if (c.rule) expect(ruleText(c.rule)).not.toBe('');
		});
	}
});

describe('the form', () => {
	const suggested = fx.get.suggested as InactivityPolicy;
	it('starts from the stored policy; a step that is off keeps suggested months', () => {
		const f = formOf(suggested, suggested);
		expect(f).toMatchObject({
			enabled: false,
			warnMonths: '11',
			disableOn: false,
			deleteOn: true,
			deleteMonths: '12'
		});
		expect(draftOf(f)).toEqual({
			enabled: false,
			warnMonths: 11,
			disableMonths: 0,
			deleteMonths: 12,
			exemptTokenHolders: true,
			exemptGroups: []
		});
		expect(draftOf({ ...f, disableOn: true })).toMatchObject({ disableMonths: 12 });
	});
	it('a month count that is not a whole number breaks the rule', () => {
		const f = formOf(suggested, suggested);
		expect(policyRule(draftOf({ ...f, warnMonths: '1.5' }))).toBe('warn_range');
		expect(policyRule(draftOf({ ...f, warnMonths: '' }))).toBe('warn_range');
	});
	it('switching on needs a dry run of the same rules and the re-authentication; switching off needs neither', () => {
		const on = { ...draftOf(formOf(suggested, suggested)), enabled: true };
		expect(canSave(on, null)).toBe(false);
		expect(canSave(on, draftKey(on))).toBe(true);
		expect(canSave({ ...on, deleteMonths: 13 }, draftKey(on))).toBe(false);
		expect(canSave({ ...on, enabled: false }, null)).toBe(true);
		expect(draftKey({ ...on, enabled: false })).toBe(draftKey(on));
		expect(draftKey({ ...on, exemptGroups: [3, 1] })).toBe(draftKey({ ...on, exemptGroups: [1, 3] }));
		expect(saveNeedsReauth(on)).toBe(true);
		expect(saveNeedsReauth({ ...on, enabled: false })).toBe(false);
	});
});

describe('the dry run', () => {
	const p = fx.preview as InactivityPreview;
	it('one line per account and the summary', () => {
		for (const a of p.accounts) expect(stepLine(a as InactivityPreviewItem)).not.toBe('');
		expect(stepLine({ ...(p.accounts[0] as InactivityPreviewItem), next: 'delete', due: true })).not.toBe(
			stepLine(p.accounts[0] as InactivityPreviewItem)
		);
		for (const a of p.exempt) expect(reasonText(a.reason)).not.toBe('');
		expect(previewLines(p).length).toBe(3);
		expect(previewLines({ ...p, truncated: true }).length).toBe(4);
	});
});
