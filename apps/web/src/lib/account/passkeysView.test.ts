import { describe, expect, it } from 'vitest';
import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { needsSecondStep, passkeyRows, passkeySection, defaultPasskeyName } from './passkeysView';
import type { PasskeyList } from '#lib/api/passkeys.ts';

const fixture = JSON.parse(
	readFileSync(join(__dirname, '../../../../../docs/contracts/auth/passkeys.json'), 'utf8')
) as Record<string, { body: unknown }>;

describe('passkeySection', () => {
	const list = fixture.list.body as PasskeyList;
	it('is hidden where the browser has no WebAuthn (the Android shell today)', () => {
		expect(passkeySection(list, false).kind).toBe('unsupported');
	});
	it('says why the server cannot offer passkeys', () => {
		const s = passkeySection(fixture.list_unavailable.body as PasskeyList, true);
		expect(s.kind).toBe('unavailable');
		expect(s.kind === 'unavailable' && s.text).toMatch(/HTTPS/);
		const ip = passkeySection({ ...list, available: false, reason: 'ip_address' }, true);
		expect(ip.kind === 'unavailable' && ip.text).toMatch(/domain name/);
	});
	it('offers adding until the limit', () => {
		expect(passkeySection(list, true)).toMatchObject({ kind: 'ready', canAdd: true });
		const full = { ...list, passkeys: Array.from({ length: 20 }, (_, i) => ({ ...list.passkeys[0], id: i })) };
		expect(passkeySection(full, true)).toMatchObject({ kind: 'ready', canAdd: false });
	});
});

describe('passkeyRows', () => {
	it('words dates and the kind of key', () => {
		const list = fixture.list.body as PasskeyList;
		const rows = passkeyRows(list.passkeys, new Date('2026-12-01T13:30:00Z'), 'UTC');
		expect(rows[0]).toMatchObject({
			id: 1,
			name: 'Laptop',
			kind: 'Synced passkey',
			lastUsed: 'Last used 1 hour ago'
		});
		expect(rows[0].created).toMatch(/1 December 2026/);
		const never = passkeyRows([{ ...list.passkeys[0], lastUsedAt: null, backedUp: false }], new Date(), 'UTC');
		expect(never[0]).toMatchObject({ kind: 'On one device only', lastUsed: 'Not used yet' });
	});
});

describe('needsSecondStep and defaultPasskeyName', () => {
	it('asks for a code when the account has an authenticator or a passkey', () => {
		expect(needsSecondStep(undefined)).toBe(false);
		expect(needsSecondStep({ totp: false, email: true, recoveryCodesLeft: 0 })).toBe(false);
		expect(needsSecondStep({ totp: true, email: false, recoveryCodesLeft: 3 })).toBe(true);
		expect(needsSecondStep({ totp: false, email: false, recoveryCodesLeft: 9, passkeys: 1 })).toBe(true);
	});
	it('suggests a name from the browser and platform', () => {
		expect(defaultPasskeyName('Mozilla/5.0 (X11; Linux x86_64; rv:140.0) Gecko/20100101 Firefox/140.0')).toBe(
			'Firefox on Linux'
		);
		expect(
			defaultPasskeyName(
				'Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15 Version/18.0 Mobile/15E148 Safari/604.1'
			)
		).toBe('Safari on iPhone');
		expect(defaultPasskeyName('')).toBe('Passkey');
	});
});
