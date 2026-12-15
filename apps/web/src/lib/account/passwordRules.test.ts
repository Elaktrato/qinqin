import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/auth/password-policy.json';
import {
	DEFAULT_POLICY,
	RULE_ORDER,
	confirmProblem,
	failedRules,
	passwordHint,
	passwordProblem,
	ruleChecklist
} from './passwordRules';

// docs/contracts/auth/password-policy.json: the server applies the same cases (Go decodes the file too).
describe('docs/contracts/auth/password-policy.json', () => {
	it('has the rule order and the default policy of this client', () => {
		expect(fixture.ruleOrder).toEqual(RULE_ORDER);
		expect(fixture.options.passwordPolicy).toEqual(DEFAULT_POLICY);
		expect(fixture.defaults.minLength).toBe(DEFAULT_POLICY.minLength);
	});

	it.each(fixture.cases.map((c) => [c.name, c] as const))('%s', (_name, c) => {
		const serverOnly = new Set<string>('serverOnly' in c ? (c.serverOnly as string[]) : []);
		const want = c.failed.filter((id) => !serverOnly.has(id));
		expect(failedRules({ ...DEFAULT_POLICY, minLength: c.minLength }, c.username, c.password)).toEqual(want);
	});
});

describe('passwordProblem', () => {
	it('names the first failed rule', () => {
		expect(passwordProblem('alice', 'Short-1a')).toBe('Use at least 12 characters.');
		expect(passwordProblem('alice', 'alllowercase-123')).toBe('Use at least one uppercase letter.');
		expect(passwordProblem('alice', 'NoSpecial1234abc')).toBe(
			'Use at least one special character, such as ! or %.'
		);
		expect(passwordProblem('alice', 'Aa1!' + 'x'.repeat(253))).toBe('Use at most 256 characters.');
		expect(passwordProblem('Bob_Smith-2024', 'BOB_smith-2024')).toBe('The password must differ from the username.');
		expect(passwordProblem('alice', 'Correct-Horse-7')).toBeNull();
	});

	it('follows a raised minimum', () => {
		expect(passwordProblem('alice', 'Correct-Horse-7', { ...DEFAULT_POLICY, minLength: 16 })).toBe(
			'Use at least 16 characters.'
		);
	});

	it('never goes below the floor, whatever the policy says', () => {
		expect(passwordProblem('alice', 'Short-Pw1!', { ...DEFAULT_POLICY, minLength: 8 })).toBe(
			'Use at least 12 characters.'
		);
	});

	it('counts characters, not UTF-16 units', () => {
		expect(passwordProblem('u', 'Aa1!' + '😀'.repeat(7))).toBe('Use at least 12 characters.');
		expect(passwordProblem('u', 'Aa1!' + '😀'.repeat(8))).toBeNull();
	});
});

describe('ruleChecklist', () => {
	it('lists each rule with its state; the common check is left to the server', () => {
		const list = ruleChecklist({ ...DEFAULT_POLICY, notCommon: true }, 'alice', 'abc1');
		expect(list.map((r) => [r.id, r.met])).toEqual([
			['length', false],
			['digit', true],
			['upper', false],
			['lower', true],
			['special', false],
			['notUsername', true],
			['notCommon', null]
		]);
		expect(list[0].text).toBe('At least 12 characters');
	});

	it('shows no common-password line without an installed list', () => {
		expect(ruleChecklist(DEFAULT_POLICY, 'alice', 'abc1').map((r) => r.id)).not.toContain('notCommon');
	});

	it('shows the upper bound only once it is broken', () => {
		expect(ruleChecklist(DEFAULT_POLICY, 'a', 'Aa1!' + 'x'.repeat(300)).map((r) => r.id)).toContain('maxLength');
	});

	it('the hint names the minimum', () => {
		expect(passwordHint({ ...DEFAULT_POLICY, minLength: 14 })).toBe(
			'At least 14 characters, with a number, an uppercase and a lowercase letter and a special character.'
		);
	});
});

describe('confirmProblem', () => {
	it('is silent until a confirmation is typed', () => {
		expect(confirmProblem('Correct-Horse-7', '')).toBeNull();
	});

	it('says when the two differ', () => {
		expect(confirmProblem('Correct-Horse-7', 'Correct-Horse-')).toBe('The two passwords do not match.');
	});

	it('accepts a match', () => {
		expect(confirmProblem('Correct-Horse-7', 'Correct-Horse-7')).toBeNull();
	});
});
