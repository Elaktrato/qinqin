import { describe, expect, it, vi } from 'vitest';
import {
	PasskeyAlreadyHere,
	PasskeyCancelled,
	passkeyConfirm,
	passkeyRegister,
	passkeySecondStep,
	passkeySignIn
} from './passkeyFlow';

const loginOptions = { challenge: 'Y2hhbGxlbmdl', rpId: 'qinqin.example.org', userVerification: 'required' };
const createOptions = {
	rp: { name: 'qinqin', id: 'qinqin.example.org' },
	user: { id: 'aGFuZGxl', name: 'bobby', displayName: 'bobby' },
	challenge: 'Y2hhbGxlbmdl',
	pubKeyCredParams: [{ type: 'public-key', alg: -7 }],
	authenticatorSelection: { residentKey: 'required', userVerification: 'required' },
	attestation: 'none'
};
const cred = { toJSON: () => ({ id: 'Y3JlZA' }) } as unknown as Credential;

describe('passkey ceremonies', () => {
	it('signs in: begin, get with the decoded options, finish with the JSON', async () => {
		const get = vi.fn(async (_o?: CredentialRequestOptions) => cred);
		const finish = vi.fn(async () => ({ status: 'ok', token: 'tok' }));
		const out = await passkeySignIn({
			credentials: { get, create: vi.fn() },
			api: {
				passkeyLoginBegin: async () => ({ ceremony: 'c1', publicKey: loginOptions, expiresAt: '' }),
				passkeyLoginFinish: finish
			}
		});
		expect(out.token).toBe('tok');
		expect(finish).toHaveBeenCalledWith('c1', { id: 'Y3JlZA' });
		const arg = get.mock.calls[0][0] as CredentialRequestOptions;
		expect(arg.publicKey?.rpId).toBe('qinqin.example.org');
		expect(arg.mediation).toBeUndefined();
	});
	it('asks for the autofill with conditional and passes the abort signal', async () => {
		const get = vi.fn(async (_o?: CredentialRequestOptions) => cred);
		const signal = new AbortController().signal;
		await passkeySignIn(
			{
				credentials: { get, create: vi.fn() },
				api: {
					passkeyLoginBegin: async () => ({ ceremony: 'c', publicKey: loginOptions, expiresAt: '' }),
					passkeyLoginFinish: async () => ({ status: 'ok' })
				}
			},
			{ conditional: true, signal }
		);
		const arg = get.mock.calls[0][0] as CredentialRequestOptions;
		expect(arg.mediation).toBe('conditional');
		expect(arg.signal).toBe(signal);
	});
	it('turns a closed dialog into PasskeyCancelled and sends nothing', async () => {
		const finish = vi.fn();
		const deps = {
			credentials: {
				get: vi.fn(async () => Promise.reject(new DOMException('no', 'NotAllowedError'))),
				create: vi.fn()
			},
			api: {
				passkeyLoginBegin: async () => ({ ceremony: 'c', publicKey: loginOptions, expiresAt: '' }),
				passkeyLoginFinish: finish
			}
		};
		await expect(passkeySignIn(deps)).rejects.toBeInstanceOf(PasskeyCancelled);
		expect(finish).not.toHaveBeenCalled();
	});
	it('answers the second step with the challenge', async () => {
		const finish = vi.fn(async () => ({ status: 'ok', token: 't' }));
		await passkeySecondStep(
			{
				credentials: { get: async () => cred, create: vi.fn() },
				api: {
					passkeyMfaBegin: async () => ({ ceremony: 'm', publicKey: loginOptions, expiresAt: '' }),
					passkeyMfaFinish: finish
				}
			},
			'chal'
		);
		expect(finish).toHaveBeenCalledWith('chal', 'm', { id: 'Y3JlZA' });
	});
	it('returns a confirmation', async () => {
		const c = await passkeyConfirm({
			credentials: { get: async () => cred, create: vi.fn() },
			api: {
				passkeyConfirmBegin: async () => ({ ceremony: 'k', publicKey: loginOptions, expiresAt: '' }),
				passkeyConfirmFinish: async () => ({ confirmation: 'conf', expiresAt: '' })
			}
		});
		expect(c).toBe('conf');
	});
	it('registers with the proof and maps a passkey already on this device', async () => {
		const begin = vi.fn(async () => ({ ceremony: 'r', publicKey: createOptions, expiresAt: '' }));
		const finish = vi.fn(async () => ({
			passkey: { id: 1, name: 'Laptop', createdAt: '', lastUsedAt: null, transports: [], backedUp: false }
		}));
		const create = vi.fn(async (_o?: CredentialCreationOptions) => cred);
		await passkeyRegister(
			{
				credentials: { get: vi.fn(), create },
				api: { passkeyRegisterBegin: begin, passkeyRegisterFinish: finish }
			},
			'Laptop',
			{
				password: 'pw'
			}
		);
		expect(begin).toHaveBeenCalledWith('Laptop', { password: 'pw' });
		expect(finish).toHaveBeenCalledWith('r', { id: 'Y3JlZA' });
		const arg = create.mock.calls[0][0] as CredentialCreationOptions;
		expect(arg.publicKey?.user.name).toBe('bobby');
		const dup = vi.fn(async () => Promise.reject(new DOMException('dup', 'InvalidStateError')));
		await expect(
			passkeyRegister(
				{
					credentials: { get: vi.fn(), create: dup },
					api: { passkeyRegisterBegin: begin, passkeyRegisterFinish: finish }
				},
				'x',
				{}
			)
		).rejects.toBeInstanceOf(PasskeyAlreadyHere);
	});
});
