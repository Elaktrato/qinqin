import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/auth/admin-reauth.json';
import oidc from '../../../../../docs/contracts/auth/oidc.json';
import type { AdminProvider } from '#lib/api/oidc.ts';
import {
	availabilityKey,
	blankDraft,
	draftOf,
	grantsAdmin,
	incompleteRule,
	rulesInput,
	providerReauthNeeded,
	providerUpdate,
	providerCreate
} from './signInAdminView';

const stored = oidc.admin_list.body.providers[0] as AdminProvider;

describe('providerReauthNeeded (docs/contracts/auth/admin-reauth.json oidcProvider)', () => {
	it.each(fixture.oidcProvider.map((c) => [c.name, c] as const))('%s', (_, c) => {
		expect(providerReauthNeeded({ ...stored, ...c.current }, c.patch)).toBe(c.reauth);
	});
});

describe('providerUpdate', () => {
	it('sends only what changed, never the slug or issuer, and the secret only when typed or removed', () => {
		const d = draftOf(stored);
		expect(providerUpdate(stored, d)).toEqual({});
		expect(providerUpdate(stored, { ...d, name: 'Corp SSO', scopes: 'groups' })).toEqual({
			name: 'Corp SSO',
			scopes: 'groups'
		});
		expect(providerUpdate(stored, { ...d, clientSecret: 'new' })).toEqual({ clientSecret: 'new' });
		expect(providerUpdate(stored, { ...d, removeSecret: true })).toEqual({ clientSecret: '' });
		expect(providerUpdate(stored, { ...d, trustMfa: true, slug: 'x', issuer: 'https://elsewhere' })).toEqual({
			trustMfa: true
		});
	});
});

describe('providerCreate', () => {
	it('trims and leaves out an empty secret (a public client)', () => {
		const d = {
			...blankDraft(),
			slug: ' kc ',
			name: ' Keycloak ',
			issuer: ' https://id.example.org/realms/main ',
			clientId: 'qinqin ',
			enabled: true
		};
		expect(providerCreate(d)).toEqual({
			slug: 'kc',
			name: 'Keycloak',
			issuer: 'https://id.example.org/realms/main',
			clientId: 'qinqin',
			scopes: '',
			enabled: true,
			allowSignup: false,
			trustMfa: false,
			groupsClaim: '',
			groupRules: []
		});
		expect(providerCreate({ ...d, clientSecret: 's' }).clientSecret).toBe('s');
	});
});

describe('availabilityKey', () => {
	it('explains why provider sign-in is not offered', () => {
		expect(availabilityKey({ available: true })).toBeNull();
		expect(availabilityKey({ available: false, reason: 'no_public_url' })).toBe('admin.signin.needsPublicUrl');
		expect(availabilityKey({ available: false, reason: 'not_https' })).toBe('admin.signin.needsHttps');
		expect(availabilityKey({ available: false, reason: 'ip_address' })).toBe('admin.signin.needsHttps');
	});
});

describe('group rules (#379)', () => {
	const withRules: AdminProvider = {
		...stored,
		groupsClaim: 'groups',
		groupRules: [
			{ value: 'staff', group: { id: 4, name: 'Staff' }, admin: false },
			{ value: 'ops', group: null, admin: true }
		]
	};
	it('drafts the stored rules and sends nothing when they are unchanged', () => {
		const d = draftOf(withRules);
		expect(d.groupsClaim).toBe('groups');
		expect(d.rules).toEqual([
			{ value: 'staff', target: '4' },
			{ value: 'ops', target: 'admin' }
		]);
		expect(providerUpdate(withRules, d)).toEqual({});
		expect(grantsAdmin(d.rules)).toBe(true);
	});
	it('sends the whole list when a rule changes, without empty rows', () => {
		const d = draftOf(withRules);
		const next = { ...d, rules: [d.rules[0], { value: '  ', target: 'admin' }] };
		expect(providerUpdate(withRules, next)).toEqual({ groupRules: [{ value: 'staff', groupId: 4 }] });
		expect(grantsAdmin(next.rules)).toBe(false);
		expect(providerReauthNeeded(withRules, providerUpdate(withRules, next))).toBe(true);
		expect(providerUpdate(withRules, { ...d, groupsClaim: ' roles ' })).toEqual({ groupsClaim: 'roles' });
	});
	it('reads a provider from a server before the rules as having none', () => {
		const old = { ...stored, groupsClaim: undefined, groupRules: undefined };
		expect(draftOf(old)).toMatchObject({ groupsClaim: '', rules: [] });
		expect(providerUpdate(old, draftOf(old))).toEqual({});
		expect(rulesInput([{ value: 'x', target: '' }])).toEqual([]);
		expect(incompleteRule([{ value: 'x', target: '' }])).toBe(true);
		expect(incompleteRule([{ value: '', target: '' }])).toBe(false);
	});
});
