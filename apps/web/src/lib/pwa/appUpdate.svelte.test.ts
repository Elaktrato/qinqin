import { describe, expect, it, vi } from 'vitest';
import type { Timers } from '#lib/context/deps.ts';
import type { AppUpdateDoor, AppUpdateStatus } from '#lib/native/appUpdate.ts';
import { AppUpdateState, POLL_MS } from './appUpdate.svelte';

// #731: when the page asks the shell to check for an app update, and what it does with the person's taps.

const READY: AppUpdateStatus = {
	enabled: true,
	installed: '0.14.0',
	checkedAt: 1,
	available: { version: '0.15.0', notes: '', page: 'https://github.com/Elaktrato/qinqin/releases/tag/v0.15.0' },
	notice: true,
	phase: 'idle',
	progress: 0,
	error: null,
	canInstall: true
};

function fakeDoor(
	answer: () => AppUpdateStatus = () => READY
): AppUpdateDoor & Record<string, ReturnType<typeof vi.fn>> {
	return {
		status: vi.fn(async () => answer()),
		check: vi.fn(async () => answer()),
		setEnabled: vi.fn(async (on: boolean) => ({ ...answer(), enabled: on })),
		dismiss: vi.fn(async () => ({ ...answer(), notice: false })),
		update: vi.fn(async () => ({ ...answer(), phase: 'downloading' as const })),
		allowInstalls: vi.fn(async () => undefined)
	};
}

function fakeTimers(): Timers & { run(): void; pending: number } {
	let queue: (() => void)[] = [];
	return {
		set: (fn) => {
			queue.push(fn);
			return queue.length;
		},
		clear: () => {
			queue = [];
		},
		every: () => 0,
		stop: () => undefined,
		run() {
			const now = queue;
			queue = [];
			for (const fn of now) fn();
		},
		get pending() {
			return queue.length;
		}
	};
}

function events() {
	const target = new EventTarget() as EventTarget & { visibilityState: string };
	target.visibilityState = 'visible';
	return target;
}

const flush = () => new Promise((r) => setTimeout(r, 0));

describe('AppUpdateState', () => {
	it('does nothing without a door (a browser, an older app, a store build)', async () => {
		const s = new AppUpdateState({ door: null, timers: fakeTimers(), online: () => true });
		const stop = s.watch(events(), events());
		await s.check();
		await s.update();
		expect(s.status).toBeNull();
		expect(s.present).toBe(false);
		stop();
	});

	it('checks on start, back in front and on going online; offline it only reads the status', async () => {
		const door = fakeDoor();
		let online = true;
		const win = events();
		const doc = events();
		const s = new AppUpdateState({ door, timers: fakeTimers(), online: () => online });
		const stop = s.watch(win, doc);
		await flush();
		expect(door.check).toHaveBeenCalledTimes(1);
		expect(s.status?.available?.version).toBe('0.15.0');
		doc.visibilityState = 'hidden';
		doc.dispatchEvent(new Event('visibilitychange'));
		await flush();
		expect(door.check).toHaveBeenCalledTimes(1);
		doc.visibilityState = 'visible';
		doc.dispatchEvent(new Event('visibilitychange'));
		await flush();
		expect(door.check).toHaveBeenCalledTimes(2);
		win.dispatchEvent(new Event('online'));
		await flush();
		expect(door.check).toHaveBeenCalledTimes(3);
		online = false;
		await s.check();
		expect(door.check).toHaveBeenCalledTimes(3);
		expect(door.status).toHaveBeenCalledTimes(1);
		stop();
		win.dispatchEvent(new Event('online'));
		await flush();
		expect(door.check).toHaveBeenCalledTimes(3);
	});

	it('reads the status every second while the download runs, then stops', async () => {
		let phase: AppUpdateStatus['phase'] = 'downloading';
		const door = fakeDoor(() => ({ ...READY, phase }));
		const timers = fakeTimers();
		const s = new AppUpdateState({ door, timers, online: () => true });
		await s.update();
		expect(s.status?.phase).toBe('downloading');
		expect(timers.pending).toBe(1);
		timers.run();
		await flush();
		expect(door.status).toHaveBeenCalledTimes(1);
		expect(timers.pending).toBe(1);
		phase = 'idle';
		timers.run();
		await flush();
		expect(s.status?.phase).toBe('idle');
		expect(timers.pending).toBe(0);
		expect(POLL_MS).toBe(1000);
	});

	it('passes the switch and Later on', async () => {
		const door = fakeDoor();
		const s = new AppUpdateState({ door, timers: fakeTimers(), online: () => true });
		await s.check();
		await s.setEnabled(false);
		expect(door.setEnabled).toHaveBeenCalledWith(false);
		expect(s.status?.enabled).toBe(false);
		await s.later();
		expect(door.dismiss).toHaveBeenCalledWith('0.15.0');
		expect(s.status?.notice).toBe(false);
	});

	it('coming back from Android’s setting with installs allowed starts the update', async () => {
		let canInstall = false;
		const door = fakeDoor(() => ({ ...READY, canInstall }));
		const doc = events();
		const s = new AppUpdateState({ door, timers: fakeTimers(), online: () => true });
		const stop = s.watch(events(), doc);
		await flush();
		await s.allowInstalls();
		expect(door.allowInstalls).toHaveBeenCalledTimes(1);
		doc.dispatchEvent(new Event('visibilitychange'));
		await flush();
		expect(door.update).not.toHaveBeenCalled();
		canInstall = true;
		doc.dispatchEvent(new Event('visibilitychange'));
		await flush();
		expect(door.update).toHaveBeenCalledTimes(1);
		doc.dispatchEvent(new Event('visibilitychange'));
		await flush();
		expect(door.update).toHaveBeenCalledTimes(1);
		stop();
	});
});
