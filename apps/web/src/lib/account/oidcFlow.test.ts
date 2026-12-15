import { describe, expect, it, vi } from 'vitest';
import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import {
	finishProviderFlow,
	goToProvider,
	OIDC_FLOW_KEY,
	oidcErrorKey,
	providerButtons,
	readOidcFragment,
	type FlowStorage
} from './oidcFlow';

const fixture = JSON.parse(
	readFileSync(join(__dirname, '../../../../../docs/contracts/auth/oidc.json'), 'utf8')
) as Record<string, { status: number; body?: Record<string, unknown> }>;

function memory(): FlowStorage & { data: Map<string, string> } {
	const data = new Map<string, string>();
	return {
		data,
		getItem: (k) => data.get(k) ?? null,
		setItem: (k, v) => void data.set(k, v),
		removeItem: (k) => void data.delete(k)
	};
}

describe('readOidcFragment', () => {
	it('reads a handoff or an error code and nothing else', () => {
		expect(readOidcFragment('#oidc=abc')).toEqual({ handoff: 'abc', error: null });
		expect(readOidcFragment('#oidc-error=token_invalid')).toEqual({ handoff: null, error: 'token_invalid' });
		expect(readOidcFragment('#invite=x')).toEqual({ handoff: null, error: null });
		expect(readOidcFragment('')).toEqual({ handoff: null, error: null });
	});
});

describe('oidcErrorKey', () => {
	it('maps every callback error code, and an unknown one to the generic text', () => {
		expect(oidcErrorKey('flow_expired')).toBe('auth.oidc.error.expired');
		expect(oidcErrorKey('cancelled')).toBe('auth.oidc.error.cancelled');
		expect(oidcErrorKey('provider_error')).toBe('auth.oidc.error.provider');
		expect(oidcErrorKey('token_invalid')).toBe('auth.oidc.error.invalid');
		expect(oidcErrorKey('busy')).toBe('auth.oidc.error.busy');
		expect(oidcErrorKey('something_new')).toBe('auth.oidc.error.invalid');
	});
	it('covers the codes the contract lists', () => {
		const doc = String((fixture as unknown as { _doc: string })._doc);
		for (const code of ['flow_expired', 'cancelled', 'provider_error', 'token_invalid', 'busy']) {
			expect(doc).toContain(code);
		}
	});
});

describe('providerButtons', () => {
	it('shows the providers in a browser, none in the Android shell or without options', () => {
		const providers = [{ slug: 'kc', name: 'Keycloak' }];
		expect(providerButtons({ providers }, false)).toEqual(providers);
		expect(providerButtons({ providers }, true)).toEqual([]);
		expect(providerButtons(null, false)).toEqual([]);
		expect(providerButtons({}, false)).toEqual([]);
	});
});

describe('goToProvider and finishProviderFlow', () => {
	it('keeps the binding for the return, sends the browser away, and completes once', async () => {
		const storage = memory();
		const start = fixture.start.body as { url: string; binding: string; expiresAt: string };
		const assign = vi.fn();
		await goToProvider(() => Promise.resolve(start), { kind: 'link', slug: 'kc' }, { storage, assign });
		expect(assign).toHaveBeenCalledWith(start.url);
		expect(JSON.parse(storage.data.get(OIDC_FLOW_KEY)!)).toEqual({
			binding: start.binding,
			pending: { kind: 'link', slug: 'kc' }
		});

		const complete = vi.fn().mockResolvedValue(fixture.complete_linked.body);
		const out = await finishProviderFlow('#oidc=h1', storage, complete);
		expect(complete).toHaveBeenCalledWith('h1', start.binding);
		expect(out).toEqual({
			kind: 'done',
			result: fixture.complete_linked.body,
			pending: { kind: 'link', slug: 'kc' }
		});
		expect(storage.data.has(OIDC_FLOW_KEY)).toBe(false);
	});

	it('does nothing without a fragment and says why when the binding is gone', async () => {
		const storage = memory();
		const complete = vi.fn();
		expect(await finishProviderFlow('', storage, complete)).toBeNull();
		expect(await finishProviderFlow('#oidc=h1', storage, complete)).toEqual({
			kind: 'error',
			key: 'auth.oidc.error.elsewhere'
		});
		expect(complete).not.toHaveBeenCalled();
	});

	it('turns a callback error into its text and forgets the flow', async () => {
		const storage = memory();
		storage.setItem(OIDC_FLOW_KEY, JSON.stringify({ binding: 'b' }));
		expect(await finishProviderFlow('#oidc-error=cancelled', storage, vi.fn())).toEqual({
			kind: 'error',
			key: 'auth.oidc.error.cancelled'
		});
		expect(storage.data.has(OIDC_FLOW_KEY)).toBe(false);
	});

	it('survives storage that throws (private mode)', async () => {
		const broken: FlowStorage = {
			getItem: () => {
				throw new Error('denied');
			},
			setItem: () => {
				throw new Error('denied');
			},
			removeItem: () => undefined
		};
		const assign = vi.fn();
		await expect(
			goToProvider(() => Promise.resolve({ url: 'u', binding: 'b', expiresAt: '' }), null, {
				storage: broken,
				assign
			})
		).rejects.toThrow();
		expect(assign).not.toHaveBeenCalled();
		expect(await finishProviderFlow('#oidc=h', broken, vi.fn())).toEqual({
			kind: 'error',
			key: 'auth.oidc.error.elsewhere'
		});
	});
});
