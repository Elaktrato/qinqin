import { afterEach, describe, expect, it, vi } from 'vitest';
import { appOutdated, bundledServer } from './bundled';

// The shell names the server only to the bundled page (#456); a browser and an older shell answer null.

/** The bundled page of http://192.168.1.20:8085 (BundleModeTest.java). */
const PAGE = 'http://s2f44a8eb9e5d9a57.localhost';

function fakeShell(bundled: () => Promise<{ server?: string | null; newerServer?: boolean }>): void {
	vi.stubGlobal('Capacitor', {
		isNativePlatform: () => true,
		Plugins: { QinqinShell: { bundledServer: bundled } }
	});
}

describe('bundledServer', () => {
	afterEach(() => vi.unstubAllGlobals());

	it('is null in a browser', async () => {
		expect(await bundledServer(PAGE)).toBeNull();
	});

	it('is the server the shell names to the bundled page', async () => {
		fakeShell(async () => ({ server: 'http://192.168.1.20:8080' }));
		expect(await bundledServer(PAGE)).toBe('http://192.168.1.20:8080');
		// The browser suite serves the build on a port of its own.
		expect(await bundledServer('http://s2f44a8eb9e5d9a57.localhost:4173')).toBe('http://192.168.1.20:8080');
	});

	it('is null on any other page, even when the shell would answer', async () => {
		fakeShell(async () => ({ server: 'http://192.168.1.20:8080' }));
		expect(await bundledServer('http://192.168.1.20:8080')).toBeNull();
		// The first-run screen's origin, https, two names, a name that only starts like it.
		expect(await bundledServer('http://localhost')).toBeNull();
		expect(await bundledServer('https://s2f44a8eb9e5d9a57.localhost')).toBeNull();
		expect(await bundledServer('http://a.s2f44a8eb9e5d9a57.localhost')).toBeNull();
		expect(await bundledServer('http://s2f44a8eb9e5d9a57.localhost.example')).toBeNull();
	});

	it('is null for an older shell, no server, or a value that is not an origin', async () => {
		fakeShell(async () => Promise.reject(new Error('not implemented')));
		expect(await bundledServer(PAGE)).toBeNull();
		for (const server of [null, undefined, '', 'http://host/path', PAGE]) {
			fakeShell(async () => ({ server }));
			expect(await bundledServer(PAGE)).toBeNull();
		}
	});
});

describe('appOutdated', () => {
	afterEach(() => vi.unstubAllGlobals());

	it('is what the shell says, only on the bundled page', async () => {
		expect(await appOutdated(PAGE)).toBe(false);
		fakeShell(async () => ({ server: 'http://192.168.1.20:8080', newerServer: true }));
		expect(await appOutdated(PAGE)).toBe(true);
		expect(await appOutdated('http://192.168.1.20:8080')).toBe(false);
		fakeShell(async () => ({ server: 'http://192.168.1.20:8080', newerServer: false }));
		expect(await appOutdated(PAGE)).toBe(false);
		fakeShell(async () => Promise.reject(new Error('not implemented')));
		expect(await appOutdated(PAGE)).toBe(false);
	});
});
