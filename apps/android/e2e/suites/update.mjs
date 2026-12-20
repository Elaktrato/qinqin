// Update suite (#731): the app updates itself from a release, against a fake GitHub (updateFeed.mjs). The CI build is
// made with -PqinqinUpdateTestFeed=http://localhost:8790 (reached through `adb reverse`), so the updater asks that
// origin and compares a download with the app's own (debug) certificate. The workflow also builds the same app at a
// higher version (E2E_UPDATE_APK, versionName E2E_UPDATE_VERSION) and re-signs it with a throw-away key
// (E2E_UPDATE_APK_OTHER_KEY).
//   1. "Check for app updates" off: a check sends nothing at all;
//   2. on: one request with the fixed user agent and no cookie; the newer release shows the notice; Android's
//      "Install unknown apps" is asked for first (the notice's Allow opens Android's setting);
//   3. a .sha256 that does not match is refused, and so is an APK signed with another key; nothing is left in the cache;
//   4. the checked APK is handed to Android: its install prompt shows, the file is already gone from the cache; the
//      prompt is cancelled (installing would replace the app under the suite);
//   5. Later hides the notice; Settings → About still shows the line.
import { readFileSync } from 'node:fs';
import { jsLiteral } from '../jsLiteral.mjs';
import { adb, screenshot, waitFor } from '../lib.mjs';
import { back, bodyText, click, find, resumedActivity, waitText } from '../page.mjs';
import { FEED_PORT, USER_AGENT, sha256, shaFile, startFeed } from '../updateFeed.mjs';

const U = 'window.Capacitor.Plugins.QinqinUpdate';
const HEADING = (version) => `Version ${version} is ready`;

/** The updater's status as the shell answers it. */
const status = (cdp) => cdp.eval(`${U}.status()`);

/** A check now (the test build lets `force` skip the day; never the switch or the connection). */
const forceCheck = (cdp) => cdp.eval(`${U}.check({ force: true })`);

/** Makes the page read the shell's status again, as when it comes back to the front. */
const nudgePage = (cdp) => cdp.eval(`document.dispatchEvent(new Event('visibilitychange'))`);

/** What the updater keeps in the app's cache (cache/updates/): the file names, [] when empty or absent. */
function cached(pkg) {
	const out = adb(['shell', `run-as ${pkg} ls cache/updates 2>/dev/null; echo ls-done`], { soft: true });
	return out
		.split('\n')
		.map((l) => l.trim())
		.filter((l) => l !== '' && l !== 'ls-done');
}

/** Waits for the shell's status to pass `ok`, nudging the page so that its notice follows. */
async function statusWhen(ctx, what, ok, timeout = 60_000) {
	return waitFor(
		`the updater: ${what}`,
		async () => {
			const s = await status(ctx.cdp);
			return ok(s) ? s : null;
		},
		{ timeout, interval: 500 }
	);
}

export async function run(ctx) {
	const { rec, num, PKG } = ctx;
	const version = process.env.E2E_UPDATE_VERSION || '0.6.1';
	const newer = readFileSync(process.env.E2E_UPDATE_APK || '');
	const otherKey = readFileSync(process.env.E2E_UPDATE_APK_OTHER_KEY || '');
	let feed = null;
	const out = {};

	const ready = await rec.step('update: a fake GitHub, and the test build’s updater', async () => {
		feed = await startFeed({
			port: FEED_PORT,
			version,
			notes: '## Changed\n\n- **The app updates itself** from GitHub releases.',
			publicOrigin: `http://localhost:${FEED_PORT}`
		});
		adb(['reverse', `tcp:${FEED_PORT}`, `tcp:${FEED_PORT}`]);
		// Android's "Install unknown apps" for qinqin as on a new phone: not allowed.
		adb(['shell', 'appops', 'set', PKG, 'REQUEST_INSTALL_PACKAGES', 'default']);
		feed.serve({ apk: newer, sha: shaFile(sha256(newer), feed.apkName) });
		const s = await status(ctx.cdp);
		if (s.active !== true) throw new Error(`the test build's updater is not active: ${JSON.stringify(s)}`);
		return { installed: s.installed, canInstall: s.canInstall, newer: newer.length, otherKey: otherKey.length };
	});
	if (!ready) {
		await feed?.stop();
		return;
	}

	await rec.step('update: with "Check for app updates" off, a check sends nothing', async () => {
		await ctx.cdp.eval(`${U}.setEnabled({ on: false })`);
		const before = feed.requests.length;
		// check() answers after the request it would have sent: nothing to wait for beyond its answer.
		const s = await forceCheck(ctx.cdp);
		const sent = feed.requests.length - before;
		if (sent !== 0) throw new Error(`${sent} request(s) sent with the switch off`);
		if (s.available !== null) throw new Error('an update appeared with the switch off');
		await ctx.cdp.eval(`${U}.setEnabled({ on: true })`);
		return { sent, enabled: s.enabled };
	});

	await rec.step('update: on, one request names the newer release and the notice shows', async () => {
		const before = feed.requests.length;
		const s = await forceCheck(ctx.cdp);
		const sent = feed.requests.slice(before);
		if (sent.length !== 1 || sent[0].path !== '/repos/Elaktrato/qinqin/releases/latest')
			throw new Error(`requests: ${JSON.stringify(sent)}`);
		if (sent[0].ua !== USER_AGENT || sent[0].cookie !== null)
			throw new Error(`headers: ${JSON.stringify(sent[0])}`);
		if (s.available?.version !== version) throw new Error(`no update named: ${JSON.stringify(s)}`);
		await nudgePage(ctx.cdp);
		await waitText(ctx.cdp, new RegExp(HEADING(version).replace(/\./g, '\\.')), { timeout: 20_000 });
		const text = await bodyText(ctx.cdp);
		if (!/permission for qinqin to install updates/.test(text))
			throw new Error('the notice does not ask for Allow');
		screenshot('update-notice');
		out.request = sent[0];
		return out.request;
	});

	await rec.step(
		'update: Allow opens Android’s setting; back with it allowed, a wrong SHA-256 is refused',
		async () => {
			// The .sha256 names another file's hash: the download must be refused.
			feed.serve({ apk: newer, sha: shaFile(sha256(otherKey), feed.apkName) });
			await click(ctx.cdp, find.named('Allow', '.notice-banners button'));
			await waitFor('Android’s "Install unknown apps" setting', () => /settings/i.test(resumedActivity()), {
				timeout: 30_000
			});
			screenshot('update-allow-setting');
			adb(['shell', 'appops', 'set', PKG, 'REQUEST_INSTALL_PACKAGES', 'allow']);
			back();
			await waitFor('the app in front again', () => resumedActivity().includes(PKG), { timeout: 30_000 });
			// Back in front with installs allowed, the page starts the update by itself.
			const s = await statusWhen(
				ctx,
				'the wrong checksum refused',
				(x) => x.phase === 'idle' && x.error !== null
			);
			if (s.error !== 'sha') throw new Error(`error ${s.error}, want sha`);
			await nudgePage(ctx.cdp);
			await waitText(ctx.cdp, /did not match its checksum/, { timeout: 20_000 });
			const left = cached(PKG);
			if (left.length > 0) throw new Error(`left in the cache: ${left.join(', ')}`);
			screenshot('update-refused-sha');
			return { error: s.error, cache: left };
		}
	);

	await rec.step('update: an APK signed with another key is refused', async () => {
		feed.serve({ apk: otherKey, sha: shaFile(sha256(otherKey), feed.apkName) });
		// The release now names the other file's size: the app learns it from a new answer, as from GitHub.
		await forceCheck(ctx.cdp);
		await ctx.cdp.eval(`${U}.update()`);
		const s = await statusWhen(ctx, 'the other key refused', (x) => x.phase === 'idle' && x.error !== null);
		if (s.error !== 'certificate') throw new Error(`error ${s.error}, want certificate`);
		await nudgePage(ctx.cdp);
		await waitText(ctx.cdp, /not signed with qinqin/, { timeout: 20_000 });
		const left = cached(PKG);
		if (left.length > 0) throw new Error(`left in the cache: ${left.join(', ')}`);
		return { error: s.error, cache: left };
	});

	await rec.step('update: the checked APK goes to Android’s installer, the file already gone', async () => {
		feed.serve({ apk: newer, sha: shaFile(sha256(newer), feed.apkName) });
		await forceCheck(ctx.cdp);
		await ctx.cdp.eval(`${U}.update()`);
		await waitFor('Android’s install prompt', () => /packageinstaller/i.test(resumedActivity()), {
			timeout: 90_000,
			interval: 1000
		});
		screenshot('update-install-prompt');
		const left = cached(PKG);
		if (left.length > 0) throw new Error(`left in the cache: ${left.join(', ')}`);
		// Cancel: installing would replace the app under the suite.
		back();
		await waitFor('the app in front again', () => resumedActivity().includes(PKG), { timeout: 30_000 });
		const s = await statusWhen(ctx, 'the cancelled prompt', (x) => x.phase === 'idle');
		const installed = adb(['shell', 'dumpsys', 'package', PKG], { soft: true }).match(/versionName=(\S+)/)?.[1];
		if (installed === version) throw new Error('the update was installed although the prompt was cancelled');
		return { error: s.error, installed, cache: left };
	});

	await rec.step('update: Later hides the notice; Settings → About keeps the line', async () => {
		await nudgePage(ctx.cdp);
		await waitText(ctx.cdp, new RegExp(HEADING(version).replace(/\./g, '\\.')), { timeout: 20_000 });
		await click(ctx.cdp, find.named('Later', '.notice-banners button'));
		await waitFor(
			'the notice gone',
			async () =>
				!(await ctx.cdp.eval(`!!document.querySelector(${jsLiteral(`[aria-label="${HEADING(version)}"]`)})`)),
			{ timeout: 20_000 }
		);
		const s = await status(ctx.cdp);
		if (s.notice !== false) throw new Error('the shell still shows the notice');
		await ctx.cdp.eval(`location.assign('/settings?tab=about')`);
		await waitText(ctx.cdp, /Check for app updates/, { timeout: 30_000 });
		const text = await bodyText(ctx.cdp);
		if (!text.includes(HEADING(version))) throw new Error('About does not name the new version');
		screenshot('update-about');
		num.update = { requests: feed.requests.length };
		return { notice: s.notice };
	});

	await feed.stop();
	adb(['reverse', '--remove', `tcp:${FEED_PORT}`], { soft: true });
}
