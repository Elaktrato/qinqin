import { describe, expect, it } from 'vitest';
import contract from '../../../../../docs/contracts/updates/apply.json';
import type { ApplyStatus, UpdateAttempt } from '#lib/api/adminUpdate.ts';
import {
	BLOCKED_KEYS,
	FAILURE_TEXT,
	PROBLEM_TEXT,
	STATE_TEXT,
	applyErrorText,
	attemptLine,
	blockedText,
	backupLine,
	canSubmit,
	manualImage,
	providerLine,
	rollbackImage,
	waitForVersion
} from './updateApplyView';

const status = contract.answer as unknown as ApplyStatus;

describe('the contract', () => {
	it('decodes the answer and names every code the server uses', () => {
		expect(status.provider.kind).toBe('portainer');
		expect(status.target?.version).toBe('0.10.0');
		expect(Object.keys(PROBLEM_TEXT).sort()).toEqual([...contract.problems].sort());
		expect(Object.keys(FAILURE_TEXT).sort()).toEqual([...contract.failures].sort());
		expect(Object.keys(STATE_TEXT).sort()).toEqual([...contract.states].sort());
		expect(Object.keys(BLOCKED_KEYS).sort()).toEqual([...contract.blocked].sort());
		expect(contract.providers).toContain(status.provider.kind);
		expect(contract.pinning).toContain(status.image.pinning);
		expect(status.waitSeconds).toBe(contract.limits.waitSeconds);
		expect(status.backup.maxAgeSeconds).toBe(contract.limits.backupMaxAgeSeconds);
	});
});

describe('providerLine', () => {
	it('names the kind or the problem, never an address', () => {
		expect(providerLine(status.provider)).toBe('Updates go through a Portainer stack webhook.');
		expect(providerLine({ kind: 'manual', configured: false, allowPrivate: false })).toBe(
			'Updates are applied by hand: the steps are below.'
		);
		expect(
			providerLine({ kind: 'watchtower', configured: false, problem: 'missing_token', allowPrivate: false })
		).toBe('An update provider is set but cannot be used (no token). Check the server’s environment variables.');
	});
});

describe('backupLine', () => {
	it('says how old the newest backup is and whether it is recent enough', () => {
		expect(backupLine({ lastAt: null, ageSeconds: null, fresh: false, maxAgeSeconds: 3600 })).toBe(
			'No server backup with the database is known. An update needs one made within the last hour.'
		);
		expect(backupLine({ lastAt: '2026-12-01T09:40:00Z', ageSeconds: 1200, fresh: true, maxAgeSeconds: 3600 })).toBe(
			'Last server backup: 20 minutes ago.'
		);
		expect(
			backupLine({ lastAt: '2026-11-30T09:40:00Z', ageSeconds: 3 * 3600, fresh: false, maxAgeSeconds: 3600 })
		).toBe('Last server backup: 3 hours ago. An update needs one made within the last hour.');
	});
});

describe('canSubmit', () => {
	const form = { confirm: true, skipBackup: false, busy: false };
	it('needs the confirmation and a recent backup or the explicit skip; the proof is the confirm sheet’s (#367)', () => {
		expect(canSubmit(status, form)).toBe(true);
		expect(canSubmit(status, { ...form, confirm: false })).toBe(false);
		expect(canSubmit(status, { ...form, busy: true })).toBe(false);
		const stale = { ...status, backup: { ...status.backup, fresh: false } };
		expect(canSubmit(stale, form)).toBe(false);
		expect(canSubmit(stale, { ...form, skipBackup: true })).toBe(true);
		expect(canSubmit({ ...status, blocked: 'update_running' }, form)).toBe(false);
		expect(canSubmit({ ...status, target: null }, form)).toBe(false);
	});
});

describe('the image of the manual steps and of the way back', () => {
	it('moves a pinned tag and keeps a moving one', () => {
		expect(
			manualImage({
				...status,
				image: { ref: 'r:v0.9.0', repo: 'ghcr.io/elaktrato/qinqin', tag: 'v0.9.0', pinning: 'release' }
			})
		).toBe('ghcr.io/elaktrato/qinqin:v0.10.0');
		expect(manualImage(status)).toBe('ghcr.io/elaktrato/qinqin:v0.10.0');
		expect(manualImage({ ...status, image: { ref: '', repo: '', tag: '', pinning: 'unknown' } })).toBe(
			'ghcr.io/elaktrato/qinqin:v0.10.0'
		);
		expect(rollbackImage(status.attempts[0] as UpdateAttempt, status.image)).toBe(
			'ghcr.io/elaktrato/qinqin:v0.8.0'
		);
	});
});

describe('attemptLine', () => {
	it('says who updated from what to what and how it ended', () => {
		const [done, refused] = status.attempts as UpdateAttempt[];
		expect(attemptLine(done)).toMatch(/: 0\.8\.0 → 0\.9\.0, admin, now running 0\.9\.0$/);
		expect(attemptLine(refused)).toMatch(
			/: 0\.8\.0 → 0\.9\.0, a deleted administrator, without a backup, refused: the provider refused the credentials$/
		);
	});

	it('says when a failed update left maintenance mode on (#380)', () => {
		const [done] = status.attempts as UpdateAttempt[];
		const held: UpdateAttempt = { ...done, state: 'timed_out', error: 'timed_out', maintenance: 'held' };
		expect(attemptLine(held)).toMatch(/, maintenance left on$/);
	});
});

describe('applyErrorText', () => {
	it('words the refusals of the apply', () => {
		expect(applyErrorText('provider_failed', { reason: 'unreachable' })).toBe(
			'The update was not started: the provider could not be reached.'
		);
		expect(applyErrorText('update_unavailable', { reason: 'target_changed' })).toBe(blockedText('target_changed'));
		expect(applyErrorText('backup_required', {})).toBe(
			'Make a server backup first, or choose to update without one.'
		);
		expect(applyErrorText('wrong_password', {})).toBe('Your password is wrong.');
		expect(applyErrorText(undefined, {})).toBe('Could not start the update.');
	});
});

describe('waitForVersion', () => {
	function clock() {
		let now = 0;
		return { now: () => now, sleep: async (ms: number) => void (now += ms) };
	}

	it('returns once a different version answers, through failed polls', async () => {
		const c = clock();
		const answers: (string | Error)[] = [new Error('down'), '0.9.0', new Error('down'), '0.10.0'];
		const seen: string[] = [];
		const got = await waitForVersion({
			from: '0.9.0',
			waitMs: 600_000,
			intervalMs: 5000,
			fetchVersion: async () => {
				const a = answers.shift()!;
				if (a instanceof Error) throw a;
				return a;
			},
			...c,
			onTick: (s) => seen.push(s)
		});
		expect(got).toEqual({ outcome: 'back', version: '0.10.0' });
		expect(seen).toContain('down');
	});

	it('times out when the version never changes', async () => {
		const c = clock();
		const got = await waitForVersion({
			from: '0.9.0',
			waitMs: 60_000,
			intervalMs: 5000,
			fetchVersion: async () => '0.9.0',
			...c
		});
		expect(got).toEqual({ outcome: 'timeout' });
		expect(c.now()).toBeGreaterThanOrEqual(60_000);
	});

	it('stops when aborted', async () => {
		const c = clock();
		const ac = new AbortController();
		ac.abort();
		const got = await waitForVersion({
			from: '0.9.0',
			waitMs: 60_000,
			intervalMs: 5000,
			fetchVersion: async () => '0.9.0',
			...c,
			signal: ac.signal
		});
		expect(got).toEqual({ outcome: 'aborted' });
	});
});
