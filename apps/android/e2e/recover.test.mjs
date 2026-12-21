// The emulator driver's recovery from an unplanned activity relaunch (the flake of #35/#37): counting "App destroyed"
// lines of the shell's logcat, and retrying a step once after the page's DevTools target died with a relaunch.
import { describe, expect, it, vi } from 'vitest';
import {
	AppGone,
	RelaunchCounter,
	SHELL_RETRY,
	goneWatch,
	looksDead,
	pickTarget,
	restartIfKilled,
	withRecovery
} from './recover.mjs';

describe('RelaunchCounter', () => {
	it("with SHELL_RETRY counts the shell's first-page retries and nothing else", () => {
		const c = new RelaunchCounter(SHELL_RETRY);
		c.feed(
			[
				'12-09 09:37:15.490 I/qinqin-shell( 4675): offline retry (error -1)',
				'12-09 09:37:15.490 D/Capacitor( 4675): App destroyed',
				'12-09 09:37:15.491 I/qinqin-shell( 4675): something else',
				'12-09 09:37:15.492 I/other( 4675): offline retry (error -1)',
				'12-09 09:37:16.000 I/qinqin-shell(12345): offline retry (error -6, net::ERR_SOCKET_NOT_CONNECTED)',
				''
			].join('\n')
		);
		expect(c.count).toBe(2);
		const d = new RelaunchCounter();
		d.feed('12-09 09:37:15.490 I/qinqin-shell( 4675): offline retry (error -1)\n');
		expect(d.count).toBe(0);
	});

	it('counts the Capacitor "App destroyed" lines and nothing else', () => {
		const c = new RelaunchCounter();
		c.feed(
			[
				'11-26 09:37:15.490 D/Capacitor( 4675): App destroyed',
				'11-26 09:37:15.489 D/Capacitor( 4675): App stopped',
				'11-26 09:37:15.490 D/Capacitor/AppPlugin( 4675): App destroyed',
				'11-26 09:37:16.000 D/OtherTag( 1): App destroyed',
				'11-26 09:37:17.000 D/Capacitor(12345): App destroyed',
				''
			].join('\n')
		);
		expect(c.count).toBe(2);
	});

	it('joins a line split across two chunks', () => {
		const c = new RelaunchCounter();
		c.feed('11-26 09:37:15.490 D/Capacitor( 4675): App dest');
		expect(c.count).toBe(0);
		c.feed('royed\n');
		expect(c.count).toBe(1);
	});

	it('handles Windows line ends and calls every listener once per relaunch', () => {
		const c = new RelaunchCounter();
		const a = vi.fn();
		const b = vi.fn();
		c.onRelaunch(a);
		c.onRelaunch(b);
		c.feed('x D/Capacitor( 1): App destroyed\r\ny D/Capacitor( 1): App destroyed\r\n');
		expect(a).toHaveBeenCalledTimes(2);
		expect(b).toHaveBeenCalledTimes(2);
		expect(c.count).toBe(2);
	});

	it('a listener that throws does not stop the counting', () => {
		const c = new RelaunchCounter();
		c.onRelaunch(() => {
			throw new Error('boom');
		});
		c.feed('x D/Capacitor( 1): App destroyed\n');
		expect(c.count).toBe(1);
	});
});

describe('looksDead', () => {
	it('recognises a closed or silent DevTools target and a timeout', () => {
		expect(looksDead(new Error('DevTools socket closed'))).toBe(true);
		expect(looksDead(new Error('Runtime.evaluate: no answer in 60 s'))).toBe(true);
		expect(
			looksDead(new Error('timeout (60000 ms) waiting for the worker ready: Runtime.evaluate: no answer in 60 s'))
		).toBe(true);
	});
	it('does not take an ordinary failure for a dead page', () => {
		expect(looksDead(new Error('unexpected notes: x'))).toBe(false);
		expect(looksDead(new Error('page exception: TypeError: x'))).toBe(false);
		expect(looksDead(undefined)).toBe(false);
	});
});

describe('withRecovery', () => {
	const dead = () => new Error('Runtime.evaluate: no answer in 60 s');

	it('returns the result and does not recover when the step passes', async () => {
		const counter = new RelaunchCounter();
		const recover = vi.fn();
		const r = await withRecovery(async () => 'ok', { counter, recover });
		expect(r).toEqual({ value: 'ok', retried: false });
		expect(recover).not.toHaveBeenCalled();
	});

	it('runs the step again once, after recover(), when the page died together with a relaunch', async () => {
		const counter = new RelaunchCounter();
		const order = [];
		let calls = 0;
		const r = await withRecovery(
			async () => {
				order.push(`run${++calls}`);
				if (calls === 1) {
					counter.feed('x D/Capacitor( 1): App destroyed\n');
					throw dead();
				}
				return 'second';
			},
			{
				counter,
				recover: async () => {
					order.push('recover');
				}
			}
		);
		expect(r).toEqual({ value: 'second', retried: true });
		expect(order).toEqual(['run1', 'recover', 'run2']);
	});

	it('a second failure after the retry is thrown, not retried again', async () => {
		const counter = new RelaunchCounter();
		const fn = vi.fn(async () => {
			counter.feed('x D/Capacitor( 1): App destroyed\n');
			throw dead();
		});
		const recover = vi.fn(async () => {});
		await expect(withRecovery(fn, { counter, recover })).rejects.toThrow(/no answer/);
		expect(fn).toHaveBeenCalledTimes(2);
		expect(recover).toHaveBeenCalledTimes(1);
	});

	it('does not retry a dead page without a relaunch (the step stays a real failure)', async () => {
		const counter = new RelaunchCounter();
		const fn = vi.fn(async () => {
			throw dead();
		});
		await expect(withRecovery(fn, { counter, recover: vi.fn() })).rejects.toThrow(/no answer/);
		expect(fn).toHaveBeenCalledTimes(1);
	});

	it('does not retry an ordinary failure even when a relaunch happened', async () => {
		const counter = new RelaunchCounter();
		const fn = vi.fn(async () => {
			counter.feed('x D/Capacitor( 1): App destroyed\n');
			throw new Error('unexpected notes: x');
		});
		await expect(withRecovery(fn, { counter, recover: vi.fn() })).rejects.toThrow(/unexpected notes/);
		expect(fn).toHaveBeenCalledTimes(1);
	});

	it('is off when disabled', async () => {
		const counter = new RelaunchCounter();
		const fn = vi.fn(async () => {
			counter.feed('x D/Capacitor( 1): App destroyed\n');
			throw dead();
		});
		await expect(withRecovery(fn, { counter, recover: vi.fn(), enabled: false })).rejects.toThrow(/no answer/);
		expect(fn).toHaveBeenCalledTimes(1);
	});

	it('a relaunch that happened before the step does not count', async () => {
		const counter = new RelaunchCounter();
		counter.feed('x D/Capacitor( 1): App destroyed\n');
		const fn = vi.fn(async () => {
			throw dead();
		});
		await expect(withRecovery(fn, { counter, recover: vi.fn() })).rejects.toThrow(/no answer/);
		expect(fn).toHaveBeenCalledTimes(1);
	});

	it('when recover() itself fails, that failure is thrown', async () => {
		const counter = new RelaunchCounter();
		const fn = async () => {
			counter.feed('x D/Capacitor( 1): App destroyed\n');
			throw dead();
		};
		await expect(
			withRecovery(fn, {
				counter,
				recover: async () => {
					throw new Error('no WebView page');
				}
			})
		).rejects.toThrow(/no WebView page/);
	});

	// #352: the relaunch fell between two steps (during an adb-only step, which passed), and the next step ran on the
	// destroyed page's socket ("no answer in 60 s"): the page in use was attached before that relaunch.
	describe('a relaunch since the page was attached (`since`)', () => {
		it('re-attaches before the step when a relaunch came after the attach, and the step then passes', async () => {
			const counter = new RelaunchCounter();
			let attachedAt = 0;
			counter.feed('x D/Capacitor( 1): App destroyed\n');
			const order = [];
			const r = await withRecovery(
				async () => {
					order.push('run');
					return 'ok';
				},
				{
					counter,
					since: () => attachedAt,
					recover: async () => {
						order.push('recover');
						attachedAt = counter.count;
					}
				}
			);
			expect(r).toEqual({ value: 'ok', retried: false, reattached: true });
			expect(order).toEqual(['recover', 'run']);
		});

		it('does not re-attach when the page was attached after the last relaunch', async () => {
			const counter = new RelaunchCounter();
			counter.feed('x D/Capacitor( 1): App destroyed\n');
			const recover = vi.fn();
			const r = await withRecovery(async () => 'ok', { counter, since: () => 1, recover });
			expect(r).toEqual({ value: 'ok', retried: false });
			expect(recover).not.toHaveBeenCalled();
		});

		it('a dead page after a relaunch that came before the step but after the attach recovers once', async () => {
			const counter = new RelaunchCounter();
			let attachedAt = 0;
			let calls = 0;
			// A pre-step re-attach that did not help (the new page died too) is followed by the usual single retry.
			counter.feed('x D/Capacitor( 1): App destroyed\n');
			const recover = vi.fn(async () => {
				attachedAt = 0; // the re-attach landed on a page that was already going away
			});
			const fn = vi.fn(async () => {
				calls++;
				if (calls === 1) throw dead();
				return 'second';
			});
			const r = await withRecovery(fn, { counter, since: () => attachedAt, recover });
			expect(r).toEqual({ value: 'second', retried: true, reattached: true });
			expect(fn).toHaveBeenCalledTimes(2);
			expect(recover).toHaveBeenCalledTimes(2);
		});

		it('an ordinary failure is still thrown, re-attached or not', async () => {
			const counter = new RelaunchCounter();
			counter.feed('x D/Capacitor( 1): App destroyed\n');
			const fn = vi.fn(async () => {
				throw new Error('unexpected notes: x');
			});
			await expect(withRecovery(fn, { counter, since: () => 0, recover: vi.fn(async () => {}) })).rejects.toThrow(
				/unexpected notes/
			);
			expect(fn).toHaveBeenCalledTimes(1);
		});

		it('is off when disabled', async () => {
			const counter = new RelaunchCounter();
			counter.feed('x D/Capacitor( 1): App destroyed\n');
			const recover = vi.fn();
			const fn = vi.fn(async () => {
				throw dead();
			});
			await expect(withRecovery(fn, { counter, since: () => 0, recover, enabled: false })).rejects.toThrow(
				/no answer/
			);
			expect(recover).not.toHaveBeenCalled();
		});
	});
});

describe('pickTarget', () => {
	const t = (url, type = 'page') => ({ type, url, webSocketDebuggerUrl: `ws://x/${url}` });
	it('takes the page of the first prefix that has one, in the given order', () => {
		const targets = [t('http://localhost:8085/study'), t('https://localhost/')];
		expect(pickTarget(targets, ['https://localhost/', 'http://localhost:8085/'])?.url).toBe('https://localhost/');
		expect(pickTarget(targets, ['http://localhost:8085/', 'https://localhost/'])?.url).toBe(
			'http://localhost:8085/study'
		);
	});
	it('falls back to the next prefix, ignores other target types and answers null for none', () => {
		expect(
			pickTarget(
				[t('http://localhost:8085/'), t('https://localhost/', 'service_worker')],
				['https://localhost/', 'http://localhost:8085/']
			)?.url
		).toBe('http://localhost:8085/');
		expect(pickTarget([t('about:blank')], ['https://localhost/'])).toBeNull();
		expect(pickTarget(undefined, ['https://localhost/'])).toBeNull();
	});
});

// #767: after the first-run screen's Open the emulator image killed the app (a Google Play services restart: "depends
// on provider ...FontsProvider in dying proc"); the driver waited 90 s for a page of a process that was gone, then ran
// the whole step again on the server page the restarted app showed ("Cannot set properties of null").
describe('goneWatch', () => {
	const none = { ran: true, pid: null };
	const alive = { ran: true, pid: '4242' };
	const hiccup = { ran: false, pid: null };

	it('answers true once pidof found no process three times in a row', () => {
		const gone = goneWatch();
		expect(gone(none)).toBe(false);
		expect(gone(none)).toBe(false);
		expect(gone(none)).toBe(true);
	});

	it('a running process starts the count again', () => {
		const gone = goneWatch();
		gone(none);
		gone(none);
		expect(gone(alive)).toBe(false);
		expect(gone(none)).toBe(false);
		expect(gone(none)).toBe(false);
		expect(gone(none)).toBe(true);
	});

	it('an adb hiccup is no reading: it neither counts nor starts the count again', () => {
		const gone = goneWatch();
		gone(none);
		expect(gone(hiccup)).toBe(false);
		gone(none);
		expect(gone(hiccup)).toBe(false);
		expect(gone(none)).toBe(true);
		const other = goneWatch();
		for (let i = 0; i < 10; i++) expect(other(hiccup)).toBe(false);
	});
});

describe('restartIfKilled', () => {
	it('answers the page and restarts nothing when the app lives', async () => {
		const restart = vi.fn();
		expect(await restartIfKilled(async () => 'page', { restart })).toEqual({ value: 'page', restarted: false });
		expect(restart).not.toHaveBeenCalled();
	});

	it('starts a killed app once and attaches to the page it opens', async () => {
		const order = [];
		let calls = 0;
		const r = await restartIfKilled(
			async () => {
				order.push(`attach${++calls}`);
				if (calls === 1) throw new AppGone('the app process is gone');
				return 'server page';
			},
			{ restart: async () => order.push('restart') }
		);
		expect(r).toEqual({ value: 'server page', restarted: true });
		expect(order).toEqual(['attach1', 'restart', 'attach2']);
	});

	it('a failure after the restart is final: withRecovery does not run the step again', async () => {
		const counter = new RelaunchCounter();
		const step = vi.fn(async () => {
			// The planned recreate of Open counts as a relaunch too.
			counter.feed('x D/Capacitor( 1): App destroyed\n');
			let calls = 0;
			return restartIfKilled(
				async () => {
					if (++calls === 1) throw new AppGone('the app process is gone');
					throw new Error('timeout (90000 ms) waiting for a WebView page');
				},
				{ restart: async () => {} }
			);
		});
		const recover = vi.fn(async () => {});
		await expect(withRecovery(step, { counter, recover })).rejects.toThrow(/timeout/);
		expect(step).toHaveBeenCalledTimes(1);
		expect(recover).not.toHaveBeenCalled();
	});

	it('a second kill is not met with a second start', async () => {
		const restart = vi.fn(async () => {});
		await expect(
			restartIfKilled(
				async () => {
					throw new AppGone('gone');
				},
				{ restart }
			)
		).rejects.toThrow(/gone/);
		expect(restart).toHaveBeenCalledTimes(1);
	});

	it('any other failure is thrown as it is, without a start', async () => {
		const restart = vi.fn();
		await expect(
			restartIfKilled(
				async () => {
					throw new Error('timeout (90000 ms) waiting for a WebView page');
				},
				{ restart }
			)
		).rejects.toThrow(/timeout/);
		expect(restart).not.toHaveBeenCalled();
	});
});
