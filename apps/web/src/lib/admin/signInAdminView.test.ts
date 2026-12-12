import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/auth/admin-reauth.json';
import oidc from '../../../../../docs/contracts/auth/oidc.json';
import type { AdminProvider } from '#lib/api/oidc.ts';
import {
	availabilityKey,
	blankDraft,
	draftOf,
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
			trustMfa: false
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
