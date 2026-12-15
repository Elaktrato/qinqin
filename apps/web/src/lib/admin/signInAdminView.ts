// Settings, Admin, Sign-in: the sign-in providers (#337). Pure; the
// component renders it. The re-authentication rule mirrors the server's
// (docs/contracts/auth/admin-reauth.json, "oidcProvider").

import type { AdminProvider, AdminProviders, OidcGroupRule, OidcGroupRuleInput, ProviderInput } from '#lib/api/oidc.ts';
import type { MessageKey } from '#lib/i18n/index.ts';

export interface ProviderDraft {
	slug: string;
	name: string;
	issuer: string;
	clientId: string;
	/** Typed in the form; '' keeps the stored secret on an edit. */
	clientSecret: string;
	removeSecret: boolean;
	scopes: string;
	enabled: boolean;
	allowSignup: boolean;
	trustMfa: boolean;
	/** #379: the groups claim and its rules, in the form's order. */
	groupsClaim: string;
	rules: RuleDraft[];
}

/** A group rule in the form: the claim value and what it gives, ADMIN_TARGET or a group id as text. */
export interface RuleDraft {
	value: string;
	target: string;
}

export const ADMIN_TARGET = 'admin';

function ruleDraft(r: OidcGroupRule): RuleDraft {
	return { value: r.value, target: r.admin || !r.group ? ADMIN_TARGET : String(r.group.id) };
}

/** The rules as sent: rows without a value are left out; the server checks the rest. */
export function rulesInput(rules: readonly RuleDraft[]): OidcGroupRuleInput[] {
	return rules
		.filter((r) => r.value.trim() !== '' && r.target !== '')
		.map((r) =>
			r.target === ADMIN_TARGET
				? { value: r.value.trim(), admin: true }
				: { value: r.value.trim(), groupId: Number(r.target) }
		);
}

function sameRules(cur: readonly OidcGroupRule[], next: readonly OidcGroupRuleInput[]): boolean {
	return (
		cur.length === next.length &&
		cur.every((c, i) => {
			const n = next[i];
			return (
				c.value === n.value && c.admin === (n.admin === true) && (c.group?.id ?? null) === (n.groupId ?? null)
			);
		})
	);
}

/** A rule with a value but nothing picked for it to give: the form refuses to save it. */
export function incompleteRule(rules: readonly RuleDraft[]): boolean {
	return rules.some((r) => r.value.trim() !== '' && r.target === '');
}

/** Whether any rule gives the server admin role (the form warns). */
export function grantsAdmin(rules: readonly RuleDraft[]): boolean {
	return rules.some((r) => r.target === ADMIN_TARGET && r.value.trim() !== '');
}

export function blankDraft(): ProviderDraft {
	return {
		slug: '',
		name: '',
		issuer: '',
		clientId: '',
		clientSecret: '',
		removeSecret: false,
		scopes: '',
		enabled: true,
		allowSignup: false,
		trustMfa: false,
		groupsClaim: '',
		rules: []
	};
}

export function draftOf(p: AdminProvider): ProviderDraft {
	return {
		slug: p.slug,
		name: p.name,
		issuer: p.issuer,
		clientId: p.clientId,
		clientSecret: '',
		removeSecret: false,
		scopes: p.scopes,
		enabled: p.enabled,
		allowSignup: p.allowSignup,
		trustMfa: p.trustMfa,
		groupsClaim: p.groupsClaim ?? '',
		rules: (p.groupRules ?? []).map(ruleDraft)
	};
}

export function providerCreate(d: ProviderDraft): ProviderInput {
	return {
		slug: d.slug.trim(),
		name: d.name.trim(),
		issuer: d.issuer.trim(),
		clientId: d.clientId.trim(),
		...(d.clientSecret ? { clientSecret: d.clientSecret } : {}),
		scopes: d.scopes.trim(),
		enabled: d.enabled,
		allowSignup: d.allowSignup,
		trustMfa: d.trustMfa,
		groupsClaim: d.groupsClaim.trim(),
		groupRules: rulesInput(d.rules)
	};
}

/** The PUT body: only the fields that changed (the slug and the issuer never do). */
export function providerUpdate(cur: AdminProvider, d: ProviderDraft): ProviderInput {
	const out: ProviderInput = {};
	if (d.name.trim() !== cur.name) out.name = d.name.trim();
	if (d.clientId.trim() !== cur.clientId) out.clientId = d.clientId.trim();
	if (d.scopes.trim() !== cur.scopes) out.scopes = d.scopes.trim();
	if (d.enabled !== cur.enabled) out.enabled = d.enabled;
	if (d.allowSignup !== cur.allowSignup) out.allowSignup = d.allowSignup;
	if (d.trustMfa !== cur.trustMfa) out.trustMfa = d.trustMfa;
	if (d.clientSecret) out.clientSecret = d.clientSecret;
	else if (d.removeSecret) out.clientSecret = '';
	if (d.groupsClaim.trim() !== (cur.groupsClaim ?? '')) out.groupsClaim = d.groupsClaim.trim();
	const rules = rulesInput(d.rules);
	if (!sameRules(cur.groupRules ?? [], rules)) out.groupRules = rules;
	return out;
}

/** Whether an update needs the administrator's password: it opens a way in or lowers a protection. */
export function providerReauthNeeded(
	cur: Pick<AdminProvider, 'enabled' | 'allowSignup' | 'trustMfa' | 'clientId' | 'groupsClaim' | 'groupRules'>,
	patch: Partial<
		Pick<
			ProviderInput,
			'enabled' | 'allowSignup' | 'trustMfa' | 'clientId' | 'clientSecret' | 'groupsClaim' | 'groupRules'
		>
	>
): boolean {
	const on = (v: boolean | undefined, was: boolean) => v === true && !was;
	return (
		on(patch.enabled, cur.enabled) ||
		on(patch.allowSignup, cur.allowSignup) ||
		on(patch.trustMfa, cur.trustMfa) ||
		patch.clientSecret !== undefined ||
		(patch.clientId !== undefined && patch.clientId !== cur.clientId) ||
		(patch.groupsClaim !== undefined && patch.groupsClaim !== (cur.groupsClaim ?? '')) ||
		(patch.groupRules !== undefined && !sameRules(cur.groupRules ?? [], patch.groupRules))
	);
}

/** Why provider sign-in is not offered on this server, or null when it is. */
export function availabilityKey(list: Pick<AdminProviders, 'available' | 'reason'>): MessageKey | null {
	if (list.available) return null;
	return list.reason === 'no_public_url' ? 'admin.signin.needsPublicUrl' : 'admin.signin.needsHttps';
}
