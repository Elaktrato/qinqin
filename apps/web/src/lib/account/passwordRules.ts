// Client mirror of the server's password policy (#316, docs/contracts/auth/password-policy.json, which
// passwordRules.test.ts decodes): at least `minLength` characters (code points), at most 256, a digit, an
// uppercase and a lowercase letter, a special character, not the username in any letter case, not a common
// password (only when the administrator installed a list: `policy.notCommon`). The server decides; this only shows
// each rule as met before submit. `notCommon` is checked by the server only, so the checklist shows it as "checked
// when you save".

import { getAuthOptions, type PasswordPolicy } from '#lib/api/account.ts';
import { t, type MessageKey } from '#lib/i18n/index.ts';

export type PasswordRuleId =
	'length' | 'maxLength' | 'digit' | 'upper' | 'lower' | 'special' | 'notUsername' | 'notCommon';

/** The rules in the order the server lists them and a form shows them. */
export const RULE_ORDER: readonly PasswordRuleId[] = [
	'length',
	'maxLength',
	'digit',
	'upper',
	'lower',
	'special',
	'notUsername',
	'notCommon'
];

export type { PasswordPolicy };

/**
 * The owner's floor: what a form shows until (or unless) the server's policy arrives. No common-password list is
 * bundled, so notCommon is off until the server says one is installed.
 */
export const DEFAULT_POLICY: PasswordPolicy = {
	minLength: 12,
	maxLength: 256,
	digit: true,
	upper: true,
	lower: true,
	special: true,
	notUsername: true,
	notCommon: false
};

const DIGIT = /\p{Nd}/u;
const UPPER = /[\p{Lu}\p{Lt}]/u;
const LOWER = /\p{Ll}/u;
const SPECIAL = /[^\p{L}\p{M}\p{Nd}]/u;

/** The rules `password` fails that a client can check (never `notCommon`), in RULE_ORDER. */
export function failedRules(policy: PasswordPolicy, username: string, password: string): PasswordRuleId[] {
	const length = [...password].length;
	const failed: PasswordRuleId[] = [];
	if (length < Math.max(policy.minLength, DEFAULT_POLICY.minLength)) failed.push('length');
	if (length > policy.maxLength) failed.push('maxLength');
	if (policy.digit && !DIGIT.test(password)) failed.push('digit');
	if (policy.upper && !UPPER.test(password)) failed.push('upper');
	if (policy.lower && !LOWER.test(password)) failed.push('lower');
	if (policy.special && !SPECIAL.test(password)) failed.push('special');
	if (policy.notUsername && password !== '' && password.toLowerCase() === username.toLowerCase())
		failed.push('notUsername');
	return failed;
}

const RULE_TEXT: Record<PasswordRuleId, MessageKey> = {
	length: 'account.password.rule.length',
	maxLength: 'account.password.rule.maxLength',
	digit: 'account.password.rule.digit',
	upper: 'account.password.rule.upper',
	lower: 'account.password.rule.lower',
	special: 'account.password.rule.special',
	notUsername: 'account.password.rule.notUsername',
	notCommon: 'account.password.rule.notCommon'
};

/** The sentence of one rule, as the checklist shows it. */
export function ruleText(id: PasswordRuleId, policy: PasswordPolicy = DEFAULT_POLICY): string {
	return t(RULE_TEXT[id], { min: Math.max(policy.minLength, DEFAULT_POLICY.minLength), max: policy.maxLength });
}

export interface RuleState {
	id: PasswordRuleId;
	text: string;
	/** true met, false not yet, null checked by the server when the form is sent (notCommon). */
	met: boolean | null;
}

/** The checklist: every rule of the policy with its state; maxLength only once it is broken. */
export function ruleChecklist(policy: PasswordPolicy, username: string, password: string): RuleState[] {
	const failed = new Set(failedRules(policy, username, password));
	return RULE_ORDER.filter((id) => {
		if (id === 'length' || id === 'maxLength') return id === 'length' || failed.has(id);
		return policy[id];
	}).map((id) => ({ id, text: ruleText(id, policy), met: id === 'notCommon' ? null : !failed.has(id) }));
}

/** One line for places without the checklist: the length and the character rules. */
export function passwordHint(policy: PasswordPolicy = DEFAULT_POLICY): string {
	return t('account.password.hint', { min: policy.minLength });
}

const PROBLEM_TEXT: Partial<Record<PasswordRuleId, MessageKey>> = {
	length: 'account.password.tooShort',
	maxLength: 'account.password.tooLong',
	digit: 'account.password.needsDigit',
	upper: 'account.password.needsUpper',
	lower: 'account.password.needsLower',
	special: 'account.password.needsSpecial',
	notUsername: 'account.password.sameAsUser'
};

/** The sentence for a password the policy rejects (the first failed rule), or null when it passes here. */
export function passwordProblem(
	username: string,
	password: string,
	policy: PasswordPolicy = DEFAULT_POLICY
): string | null {
	const first = failedRules(policy, username, password)[0];
	return first
		? t(PROBLEM_TEXT[first] as MessageKey, {
				min: Math.max(policy.minLength, DEFAULT_POLICY.minLength),
				max: policy.maxLength
			})
		: null;
}

/** The sentence for a confirmation that differs; silent until one is typed. */
export function confirmProblem(password: string, confirm: string): string | null {
	if (confirm === '') return null;
	return password === confirm ? null : t('account.password.mismatch');
}

/**
 * The server's policy (GET /api/auth/options); the floor when the server is older or unreachable (the server checks
 * anyway). No cache: a form asks once when it opens.
 */
export async function loadPasswordPolicy(): Promise<PasswordPolicy> {
	try {
		const o = await getAuthOptions();
		return (
			o.passwordPolicy ?? {
				...DEFAULT_POLICY,
				minLength: Math.max(o.passwordMinLength ?? 0, DEFAULT_POLICY.minLength)
			}
		);
	} catch {
		return DEFAULT_POLICY;
	}
}
