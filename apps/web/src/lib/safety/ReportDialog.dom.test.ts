import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/api/safety.ts', () => ({
	sendReport: vi.fn(),
	blockPerson: vi.fn()
}));

import * as api from '#lib/api/safety.ts';
import ReportDialog from './ReportDialog.svelte';

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
	vi.mocked(api.sendReport).mockResolvedValue();
	vi.mocked(api.blockPerson).mockResolvedValue();
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('ReportDialog', () => {
	it('says who reads it and that the reporter stays private; a reason is needed', async () => {
		const onclose = vi.fn();
		render(ReportDialog, { props: { target: { kind: 'user', id: 4 }, name: 'ben', groupId: 7, onclose }, context: ctx.context });
		expect(screen.getByRole('dialog', { name: 'Report ben' })).toBeTruthy();
		expect(screen.getByText("The server's administrators and this group's admins read your report.")).toBeTruthy();
		expect(screen.getByText('The person you report is never told who reported them.')).toBeTruthy();
		const send = screen.getByRole('button', { name: 'Send report' }) as HTMLButtonElement;
		expect(send.disabled).toBe(true);
		await fireEvent.change(screen.getByRole('combobox', { name: 'Reason' }), { target: { value: 'harassment' } });
		await fireEvent.input(screen.getByRole('textbox', { name: 'What happened (optional)' }), { target: { value: '  Rude.  ' } });
		await fireEvent.click(screen.getByRole('checkbox', { name: 'Also block ben' }));
		await fireEvent.click(send);
		await waitFor(() => expect(onclose).toHaveBeenCalledWith({ sent: true, blocked: true }));
		expect(api.sendReport).toHaveBeenCalledWith({ target: { kind: 'user', id: 4 }, reason: 'harassment', note: 'Rude.', groupId: 7 });
		expect(api.blockPerson).toHaveBeenCalledWith(4);
	});
	it('content: no block offer, the server-only note', async () => {
		render(ReportDialog, { props: { target: { kind: 'deck', id: 9 }, onclose: vi.fn() }, context: ctx.context });
		expect(screen.getByRole('dialog', { name: 'Report this content' })).toBeTruthy();
		expect(screen.queryByRole('checkbox')).toBeNull();
		expect(screen.getByText("The server's administrators read your report.")).toBeTruthy();
	});
	it('a failed send says so and keeps the dialog', async () => {
		vi.mocked(api.sendReport).mockRejectedValue(new Error('offline'));
		const onclose = vi.fn();
		render(ReportDialog, { props: { target: { kind: 'user', id: 4 }, onclose }, context: ctx.context });
		await fireEvent.change(screen.getByRole('combobox', { name: 'Reason' }), { target: { value: 'spam' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Send report' }));
		expect((await screen.findByRole('alert')).textContent).toContain('could not be sent');
		expect(onclose).not.toHaveBeenCalled();
	});
});
