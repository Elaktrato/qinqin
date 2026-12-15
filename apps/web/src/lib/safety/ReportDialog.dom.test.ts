import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/api/safety.ts', () => ({
	sendReport: vi.fn(),
	blockPerson: vi.fn()
}));

import * as api from '#lib/api/safety.ts';
import BlockDialog from './BlockDialog.svelte';
import ModerationDialog from './ModerationDialog.svelte';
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

// #329's rules in the #364 sheets (ReportSheet, BlockSheet, ModerateSheet boards): the same calls, the same limits.
describe('ReportDialog (the report sheet)', () => {
	it('says who reads it and that the reporter stays private; a reason is needed', async () => {
		const onclose = vi.fn();
		render(ReportDialog, {
			props: { target: { kind: 'user', id: 4 }, name: 'ben', groupId: 7, onclose },
			context: ctx.context
		});
		expect(screen.getByRole('dialog', { name: 'Report ben' })).toBeTruthy();
		expect(screen.getByText("The server's administrators and this group's admins read your report.")).toBeTruthy();
		expect(screen.getByText('The person you report is never told who reported them.')).toBeTruthy();
		const send = screen.getByRole('button', { name: 'Send report' }) as HTMLButtonElement;
		expect(send.disabled).toBe(true);
		await fireEvent.click(screen.getByRole('radio', { name: 'Harassment or bullying' }));
		await fireEvent.input(screen.getByRole('textbox', { name: 'What happened (optional)' }), {
			target: { value: '  Rude.  ' }
		});
		await fireEvent.click(screen.getByRole('switch', { name: /Also block ben/ }));
		await fireEvent.click(send);
		await waitFor(() => expect(onclose).toHaveBeenCalledWith({ sent: true, blocked: true }));
		expect(api.sendReport).toHaveBeenCalledWith({
			target: { kind: 'user', id: 4 },
			reason: 'harassment',
			note: 'Rude.',
			groupId: 7
		});
		expect(api.blockPerson).toHaveBeenCalledWith(4);
	});
	it('content: no block offer, the server-only note', async () => {
		render(ReportDialog, { props: { target: { kind: 'deck', id: 9 }, onclose: vi.fn() }, context: ctx.context });
		expect(screen.getByRole('dialog', { name: 'Report this content' })).toBeTruthy();
		expect(screen.queryByRole('switch')).toBeNull();
		expect(screen.getByText("The server's administrators read your report.")).toBeTruthy();
	});
	it('a failed send says so and keeps the sheet', async () => {
		vi.mocked(api.sendReport).mockRejectedValue(new Error('offline'));
		const onclose = vi.fn();
		render(ReportDialog, { props: { target: { kind: 'user', id: 4 }, onclose }, context: ctx.context });
		await fireEvent.click(screen.getByRole('radio', { name: 'Spam or advertising' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Send report' }));
		expect((await screen.findByRole('alert')).textContent).toContain('could not be sent');
		expect(onclose).not.toHaveBeenCalled();
	});
});

describe('BlockDialog (the block sheet)', () => {
	it('blocks silently; also reporting asks for a reason and sends the report with the group', async () => {
		const onclose = vi.fn();
		render(BlockDialog, { props: { userId: 5, name: 'sam', groupId: 3, onclose }, context: ctx.context });
		expect(screen.getByRole('dialog', { name: 'Block sam?' })).toBeTruthy();
		expect(screen.getByText('Blocking is silent: they are not told.')).toBeTruthy();
		await fireEvent.click(screen.getByRole('switch', { name: 'Also report sam to the admins' }));
		const block = screen.getByRole('button', { name: 'Block' }) as HTMLButtonElement;
		expect(block.disabled).toBe(true);
		await fireEvent.click(screen.getByRole('radio', { name: 'Spam or advertising' }));
		await fireEvent.click(block);
		await waitFor(() => expect(onclose).toHaveBeenCalledWith(true));
		expect(api.sendReport).toHaveBeenCalledWith({
			target: { kind: 'user', id: 5 },
			reason: 'spam',
			note: '',
			groupId: 3
		});
		expect(api.blockPerson).toHaveBeenCalledWith(5);
	});
	it('a plain block sends no report', async () => {
		const onclose = vi.fn();
		render(BlockDialog, { props: { userId: 5, name: 'sam', onclose }, context: ctx.context });
		await fireEvent.click(screen.getByRole('button', { name: 'Block' }));
		await waitFor(() => expect(onclose).toHaveBeenCalledWith(true));
		expect(api.sendReport).not.toHaveBeenCalled();
	});
});

describe('ModerationDialog (the moderate sheet)', () => {
	it('a warning sends the message and says it is logged', async () => {
		const onconfirm = vi.fn().mockResolvedValue(undefined);
		const onclose = vi.fn();
		render(ModerationDialog, { props: { action: 'warn', name: 'sam', onconfirm, onclose }, context: ctx.context });
		expect(screen.getByText('Everything here goes into the activity log.')).toBeTruthy();
		await fireEvent.input(screen.getByRole('textbox', { name: 'Message to sam (optional)' }), {
			target: { value: ' Be kind. ' }
		});
		await fireEvent.click(screen.getByRole('button', { name: 'Warn' }));
		await waitFor(() => expect(onclose).toHaveBeenCalled());
		expect(onconfirm).toHaveBeenCalledWith('Be kind.');
	});
	it('a suspension has no message', async () => {
		render(ModerationDialog, {
			props: { action: 'suspend', name: 'sam', onconfirm: vi.fn(), onclose: vi.fn() },
			context: ctx.context
		});
		expect(screen.queryByRole('textbox')).toBeNull();
	});
});
