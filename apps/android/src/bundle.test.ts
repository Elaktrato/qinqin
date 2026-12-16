import { createHash } from 'node:crypto';
import { readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';
import {
	bundledIndexHtml,
	bundledPolicy,
	contractVersion,
	inlineScriptHashes,
	skipInBundle
} from '../../web/scripts/android-bundle.mjs';

// The web app built into the APK (#456): what scripts/build-first-run.mjs does to apps/web/build.

const PAGE = `<!doctype html>
<html>
	<head>
		<meta charset="utf-8" />
		<script src="/boot/theme.js"></script>
		<script>
			start();
		</script>
	</head>
</html>`;

const sha = (text: string) => `'sha256-${createHash('sha256').update(text).digest('base64')}'`;

describe('the bundled web app', () => {
	it('hashes the inline scripts only', () => {
		expect(inlineScriptHashes(PAGE)).toEqual([sha('\n\t\t\tstart();\n\t\t')]);
		// An end tag with a space ends the script too, as in the HTML tokenizer the server uses.
		expect(inlineScriptHashes('<script>a()</script ><script>b()</script>')).toEqual([sha('a()'), sha('b()')]);
	});

	it('puts the policy after the charset and before every script', () => {
		const out = bundledIndexHtml(PAGE);
		const policy = out.indexOf('Content-Security-Policy');
		expect(out.indexOf('charset')).toBeLessThan(policy);
		expect(policy).toBeLessThan(out.indexOf('<script'));
		expect(out).toContain(sha('\n\t\t\tstart();\n\t\t'));
	});

	it('lets the page reach its server, and runs no other script', () => {
		const p = bundledPolicy(["'sha256-x'"]);
		expect(p).toMatch(/connect-src 'self' http: https:/);
		expect(p).toMatch(/script-src 'self' 'sha256-x';/);
		expect(p).toMatch(/require-trusted-types-for 'script'/);
		expect(p).not.toMatch(/unsafe-inline|unsafe-eval|frame-ancestors|report-uri/);
	});

	it('keeps the server app policy in step, apart from the server origin', () => {
		const go = readFileSync(new URL('../../../server/internal/secheaders/secheaders.go', import.meta.url), 'utf8');
		const server = [...go.slice(go.indexOf('func AppPolicy')).matchAll(/^\t\t"([a-z-]+) ([^"]*)",?$/gm)];
		const bundled = new Map(
			bundledPolicy([])
				.split('; ')
				.map((d) => [d.slice(0, d.indexOf(' ')), d.slice(d.indexOf(' ') + 1)])
		);
		for (const [, name, value] of server) {
			if (name === 'script-src' || name === 'style-src-attr' || name === 'frame-ancestors') continue;
			const want = name === 'connect-src' || name === 'font-src' ? `${value} http: https:` : value;
			expect(bundled.get(name), name).toBe(want);
		}
		expect(server.length).toBeGreaterThan(10);
	});

	it('reads the contract version of the server it was built with', () => {
		const version = contractVersion(new URL('../../../server/internal/api/version.go', import.meta.url).pathname);
		expect(version).toBeGreaterThan(181);
	});

	it('leaves the precompressed copies out', () => {
		expect(skipInBundle('/x/index.html.br')).toBe(true);
		expect(skipInBundle('/x/a.js.gz')).toBe(true);
		expect(skipInBundle('/x/a.js')).toBe(false);
	});
});
