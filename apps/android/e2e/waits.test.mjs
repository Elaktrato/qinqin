// The driver's waits (#594): conditions with deadlines instead of fixed pauses.
import { describe, expect, it } from 'vitest';
import {
	COMMIT_MARK,
	LOCAL_STORAGE_DIR,
	STORAGE_COMMIT_MS,
	baseline,
	commitNeedle,
	commitProbe,
	commitWindowLeft,
	committed,
	ended,
	gone,
	parsePidof,
	phases,
	resumedPackage,
	pidofCommand,
	restarted,
	rideOutPhases,
	steady,
	waitFor,
	withDeadline
} from './waits.mjs';

const fast = { timeout: 500, interval: 1 };

describe('waitFor', () => {
	it('answers the first truthy value', async () => {
		let n = 0;
		await expect(waitFor('three', () => (++n >= 3 ? n : null), fast)).resolves.toBe(3);
	});
	it('names what it waited for and the last error on a timeout', async () => {
		await expect(
			waitFor(
				'the page',
				() => {
					throw new Error('socket closed');
				},
				{ timeout: 20, interval: 1 }
			)
		).rejects.toThrow(/timeout \(20 ms\) waiting for the page: socket closed/);
	});
});

describe('steady', () => {
	it('answers once the same value came twice in a row', async () => {
		const reads = [{ y: 10 }, { y: 40 }, { y: 40 }, { y: 41 }];
		let i = 0;
		await expect(steady('the box', () => reads[i++], fast)).resolves.toEqual({ y: 40 });
		expect(i).toBe(3);
	});
	it('does not count missing answers and can ask for more readings', async () => {
		const reads = ['1', null, '1', '1', '1'];
		let i = 0;
		await expect(steady('the pid', () => reads[i++], { ...fast, times: 3 })).resolves.toBe('1');
		expect(i).toBe(5);
	});
	it('takes its own idea of the same', async () => {
		const reads = [10, 10.2];
		let i = 0;
		const same = (a, b) => Math.abs(a - b) < 0.5;
		await expect(steady('the point', () => reads[i++], { ...fast, same })).resolves.toBe(10.2);
	});
	it('times out on a value that keeps changing', async () => {
		let i = 0;
		await expect(steady('the box', () => i++, { timeout: 20, interval: 1 })).rejects.toThrow(/the box/);
	});
});

describe('withDeadline', () => {
	it('answers the promise when it settles first', async () => {
		await expect(withDeadline(Promise.resolve('exited'), 1000, () => 'cap')).resolves.toBe('exited');
	});
	it('answers the cap when the promise does not settle in time', async () => {
		await expect(withDeadline(new Promise(() => {}), 5, () => 'cap')).resolves.toBe('cap');
	});
});

describe('phases', () => {
	it('names the phases reached and the one missed, and runs nothing after it', async () => {
		let third = false;
		const r = await phases([
			['restart', () => true, fast],
			['kill', () => false, { timeout: 5, interval: 1 }],
			['never', () => (third = true), fast]
		]);
		expect(r.reached).toEqual(['restart']);
		expect(r.missed).toBe('kill');
		expect(third).toBe(false);
	});
	it('reaches every phase', async () => {
		const r = await phases([
			['a', () => 1, fast],
			['b', () => 1, fast]
		]);
		expect(r).toMatchObject({ reached: ['a', 'b'], missed: null });
	});
});

describe('parsePidof, restarted, ended', () => {
	const ran = (pid) => ({ ran: true, pid });
	const hiccup = { ran: false, pid: null };
	it('reads a pid, no process, and an adb error apart', () => {
		expect(pidofCommand('qinqin.shell')).toBe('pidof qinqin.shell; echo pidof-rc=$?');
		expect(parsePidof('4242\npidof-rc=0')).toEqual(ran('4242'));
		expect(parsePidof('4242 4343\npidof-rc=0')).toEqual(ran('4242'));
		expect(parsePidof('pidof-rc=1')).toEqual(ran(null));
		expect(parsePidof('ERROR: adb: device offline')).toEqual(hiccup);
		expect(parsePidof('')).toEqual(hiccup);
		expect(parsePidof('pidof-rc=0')).toEqual(hiccup);
		expect(parsePidof('ERROR: x\npidof-rc=1')).toEqual(hiccup);
		expect(parsePidof('pidof: not found\npidof-rc=127')).toEqual(hiccup);
	});
	it('restarted: only a new numeric pid', () => {
		expect(restarted(ran('200'), '100')).toBe(true);
		expect(restarted(ran('100'), '100')).toBe(false);
		expect(restarted(ran(null), '100')).toBe(false);
		expect(restarted(hiccup, '100')).toBe(false);
	});
	it('ended: no process or a new numeric pid, and only when pidof ran', () => {
		expect(ended(ran(null), '100')).toBe(true);
		expect(ended(ran('200'), '100')).toBe(true);
		expect(ended(ran('100'), '100')).toBe(false);
		expect(ended(hiccup, '100')).toBe(false);
	});
	it('ended: never without a pid from before', () => {
		expect(ended(ran(null), null)).toBe(false);
		expect(ended(ran('200'), null)).toBe(false);
		expect(ended(ran(null), undefined)).toBe(false);
	});
	it('gone: only an answer of no such process', () => {
		expect(gone(ran(null))).toBe(true);
		expect(gone(ran('100'))).toBe(false);
		expect(gone(hiccup)).toBe(false);
	});
});

describe('baseline, rideOutPhases', () => {
	const ran = (pid) => ({ ran: true, pid });
	const hiccup = { ran: false, pid: null };
	const quick = { timeout: 5, interval: 1 };
	const reader = (answers) => {
		let i = 0;
		const read = () => answers[Math.min(i++, answers.length - 1)];
		read.calls = () => i;
		return read;
	};
	it('baseline: skips hiccups and takes the first answer of pidof', async () => {
		const probe = reader([hiccup, hiccup, ran('100')]);
		await expect(baseline(probe, fast)).resolves.toEqual(ran('100'));
		expect(probe.calls()).toBe(3);
		await expect(baseline(reader([hiccup, ran(null)]), fast)).resolves.toEqual(ran(null));
	});
	it('baseline: null when pidof never answered', async () => {
		await expect(baseline(reader([hiccup]), { timeout: 10, interval: 1 })).resolves.toBeNull();
	});
	it('both baselines: the restart, then the end of the old app process', async () => {
		const { list, skipped } = rideOutPhases(
			{ gms: ran('10'), app: ran('100') },
			{
				probeGms: reader([ran('10'), hiccup, ran('11')]),
				probeApp: reader([ran('100'), ran(null)]),
				gmsWait: fast,
				appWait: fast
			}
		);
		expect(skipped).toEqual([]);
		await expect(phases(list)).resolves.toMatchObject({
			reached: ['Google Play services to restart', 'the app to be killed'],
			missed: null
		});
	});
	it('no gms baseline: its phase is skipped and named, never passed by a hiccup', async () => {
		const probeGms = reader([ran('11')]);
		const { list, skipped } = rideOutPhases(
			{ gms: null, app: ran('100') },
			{ probeGms, probeApp: reader([ran(null)]), gmsWait: fast, appWait: fast }
		);
		expect(skipped).toEqual(['Google Play services to restart (no baseline: pidof never answered)']);
		expect(list.map(([what]) => what)).toEqual(['the app to be killed']);
		await expect(phases(list)).resolves.toMatchObject({ reached: ['the app to be killed'], missed: null });
		expect(probeGms.calls()).toBe(0);
	});
	it('no app baseline: a running app is not an end, only no process is', async () => {
		const still = rideOutPhases(
			{ gms: ran('10'), app: null },
			{ probeGms: reader([ran('11')]), probeApp: reader([ran('100')]), gmsWait: fast, appWait: quick }
		);
		await expect(phases(still.list)).resolves.toMatchObject({ missed: 'the app to be killed' });
		const died = rideOutPhases(
			{ gms: ran('10'), app: ran(null) },
			{ probeGms: reader([ran('11')]), probeApp: reader([hiccup, ran(null)]), gmsWait: fast, appWait: fast }
		);
		await expect(phases(died.list)).resolves.toMatchObject({ missed: null });
	});
	it('a hiccup passes no phase', async () => {
		const { list } = rideOutPhases(
			{ gms: ran('10'), app: ran('100') },
			{ probeGms: reader([hiccup]), probeApp: reader([hiccup]), gmsWait: quick, appWait: quick }
		);
		await expect(phases(list)).resolves.toMatchObject({ reached: [], missed: 'Google Play services to restart' });
	});
});

describe('commitWindowLeft', () => {
	it('is the rest of the window after a write, and nothing once it passed or with no write', () => {
		expect(commitWindowLeft(1_000, 2_000)).toBe(STORAGE_COMMIT_MS - 1_000);
		expect(commitWindowLeft(1_000, 1_000 + STORAGE_COMMIT_MS)).toBe(0);
		expect(commitWindowLeft(1_000, 99_000)).toBe(0);
		expect(commitWindowLeft(undefined, 5)).toBe(0);
		expect(commitWindowLeft(0, 100, 500)).toBe(400);
	});

	it('outlasts Chromium’s 5 s localStorage commit delay', () => {
		expect(STORAGE_COMMIT_MS).toBeGreaterThan(5_000);
	});
});

describe('the localStorage commit probe', () => {
	it('looks for the tail of a token, and for nothing a shell or Latin-1 storage would change', () => {
		expect(commitNeedle('abcdefghijklmnopqrstuvwxyz0123456789')).toBe('mnopqrstuvwxyz0123456789');
		expect(commitNeedle('short')).toBeNull();
		expect(commitNeedle("abcdefghijklmnop'; rm -rf /")).toBeNull();
		expect(commitNeedle('abcdefghijklmnopé')).toBeNull();
		expect(commitNeedle(undefined)).toBeNull();
	});

	it('runs grep and find as the app over its LevelDB, and counts only a named file as a commit', () => {
		expect(commitProbe('a.b', 'tok')).toBe(
			`run-as a.b sh -c "grep -rlF tok '${LOCAL_STORAGE_DIR}'; find '${LOCAL_STORAGE_DIR}' -name '*.log' -newer ${COMMIT_MARK}"`
		);
		expect(commitProbe('a.b', null)).toBe(
			`run-as a.b sh -c "find '${LOCAL_STORAGE_DIR}' -name '*.log' -newer ${COMMIT_MARK}"`
		);
		expect(committed(`${LOCAL_STORAGE_DIR}/000003.log`)).toBe(true);
		expect(committed('')).toBe(false);
		expect(committed('ERROR: run-as: package not debuggable')).toBe(false);
	});
});

describe('resumedPackage', () => {
	it('reads the resumed activity of dumpsys activity, in both spellings', () => {
		const top =
			'  topResumedActivity=ActivityRecord{35966c9 u0 io.github.elaktrato.qinqin/qinqin.shell.MainActivity t9}';
		expect(resumedPackage(top)).toBe('io.github.elaktrato.qinqin');
		const old =
			'    mResumedActivity: ActivityRecord{24a06cd u0 com.google.android.apps.nexuslauncher/.NexusLauncherActivity t1}';
		expect(resumedPackage(old)).toBe('com.google.android.apps.nexuslauncher');
		expect(resumedPackage('ERROR: device offline')).toBeNull();
		expect(resumedPackage('  topResumedActivity=null')).toBeNull();
	});
});
