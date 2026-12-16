// The web app bundled in the Android app (#456) in the browser suite: the build served by a static server of its own
// at a name under localhost (the bundled page's origin, with a port), a qinqin server at http://127.0.0.1:<port> that
// allows that origin (QINQIN_APP_ORIGINS), and a fake shell in the page whose QinqinShell.bundledServer names the
// server, as the Android shell does on a plain-http server. Everything else of the shell answers nothing.

import { createReadStream, existsSync, readFileSync, statSync } from 'node:fs';
import { createServer, type Server } from 'node:http';
import { extname, join, normalize } from 'node:path';
import type { BrowserContext } from '@playwright/test';
import { bundledIndexHtml } from '../../scripts/android-bundle.mjs';
import { webRoot } from './build';

const TYPES: Record<string, string> = {
	'.html': 'text/html; charset=utf-8',
	'.js': 'text/javascript; charset=utf-8',
	'.mjs': 'text/javascript; charset=utf-8',
	'.css': 'text/css; charset=utf-8',
	'.json': 'application/json',
	'.webmanifest': 'application/manifest+json',
	'.svg': 'image/svg+xml',
	'.png': 'image/png',
	'.woff2': 'font/woff2',
	'.wasm': 'application/wasm',
	'.txt': 'text/plain; charset=utf-8'
};

export interface BundledApp {
	/** The bundled page's origin, a name under localhost as the shell gives it (with a port). */
	origin: string;
	stop: () => Promise<void>;
}

/**
 * serveBundle serves apps/web/build as Capacitor's local server does: a file by its path, any other path the app's
 * index.html (its fallback). index.html is the APK's copy, with the meta CSP the Android build writes into it
 * (scripts/android-bundle.mjs), so the suite runs under the bundled page's policy.
 */
export async function serveBundle(): Promise<BundledApp> {
	const root = join(webRoot, 'build');
	const index = join(root, 'index.html');
	const page = bundledIndexHtml(readFileSync(index, 'utf8'));
	const server: Server = createServer((req, res) => {
		const path = decodeURIComponent(new URL(req.url ?? '/', 'http://localhost').pathname);
		const file = normalize(join(root, path));
		const inside = file.startsWith(root + '/') && existsSync(file) && statSync(file).isFile();
		const served = inside ? file : index;
		res.writeHead(200, {
			'content-type': TYPES[extname(served)] ?? 'application/octet-stream',
			'cache-control': 'no-cache'
		});
		if (served === index) res.end(page);
		else createReadStream(served).pipe(res);
	});
	await new Promise<void>((resolve) => server.listen(0, '127.0.0.1', resolve));
	const address = server.address();
	const port = typeof address === 'object' && address !== null ? address.port : 0;
	return {
		// The shell's name for http://192.168.1.20:8085 (BundleModeTest.java); Chromium resolves any name under
		// localhost to this machine.
		origin: `http://s2f44a8eb9e5d9a57.localhost:${port}`,
		stop: () => new Promise((resolve) => server.close(() => resolve()))
	};
}

/**
 * fakeShell puts a Capacitor global in every page of the context: the native platform, and plugins whose every
 * method answers nothing, except QinqinShell.bundledServer, which names `server` (only on the bundled page, as the
 * shell does), and QinqinShell.reportOutbox, which keeps the last counts in `window.qinqinOutbox` and `window.qinqinFiles`.
 */
export async function fakeShell(context: BrowserContext, server: string): Promise<void> {
	await context.addInitScript((serverOrigin) => {
		const nothing = async () => ({});
		const listener = async () => ({ remove: async () => undefined });
		const plugin = (name: string) =>
			new Proxy(
				{},
				{
					get: (_target, method) => {
						if (method === 'then') return undefined;
						if (method === 'addListener') return listener;
						if (name === 'QinqinShell' && method === 'bundledServer')
							return async () => ({
								server: location.hostname.endsWith('.localhost') ? serverOrigin : null
							});
						if (name === 'QinqinShell' && method === 'reportOutbox')
							return async ({ count, files }: { count?: number; files?: number }) => {
								const w = window as unknown as { qinqinOutbox?: number; qinqinFiles?: number };
								if (count !== undefined) w.qinqinOutbox = count;
								if (files !== undefined) w.qinqinFiles = files;
								return {};
							};
						return nothing;
					}
				}
			);
		const plugins: Record<string, unknown> = {};
		(window as unknown as { Capacitor: unknown }).Capacitor = {
			isNativePlatform: () => true,
			getPlatform: () => 'android',
			Plugins: new Proxy(plugins, { get: (all, name: string) => (all[name] ??= plugin(name)) }),
			registerPlugin: (name: string) => plugin(name)
		};
	}, server);
}
