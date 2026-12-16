import { afterEach, describe, expect, it, vi } from 'vitest';
import { appOutdated, bundledServer } from './bundled';

// The shell names the server only to the bundled page (#456); a browser and an older shell answer null.

function fakeShell(bundled: () => Promise<{ server?: string | null; newerServer?: boolean }>): void {
	vi.stubGlobal('Capacitor', {
		isNativePlatform: () => true,
		Plugins: { QinqinShell: { bundledServer: bundled } }
	});
}

describe('bundledServer', () => {
	afterEach(() => vi.unstubAllGlobals());

	it('is null in a browser', async () => {
		expect(await bundledServer('http://localhost')).toBeNull();
	});

	it('is the server the shell names to the bundled page', async () => {
		fakeShell(async () => ({ server: 'http://192.168.1.20:8080' }));
		expect(await bundledServer('http://localhost')).toBe('http://192.168.1.20:8080');
		// The browser suite serves the build on a port of its own.
		expect(await bundledServer('http://localhost:4173')).toBe('http://192.168.1.20:8080');
	});

	it('is null on any other page, even when the shell would answer', async () => {
		fakeShell(async () => ({ server: 'http://192.168.1.20:8080' }));
		expect(await bundledServer('http://192.168.1.20:8080')).toBeNull();
		expect(await bundledServer('https://localhost')).toBeNull();
		expect(await bundledServer('http://localhost.example')).toBeNull();
	});

	it('is null for an older shell, no server, or a value that is not an origin', async () => {
		fakeShell(async () => Promise.reject(new Error('not implemented')));
		expect(await bundledServer('http://localhost')).toBeNull();
		for (const server of [null, undefined, '', 'http://host/path', 'http://localhost']) {
			fakeShell(async () => ({ server }));
			expect(await bundledServer('http://localhost')).toBeNull();
		}
	});
});

describe('appOutdated', () => {
	afterEach(() => vi.unstubAllGlobals());

	it('is what the shell says, only on the bundled page', async () => {
		expect(await appOutdated('http://localhost')).toBe(false);
		fakeShell(async () => ({ server: 'http://192.168.1.20:8080', newerServer: true }));
		expect(await appOutdated('http://localhost')).toBe(true);
		expect(await appOutdated('http://192.168.1.20:8080')).toBe(false);
		fakeShell(async () => ({ server: 'http://192.168.1.20:8080', newerServer: false }));
		expect(await appOutdated('http://localhost')).toBe(false);
		fakeShell(async () => Promise.reject(new Error('not implemented')));
		expect(await appOutdated('http://localhost')).toBe(false);
	});
});
