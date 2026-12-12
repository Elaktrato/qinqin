import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/auth/session-cookie.json';
import { CSRF_HEADER, NO_SESSION, SESSION_KEY, TOKEN_KEY } from './client';
import { requestCredential } from '../pwa/sw/partition';
import type { LoginBody } from './mfa';

// docs/contracts/auth/session-cookie.json (#377) against the web client.
describe('auth/session-cookie.json', () => {
	it('names the storage keys, the header and the signed-out marker the client uses', () => {
		expect(fixture.names.storageKey).toBe(SESSION_KEY);
		expect(fixture.names.legacyStorageKey).toBe(TOKEN_KEY);
		expect(fixture.names.csrfHeader.toLowerCase()).toBe(CSRF_HEADER);
		expect(fixture.names.signedOut).toBe(NO_SESSION);
	});

	it('the worker partitions a key as the contract names it, and never a signed-out request', () => {
		const key = fixture.split.examples[0].key;
		const headers = (h: Record<string, string>) => ({ get: (n: string) => h[n.toLowerCase()] ?? null });
		expect(requestCredential(headers({ 'x-qinqin-csrf': key }))).toBe(
			fixture.names.partitionCredential.replace('<key>', key)
		);
		expect(requestCredential(headers({ 'x-qinqin-csrf': fixture.names.signedOut }))).toBeNull();
		expect(requestCredential(headers({}))).toBeNull();
		// Neither the cookie half nor a whole token is a key.
		expect(requestCredential(headers({ 'x-qinqin-csrf': fixture.split.examples[0].token }))).toBeNull();
	});

	it('a cookie sign-in answer carries the key and no token', () => {
		const body = fixture.signIn.body as LoginBody;
		expect(body.session).toBe(fixture.split.examples[0].key);
		expect(body.token).toBeUndefined();
	});
});
