// Server admin → AI (#342): the server's own key (saved and removed through the confirm sheet with the
// administrator's re-authentication) and the monthly budgets with this month's spending.
import { testContext, testUser } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { ProviderInfo } from '#lib/api/ai.ts';
import type { AIBudgets, ServerAIAdmin } from '#lib/api/aiServer.ts';

vi.mock('#lib/api/ai.ts', () => ({ getAiProviders: vi.fn(), getAiStatus: vi.fn() }));
vi.mock('#lib/api/aiServer.ts', () => ({
	getServerAI: vi.fn(),
	putServerAI: vi.fn(),
	deleteServerAI: vi.fn(),
	getAIBudgets: vi.fn(),
	setAIBudget: vi.fn()
}));
vi.mock('#lib/api/groups.ts', () => ({ adminGroups: vi.fn().mockResolvedValue([{ id: 2, name: 'Class 3B' }]) }));
vi.mock('#lib/api/adminUsers.ts', () => ({ listUsers: vi.fn().mockResolvedValue([{ id: 5, username: 'alice' }]) }));
vi.mock('#lib/api/oidc.ts', () => ({
	listLinkedAccounts: vi
		.fn()
		.mockResolvedValue({ available: true, providers: [], links: [], hasPassword: true, passkeys: 0 }),
	startProviderConfirm: vi.fn()
}));

import * as ai from '#lib/api/ai.ts';
import * as srv from '#lib/api/aiServer.ts';
import { ApiError } from '#lib/api/client.ts';
import { confirmWithPassword } from './testing/confirm';
import AiServerAdmin from './AiServerAdmin.svelte';

const m = vi.mocked(ai);
const s = vi.mocked(srv);

const ANTHROPIC: ProviderInfo = {
	id: 'anthropic',
	name: 'Anthropic',
	kind: 'anthropic',
	custom: false,
	keyRequired: true,
	defaultModel: 'claude-haiku-5-5',
	models: [{ id: 'claude-haiku-5-5', label: 'Haiku' }],
	structured: 'json_schema',
	vision: true
};
const SPENT = { calls: 0, inputTokens: 0, outputTokens: 0 };
const NONE: ServerAIAdmin = {
	key: null,
	providerName: '',
	usable: false,
	reason: 'no_key',
	month: '2026-12',
	spent: SPENT
};
const STORED: ServerAIAdmin = {
	key: {
		provider: 'anthropic',
		hint: '…wxyz',
		model: 'claude-haiku-5-5',
		state: 'ok',
		createdAt: '2026-12-01T09:00:00Z',
		updatedAt: '2026-12-01T09:00:00Z'
	},
	providerName: 'Anthropic',
	usable: true,
	reason: '',
	month: '2026-12',
	spent: SPENT
};
const BUDGETS: AIBudgets = {
	server: { calls: 100, tokens: null },
	total: { calls: null, tokens: null },
	groups: [],
	users: [],
	month: '2026-12',
	resetsAt: '2027-01-01T00:00:00Z',
	nearShare: 0.9,
	spent: {
		total: { calls: 30, inputTokens: 25000, outputTokens: 6000 },
		people: [
			{
				id: 5,
				name: 'alice',
				spent: { calls: 30, inputTokens: 25000, outputTokens: 6000 },
				limits: { calls: 100, tokens: 0 }
			}
		],
		groups: []
	}
};

let ctx = testContext();
beforeEach(() => {
	ctx = testContext();
	ctx.app.auth.set({
		token: 't',
		user: testUser({ id: 1, username: 'owner', admin: true, mfa: { totp: false } } as never)
	});
	m.getAiProviders.mockResolvedValue({ providers: [ANTHROPIC], canManageCustom: true, privateAllowed: false });
	s.getServerAI.mockResolvedValue(NONE);
	s.getAIBudgets.mockResolvedValue(BUDGETS);
	m.getAiStatus.mockResolvedValue({ available: false, reason: 'no_key' } as never);
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

const show = () => render(AiServerAdmin, { context: ctx.context });

describe('Server admin → AI for everyone', () => {
	it('stores a key after the administrator confirms, never showing it back', async () => {
		s.putServerAI.mockResolvedValue(STORED);
		show();
		expect(await screen.findByTestId('ai-server-none')).toBeTruthy();
		await fireEvent.change(screen.getByLabelText('Provider'), { target: { value: 'anthropic' } });
		expect((screen.getByLabelText('Model') as HTMLInputElement).value).toBe('claude-haiku-5-5');
		const save = screen.getByRole('button', { name: 'Save key' }) as HTMLButtonElement;
		expect(save.disabled).toBe(true);
		await fireEvent.input(screen.getByLabelText('API key'), { target: { value: 'sk-ant-0123456789abcdefghij' } });
		await fireEvent.click(save);
		await confirmWithPassword('Use Anthropic for everyone?', 'Save key');
		await waitFor(() =>
			expect(s.putServerAI).toHaveBeenCalledWith(
				{ provider: 'anthropic', key: 'sk-ant-0123456789abcdefghij', model: 'claude-haiku-5-5' },
				{ currentPassword: 'own-pw' }
			)
		);
		expect(await screen.findByText('Key saved.')).toBeTruthy();
		expect(screen.getByText('key …wxyz · claude-haiku-5-5')).toBeTruthy();
		expect((screen.getByLabelText('API key') as HTMLInputElement).value).toBe('');
	});

	it("asks the administrator's own AI status again after a save and a removal, so features follow at once", async () => {
		s.putServerAI.mockResolvedValue(STORED);
		s.deleteServerAI.mockResolvedValue();
		s.getServerAI.mockResolvedValueOnce(NONE).mockResolvedValue(NONE);
		expect(await ctx.session.ai.whenSettled()).toBe(false);
		m.getAiStatus.mockResolvedValue({ available: true, reason: '', source: 'server' } as never);
		show();
		await fireEvent.change(await screen.findByLabelText('Provider'), { target: { value: 'anthropic' } });
		await fireEvent.input(screen.getByLabelText('API key'), { target: { value: 'sk-ant-0123456789abcdefghij' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Save key' }));
		await confirmWithPassword('Use Anthropic for everyone?', 'Save key');
		await waitFor(() => expect(ctx.session.ai.available).toBe(true));
		m.getAiStatus.mockResolvedValue({ available: false, reason: 'no_key' } as never);
		await fireEvent.click(await screen.findByRole('button', { name: 'Remove key' }));
		await confirmWithPassword("Remove the server's AI key?", 'Remove');
		await waitFor(() => expect(s.deleteServerAI).toHaveBeenCalled());
		await waitFor(() => expect(ctx.session.ai.available).toBe(false));
		expect(m.getAiStatus).toHaveBeenCalledTimes(3);
	});

	it('shows a refused key in the sheet in the AI words', async () => {
		s.putServerAI.mockRejectedValue(
			new ApiError(422, JSON.stringify({ error: 'key_rejected', message: 'The provider rejected the key.' }))
		);
		show();
		await fireEvent.change(await screen.findByLabelText('Provider'), { target: { value: 'anthropic' } });
		await fireEvent.input(screen.getByLabelText('API key'), { target: { value: 'sk-ant-0123456789abcdefghij' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Save key' }));
		const sheet = await confirmWithPassword('Use Anthropic for everyone?', 'Save key');
		expect(await within(sheet).findByText(/rejected/i)).toBeTruthy();
	});

	it('a wrong password stays the refusal of the confirm sheet', async () => {
		s.putServerAI.mockRejectedValue(
			new ApiError(401, JSON.stringify({ error: 'wrong_password', message: 'Wrong password.' }))
		);
		show();
		await fireEvent.change(await screen.findByLabelText('Provider'), { target: { value: 'anthropic' } });
		await fireEvent.input(screen.getByLabelText('API key'), { target: { value: 'sk-ant-0123456789abcdefghij' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Save key' }));
		const sheet = await confirmWithPassword('Use Anthropic for everyone?', 'Save key');
		expect(await within(sheet).findByText('Your password is wrong.')).toBeTruthy();
		expect(within(sheet).queryByText(/AI calls for this hour/)).toBeNull();
	});

	it('removes the stored key after the administrator confirms', async () => {
		s.getServerAI.mockResolvedValueOnce(STORED).mockResolvedValue(NONE);
		s.deleteServerAI.mockResolvedValue();
		show();
		await fireEvent.click(await screen.findByRole('button', { name: 'Remove key' }));
		await confirmWithPassword("Remove the server's AI key?", 'Remove');
		await waitFor(() => expect(s.deleteServerAI).toHaveBeenCalledWith({ currentPassword: 'own-pw' }));
		expect(await screen.findByText('Key removed.')).toBeTruthy();
	});

	it('lists the budgets and the spending, and saves a budget', async () => {
		s.setAIBudget.mockResolvedValue({ limits: { calls: 50, tokens: null } });
		show();
		expect(await screen.findByText('Calls 100')).toBeTruthy();
		const people = await screen.findByTestId('ai-spent-people');
		expect(within(people).getByText('30 calls · 31,000 tokens')).toBeTruthy();
		expect(within(people).getByText('Limit: 100 calls · no token limit')).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: /Default per person/ }));
		const form = screen.getByTestId('ai-budget-form-server');
		await fireEvent.input(within(form).getByLabelText('Calls per month'), { target: { value: '1.5' } });
		await fireEvent.click(within(form).getByRole('button', { name: 'Save budget' }));
		expect(within(form).getByText('Enter a whole number, or leave it empty.')).toBeTruthy();
		await fireEvent.input(within(form).getByLabelText('Calls per month'), { target: { value: '50' } });
		await fireEvent.click(within(form).getByRole('button', { name: 'Save budget' }));
		await waitFor(() =>
			expect(s.setAIBudget).toHaveBeenCalledWith({ scope: 'server' }, { calls: 50, tokens: null })
		);
		expect(await screen.findByText('Budget saved.')).toBeTruthy();
	});

	it('a new scope for an added budget starts with nobody chosen', async () => {
		show();
		await fireEvent.change(await screen.findByLabelText('Which'), { target: { value: '2' } });
		expect(screen.getByTestId('ai-budget-form-add')).toBeTruthy();
		await fireEvent.change(screen.getByLabelText('Add a budget for'), { target: { value: 'user' } });
		expect(screen.queryByTestId('ai-budget-form-add')).toBeNull();
		expect((screen.getByLabelText('Which') as HTMLSelectElement).value).toBe('');
	});

	it('switching the provider clears a typed key', async () => {
		m.getAiProviders.mockResolvedValue({
			providers: [ANTHROPIC, { ...ANTHROPIC, id: 'openai', name: 'OpenAI', defaultModel: 'gpt-x' }],
			canManageCustom: true,
			privateAllowed: false
		});
		show();
		await fireEvent.change(await screen.findByLabelText('Provider'), { target: { value: 'anthropic' } });
		await fireEvent.input(screen.getByLabelText('API key'), { target: { value: 'sk-ant-0123456789abcdefghij' } });
		await fireEvent.change(screen.getByLabelText('Provider'), { target: { value: 'openai' } });
		expect((screen.getByLabelText('API key') as HTMLInputElement).value).toBe('');
		expect((screen.getByLabelText('Model') as HTMLInputElement).value).toBe('gpt-x');
	});
});
