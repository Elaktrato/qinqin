import { afterEach, describe, expect, it, vi } from 'vitest';
import { shellPort } from './shellPort';

type Calls = { name: string; arg: unknown }[];

function installShell(permission = 'granted', replaceAll?: (arg: unknown) => Promise<unknown>): Calls {
	const calls: Calls = [];
	const record = (name: string, result: unknown) => async (arg?: unknown) => {
		calls.push({ name, arg });
		return result;
	};
	(window as unknown as { Capacitor: unknown }).Capacitor = {
		isNativePlatform: () => true,
		Plugins: {
			QinqinNotifications: {
				permission: record('permission', { state: permission }),
				requestPermission: record('requestPermission', { state: permission }),
				schedule: record('schedule', {}),
				cancel: record('cancel', {}),
				cancelAll: record('cancelAll', {}),
				pending: record('pending', { ids: [] }),
				...(replaceAll
					? {
							replaceAll: async (arg: unknown) => {
								calls.push({ name: 'replaceAll', arg });
								return replaceAll(arg);
							}
						}
					: {})
			}
		}
	};
	return calls;
}

afterEach(() => {
	delete (window as unknown as { Capacitor?: unknown }).Capacitor;
	vi.useRealTimers();
});

describe('shellPort', () => {
	it('reports unsupported outside the shell and does nothing', async () => {
		expect(await shellPort.permissionStatus()).toBe('unsupported');
		await shellPort.schedule([{ id: 1, title: 'x', body: '', at: new Date(Date.now() + 60_000) }]);
		await shellPort.cancelAll();
	});

	it('schedules each notification on the reminders channel', async () => {
		const calls = installShell();
		const at = new Date(Date.now() + 3_600_000);
		await shellPort.schedule([
			{ id: 7, title: 'Time to study', body: '3 cards are due.', at, route: '/study' },
			{ id: 8, title: 'Your daily goal', body: 'Open.', at, route: '/study' }
		]);
		const scheduled = calls
			.filter((c) => c.name === 'schedule')
			.map((c) => c.arg as { id: number; channel: { id: string } });
		expect(scheduled.map((s) => s.id)).toEqual([7, 8]);
		expect(scheduled[0].channel.id).toBe('reminders');
	});

	it('passes permission and cancel through', async () => {
		const calls = installShell('prompt');
		expect(await shellPort.permissionStatus()).toBe('prompt');
		expect(await shellPort.requestPermission()).toBe('prompt');
		await shellPort.cancelAll();
		expect(calls.map((c) => c.name)).toEqual(['permission', 'requestPermission', 'cancelAll']);
	});

	describe('replacing the planned set (#594)', () => {
		const at = new Date(Date.now() + 3_600_000);
		const items = [
			{ id: 7, title: 'Time to study', body: '3 cards are due.', at, route: '/study' },
			{ id: 8, title: 'Your daily goal', body: 'Open.', at, route: '/study' }
		];

		it('sends the whole set in one call on the reminders channel, and never cancels everything', async () => {
			const calls = installShell('granted', async () => ({ armed: 2, removed: 0, kept: 0 }));
			await shellPort.replaceAll(items);
			expect(calls.map((c) => c.name)).toEqual(['replaceAll']);
			const sent = (calls[0].arg as { items: { id: number; channel: { id: string } }[] }).items;
			expect(sent.map((n) => n.id)).toEqual([7, 8]);
			expect(sent[0].channel.id).toBe('reminders');
		});

		it('an app from before the call: cancels everything and schedules one at a time, as before', async () => {
			const unimplemented = Object.assign(new Error('not implemented on android'), { code: 'UNIMPLEMENTED' });
			const calls = installShell('granted', async () => Promise.reject(unimplemented));
			await shellPort.replaceAll(items);
			expect(calls.map((c) => c.name)).toEqual(['replaceAll', 'cancelAll', 'schedule', 'schedule']);
			const older = installShell();
			await shellPort.replaceAll(items);
			expect(older.map((c) => c.name)).toEqual(['cancelAll', 'schedule', 'schedule']);
		});

		it('a refusal of the shell is an error (the scheduler logs it) and schedules nothing else', async () => {
			const calls = installShell('granted', async () => Promise.reject(new Error('not a list')));
			await expect(shellPort.replaceAll(items)).rejects.toThrow();
			expect(calls.map((c) => c.name)).toEqual(['replaceAll']);
		});
	});
});
