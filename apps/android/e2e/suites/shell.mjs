// Shell suite (#35, #36): the native plugins, share-in, a local notification, keep-awake, offline preparation and the
// storage numbers, then airplane mode with the server stopped: a cold start from the service worker's cache, an
// offline study session of the first learner's four cards, a restart with the reviews unsent, going online, and the
// exactly-once check on the server (also after two more restarts). recoverOnline() puts the device back online for
// the suites after it, whatever step this one ended on.
import { jsLiteral } from '../jsLiteral.mjs';
import { PKG, adb, appPid, connectPage, screenshot, waitFor } from '../lib.mjs';
import {
	airplaneOn,
	bodyText,
	launch,
	leftFront,
	outboxCount,
	radiosOn,
	rendered,
	resendWindow,
	stopped,
	storageCommitted
} from '../app.mjs';
import { SW_STATE } from '../diagnose.mjs';
import { reviewEvents } from '../server.mjs';
import { FRAMES, steady } from '../waits.mjs';
import { WORDS } from './setup.mjs';

const GRADES = [
	['Again', 1],
	['Hard', 2],
	['Good', 3],
	['Easy', 4]
];
const FILL_CAP_MB = Number(process.env.E2E_FILL_CAP_MB || 1024);

const MEASURE = `(async () => {
	const e = await navigator.storage.estimate();
	const out = { quota: e.quota, usage: e.usage, usageDetails: e.usageDetails || null, persisted: await navigator.storage.persisted(), caches: [], idb: [], localStorageKeys: Object.keys(localStorage).length };
	for (const n of await caches.keys()) {
		const c = await caches.open(n); const ks = await c.keys(); let bytes = 0;
		for (const k of ks) { const r = await c.match(k); bytes += (await r.blob()).size; }
		out.caches.push({ entries: ks.length, bytes });
	}
	if (indexedDB.databases) out.idb = (await indexedDB.databases()).map((d) => d.name);
	return out;
})()`;
const FILL = (cap, chunk) => `(async () => {
	const c = await caches.open('e2e-fill'); const buf = new Uint8Array(${chunk} * 1048576).fill(7);
	let written = 0, error = null;
	try { for (let i = 0; written < ${cap}; i++) { await c.put('/e2e-fill/' + i, new Response(buf.slice())); written += ${chunk}; } }
	catch (e) { error = e.name + ': ' + e.message; }
	const est = await navigator.storage.estimate();
	await caches.delete('e2e-fill');
	const after = await navigator.storage.estimate();
	return { writtenMB: written, error, usageAtEnd: est.usage, quota: est.quota, usageAfterDelete: after.usage };
})()`;

/** Clicks the first enabled button whose text starts with `label` (an element click, not a touch); false when none. */
const clickButton = (cdp, label, scope = 'button') =>
	cdp.eval(
		`(() => { const b = [...document.querySelectorAll(${jsLiteral(scope)})].find((x) => x.textContent.trim().startsWith(${jsLiteral(label)}) && !x.disabled); if (!b) return false; b.click(); return true; })()`
	);

/** The Capacitor bridge's log lines for one plugin method so far (logcat, tag Capacitor). */
const bridgeCalls = (method) =>
	(
		adb(['logcat', '-d', '-s', 'Capacitor'], { soft: true, timeout: 60_000 }).match(
			new RegExp(`methodName: ${method}\\b`, 'g')
		) || []
	).length;

export async function run(ctx) {
	const { rec, num } = ctx;
	const recorded = [];
	const serverReviews = () => reviewEvents(ctx.learnerA.api, ctx.learnerA.wsId);
	// ---- native device features (#36): cheap, deterministic checks of the bridge pieces ------------------------
	await rec.step(
		'native plugins: speech, files, share, print, notifications and the shell answer through the bridge (local network: granted below API 37)',
		async () => {
			const r = await ctx.cdp.eval(`(async () => {
			const P = window.Capacitor.Plugins;
			const kinds = Object.fromEntries(['QinqinShell', 'QinqinSpeech', 'QinqinFiles', 'QinqinShare', 'QinqinPrint', 'QinqinNotifications'].map((n) => [n, typeof P[n]]));
			const zh = await P.QinqinSpeech.isAvailable({ lang: 'zh' });
			const ja = await P.QinqinSpeech.isAvailable({ lang: 'ja' });
			const perm = await P.QinqinNotifications.permission();
			const pending = await P.QinqinNotifications.pending();
			const buzz = await P.QinqinShell.vibrate({ ms: 20 });
			const lan = await P.QinqinShell.localNetwork();
			return { kinds, zh, ja, perm, pending, buzz, lan };
		})()`);
			for (const [n, k] of Object.entries(r.kinds))
				if (k === 'undefined') throw new Error(`${n} is missing: ${jsLiteral(r)}`);
			if (typeof r.zh.available !== 'boolean' || typeof r.ja.available !== 'boolean')
				throw new Error(`speech answers: ${jsLiteral(r)}`);
			if (!['granted', 'denied', 'prompt'].includes(r.perm.state) || !Array.isArray(r.pending.ids))
				throw new Error(JSON.stringify(r));
			// Android 17's local network permission (#459) does not exist below API 37: the shell must say "granted",
			// or a server on the home network would be held back on every older phone.
			const api = Number(adb(['shell', 'getprop', 'ro.build.version.sdk']));
			if (api < 37 ? r.lan.state !== 'granted' : !['granted', 'denied', 'prompt'].includes(r.lan.state))
				throw new Error(`local network permission on API ${api}: ${jsLiteral(r.lan)}`);
			num.nativePlugins = r;
			return r;
		}
	);

	await rec.step('share in: ACTION_SEND text/plain opens the lookup with that text', async () => {
		// One shell string: adb would split an argument with a space into two words.
		adb([
			'shell',
			`am start -a android.intent.action.SEND -t text/plain --es android.intent.extra.TEXT '你好 world' -n ${PKG}/qinqin.shell.MainActivity`
		]);
		const where = await ctx.waitOnPage(
			'shareSend',
			'the lookup',
			async () => {
				const w = await ctx.cdp.eval(
					'({ path: location.pathname, q: new URLSearchParams(location.search).get("q") })'
				);
				return w.path === '/search' && w.q === '你好 world' ? w : false;
			},
			{ timeout: 30_000 }
		);
		screenshot('04a-shared-text');
		return where;
	});

	await rec.step('share in: "Look up in qinqin" (ACTION_PROCESS_TEXT) opens the lookup', async () => {
		adb([
			'shell',
			'am',
			'start',
			'-a',
			'android.intent.action.PROCESS_TEXT',
			'-t',
			'text/plain',
			'--es',
			'android.intent.extra.PROCESS_TEXT',
			'谢谢',
			'-n',
			`${PKG}/qinqin.shell.LookupAlias`
		]);
		return await ctx.waitOnPage(
			'shareProcessText',
			'the lookup',
			async () => {
				const w = await ctx.cdp.eval(
					'({ path: location.pathname, q: new URLSearchParams(location.search).get("q") })'
				);
				return w.path === '/search' && w.q === '谢谢' ? w : false;
			},
			{ timeout: 30_000 }
		);
	});

	await rec.step(
		'local notification: granted, scheduled, posted by the alarm; a tap route opens the page',
		async () => {
			adb(['shell', 'pm', 'grant', PKG, 'android.permission.POST_NOTIFICATIONS'], { soft: true });
			// Doze and app standby may hold an inexact alarm for minutes on the emulator image: switch them off for this step.
			adb(['shell', 'dumpsys', 'deviceidle', 'disable'], { soft: true });
			adb(['shell', 'cmd', 'appops', 'set', PKG, 'RUN_ANY_IN_BACKGROUND', 'allow'], { soft: true });
			// Two things on the emulator can destroy a scheduled test notification before its alarm rings; the step rides
			// both out instead of sleeping and hoping:
			//  1. The web app's reminder scheduler (#137) calls cancelAll() once per page load after sign-in when the
			//     account has no reminders on. The device channel owns every local notification, so that is intended;
			//     the driver waits for that call (the bridge logs it) before it schedules its own.
			//  2. The emulator's GMS (com.google.android.gms.persistent) restarts itself to refresh its configuration a few
			//     seconds after the first check-in, and the OS then kills every app bound to its FontsProvider, ours
			//     included ("Killing ...: depends on provider ...FontsProvider in dying proc"). The relaunch replans
			//     (cancelAll) again, so a dead app means: relaunch, wait for that replan, schedule again.
			const cancelCalls = () => bridgeCalls('cancelAll');
			const attempts = [];
			let shown = false;
			let left = null;
			for (let attempt = 1; attempt <= 3 && !shown; attempt++) {
				let alive = !!appPid();
				if (alive) {
					try {
						await ctx.cdp.send('Runtime.evaluate', { expression: '1+1', returnByValue: true }, 10_000);
					} catch {
						alive = false;
					}
				}
				let base = 0; // the page that has been up since sign-in may have replanned already
				if (!alive) {
					ctx.cdp.close();
					launch();
					ctx.cdp = await connectPage(ctx.ORIGIN + '/', { timeout: 90_000 });
					await rendered(ctx.cdp, 'the app to render', 40, 60_000);
					base = cancelCalls();
				}
				// No cancelAll within 40 s of a page load means none is coming.
				const replan = await waitFor('the reminder replan', () => cancelCalls() > base, {
					timeout: 40_000,
					interval: 1000
				}).catch(() => false);
				// The replan's cancelAll must be done before the driver schedules (it would cancel the driver's alarm). The
				// bridge runs one plugin's calls in order, so an answer to a later call of the same plugin means it is.
				await ctx.cdp.eval('window.Capacitor.Plugins.QinqinNotifications.pending()');
				attempts.push(
					`attempt ${attempt}: ${alive ? 'app alive' : 'app was dead, relaunched'}, replan seen: ${!!replan}`
				);
				const perm = await ctx.cdp.eval('window.Capacitor.Plugins.QinqinNotifications.permission()');
				if (perm.state !== 'granted') throw new Error(`permission: ${jsLiteral(perm)}`);
				await ctx.cdp.eval(
					`window.Capacitor.Plugins.QinqinNotifications.schedule({ id: 4242, title: 'qinqin e2e reminder', body: 'ready', at: Date.now() + 4000, channel: { id: 'e2e', name: 'E2E' }, route: '/stats' })`
				);
				const pending = await ctx.cdp.eval('window.Capacitor.Plugins.QinqinNotifications.pending()');
				if (!pending.ids.includes(4242)) throw new Error(`not pending: ${jsLiteral(pending)}`);
				const scheduledPid = appPid();
				const got = await waitFor(
					'the notification',
					() =>
						adb(['shell', 'dumpsys', 'notification', '--noredact'], { soft: true }).includes(
							'qinqin e2e reminder'
						) || (appPid() !== scheduledPid ? 'app-died' : false),
					{ timeout: 60_000, interval: 2000 }
				).catch(() => false);
				shown = got === true;
				if (shown) left = await ctx.cdp.eval('window.Capacitor.Plugins.QinqinNotifications.pending()');
			}
			if (!shown) throw new Error(`timeout waiting for the notification (${attempts.join('; ')})`);
			// Another app can send any extra to the exported MainActivity: a forged route must go nowhere.
			const before = await ctx.cdp.eval('location.pathname');
			// `-W` does not wait for onNewIntent: MainActivity is singleTask and already on top, so am returns once the
			// intent is delivered, and onNewIntent runs later on the main thread. So no single read of the shell's queue
			// (IncomingStore.take, through the bridge) can prove the extra was dropped. A negative has no end signal: 4 s
			// is the observation window (the old fixed pause), and within it the queue is polled and must never hold a
			// route item, and the page must never open /stats (the page may take a queued route before the poll does).
			// A poll that throws (the page died) only ends that poll; the final read after the window does not catch, so
			// a dead page fails the step, and a route queued at the very end of the window is still seen.
			adb([
				'shell',
				'am',
				'start',
				'-W',
				'-n',
				`${PKG}/qinqin.shell.MainActivity`,
				'--es',
				'qinqin.shell.ROUTE',
				'/stats'
			]);
			const forgedRoute = async () => {
				const queued = await ctx.cdp.eval('window.Capacitor.Plugins.QinqinShare.takeIncoming()');
				if ((queued?.items || []).some((i) => i.kind === 'route')) return `queued: ${jsLiteral(queued)}`;
				return before !== '/stats' && (await ctx.cdp.eval('location.pathname')) === '/stats' ? 'opened' : false;
			};
			const forged =
				(await waitFor('a forged route to be queued or opened', forgedRoute, {
					timeout: 4000,
					interval: 200
				}).catch(() => false)) || (await forgedRoute());
			if (forged) throw new Error(`a route extra sent to MainActivity was honoured (${forged})`);
			// The real tap: open the shade and tap the notification (its PendingIntent starts the non-exported trampoline).
			// The shade animates open, so the notification's bounds are taken from two equal view dumps in a row (a dump
			// in mid-animation has it elsewhere); expanding again is harmless while it opens. A tap that did not open
			// /stats (the shade moved, or the tap landed before it settled) is tried again, three times at most.
			const shadeBounds = () => {
				adb(['shell', 'cmd', 'statusbar', 'expand-notifications'], { soft: true });
				adb(['shell', 'uiautomator', 'dump', '/sdcard/shade.xml'], { soft: true, timeout: 30_000 });
				const xml = adb(['shell', 'cat', '/sdcard/shade.xml'], { soft: true });
				const m = /text="qinqin e2e reminder"[^>]*bounds="\[(\d+),(\d+)\]\[(\d+),(\d+)\]"/.exec(xml);
				return m ? m.slice(1, 5).map(Number) : null;
			};
			const onStats = async () => ((await ctx.cdp.eval('location.pathname')) === '/stats' ? true : false);
			let at = null;
			const taps = [];
			for (let tap = 1; !at; tap++) {
				const bounds = await steady('the notification in the shade', shadeBounds, {
					timeout: 30_000,
					interval: 1000
				}).catch(() => null);
				if (!bounds) {
					if (taps.length === 0) throw new Error('the notification was not found in the shade');
					// The last tap took the notification away after all (a slow route): /stats must still open.
					at = await ctx.waitOnPage('notificationRoute', 'the route', onStats, { timeout: 30_000 });
					break;
				}
				const [x1, y1, x2, y2] = bounds;
				const x = Math.round((x1 + x2) / 2);
				const y = Math.round((y1 + y2) / 2);
				taps.push(`${x},${y}`);
				adb(['shell', 'input', 'tap', String(x), String(y)]);
				// The last tap's timeout keeps the page state for the summary; an earlier one only leads to the next tap.
				at =
					tap >= 3
						? await ctx.waitOnPage('notificationRoute', 'the route', onStats, { timeout: 30_000 })
						: await waitFor('the route', onStats, { timeout: 10_000, interval: 500 }).catch(() => null);
			}
			return { shown, stillPending: left.ids, routed: at, taps, forgedIgnored: true, attempts };
		}
	);

	await rec.step('keep awake: the window flag is set while asked (informational)', async () => {
		await ctx.cdp.eval('window.Capacitor.Plugins.QinqinShell.keepAwake({ on: true })');
		// The plugin sets the flag on the UI thread after it answers: look for it a few times (informational).
		const on = await waitFor(
			'the KEEP_SCREEN_ON flag',
			() => adb(['shell', 'dumpsys window windows'], { soft: true }).includes('KEEP_SCREEN_ON'),
			{ timeout: 5000, interval: 250 }
		).catch(() => false);
		await ctx.cdp.eval('window.Capacitor.Plugins.QinqinShell.keepAwake({ on: false })');
		num.keepScreenOnFlagSeen = on;
		return { flagSeenInDumpsys: on };
	});

	await rec.step('offline preparation: settings page saves the cards (receipt line)', async () => {
		const t0 = Date.now();
		await ctx.cdp.eval("location.assign('/settings?tab=about')");
		const line = await ctx.waitOnPage(
			'offlineReady',
			'"Offline: ready"',
			async () => (await bodyText(ctx.cdp)).match(/Offline: ready - (\d+) cards? saved/)?.[0],
			{ timeout: 90_000, interval: 1000 }
		);
		num.prepareOfflineMs = Date.now() - t0;
		screenshot('04-offline-ready');
		return { line, ms: num.prepareOfflineMs };
	});

	await rec.step('storage: estimate, persisted(), persist(), cache contents', async () => {
		const before = await ctx.cdp.eval(MEASURE);
		const persistedByApp = before.persisted;
		const persistResult = await ctx.cdp.eval(
			'navigator.storage.persist ? navigator.storage.persist() : "no persist()"'
		);
		const after = await ctx.cdp.eval('navigator.storage.persisted()');
		const df = adb(['shell', 'df', '/data'], { soft: true });
		const r = {
			quotaBytes: before.quota,
			usageBytes: before.usage,
			usageDetails: before.usageDetails,
			persistedAfterAppStart: persistedByApp,
			persistCall: persistResult,
			persistedAfterCall: after,
			caches: before.caches,
			idb: before.idb,
			localStorageKeys: before.localStorageKeys,
			dataPartition: df.split('\n').slice(-1)[0]
		};
		num.storage = r;
		return r;
	});

	await rec.step('storage: write until the quota or the cap, then delete', async () => {
		const r = await ctx.cdp.eval(FILL(FILL_CAP_MB, 32));
		num.fill = r;
		const after = await ctx.cdp.eval(MEASURE);
		num.cachesAfterFill = after.caches;
		return { ...r, capMB: FILL_CAP_MB };
	});

	await rec.step('storage survives: force-stop, pm trim-caches, relaunch', async () => {
		let before;
		try {
			before = (await ctx.cdp.eval(MEASURE)).caches;
		} catch (err) {
			// The emulator image may have killed the app (a Google Play services restart): start it again and measure.
			num.storageSurvivesRelaunched = String(err.message);
			ctx.cdp = (await ctx.coldStart('online')).cdp;
			before = (await ctx.cdp.eval(MEASURE)).caches;
		}
		ctx.cdp.close();
		await storageCommitted(ctx);
		await leftFront();
		await stopped();
		const trim = adb(['shell', 'pm', 'trim-caches', '9999999999999'], { soft: true });
		const c = await ctx.coldStart('online');
		ctx.cdp = c.cdp;
		const after = (await ctx.cdp.eval(MEASURE)).caches;
		const sum = (a) => a.reduce((s, x) => s + x.entries, 0);
		if (sum(after) < sum(before)) throw new Error(`entries before ${sum(before)}, after ${sum(after)}`);
		return { trim, entriesBefore: sum(before), entriesAfter: sum(after), coldStart: num.coldStart_online };
	});

	await rec.step('go offline: airplane mode on, server stopped', async () => {
		const off = await airplaneOn();
		const a = off.command;
		await ctx.stopServer();
		let stillOnLine = await waitFor(
			'navigator.onLine false',
			async () => (await ctx.cdp.eval('navigator.onLine')) === false,
			{ timeout: 20_000 }
		).then(
			() => false,
			() => true
		);
		let fallback = null;
		if (stillOnLine) {
			// Airplane mode did not change what the WebView sees: try the radios directly.
			fallback =
				adb(['shell', 'svc', 'wifi', 'disable'], { soft: true }) +
				adb(['shell', 'svc', 'data', 'disable'], { soft: true });
			stillOnLine = await waitFor(
				'navigator.onLine false',
				async () => (await ctx.cdp.eval('navigator.onLine')) === false,
				{ timeout: 20_000 }
			).then(
				() => false,
				() => true
			);
		}
		num.airplane = { command: a, fallbackSvc: fallback, navigatorOnLineStillTrue: stillOnLine };
		if (await ctx.serverReachable()) throw new Error('server still reachable');
		// Toggling airplane mode makes Google Play services restart on the google_apis image, and the system then kills
		// every process that uses its fonts provider (the app too) about 20 s later (seen on the run of 2026-11-25:
		// an app kill during the offline session). The app is restarted below anyway; wait the kill out first.
		num.airplane.gmsRestart = await off.rideOut();
		return num.airplane;
	});

	await rec.step('offline cold start: the app opens from the service worker cache', async () => {
		ctx.cdp.close();
		const c = await ctx.coldStart('offline');
		ctx.cdp = c.cdp;
		const sw = await ctx.cdp.eval(SW_STATE);
		screenshot('05-offline-start');
		const text = await bodyText(ctx.cdp);
		if (!sw.controller) throw new Error('page not controlled by the worker');
		// The bundled first-run page (#368/#405), whose error screen shows when the saved server is gone. Told apart by
		// its own markup (the messages it carries), not by words: the web app's offline note also says "Can’t reach".
		if (
			await ctx.cdp.eval(
				'!!document.querySelector("script#messages") && !!document.querySelector("#form #address")'
			)
		) {
			throw new Error('the first-run error screen is showing');
		}
		return {
			controller: sw.controller,
			onLine: sw.onLine,
			textStart: text.slice(0, 120),
			coldStart: num.coldStart_offline
		};
	});

	await rec.step('offline study session: four cards, one grade each', async () => {
		await ctx.cdp.eval("location.assign('/study')");
		await waitFor('Start · n', () => clickButton(ctx.cdp, 'Start · '), { timeout: 60_000 });
		const seen = new Map();
		for (let shown = 0; shown < 12; shown++) {
			const state = await waitFor(
				'a card or the end',
				async () => {
					const t = await bodyText(ctx.cdp);
					if (/Done for now/.test(t)) return 'done';
					return (await ctx.cdp.eval(
						'!![...document.querySelectorAll("button")].find((b) => b.textContent.trim().startsWith("Show answer"))'
					))
						? 'card'
						: null;
				},
				{ timeout: 30_000, interval: 300 }
			);
			if (state === 'done') break;
			const word = await ctx.cdp.eval(
				`(${jsLiteral(WORDS)}).find((w) => (document.querySelector("article")?.innerText || "").includes(w)) || null`
			);
			if (!word) throw new Error('could not read the card word');
			const first = !seen.has(word);
			const [name, value] = first ? GRADES[seen.size] : ['Good', 3];
			if (first) {
				seen.set(word, value);
				recorded.push(value);
			}
			await clickButton(ctx.cdp, 'Show answer');
			await waitFor(`${name} button`, () => clickButton(ctx.cdp, name), { timeout: 15_000, interval: 200 });
		}
		if (seen.size !== WORDS.length) throw new Error(`only ${seen.size} words were graded`);
		const saved = await waitFor(
			'the unsent-reviews line',
			async () => (await bodyText(ctx.cdp)).match(/(\d+) reviews? (?:are|is) saved on this device/)?.[0],
			{ timeout: 15_000 }
		).catch(async (e) => {
			// Say what the page shows instead: the offline note and the start of the page text.
			const note = await ctx.cdp.eval(
				'document.querySelector("[data-offline-note]")?.innerText ?? "(no offline note)"'
			);
			screenshot('06-offline-session-done-failed');
			throw new Error(
				`${e.message}; offline note: ${jsLiteral(note)}; page: ${jsLiteral((await bodyText(ctx.cdp)).slice(0, 300))}`
			);
		});
		screenshot('06-offline-session-done');
		if (await ctx.serverReachable()) throw new Error('server came back');
		return { graded: [...seen.entries()], saved };
	});

	await rec.step('restart offline with unsent reviews: the outbox survives', async () => {
		// The outbox is IndexedDB with strict durability (lib/studycore/outboxStore.ts): a record is on disk once it is
		// in the store. Until it moved off localStorage, Chromium's late commit lost 2 of 4 reviews to an immediate
		// force-stop and the driver paused 8 s here; now it waits for the four reviews (outboxCount counts only the
		// event records, not queued card writes), then kills the app for real. `held` is that count.
		const held = await waitFor(
			'the four reviews in the outbox',
			async () => {
				const n = await outboxCount(ctx.cdp);
				return n >= WORDS.length ? n : null;
			},
			{
				timeout: 15_000,
				interval: 300
			}
		);
		ctx.cdp.close();
		const c = await ctx.coldStart('offline_2');
		ctx.cdp = c.cdp;
		const saved = await waitFor(
			'the unsent-reviews line',
			async () => (await bodyText(ctx.cdp)).match(/(\d+) reviews? (?:are|is) saved on this device/)?.[0],
			{ timeout: 30_000 }
		);
		if (!saved.startsWith(`${WORDS.length} `))
			throw new Error(`the outbox kept ${saved}; ${WORDS.length} were graded`);
		return { saved, outboxRecords: held };
	});

	await rec.step('back online: airplane mode off, server up, the outbox drains', async () => {
		radiosOn();
		await ctx.startServer();
		const t0 = Date.now();
		await waitFor(
			'"Everything saved offline is sent."',
			async () => /Everything saved offline is sent\./.test(await bodyText(ctx.cdp)),
			{ timeout: 60_000, interval: 1000 }
		).catch(async () => {
			// Not drained by the online event: opening the app flushes (the documented rule), so restart it.
			num.drainedWithoutRestart = false;
			ctx.cdp.close();
			ctx.cdp = (await ctx.coldStart('online_2')).cdp;
		});
		await waitFor('the server to hold the reviews', async () => (await serverReviews()).length >= WORDS.length, {
			timeout: 60_000,
			interval: 1000
		});
		num.drainMs = Date.now() - t0;
		screenshot('07-online-sent');
		return { drainMs: num.drainMs };
	});

	const verify = async (label) => {
		const r = await serverReviews();
		const ids = new Set(r.map((e) => e.id));
		const cardIds = new Set(r.map((e) => e.payload.cardId));
		const grades = r.map((e) => e.payload.grade).sort();
		if (r.length !== WORDS.length || ids.size !== WORDS.length || cardIds.size !== WORDS.length)
			throw new Error(
				`${label}: ${r.length} events, ${ids.size} ids, ${cardIds.size} cards (want ${WORDS.length})`
			);
		if (JSON.stringify(grades) !== JSON.stringify([...recorded].sort()))
			throw new Error(`${label}: grades ${grades} differ from ${recorded}`);
		return { events: r.length, distinctIds: ids.size, grades };
	};
	await rec.step(
		'exactly once: the server holds each review once',
		async () => (num.afterDrain = await verify('after drain'))
	);

	for (const n of [1, 2]) {
		await rec.step(`restart ${n} (online): nothing is sent twice`, async () => {
			ctx.cdp.close();
			const c = await ctx.coldStart(`online_restart${n}`);
			ctx.cdp = c.cdp;
			// The outbox was empty before the restart, so its flush on open has nothing to wait for: watch for a second
			// send for RESEND_WINDOW_MS (app.mjs), then count. A review sent twice would then be on the server.
			await resendWindow(ctx.cdp);
			await ctx.cdp.eval(FRAMES);
			const text = await bodyText(ctx.cdp);
			if (/reviews? (?:are|is) saved on this device/.test(text))
				throw new Error('an unsent-reviews line is showing');
			return await verify(`restart ${n}`);
		});
	}
}

/** After the shell suite: radios on, server up, the app cold-started online (the offline suite may have failed anywhere). */
export async function recoverOnline(ctx) {
	await ctx.rec.step('recover: back online, server up, app restarted', async () => {
		radiosOn();
		if (!(await ctx.serverUp())) await ctx.startServer();
		ctx.cdp?.close();
		ctx.cdp = (await ctx.coldStart('recovered')).cdp;
		return { online: await ctx.cdp.eval('navigator.onLine') };
	});
}
