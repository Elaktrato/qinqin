// Settings → Report a problem: the form sends the kind, the summary, the person's words and, only while "Attach app
// details" is on, the diagnostics; the list under it shows the person's own reports with their status and issue.
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/api/client.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/api/client.ts')>()),
	api: vi.fn()
}));

import { api } from '#lib/api/client.ts';
import ReportProblem from './ReportProblem.svelte';

let ctx: TestContext = testContext();
let sent: Record<string, unknown>[] = [];
let nextId = 9;
const own = (id: number, extra: Record<string, unknown> = {}) => ({
	id,
	kind: 'bug',
	summary: `report ${id}`,
	status: 'new',
	issueUrl: null,
	createdAt: '2026-12-17T09:00:00Z',
	...extra
});

beforeEach(() => {
	ctx = testContext();
	sent = [];
	nextId = 9;
	sessionStorage.clear();
	vi.mocked(api).mockImplementation((async (
		url: string,
		opts?: { method?: string; body?: Record<string, unknown> }
	) => {
		if (url === '/api/problem-reports' && opts?.method === 'POST') {
			sent.push(opts.body ?? {});
			return { report: own(nextId++, { summary: opts.body?.summary }) };
		}
		if (url === '/api/problem-reports') {
			return { reports: [own(1, { status: 'filed', issueUrl: 'https://github.com/o/r/issues/5' })] };
		}
		throw new Error(`unexpected ${url}`);
	}) as never);
});

afterEach(() => {
	cleanup();
	vi.mocked(api).mockReset();
});

describe('ReportProblem', () => {
	it('lists the own reports with the issue', async () => {
		render(ReportProblem, { context: ctx.context });
		const link = await screen.findByRole('link', { name: 'Open the issue' });
		expect(link.getAttribute('href')).toBe('https://github.com/o/r/issues/5');
		expect(screen.getByText(/Filed as an issue/)).toBeTruthy();
	});

	it('sends the diagnostics only while attached', async () => {
		render(ReportProblem, { context: ctx.context });
		const send = screen.getByRole('button', { name: 'Send report' });
		expect((send as HTMLButtonElement).disabled).toBe(true);
		await fireEvent.input(screen.getByLabelText('Summary'), { target: { value: 'The page goes blank' } });
		await fireEvent.click(send);
		await waitFor(() => expect(sent).toHaveLength(1));
		expect(sent[0]).toMatchObject({ kind: 'bug', summary: 'The page goes blank', details: '' });
		expect(sent[0].diagnostics).toMatchObject({ client: 'web', language: 'en', errors: [] });
		expect(await screen.findByText('Thank you. Your report was sent.')).toBeTruthy();
		expect(screen.getByText('The page goes blank')).toBeTruthy();

		await fireEvent.click(screen.getByRole('switch', { name: /Attach app details/ }));
		await fireEvent.input(screen.getByLabelText('Summary'), { target: { value: 'Another' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Send report' }));
		await waitFor(() => expect(sent).toHaveLength(2));
		expect(sent[1].diagnostics).toBeNull();
	});
});
