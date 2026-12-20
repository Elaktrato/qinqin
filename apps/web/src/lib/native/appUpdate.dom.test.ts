import { afterEach, describe, expect, it, vi } from 'vitest';
import {
	allowAppInstalls,
	appUpdateDoor,
	checkAppUpdate,
	dismissAppUpdate,
	parseAppUpdateStatus,
	setAppUpdateChecks,
	startAppUpdate
} from './appUpdate';

// #731: the web app's door to the Android app's updater (QinqinUpdate). A browser, an older shell and a store build
// (no plugin) get nothing; the shell's answers are read defensively.

const win = window as unknown as { Capacitor?: unknown };

const ACTIVE = {
	active: true,
	enabled: true,
	installed: '0.14.0',
	checkedAt: 1_800_000_000_000,
	available: { version: '0.15.0', notes: 'Notes', page: 'https://github.com/Elaktrato/qinqin/releases/tag/v0.15.0' },
	notice: true,
	phase: 'idle',
	progress: 0,
	error: null,
	canInstall: true
};

afterEach(() => {
	delete win.Capacitor;
});

function shell(plugin: Record<string, unknown> | null): void {
	win.Capacitor = {
		isNativePlatform: () => true,
		isPluginAvailable: (name: string) => name === 'QinqinUpdate' && plugin !== null,
		Plugins: plugin === null ? {} : { QinqinUpdate: plugin }
	};
}

describe('the app updater in a browser', () => {
	it('has no door and every call answers nothing', async () => {
		expect(appUpdateDoor()).toBeNull();
		expect(await checkAppUpdate()).toBeNull();
		expect(await setAppUpdateChecks(false)).toBeNull();
		expect(await dismissAppUpdate('0.15.0')).toBeNull();
		expect(await startAppUpdate()).toBeNull();
		await expect(allowAppInstalls()).resolves.toBeUndefined();
	});
});

describe('the app updater in the shell', () => {
	it('is absent in a shell without the plugin (an older app, a store build)', async () => {
		shell(null);
		expect(appUpdateDoor()).toBeNull();
		expect(await checkAppUpdate()).toBeNull();
	});

	it('asks the plugin and reads its status', async () => {
		const check = vi.fn(async () => ACTIVE);
		const setEnabled = vi.fn(async () => ({ ...ACTIVE, enabled: false }));
		const dismiss = vi.fn(async () => ({ ...ACTIVE, notice: false }));
		const update = vi.fn(async () => ({ ...ACTIVE, phase: 'downloading', progress: 3 }));
		const allowInstalls = vi.fn(async () => undefined);
		shell({ check, setEnabled, dismiss, update, allowInstalls, status: vi.fn(async () => ACTIVE) });
		expect(appUpdateDoor()).not.toBeNull();
		expect(await checkAppUpdate()).toEqual({ ...ACTIVE, active: undefined, notice: true });
		expect(check).toHaveBeenCalledWith({ force: false });
		expect((await setAppUpdateChecks(false))?.enabled).toBe(false);
		expect(setEnabled).toHaveBeenCalledWith({ on: false });
		expect((await dismissAppUpdate('0.15.0'))?.notice).toBe(false);
		expect(dismiss).toHaveBeenCalledWith({ version: '0.15.0' });
		expect((await startAppUpdate())?.phase).toBe('downloading');
		await allowAppInstalls();
		expect(allowInstalls).toHaveBeenCalledTimes(1);
	});

	it('answers nothing when the plugin refuses', async () => {
		shell({ check: vi.fn().mockRejectedValue(new Error('no')) });
		expect(await checkAppUpdate()).toBeNull();
	});
});

describe('parseAppUpdateStatus', () => {
	it('is null for a build that never checks, or anything that is not a status', () => {
		expect(parseAppUpdateStatus({ active: false })).toBeNull();
		expect(parseAppUpdateStatus(null)).toBeNull();
		expect(parseAppUpdateStatus('x')).toBeNull();
		expect(parseAppUpdateStatus({ ...ACTIVE, phase: 'flying' })?.phase).toBe('idle');
	});

	it('keeps an update only with a version and a release page on the project', () => {
		expect(parseAppUpdateStatus(ACTIVE)?.available?.version).toBe('0.15.0');
		const elsewhere = { ...ACTIVE, available: { ...ACTIVE.available, page: 'https://evil.example/' } };
		expect(parseAppUpdateStatus(elsewhere)?.available?.page).toBe(
			'https://github.com/Elaktrato/qinqin/releases/tag/v0.15.0'
		);
		const noVersion = { ...ACTIVE, available: { ...ACTIVE.available, version: '' } };
		expect(parseAppUpdateStatus(noVersion)?.available).toBeNull();
		expect(parseAppUpdateStatus(noVersion)?.notice).toBe(false);
	});

	it('reads only known errors, a bounded progress and plain notes', () => {
		expect(parseAppUpdateStatus({ ...ACTIVE, error: 'sha' })?.error).toBe('sha');
		expect(parseAppUpdateStatus({ ...ACTIVE, error: '<b>' })?.error).toBeNull();
		expect(parseAppUpdateStatus({ ...ACTIVE, progress: 250 })?.progress).toBe(100);
		expect(parseAppUpdateStatus({ ...ACTIVE, progress: -1 })?.progress).toBe(0);
		const long = { ...ACTIVE, available: { ...ACTIVE.available, notes: 'x'.repeat(40_000) } };
		expect(parseAppUpdateStatus(long)?.available?.notes.length).toBeLessThanOrEqual(16_384);
	});
});
