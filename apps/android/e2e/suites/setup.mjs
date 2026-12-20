// What every run does first (#35): seed the server and the first learner, settle the device, install and launch
// the APK, the first-run screen (address, the plain-http warning, Open), the web app on the server's origin, the
// title-bar check (#283) on both screens, and the first sign-in with the service worker in control. A failure here
// ends the run (rec.failed): every suite needs a signed-in app.
import { jsLiteral } from '../jsLiteral.mjs';
import { execFileSync } from 'node:child_process';
import { join } from 'node:path';
import { PKG, adb, connectPage, gmsSettled, screenshot, waitFor } from '../lib.mjs';
import { FIRST_RUN, launch, newDocument, noTitleBar, rendered, stopped, writeLocalStorage } from '../app.mjs';
import { SW_STATE } from '../diagnose.mjs';
import { apiClient, login, pulled } from '../server.mjs';
import { appSessionToken, strokesPack } from './common.mjs';
import { restartIfKilled } from '../recover.mjs';

/** The first learner's four cards (the shell suite studies them offline). */
export const WORDS = ['私', '学校', '行く', '飲む'];

const firstRunForm = (cdp) =>
	waitFor('the first-run form', () => cdp.eval('!!document.getElementById("address")'), { timeout: 45_000 });

export async function run(ctx) {
	const { rec, num, run: cfg, learnerA } = ctx;

	await rec.step('server: seed packs, create a learner with four cards', async () => {
		// The fixture dictionaries plus a tiny generated strokes pack (two characters with two strokes each; the touch suite).
		const extraPacks = strokesPack(join(cfg.work, 'strokes-pack'));
		// The sample dictionary ja-mini (plugins/samples): the core suite keeps it on the device for its offline path (#455).
		execFileSync(
			cfg.bin,
			[
				'seed',
				'--data',
				cfg.dataDir,
				'--packs',
				[cfg.packs, ...extraPacks, join(cfg.repo, 'plugins/samples/ja-mini')].join(',')
			],
			{ env: cfg.env, stdio: 'pipe' }
		);
		execFileSync(cfg.bin, ['adduser', '--data', cfg.dataDir, '--username', learnerA.username], {
			env: { ...cfg.env, QINQIN_PASSWORD: learnerA.password },
			stdio: 'pipe'
		});
		// The learners of the suites after `shell`.
		for (const l of Object.values(ctx.learners)) {
			execFileSync(
				cfg.bin,
				['adduser', '--data', cfg.dataDir, '--username', l.username, ...(l.admin ? ['--admin'] : [])],
				{ env: { ...cfg.env, QINQIN_PASSWORD: l.password }, stdio: 'pipe' }
			);
		}
		await ctx.startServer();
		learnerA.token = await login(ctx.HOST, learnerA.username, learnerA.password, 'android-e2e');
		learnerA.api = apiClient(ctx.HOST, learnerA.token);
		const list = await learnerA.api('/api/workspaces');
		learnerA.wsId = list.find((w) => w.language === 'ja').id;
		const now = Date.now();
		const rows = [];
		for (const [i, written] of WORDS.entries()) {
			const hits = await learnerA.api(`/api/search?q=${encodeURIComponent(written)}&lang=ja`);
			const entryId = hits.find((h) => h.written === written)?.id;
			if (!entryId) throw new Error(`no entry for ${written}`);
			rows.push({
				workspaceId: learnerA.wsId,
				id: `c-vocab-${entryId}`,
				kind: 'vocab',
				entryId,
				written,
				entryKind: null,
				sentenceId: null,
				skipKinds: [],
				deckIds: ['general'],
				createdAt: new Date(now - 864e6 + i * 1000).toISOString(),
				extra: {},
				updatedAt: new Date(now).toISOString(),
				deletedAt: null
			});
		}
		await learnerA.api('/api/sync/push', { cards: rows, deckSettings: [], events: [] });
		// A pull round ships rows stamped before a whole second: wait until one ships all four.
		await pulled(
			learnerA.api,
			learnerA.wsId,
			rows.map((r) => r.id)
		);
		return { cards: rows.length };
	});
	if (rec.failed) return;

	await rec.step(
		'device: wait for Google Play services to settle (its restart kills apps)',
		async () => (num.gms = await gmsSettled())
	);

	await rec.step('device: reverse the port, install the debug APK, first launch', async () => {
		num.apiLevel = adb(['shell', 'getprop', 'ro.build.version.sdk']);
		adb(['reverse', `tcp:${cfg.port}`, `tcp:${cfg.port}`]);
		adb(['install', '-r', '-t', cfg.apk], { timeout: 300_000 });
		// A busy software emulator shows "isn't responding" dialogs that swallow touches: do not show them.
		adb(['shell', 'settings', 'put', 'global', 'hide_error_dialogs', '1'], { soft: true });
		for (let attempt = 1; ; attempt++) {
			try {
				adb(['shell', 'pm', 'clear', PKG], { soft: true });
				const l = launch();
				num.coldStart_firstRun = { amStartTotalMs: l.totalTimeMs, amStartWaitMs: l.waitTimeMs, attempt };
				ctx.cdp = await connectPage(FIRST_RUN, { timeout: 90_000 });
				await waitFor(
					'the first-run form',
					() =>
						ctx.cdp.eval(
							'!!document.getElementById("address") && document.getElementById("title").textContent.length > 0'
						),
					{ timeout: 45_000 }
				);
				num.coldStart_firstRun.bridge = await ctx.cdp.eval(
					'typeof window.Capacitor !== "undefined" && window.Capacitor.isNativePlatform()'
				);
				break;
			} catch (err) {
				if (attempt >= 3) throw err;
				console.log(`first launch failed (${err.message}); retrying once`);
				ctx.cdp?.close();
				// A process slow to end must not end the retries: log it and go on.
				await stopped().catch((e) => console.log(`the app did not stop in time (${e.message}); going on`));
			}
		}
		screenshot('01-first-run');
		return { ...num.coldStart_firstRun };
	});
	if (rec.failed) return;

	await rec.step(
		'first-run screen: no title bar, the WebView starts at or above the bottom of the status bar (#283)',
		async () =>
			noTitleBar(ctx, 'first-run', async () => {
				ctx.cdp?.close();
				adb(['shell', 'pm', 'clear', PKG], { soft: true });
				launch();
				ctx.cdp = await connectPage(FIRST_RUN, { timeout: 90_000 });
				await firstRunForm(ctx.cdp);
			})
	);
	if (rec.failed) return;

	await rec.step('first-run screen: address entry, plain-http warning, Open', async () => {
		// The emulator image may kill the app here too (a Google Play services restart): start the screen anew, twice at most.
		for (let attempt = 1; ; attempt++) {
			try {
				await ctx.cdp.eval(
					`(() => { const i = document.getElementById("address"); i.value = ${jsLiteral(ctx.ORIGIN)}; document.getElementById("form").requestSubmit(); })()`
				);
				await waitFor(
					'the check to finish',
					() => ctx.cdp.eval('!!document.querySelector("#actions button.primary")'),
					{ timeout: 30_000 }
				);
				const notes = await ctx.cdp.eval('document.getElementById("notes").innerText');
				screenshot('02-address-checked');
				if (!/plain http|http/i.test(notes) || !/Found a qinqin server/.test(notes))
					throw new Error(`unexpected notes: ${notes}`);
				// The click recreates the activity: answer first, click in the next task (a reply raced the destroyed page).
				await ctx.cdp.eval(
					'setTimeout(() => document.querySelector("#actions button.primary").click(), 50); true'
				);
				ctx.cdp.close();
				const t0 = Date.now();
				// Open saves the address and recreates the activity in the same process. The emulator image can kill
				// that process meanwhile (#767: a Google Play services restart), and nothing starts it again: start the
				// app once, as its user would, and it must open the saved server, not the first-run screen.
				const { value: page, restarted } = await restartIfKilled(
					() => connectPage(ctx.ORIGIN + '/', { timeout: 90_000, alive: true }),
					{
						restart: (err) => {
							console.log(`the app was killed after Open (${err.message}); starting it again`);
							num.appStartsAfterKill = (num.appStartsAfterKill || 0) + 1;
							(num.appKills ||= []).push(...(err.reasons ?? []));
							launch();
						}
					}
				);
				ctx.cdp = page;
				num.openToServerPageMs = Date.now() - t0;
				return restarted ? { notes, attempt, restartedAfterKill: true } : { notes, attempt };
			} catch (err) {
				if (attempt >= 3 || err?.final || !/socket closed|No page|not found/i.test(err.message)) throw err;
				console.log(`first-run screen failed (${err.message}); starting it again`);
				ctx.cdp?.close();
				// A process slow to end must not end the retries: log it and go on.
				await stopped().catch((e) => console.log(`the app did not stop in time (${e.message}); going on`));
				adb(['shell', 'pm', 'clear', PKG], { soft: true });
				launch();
				ctx.cdp = await connectPage(FIRST_RUN, { timeout: 90_000 });
				await firstRunForm(ctx.cdp);
			}
		}
	});
	if (rec.failed) return;

	await rec.step('web app: loads on the server origin, Capacitor bridge present, secure context', async () => {
		await rendered(ctx.cdp, 'the web app', 20, 60_000);
		screenshot('03-web-app');
		const r = await ctx.cdp.eval(
			`({ native: window.Capacitor?.isNativePlatform?.() === true, shell: typeof window.Capacitor?.Plugins?.QinqinShell, app: typeof window.Capacitor?.Plugins?.App, secure: isSecureContext, url: location.href })`
		);
		if (!r.native || !r.secure) throw new Error(JSON.stringify(r));
		return r;
	});
	if (rec.failed) return;

	await rec.step(
		'web app: no title bar, the WebView starts at or above the bottom of the status bar (#283)',
		async () =>
			noTitleBar(ctx, 'web-app', async () => {
				ctx.cdp?.close();
				launch();
				ctx.cdp = await connectPage(ctx.ORIGIN + '/', { timeout: 90_000 });
				await rendered(ctx.cdp, 'the web app', 20, 60_000);
			})
	);
	if (rec.failed) return;

	await rec.step('sign in (token in localStorage), service worker registers and controls', async () => {
		const appToken = await appSessionToken(ctx.HOST, learnerA.username, learnerA.password);
		await newDocument(
			ctx.cdp,
			() =>
				writeLocalStorage(
					ctx,
					() =>
						ctx.cdp.eval(`localStorage.setItem('qinqin.token', ${jsLiteral(appToken)}); location.reload()`),
					appToken
				),
			'the signed-in page',
			{ timeout: 60_000 }
		);
		await waitFor('the worker ready', () => ctx.cdp.eval('navigator.serviceWorker.ready.then(() => true)'), {
			timeout: 60_000
		});
		await newDocument(ctx.cdp, () => ctx.cdp.eval('location.reload()'), 'the reloaded page', { timeout: 60_000 });
		await waitFor('the worker controlling', () => ctx.cdp.eval('navigator.serviceWorker.controller !== null'), {
			timeout: 30_000
		});
		// Signed in for real: Home with its greeting (the later steps need a signed-in app with its workspaces).
		await ctx.waitOnPage(
			'signIn',
			'Home, signed in',
			() => ctx.cdp.eval('location.pathname === "/" && !!document.querySelector(".home > h1")'),
			{ timeout: 45_000 }
		);
		const sw = await ctx.cdp.eval(SW_STATE);
		num.serviceWorker = {
			registrations: sw.registrations.length,
			active: sw.registrations[0]?.active,
			controller: sw.controller
		};
		num.userAgent = sw.ua;
		return sw;
	});
}
