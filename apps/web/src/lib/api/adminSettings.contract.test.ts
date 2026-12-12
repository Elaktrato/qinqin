import { afterEach, describe, expect, it, vi } from 'vitest';
import fx from '../../../../../docs/contracts/auth/admin-settings-api.json';
import { answerWith, keys, members, requestOf, type Wire } from '#lib/testing/contract.ts';
import {
	createInvite,
	getAuthSettings,
	getSmtp,
	listAudit,
	listInvites,
	patchAuthSettings,
	putSmtp,
	testSmtp,
	type AuditEvent,
	type AuthSettings,
	type InviteDto,
	type SmtpSettings
} from './adminSettings';

// docs/contracts/auth/admin-settings-api.json (compared with a live server by contract_dictionary_test.go).
const AUTH = {
	registration: true,
	emailPolicy: true,
	mfaEnforced: true,
	mfaEnforcedEffective: true,
	emailCodeLogin: true,
	mail: true,
	passwordMinLength: true,
	passwordMaxAgeDays: true,
	commonPasswords: true
} as const;
const SMTP = {
	configured: true,
	host: true,
	port: true,
	tls: true,
	username: true,
	password: true,
	fromAddress: true,
	fromName: true,
	publicUrl: true,
	secret: true,
	allowPrivate: true,
	updatedAt: true,
	usersDependOnMail: true
} as const;

function checkInvite(i: Wire<InviteDto>) {
	expect(keys(i)).toEqual(
		members<InviteDto>({
			id: true,
			note: true,
			maxUses: true,
			uses: true,
			expiresAt: true,
			createdAt: true,
			createdBy: true,
			state: true,
			group: true
		})
	);
	expect(['active', 'expired', 'used_up', 'revoked', 'inactive']).toContain(i.state);
	expect(keys(i.createdBy)).toEqual(['id', 'name']);
}

describe('auth admin-settings-api.json', () => {
	afterEach(() => {
		vi.unstubAllGlobals();
	});

	it('the security settings read unchanged', async () => {
		const got: Wire<AuthSettings> = fx.auth.answer;
		const patched: Wire<AuthSettings> = fx.patchAuth.answer;
		const fetchMock = answerWith(got, patched);
		expect(await getAuthSettings()).toEqual(got);
		expect(await patchAuthSettings({ registration: 'invite', currentPassword: 'example-password' })).toEqual(
			patched
		);
		expect(requestOf(fetchMock, 1)).toMatchObject({ method: 'PATCH', body: { registration: 'invite' } });
		for (const a of [got, patched]) {
			expect(keys(a)).toEqual(members<AuthSettings>(AUTH));
			expect(['closed', 'invite', 'approval', 'open']).toContain(a.registration);
			expect(['off', 'optional', 'required']).toContain(a.emailPolicy);
			expect(keys(a.mail)).toEqual(['configured']);
			expect(keys(a.commonPasswords ?? {})).toEqual(['entries', 'installed']);
		}
	});

	it('the mail settings read unchanged, never with the password', async () => {
		const got: Wire<SmtpSettings> = fx.smtp.answer;
		const put: Wire<SmtpSettings> = fx.putSmtp.answer;
		const fetchMock = answerWith(got, put, fx.testSmtp.answer);
		expect(await getSmtp()).toEqual(got);
		const payload = {
			host: 'mail.example.org',
			port: 587,
			tls: 'starttls',
			username: 'mailer',
			fromAddress: 'qinqin@example.org',
			fromName: 'qinqin',
			publicUrl: 'https://words.example.org'
		};
		expect(await putSmtp({ ...payload, currentPassword: 'example-password' })).toEqual(put);
		expect(await testSmtp({ to: 'a@example.com' })).toEqual({ sent: true });
		expect(requestOf(fetchMock, 2).url.pathname).toBe('/api/admin/settings/smtp/test');
		for (const s of [got, put]) {
			expect(keys(s)).toEqual(members<SmtpSettings>(SMTP));
			expect(['set', 'none', 'undecryptable']).toContain(s.password);
			expect(['ok', 'missing', 'invalid']).toContain(s.secret);
			expect(['starttls', 'tls', 'none']).toContain(s.tls);
		}
	});

	it('invites and the audit log read unchanged', async () => {
		const created: Wire<{ invite: InviteDto; token: string; path: string }> = fx.createInvite.answer;
		const list: Wire<{ invites: InviteDto[] }> = fx.invites.answer;
		const audit: Wire<{ events: AuditEvent[]; next: number | null }> = fx.audit.answer;
		const fetchMock = answerWith(created, list, audit);
		expect(await createInvite({ maxUses: 1, expiresInDays: 7, note: 'for ben' })).toEqual(created);
		expect(await listInvites()).toEqual(list.invites);
		expect(await listAudit(undefined, 2)).toEqual(audit);
		expect(requestOf(fetchMock, 2).url.search).toBe('?limit=2');
		expect(keys(created)).toEqual(['invite', 'path', 'token']);
		expect(created.token).toBe('tok_example');
		checkInvite(created.invite);
		for (const i of list.invites) checkInvite(i);
		expect(keys(audit)).toEqual(['events', 'next']);
		for (const e of audit.events)
			expect(keys(e)).toEqual(
				members<AuditEvent>({ id: true, at: true, action: true, actor: true, target: true, detail: true })
			);
	});
});
