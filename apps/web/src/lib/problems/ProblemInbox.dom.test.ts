// Server admin → Problem reports: opening a new report marks it seen, Save sends the status, the issue's address and
// the note, an address that is not https is refused before anything is sent, and a new reader key is shown once.
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/api/client.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/api/client.ts')>()),
	api: vi.fn()
}));

import { api } from '#lib/api/client.ts';
import ProblemInbox from './ProblemInbox.svelte';
import { confirmWithPassword } from '#lib/admin/testing/confirm.ts';

let ctx: TestContext = testContext();
let patches: { url: string; body: Record<string, unknown> }[] = [];
let keyBodies: Record<string, unknown>[] = [];
const FAKE_KEY = 'qq_prk_' + 'cd'.repeat(32);

const item = (status: string) => ({
	report: {
		id: 4,
		kind: 'bug',
		summary: 'The grammar page goes blank',
		details: 'I opened a lesson.',
		diagnostics: {
			version: 'v1',
			client: 'web',
			platform: 'Firefox 133 / Windows',
			screen: '1280x720',
			language: 'en',
			studyLanguage: 'zh',
			online: true,
			installed: false,
			errors: []
		},
		status,
		issueUrl: null,
		note: '',
		createdAt: '2026-12-17T09:00:00Z',
		updatedAt: '2026-12-17T09:00:00Z'
	},
	reporter: { id: 2, name: 'ann' }
});

beforeEach(() => {
	ctx = testContext();
	patches = [];
	keyBodies = [];
	vi.mocked(api).mockImplementation((async (
		url: string,
		opts?: { method?: string; body?: Record<string, unknown> }
	) => {
		if (url.startsWith('/api/admin/problem-reports?')) return { reports: [item('new')] };
		if (url === '/api/admin/problem-reports/4' && opts?.method === 'PATCH') {
			patches.push({ url, body: opts.body ?? {} });
			return { report: item(String(opts.body?.status ?? 'seen')) };
		}
		if (url === '/api/admin/problem-reports/keys' && opts?.method === 'POST') {
			keyBodies.push(opts.body ?? {});
			return {
				key: FAKE_KEY,
				info: {
					id: 1,
					name: opts.body?.name,
					hint: 'cdcdcd',
					createdAt: '2026-12-17T09:00:00Z',
					lastUsedAt: null
				}
			};
		}
		if (url === '/api/admin/problem-reports/keys') return { keys: [] };
		throw new Error(`unexpected ${url}`);
	}) as never);
});

afterEach(() => {
	cleanup();
	vi.mocked(api).mockReset();
});

describe('ProblemInbox', () => {
	it('marks an opened report seen and saves its issue', async () => {
		render(ProblemInbox, { context: ctx.context });
		const head = await screen.findByRole('button', { name: /The grammar page goes blank/ });
		expect(screen.getByText(/from ann/)).toBeTruthy();
		await fireEvent.click(head);
		await waitFor(() =>
			expect(patches).toEqual([{ url: '/api/admin/problem-reports/4', body: { status: 'seen' } }])
		);
		expect(screen.getByText('I opened a lesson.')).toBeTruthy();
		expect(screen.getByText(/Firefox 133 \/ Windows/)).toBeTruthy();

		const address = screen.getByLabelText('Issue address');
		await fireEvent.input(address, { target: { value: 'javascript:alert(1)' } });
		expect(screen.getByText('Enter an https address, or leave it empty.')).toBeTruthy();
		expect((screen.getByRole('button', { name: 'Save' }) as HTMLButtonElement).disabled).toBe(true);

		await fireEvent.input(address, { target: { value: 'https://github.com/o/r/issues/7' } });
		await fireEvent.change(screen.getByLabelText('Status'), { target: { value: 'filed' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Save' }));
		await waitFor(() => expect(patches).toHaveLength(2));
		expect(patches[1].body).toEqual({ status: 'filed', issueUrl: 'https://github.com/o/r/issues/7', note: '' });
	});

	it('shows a new reader key once, after the administrator confirms', async () => {
		render(ProblemInbox, { context: ctx.context });
		await fireEvent.input(await screen.findByLabelText('Name of a new key'), { target: { value: 'Issue bot' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Make a key' }));
		expect(keyBodies).toEqual([]);
		await confirmWithPassword('Make the reader key “Issue bot”?', 'Make a key');
		expect(((await screen.findByLabelText('Key')) as HTMLInputElement).value).toBe(FAKE_KEY);
		expect(screen.getByText('Issue bot')).toBeTruthy();
		expect(keyBodies).toEqual([{ name: 'Issue bot', currentPassword: 'own-pw' }]);
	});
});
