// TEMPORARY experiment for #771 (removed before review): many cold starts, online and offline, each recording
// whether the WebView showed Chromium's error page first, whether the page ended up controlled by the service worker,
// and the logcat lines of that start (chromium with service worker logging, the shell, the activity manager).
import { adb, connectPage, pidofProbe, waitFor } from '../lib.mjs';
import { FIRST_RUN, bodyText, launch, leftFront, newDocument, stopped } from '../app.mjs';
import { SW_STATE, WHERE } from '../diagnose.mjs';
import { shellRetries } from '../lib.mjs';
import { sleep } from '../waits.mjs';

const N_ONLINE = Number(process.env.E2E_SWDIAG_ONLINE || 4);
const N_OFFLINE = Number(process.env.E2E_SWDIAG_OFFLINE || 40);
const RELEVANT = /chromium|cr_|qinqin-shell|ServiceWorker|service_worker|embedded_worker|ActivityManager.*qinqin|Capacitor\(|WebView/i;

const deviceNow = () => adb(['shell', 'date', '+%m-%d %H:%M:%S.000'], { soft: true }).trim();

function logSince(t) {
	const all = adb(['logcat', '-d', '-v', 'time', '-T', t], { soft: true, timeout: 60_000 });
	return all
		.split('\n')
		.filter((l) => RELEVANT.test(l))
		.filter((l) => !/Capacitor\/Console|Capacitor\/Plugin|V\/Capacitor\(/.test(l))
		.map((l) => l.slice(0, 260));
}

async function oneStart(ctx, label, i) {
	await leftFront();
	await stopped();
	const t = deviceNow();
	const retriesBefore = shellRetries.count;
	const t0 = Date.now();
	launch();
	const cdp = await connectPage([ctx.ORIGIN + '/', FIRST_RUN], { timeout: 60_000 });
	await waitFor('text', async () => (await bodyText(cdp)).trim().length > 20, { timeout: 30_000 });
	const first = await cdp.eval(WHERE);
	const firstText = (await bodyText(cdp)).replace(/\s+/g, ' ').slice(0, 160);
	const firstMs = Date.now() - t0;
	const error = String(first.href).startsWith('chrome-error:');
	let final = first;
	let finalCdp = cdp;
	let sw = null;
	let swDomain = null;
	let targets = null;
	if (error) {
		try {
			targets = (await (await fetch('http://127.0.0.1:9222/json')).json()).map((t) => `${t.type} ${t.url}`);
		} catch (e) {
			targets = String(e.message);
		}
		try {
			const events = [];
			for (const m of ['ServiceWorker.workerRegistrationUpdated', 'ServiceWorker.workerVersionUpdated', 'ServiceWorker.workerErrorReported'])
				cdp.on(m, (p) => events.push({ m, p }));
			await cdp.send('ServiceWorker.enable', {}, 5000);
			await sleep(1500);
			swDomain = events;
		} catch (e) {
			swDomain = String(e.message);
		}
		console.log(`SWDIAG-ERROR targets=${JSON.stringify(targets)} sw=${JSON.stringify(swDomain).slice(0, 3000)}`);
		const raw = adb(['logcat', '-d', '-v', 'time', '-T', t], { soft: true, timeout: 60_000 })
			.split('\n')
			.filter((l) => !/Capacitor\/Console|Capacitor\/Plugin|V\/Capacitor\(|AppsFilter|nativeloader/.test(l))
			.map((l) => l.slice(0, 240));
		console.log(`SWDIAG-RAW (${raw.length} lines)\n${raw.slice(0, 600).join('\n')}\nSWDIAG-RAW-END`);
		cdp.close();
		// The shell retries after a second: wait for a page that is not the error page.
		await sleep(4000);
		finalCdp = await connectPage([ctx.ORIGIN + '/', FIRST_RUN], { timeout: 60_000 });
		await waitFor('text', async () => (await bodyText(finalCdp)).trim().length > 20, { timeout: 30_000 }).catch(
			() => null
		);
		final = await finalCdp.eval(WHERE).catch((e) => ({ error: e.message }));
	}
	sw = await finalCdp.eval(SW_STATE).catch((e) => ({ error: e.message }));
	const r = {
		label,
		i,
		sinceOfflineMs: ctx.offlineAt ? Date.now() - ctx.offlineAt : null,
		firstMs,
		error,
		firstText: error ? firstText : undefined,
		final: final.href,
		controller: sw?.controller,
		active: sw?.registrations?.[0]?.active ?? null,
		retries: shellRetries.count - retriesBefore,
		pid: pidofProbe(ctx.PKG).pid
	};
	console.log(`SWDIAG ${JSON.stringify(r)}`);
	if (error || r.retries > 0 || !r.controller) {
		const lines = logSince(t);
		console.log(`SWDIAG-LOG ${label} #${i} (${lines.length} lines)\n${lines.slice(0, 400).join('\n')}`);
	}
	return { r, cdp: finalCdp };
}

export async function run(ctx) {
	const { rec, num } = ctx;
	const results = [];
	await rec.step('swdiag: chromium logging on', async () => {
		const props = {
			debuggable: adb(['shell', 'getprop', 'ro.debuggable'], { soft: true }).trim(),
			type: adb(['shell', 'getprop', 'ro.build.type'], { soft: true }).trim()
		};
		adb(
			[
				'shell',
				"echo '_ --enable-logging=stderr --v=0 --vmodule=*service_worker*=2,*embedded_worker*=2,*cache_storage*=1' > /data/local/tmp/webview-command-line"
			],
			{ soft: true }
		);
		props.file = adb(['shell', 'cat', '/data/local/tmp/webview-command-line'], { soft: true }).trim();
		return props;
	});
	await rec.step('swdiag: online cold starts', async () => {
		for (let i = 0; i < N_ONLINE; i++) {
			ctx.cdp?.close();
			const { r, cdp } = await oneStart(ctx, 'online', i);
			ctx.cdp = cdp;
			results.push(r);
		}
		return results.filter((r) => r.label === 'online').map((r) => [r.error ? 'E' : '.', r.controller ? 'c' : 'u', r.retries]);
	});
	await rec.step('swdiag: go offline', async () => {
		const off = await ctx.airplaneOn();
		ctx.offlineAt = Date.now();
		await ctx.stopServer();
		await waitFor('offline', async () => (await ctx.cdp.eval('navigator.onLine')) === false, { timeout: 20_000 }).catch(
			() => null
		);
		return { ride: await off.rideOut() };
	});
	await rec.step('swdiag: offline cold starts', async () => {
		for (let i = 0; i < N_OFFLINE; i++) {
			// Every other start comes right after a navigation inside the app (as the outbox restart does).
			if (i % 2 === 1 && ctx.cdp) {
				await newDocument(ctx.cdp, () => ctx.cdp.eval("location.assign('/study')"), '/study', {
					timeout: 20_000
				}).catch(() => null);
			}
			ctx.cdp?.close();
			const { r, cdp } = await oneStart(ctx, 'offline', i);
			ctx.cdp = cdp;
			results.push(r);
		}
		num.swdiag = results;
		const off = results.filter((r) => r.label === 'offline');
		return {
			errors: off.filter((r) => r.error).length,
			uncontrolled: off.filter((r) => !r.controller).length,
			marks: off.map((r) => `${r.error ? 'E' : '.'}${r.controller ? 'c' : 'u'}${r.retries}`).join(' ')
		};
	});
	await rec.step('swdiag: chromium lines in logcat', async () => {
		const all = adb(['logcat', '-d', '-v', 'time'], { soft: true, timeout: 60_000 }).split('\n');
		const cr = all.filter((l) => /chromium/.test(l));
		return { chromium: cr.length, sw: cr.filter((l) => /service_worker|embedded_worker/.test(l)).length, sample: cr.slice(-15) };
	});
	ctx.airplane(false);
	await ctx.startServer();
}
