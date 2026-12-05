import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import fx from '../../../../../docs/contracts/safety/safety.json';

vi.mock('#lib/api/safety.ts', () => ({
	listReports: vi.fn(),
	actOnReport: vi.fn()
}));

import * as api from '#lib/api/safety.ts';
import type { Report } from '#lib/api/safety.ts';
import ReportsQueue from './ReportsQueue.svelte';

let ctx: TestContext = testContext();
const server = () => structuredClone(fx.serverQueue.reports) as Report[];
const group = () => structuredClone(fx.groupQueue.reports) as Report[];

beforeEach(() => {
	ctx = testContext();
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('ReportsQueue', () => {
	it("the server's queue names the reporter and offers disabling the account", async () => {
		vi.mocked(api.listReports).mockResolvedValue(server());
		render(ReportsQueue, { props: { scope: { kind: 'server' } }, context: ctx.context });
		expect(await screen.findByText('by ann', { exact: false })).toBeTruthy();
		expect(screen.getByText('Rude to cat.')).toBeTruthy();
		expect(screen.getByRole('button', { name: 'Disable account: ben' })).toBeTruthy();
		expect(screen.queryByRole('button', { name: 'Hide: ben' })).toBeNull();
		expect(api.listReports).toHaveBeenCalledWith({ kind: 'server' }, 'open');
	});
	it("a group's queue never names the reporter and cannot disable accounts", async () => {
		vi.mocked(api.listReports).mockResolvedValue(group());
		render(ReportsQueue, { props: { scope: { kind: 'group', groupId: 7 } }, context: ctx.context });
		await screen.findByText('Rude to cat.');
		expect(screen.queryByText('by ', { exact: false })).toBeNull();
		expect(screen.queryByRole('button', { name: 'Disable account: ben' })).toBeNull();
	});
	it('dismissing closes the report; warning asks for a message first', async () => {
		vi.mocked(api.listReports).mockResolvedValue(group());
		const closed = { ...group()[0], status: 'closed' as const, resolution: 'dismiss' };
		vi.mocked(api.actOnReport).mockResolvedValue(closed);
		render(ReportsQueue, { props: { scope: { kind: 'group', groupId: 7 } }, context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Warn: ben' }));
		const dialog = await screen.findByRole('dialog', { name: 'Warn ben' });
		expect(dialog.textContent).toContain('never see who reported');
		// The moderate sheet (#364): closed with its own close button.
		await fireEvent.click(within(dialog).getByRole('button', { name: 'Close' }));
		await waitFor(() => expect(screen.queryByRole('dialog', { name: 'Warn ben' })).toBeNull());
		await fireEvent.click(screen.getByRole('button', { name: 'Dismiss: ben' }));
		await waitFor(() => expect(api.actOnReport).toHaveBeenCalledWith({ kind: 'group', groupId: 7 }, 5, 'dismiss', ''));
		await screen.findByText('No open reports.');
	});
});
