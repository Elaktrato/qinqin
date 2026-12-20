// The emulator job's driver (#35): runs against a booted emulator with the app's APK built (CI: the `minified`
// one), drives the real app through adb and the WebView's DevTools socket, and prints a JSON summary (also
// e2e-out/summary.json).
//
//   E2E_BIN=<qinqin binary> E2E_APK=<app-minified.apk or app-debug.apk> node apps/android/e2e/drive.mjs
//
// It starts its own server on 127.0.0.1:E2E_PORT (default 8085, reached by the emulator through `adb reverse`, so
// the app's address is http://localhost:8085: a private http address, and a secure context for the service worker),
// seeds a learner with four cards, and walks the setup (suites/setup.mjs): first-run screen, address, web app,
// bridge, service worker, with the title-bar check (#283, chrome.mjs) after the first-run screen and after the web
// app opens. Passwords are generated per run and live only in this process and the throw-away data directory.
//
// Suites (#37), chosen by E2E_SUITES (comma list; default: all), each a module of suites/: `shell` = the offline,
// native-feature and storage steps of #35/#36 (shell.mjs); `core` = sign in through the UI, a study session with
// Back, a reader lookup, the bottom bar and the back button, and the offline dictionary path of #455 (core.mjs);
// `pages` = every route in Day and Night with layout invariants and screenshots (pages.mjs); `ime` = composition in
// search, a typing card, the journal (ime.mjs); `touch` = the writing pad and the tone pad under real adb touches
// (touch.mjs); `perf` = the numbers for the design doc (perf.mjs); `update` = the app updating itself from a release of a
// fake GitHub (#731, update.mjs: needs the test build and E2E_UPDATE_APK, E2E_UPDATE_APK_OTHER_KEY).
// Every run does the setup and the first sign-in;
// `core` and later suites run as other learners so that the shell suite's reviews and offline state do not interfere.
//
// Other modules: lib.mjs (adb, the DevTools client, the step recorder), waits.mjs (every wait: no fixed sleeps,
// record 0007 and #594), server.mjs (the server and API clients), app.mjs (launch, cold start, recovery, airplane
// mode), page.mjs (finding and touching elements). E2E_RECOVER=0 turns the recovery from an unplanned activity
// relaunch off (recover.mjs); E2E_DIAG=1 logs device configuration changes.
import { randomBytes } from 'node:crypto';
import { mkdirSync, mkdtempSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join, resolve } from 'node:path';
import { PKG, OUT, Recorder, adb, logcatTail, relaunches, shellRetries, startRelaunchWatch, waitForPage } from './lib.mjs';
import { airplane, airplaneOn, coldStart, forceStop, launch, reattach, startConfigWatch } from './app.mjs';
import { apiClient, createServer, rawClient } from './server.mjs';
import * as setup from './suites/setup.mjs';
import * as shell from './suites/shell.mjs';
import * as core from './suites/core.mjs';
import * as pages from './suites/pages.mjs';
import * as ime from './suites/ime.mjs';
import * as touch from './suites/touch.mjs';
import * as perf from './suites/perf.mjs';
import * as update from './suites/update.mjs';
import * as swdiag from './suites/swdiag.mjs';

const ALL_SUITES = ['shell', 'core', 'update', 'pages', 'ime', 'touch', 'perf'];
const LATER = { core, update, pages, ime, touch, perf, swdiag };
const SUITES = new Set(
	(process.env.E2E_SUITES || ALL_SUITES.join(','))
		.split(',')
		.map((x) => x.trim())
		.filter(Boolean)
);
const PORT = Number(process.env.E2E_PORT || 8085);
const REPO = resolve(new URL('../../..', import.meta.url).pathname);
// E2E_RECOVER=0 turns the recovery from an unplanned activity relaunch off (recover.mjs): for A/B runs of the flake.
const RECOVER = process.env.E2E_RECOVER !== '0';

const work = mkdtempSync(join(tmpdir(), 'qinqin-android-e2e-'));
const emptyPacks = join(work, 'no-packs');
mkdirSync(emptyPacks);
const run = {
	bin: resolve(process.env.E2E_BIN || ''),
	apk: resolve(process.env.E2E_APK || ''),
	port: PORT,
	repo: REPO,
	packs: join(REPO, 'apps/web/e2e/fixtures/packs'),
	work,
	dataDir: join(work, 'data'),
	env: {
		PATH: process.env.PATH,
		HOME: process.env.HOME,
		QINQIN_AUTO_SEED: '0',
		QINQIN_PACKS: emptyPacks,
		QINQIN_AI_PROVIDER: 'fake',
		QINQIN_SECRET: randomBytes(32).toString('base64')
	}
};
const server = createServer({ bin: run.bin, port: PORT, dataDir: run.dataDir, env: run.env });

const newLearner = (tag, admin = false) => ({
	tag,
	admin,
	username: `${tag}-${randomBytes(3).toString('hex')}`,
	password: `${randomBytes(12).toString('hex')}-Pw2!`,
	token: '',
	ws: {},
	api: null
});

const rec = new Recorder();
const num = rec.numbers;

/** What the suites share: the recorder, the page in use (ctx.cdp, replaced on every cold start), the app and the server. */
const ctx = {
	rec,
	num,
	run,
	suite: '',
	ORIGIN: `http://localhost:${PORT}`,
	HOST: server.host,
	PKG,
	cdp: null,
	// The first learner (the setup and the shell suite): its token and Japanese workspace are filled in by the setup.
	learnerA: {
		username: `learner-${randomBytes(3).toString('hex')}`,
		password: `${randomBytes(12).toString('hex')}-Pw1!`,
		token: '',
		wsId: 0,
		api: null
	},
	// One learner per later suite, so their cards and reviews never meet: B (core, pages; an administrator so that the
	// crawl reaches the admin pages), C (touch: pads), D (ime: a typing card), P (perf).
	learners: { B: newLearner('core', true), C: newLearner('touch'), D: newLearner('ime'), P: newLearner('perf') },
	signedAs: null,
	coldStart: (label) => coldStart(ctx, label),
	launch,
	forceStop,
	airplane,
	airplaneOn,
	startServer: server.start,
	stopServer: server.stop,
	serverUp: server.up,
	serverReachable: server.reachable,
	api: (tok) => apiClient(server.host, tok),
	rawApi: (tok) => rawClient(server.host, tok),
	/** A wait for the page to change; a timeout records the page's state under numbers.pageState[label] (#352). */
	waitOnPage: (label, what, fn, opts) =>
		waitForPage(ctx.cdp, ctx.ORIGIN, what, fn, opts, (state) => {
			num.pageState = { ...(num.pageState || {}), [label]: state };
		})
};

let stopWatches = () => {};

async function main() {
	if (RECOVER) {
		rec.recover = () => reattach(ctx);
		// No page attached yet: nothing can be dead.
		rec.since = () => ctx.cdp?.attachedAt ?? relaunches.count;
	}
	stopWatches = startRelaunchWatch();
	if (process.env.E2E_DIAG === '1') {
		const stopConfig = startConfigWatch();
		const stopRelaunch = stopWatches;
		stopWatches = () => {
			stopConfig();
			stopRelaunch();
		};
	}

	// EXPERIMENT #771: WebView service worker logging from the first start; a logcat dump at every shell retry.
	adb(
		[
			'shell',
			"echo '_ --enable-logging=stderr --v=0 --vmodule=*service_worker*=2,*embedded_worker*=2,*cache_storage*=1,*navigation_request*=1' > /data/local/tmp/webview-command-line"
		],
		{ soft: true }
	);
	const dump = (n, when) => {
		const all = adb(['logcat', '-d', '-v', 'time'], { soft: true, timeout: 60_000 }).split('\n');
		const keep = all
			.filter((l) => /chromium|cr_|qinqin-shell|ActivityManager|lowmemorykiller|WebView|ServiceWorker/i.test(l))
			.filter((l) => !/Capacitor\/Console|Capacitor\/Plugin/.test(l))
			.slice(-300)
			.map((l) => l.slice(0, 300));
		console.log(`SWDIAG-RETRY #${n} ${when}\n${keep.join('\n')}\nSWDIAG-RETRY-END`);
	};
	shellRetries.onRelaunch((n) => {
		dump(n, 'at the retry');
		setTimeout(() => dump(n, '6 s later'), 6000);
	});
	await setup.run(ctx);
	if (rec.failed) return;

	if (SUITES.has('shell')) await shell.run(ctx);
	const later = Object.keys(LATER).filter((n) => SUITES.has(n));
	if (later.length > 0) {
		await shell.recoverOnline(ctx);
		for (const name of later) {
			ctx.suite = name;
			rec.startSuite();
			await LATER[name].run(ctx);
		}
	}
	ctx.cdp?.close();
}

try {
	if (!process.env.E2E_BIN || !process.env.E2E_APK) throw new Error('set E2E_BIN and E2E_APK');
	await main();
} catch (err) {
	await rec.step('driver', async () => {
		throw err;
	});
} finally {
	try {
		airplane(false);
	} catch {
		// Leave the emulator as found.
	}
	const log = logcatTail(rec.failed ? 150 : 20);
	try {
		writeFileSync(join(OUT, 'logcat.txt'), log);
	} catch (err) {
		console.log(`cannot write ${OUT}: ${err.message}`);
	}
	await server.stop();
	stopWatches();
	// The shell's retries of the server's first page (ShellWebViewClient): on an offline cold start the service worker
	// can miss the first navigation. A retry is not a failure; the steps still fail on any error page.
	num.shellRetries = shellRetries.count;
	console.log(`out dir: ${OUT}`);
	rec.write();
	process.exit(rec.summary().ok ? 0 : 1);
}
