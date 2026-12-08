// The AdminConfirm class (#367 part 2): an action that stays on its page offers no linked-account way; a run that
// throws ActionFailed shows its own sentence; Cancel tells the action.
import { describe, expect, it, vi } from 'vitest';

vi.mock('#lib/api/oidc.ts', () => ({
	listLinkedAccounts: vi.fn().mockResolvedValue({
		available: true,
		providers: [{ slug: 'kc', name: 'Keycloak' }],
		links: [{ id: 1, providerId: 1, slug: 'kc', name: 'Keycloak', email: null, createdAt: '', lastUsedAt: null }],
		hasPassword: true,
		passkeys: 0
	}),
	startProviderConfirm: vi.fn()
}));

import { ActionFailed, AdminConfirm, type AdminAction } from './adminConfirm.svelte.ts';

const action = (over: Partial<AdminAction> = {}): AdminAction => ({
	id: 'x',
	title: 'T',
	confirmLabel: 'Go',
	reauth: true,
	failed: 'It failed.',
	run: async () => {},
	...over
});

async function ready(): Promise<AdminConfirm> {
	const c = new AdminConfirm({ here: () => '/settings?tab=admin&section=email', mfa: () => ({ totp: false }) });
	await vi.waitFor(() => expect(c.person.linked).toHaveLength(1));
	return c;
}

describe('AdminConfirm', () => {
	it('offers the linked account, except for an action that stays on its page', async () => {
		const c = await ready();
		c.ask(action());
		expect(c.offer?.providers.map((p) => p.slug)).toEqual(['kc']);
		c.ask(action({ staysOnPage: true }));
		expect(c.offer?.providers).toEqual([]);
		expect(c.offer?.password).toBe(true);
	});

	it('shows the sentence an action gives with ActionFailed, and tells the action about a cancel', async () => {
		const c = await ready();
		const oncancel = vi.fn();
		c.ask(
			action({
				oncancel,
				run: async () => {
					throw new ActionFailed('A user name needs a password.');
				}
			})
		);
		expect(await c.confirm({ kind: 'password', password: 'pw' })).toBe(false);
		expect(c.error).toBe('A user name needs a password.');
		c.cancel();
		expect(oncancel).toHaveBeenCalledOnce();
		expect(c.open).toBe(false);
	});

	it('a plain confirmation offers nothing to type', async () => {
		const c = await ready();
		c.ask(action({ reauth: false }));
		expect(c.offer).toBeNull();
	});
});
