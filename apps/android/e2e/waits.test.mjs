// The driver's waits (#594): conditions with deadlines instead of fixed pauses.
import { describe, expect, it } from 'vitest';
import { phases, steady, waitFor, withDeadline } from './waits.mjs';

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
