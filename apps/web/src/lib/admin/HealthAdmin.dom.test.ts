import { testContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import fixture from '../../../../../docs/contracts/health/report.json';
import type { HealthAnswer, RepairAnswer } from '#lib/api/adminHealth.ts';

vi.mock('#lib/api/adminHealth.ts', () => ({ getHealth: vi.fn(), runRepair: vi.fn() }));
import * as api from '#lib/api/adminHealth.ts';
import HealthAdmin from './HealthAdmin.svelte';

const answer = structuredClone(fixture.answer) as unknown as HealthAnswer;

afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('HealthAdmin', () => {
	it('shows the summary, what needs attention with its fix, and the passed checks folded away', async () => {
		vi.mocked(api.getHealth).mockResolvedValue(answer);
		render(HealthAdmin, { context: testContext().context });
		expect(await screen.findByTestId('health-summary')).toHaveProperty(
			'textContent',
			'18 checks passed, 3 warnings, 1 problem'
		);
		const attention = screen.getByTestId('health-attention');
		expect(attention.textContent).toContain('Pack cedict has no licence files stored');
		expect(attention.textContent).toContain('qinqin seed');
		expect(attention.textContent).toContain('The file of download package lexicon.zh is damaged');
		expect(screen.getAllByRole('button', { name: 'Rebuild download packages' })).toHaveLength(1);
		expect(screen.getByText('qinqin doctor')).toBeTruthy();
		// #449: the classical key exchange links the proxy guidance in the wiki.
		expect(attention.textContent).toContain('uses only the classical key exchange X25519');
		const guide = screen.getByRole('link', { name: 'Read how to fix it' });
		expect(guide.getAttribute('href')).toBe(
			'https://github.com/Elaktrato/qinqin/wiki/Admin-hardening#post-quantum-key-exchange-at-the-proxy'
		);
		expect(guide.getAttribute('rel')).toBe('noopener noreferrer');
	});

	it('runs a background repair, says it is running and checks again', async () => {
		vi.mocked(api.getHealth)
			.mockResolvedValueOnce(answer)
			.mockResolvedValue({ ...answer, repairing: ['rebuildPackages'] });
		vi.mocked(api.runRepair).mockResolvedValue({ repair: 'rebuildPackages', count: 0, running: true });
		render(HealthAdmin, { context: testContext().context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Rebuild download packages' }));
		await waitFor(() => expect(api.runRepair).toHaveBeenCalledWith('rebuildPackages'));
		expect(
			await screen.findByText('Started. The repair runs in the background; check again in a moment.')
		).toBeTruthy();
		expect(await screen.findByText('Running in the background: Rebuild download packages')).toBeTruthy();
		// A fast run and a full one at the start, and again after the repair.
		expect(api.getHealth).toHaveBeenCalledTimes(4);
	});

	it('shows the fast checks at once and says the slow ones still run, then shows the full run', async () => {
		let finish: (a: HealthAnswer) => void = () => {};
		const fast: HealthAnswer = {
			...answer,
			report: { ...answer.report, summary: { ok: 2, warning: 0, problem: 0 } },
			pending: ['database.integrity', 'database.foreignKeys', 'packs.orphans']
		};
		vi.mocked(api.getHealth).mockImplementation((isFast) =>
			isFast ? Promise.resolve(fast) : new Promise((resolve) => (finish = resolve))
		);
		render(HealthAdmin, { context: testContext().context });
		expect(await screen.findByTestId('health-pending')).toHaveProperty(
			'textContent',
			expect.stringContaining('3 slower checks are still running')
		);
		expect(screen.getByTestId('health-summary').textContent).toBe('2 checks passed, 0 warnings, 0 problems');
		expect(api.getHealth).toHaveBeenCalledWith(true, expect.any(AbortSignal));
		finish(answer);
		await waitFor(() =>
			expect(screen.getByTestId('health-summary').textContent).toBe('18 checks passed, 3 warnings, 1 problem')
		);
		expect(screen.queryByTestId('health-pending')).toBeNull();
	});

	it('says how old the kept slow checks are, and Check again runs them anew', async () => {
		vi.mocked(api.getHealth).mockResolvedValue({ ...answer, slowCheckedAt: '2026-12-01T07:00:00Z' });
		render(HealthAdmin, { context: testContext().context });
		expect(await screen.findByTestId('health-kept')).toHaveProperty(
			'textContent',
			'The slower database checks ran 3 hours ago. “Check again” runs them now.'
		);
		expect(api.getHealth).toHaveBeenLastCalledWith(false, expect.any(AbortSignal), { fresh: false });
		await fireEvent.click(screen.getByRole('button', { name: 'Check again' }));
		await waitFor(() =>
			expect(api.getHealth).toHaveBeenLastCalledWith(false, expect.any(AbortSignal), { fresh: true })
		);
	});

	it('names no kept checks for a run of their own', async () => {
		vi.mocked(api.getHealth).mockResolvedValue(answer);
		render(HealthAdmin, { context: testContext().context });
		await screen.findByTestId('health-summary');
		await waitFor(() => expect(api.getHealth).toHaveBeenCalledTimes(2));
		expect(screen.queryByTestId('health-kept')).toBeNull();
	});

	it('says how many slow checks did not run when the full run fails after the fast one', async () => {
		const fast: HealthAnswer = { ...answer, pending: ['database.integrity', 'database.foreignKeys'] };
		vi.mocked(api.getHealth).mockImplementation((isFast) =>
			isFast ? Promise.resolve(fast) : Promise.reject(new Error('timeout'))
		);
		render(HealthAdmin, { context: testContext().context });
		expect(await screen.findByRole('alert')).toBeTruthy();
		expect(screen.getByTestId('health-pending').textContent).toContain('2 slower checks could not run');
	});

	it('cancels its run when the page is left', async () => {
		vi.mocked(api.getHealth).mockImplementation((isFast) =>
			isFast ? Promise.resolve(answer) : new Promise(() => {})
		);
		const { unmount } = render(HealthAdmin, { context: testContext().context });
		await vi.waitFor(() => expect(api.getHealth).toHaveBeenCalledTimes(2));
		const signal = vi.mocked(api.getHealth).mock.calls[1][1];
		expect(signal?.aborted).toBe(false);
		unmount();
		expect(signal?.aborted).toBe(true);
	});

	it('cancels the runs of a load before a repair and the load after it', async () => {
		vi.mocked(api.getHealth).mockImplementation((isFast) =>
			isFast ? Promise.resolve(answer) : new Promise(() => {})
		);
		vi.mocked(api.runRepair).mockResolvedValue({ repair: 'rebuildPackages', count: 0, running: true });
		render(HealthAdmin, { context: testContext().context });
		await vi.waitFor(() => expect(api.getHealth).toHaveBeenCalledTimes(2));
		const first = vi.mocked(api.getHealth).mock.calls[1][1];
		vi.mocked(api.runRepair).mockImplementation(async () => {
			// The running load is cancelled before the repair starts (a checkpoint waits for its reads).
			expect(first?.aborted).toBe(true);
			return { repair: 'rebuildPackages', count: 0, running: true };
		});
		await fireEvent.click(screen.getByRole('button', { name: 'Rebuild download packages' }));
		await vi.waitFor(() => expect(api.runRepair).toHaveBeenCalled());
		await vi.waitFor(() => expect(api.getHealth).toHaveBeenCalledTimes(4));
		expect(first?.aborted).toBe(true);
	});

	it('checks again after a repair that fails, and keeps its error', async () => {
		vi.mocked(api.getHealth).mockResolvedValue(answer);
		vi.mocked(api.runRepair).mockRejectedValue(new Error('busy'));
		render(HealthAdmin, { context: testContext().context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Rebuild download packages' }));
		await vi.waitFor(() => expect(api.getHealth).toHaveBeenCalledTimes(4));
		expect(await screen.findByRole('alert')).toBeTruthy();
		await vi.waitFor(() => expect(screen.getByRole('button', { name: 'Check again' })).toBeTruthy());
	});

	it('checks nothing more after a repair that answers once the page was left', async () => {
		let answerRepair: () => void = () => {};
		const repaired = new Promise<RepairAnswer>(
			(resolve) => (answerRepair = () => resolve({ repair: 'rebuildPackages', count: 0, running: true }))
		);
		vi.mocked(api.getHealth).mockResolvedValue(answer);
		vi.mocked(api.runRepair).mockReturnValue(repaired);
		const { unmount } = render(HealthAdmin, { context: testContext().context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Rebuild download packages' }));
		await vi.waitFor(() => expect(api.runRepair).toHaveBeenCalled());
		unmount();
		answerRepair();
		// Let the page's wait on the repair resume (a load would ask at once).
		await repaired;
		await new Promise((r) => setTimeout(r, 0));
		expect(api.getHealth).toHaveBeenCalledTimes(2);
	});

	it('says when the checks cannot run', async () => {
		vi.mocked(api.getHealth).mockRejectedValue(new Error('offline'));
		render(HealthAdmin, { context: testContext().context });
		expect(await screen.findByRole('alert')).toBeTruthy();
	});
});
