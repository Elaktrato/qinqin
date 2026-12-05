import { testContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import fixture from '../../../../../docs/contracts/health/report.json';
import type { HealthAnswer } from '#lib/api/adminHealth.ts';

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
		expect(await screen.findByTestId('health-summary')).toHaveProperty('textContent', '18 checks passed, 2 warnings, 1 problem');
		const attention = screen.getByTestId('health-attention');
		expect(attention.textContent).toContain('Pack cedict has no licence files stored');
		expect(attention.textContent).toContain('qinqin seed');
		expect(attention.textContent).toContain('The file of download package lexicon.zh is damaged');
		expect(screen.getAllByRole('button', { name: 'Rebuild download packages' })).toHaveLength(1);
		expect(screen.getByText('qinqin doctor')).toBeTruthy();
	});

	it('runs a background repair, says it is running and checks again', async () => {
		vi.mocked(api.getHealth).mockResolvedValueOnce(answer).mockResolvedValue({ ...answer, repairing: ['rebuildPackages'] });
		vi.mocked(api.runRepair).mockResolvedValue({ repair: 'rebuildPackages', count: 0, running: true });
		render(HealthAdmin, { context: testContext().context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Rebuild download packages' }));
		await waitFor(() => expect(api.runRepair).toHaveBeenCalledWith('rebuildPackages'));
		expect(await screen.findByText('Started. The repair runs in the background; check again in a moment.')).toBeTruthy();
		expect(await screen.findByText('Running in the background: Rebuild download packages')).toBeTruthy();
		expect(api.getHealth).toHaveBeenCalledTimes(2);
	});

	it('says when the checks cannot run', async () => {
		vi.mocked(api.getHealth).mockRejectedValue(new Error('offline'));
		render(HealthAdmin, { context: testContext().context });
		expect(await screen.findByRole('alert')).toBeTruthy();
	});
});
