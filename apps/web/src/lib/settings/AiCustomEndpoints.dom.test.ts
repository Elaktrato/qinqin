// Server admin → AI (#367, AdminAI board): the shared endpoints, their edit form, and removing one through the confirm
// sheet with the administrator's re-authentication (every person's key for it goes too).
import { testContext, testUser } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { ProviderInfo, ProvidersResponse } from '#lib/api/ai.ts';

vi.mock('#lib/api/ai.ts', () => ({
	getAiProviders: vi.fn(),
	createCustomProvider: vi.fn(),
	updateCustomProvider: vi.fn(),
	deleteCustomProvider: vi.fn()
}));
vi.mock('#lib/api/oidc.ts', () => ({
	listLinkedAccounts: vi
		.fn()
		.mockResolvedValue({ available: true, providers: [], links: [], hasPassword: true, passkeys: 0 }),
	startProviderConfirm: vi.fn()
}));

import * as ai from '#lib/api/ai.ts';
import { ApiError } from '#lib/api/client.ts';
import { confirmWithPassword } from '#lib/admin/testing/confirm.ts';
import { primaryActions } from '#lib/ui/testing/primary.ts';
import AiCustomEndpoints from './AiCustomEndpoints.svelte';

const m = vi.mocked(ai);
const CUSTOM: ProviderInfo = {
	id: 'custom-abcdefghij',
	name: 'Company gateway',
	kind: 'openai',
	custom: true,
	host: 'llm.example.com',
	keyRequired: false,
	defaultModel: 'llama3',
	models: [{ id: 'llama3', label: 'llama3' }],
	structured: 'json_object',
	vision: true
};
const providers = (over: Partial<ProvidersResponse> = {}): ProvidersResponse => ({
	providers: [CUSTOM],
	canManageCustom: true,
	privateAllowed: false,
	...over
});

let ctx = testContext();
beforeEach(() => {
	ctx = testContext();
	ctx.app.auth.set({
		token: 't',
		user: testUser({ id: 1, username: 'owner', admin: true, mfa: { totp: false } } as never)
	});
	m.getAiProviders.mockResolvedValue(providers());
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

const show = () => render(AiCustomEndpoints, { context: ctx.context });

async function fillNew(): Promise<void> {
	await fireEvent.input(await screen.findByLabelText('Name'), { target: { value: 'Local' } });
	await fireEvent.input(screen.getByLabelText('Base URL'), { target: { value: 'https://llm.example.com/v1' } });
	await fireEvent.input(screen.getByLabelText('Default model'), { target: { value: 'llama3' } });
}

describe('Server admin → AI', () => {
	it('lists the endpoints and has one primary, Add endpoint', async () => {
		show();
		expect(await screen.findByRole('heading', { name: 'Custom endpoints' })).toBeTruthy();
		expect(screen.getByRole('button', { name: /^Company gateway/ })).toBeTruthy();
		expect(primaryActions(document.body).map((b) => b.textContent?.trim())).toEqual(['Add endpoint']);
	});

	it('says so when the server does not allow custom endpoints', async () => {
		m.getAiProviders.mockResolvedValue(providers({ canManageCustom: false }));
		show();
		expect(await screen.findByText('Custom endpoints are off')).toBeTruthy();
		expect(screen.queryByLabelText('Base URL')).toBeNull();
	});

	it('creating an endpoint sends the form and reloads', async () => {
		show();
		await fillNew();
		await fireEvent.click(screen.getByRole('switch', { name: 'Reads photos' }));
		m.createCustomProvider.mockResolvedValue(CUSTOM);
		await fireEvent.click(screen.getByRole('button', { name: 'Add endpoint' }));
		await waitFor(() =>
			expect(m.createCustomProvider).toHaveBeenCalledWith({
				name: 'Local',
				baseUrl: 'https://llm.example.com/v1',
				defaultModel: 'llama3',
				vision: true,
				keyRequired: true,
				structured: 'json_object'
			})
		);
		await waitFor(() => expect(m.getAiProviders).toHaveBeenCalledTimes(2));
	});

	it('a transcription model is sent when one is given (#430)', async () => {
		show();
		await fillNew();
		await fireEvent.input(screen.getByLabelText('Transcription model (optional)'), {
			target: { value: ' Systran/faster-whisper-small ' }
		});
		m.createCustomProvider.mockResolvedValue(CUSTOM);
		await fireEvent.click(screen.getByRole('button', { name: 'Add endpoint' }));
		await waitFor(() =>
			expect(m.createCustomProvider).toHaveBeenCalledWith(
				expect.objectContaining({ hearingModel: 'Systran/faster-whisper-small' })
			)
		);
	});

	it('a failed reload after a successful creation is not reported as a failure', async () => {
		show();
		await fillNew();
		m.createCustomProvider.mockResolvedValue(CUSTOM);
		m.getAiProviders.mockRejectedValue(new Error('offline'));
		await fireEvent.click(screen.getByRole('button', { name: 'Add endpoint' }));
		await waitFor(() => expect(screen.getByText(/Endpoint added/)).toBeTruthy());
		expect(screen.queryByText(/Something went wrong/)).toBeNull();
		expect(screen.getByText(/could not refresh the list/i)).toBeTruthy();
		expect((screen.getByLabelText('Name') as HTMLInputElement).value).toBe('');
	});

	it('endpoint_blocked is linked to the URL field', async () => {
		show();
		await fillNew();
		const url = screen.getByLabelText('Base URL') as HTMLInputElement;
		await fireEvent.input(url, { target: { value: 'http://169.254.169.254/v1' } });
		m.createCustomProvider.mockRejectedValue(
			new ApiError(422, JSON.stringify({ error: 'endpoint_blocked', message: 'That address is never allowed.' }))
		);
		await fireEvent.click(screen.getByRole('button', { name: 'Add endpoint' }));
		const msg = await screen.findByText('That address is not allowed.');
		expect(url.getAttribute('aria-describedby')).toContain(msg.id);
		expect(url.getAttribute('aria-invalid')).toBe('true');
	});

	it('removing an endpoint re-authenticates through the confirm sheet', async () => {
		m.deleteCustomProvider.mockResolvedValue(undefined);
		show();
		await fireEvent.click(await screen.findByRole('button', { name: /^Company gateway/ }));
		await fireEvent.click(screen.getByRole('button', { name: 'Remove Company gateway endpoint' }));
		await confirmWithPassword('Remove the Company gateway endpoint?', 'Remove');
		await waitFor(() =>
			expect(m.deleteCustomProvider).toHaveBeenCalledWith('custom-abcdefghij', { currentPassword: 'own-pw' })
		);
		await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
	});
});
