import { describe, expect, it } from 'vitest';
import fx from '../../../../../docs/contracts/inactivity/inactivity.json';
import type { InactivityPolicy, InactivityPreview, InactivityPreviewItem, InactivityView } from './inactivity';

// docs/contracts/inactivity/inactivity.json (compared with live answers by contract_inactivity_test.go): every
// answer has exactly the members the client's types read.
const POLICY: (keyof InactivityPolicy)[] = [
	'enabled',
	'warnMonths',
	'disableMonths',
	'deleteMonths',
	'exemptTokenHolders',
	'exemptGroups',
	'enabledAt'
];
const VIEW: (keyof InactivityView)[] = ['policy', 'suggested', 'mail', 'exemptAccounts'];
const PREVIEW: (keyof InactivityPreview)[] = ['accounts', 'exempt', 'counts', 'truncated', 'mail'];
const ITEM: (keyof InactivityPreviewItem)[] = [
	'userId',
	'username',
	'lastActiveAt',
	'stage',
	'next',
	'at',
	'due',
	'warnable'
];
const keys = (o: object) => Object.keys(o).sort();
const sorted = (k: string[]) => [...k].sort();

describe('inactivity.json answers decode with the client types', () => {
	it('the view', () => {
		expect(keys(fx.get)).toEqual(sorted(VIEW));
		expect(keys(fx.get.policy)).toEqual(sorted(POLICY));
		expect(keys(fx.get.suggested)).toEqual(sorted(POLICY));
		expect(fx.get.suggested).toMatchObject({ enabled: false, warnMonths: 11, deleteMonths: 12, disableMonths: 0 });
	});
	it('the dry run never carries an address', () => {
		expect(keys(fx.preview)).toEqual(sorted(PREVIEW));
		for (const a of fx.preview.accounts) expect(keys(a)).toEqual(sorted(ITEM));
		for (const a of fx.preview.exempt) expect(keys(a)).toEqual(sorted([...ITEM, 'reason']));
		expect(JSON.stringify(fx.preview)).not.toContain('@');
	});
	it('the error code has catalogue text', async () => {
		const { API_ERROR_KEYS } = await import('./apiErrors');
		expect(API_ERROR_KEYS[fx.error.error]).toBeTruthy();
	});
});
