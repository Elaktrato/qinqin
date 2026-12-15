// The content security policy and the browser headers (#326, docs/contracts/headers/policy.json) in the real browser.
// Every other spec already fails on a violation (support/fixtures.ts); this one pins the served headers to the
// contract and proves the violation listener reports what the policy refuses, so a silent listener cannot pass.
// (eval is not tried: code run through the DevTools protocol, as page.evaluate is, is exempt from the policy; the
// header test pins that script-src has no 'unsafe-eval'.)

import { createHash } from 'node:crypto';
import { readFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { expect, test } from '../support/fixtures';

const here = dirname(fileURLToPath(import.meta.url));
const policy = JSON.parse(readFileSync(join(here, '../../../../docs/contracts/headers/policy.json'), 'utf8')) as {
	app: string[][];
	api: string[][];
	every: Record<string, string>;
	hsts: { header: string; value: string };
	trustedTypesPolicies: string[];
};

const join2 = (dirs: string[][], hashes: string[] = []): string =>
	dirs.map((d) => d.flatMap((w) => (w === '{inline-script-hashes}' ? hashes : [w])).join(' ')).join('; ');

/** The 'sha256-…' of each inline script of an HTML document, as the browser hashes it. */
function inlineHashes(html: string): string[] {
	return [...html.matchAll(/<script(\s[^>]*)?>([\s\S]*?)<\/script>/gi)]
		.filter((m) => !/\ssrc=/i.test(m[1] ?? '') && m[2] !== '')
		.map((m) => `'sha256-${createHash('sha256').update(m[2].replace(/\r\n?/g, '\n')).digest('base64')}'`);
}

test('the app, its files and the API carry the contract’s headers', async ({ page, request }) => {
	const doc = await page.goto('/');
	expect(doc).not.toBeNull();
	const html = await doc!.text();
	const hashes = inlineHashes(html);
	expect(hashes.length, 'SvelteKit’s bootstrap is the one inline script').toBe(1);
	const headers = await doc!.allHeaders();
	expect(headers['content-security-policy']).toBe(join2(policy.app, hashes));
	for (const [k, v] of Object.entries(policy.every)) expect(headers[k.toLowerCase()], k).toBe(v);
	// The e2e server has no QINQIN_PUBLIC_URL: no HSTS on a plain-HTTP home setup.
	expect(headers[policy.hsts.header.toLowerCase()]).toBeUndefined();

	for (const path of ['/boot/theme.js', '/service-worker.js', '/manifest.webmanifest', '/study']) {
		const res = await request.get(path);
		expect(res.headers()['content-security-policy'], path).toBe(join2(policy.app, hashes));
		expect(res.headers()['x-content-type-options'], path).toBe('nosniff');
	}
	for (const path of ['/api/version', '/healthz', '/api/no-such-route']) {
		const res = await request.get(path);
		expect(res.headers()['content-security-policy'], path).toBe(join2(policy.api));
		for (const [k, v] of Object.entries(policy.every))
			expect(res.headers()[k.toLowerCase()], `${path} ${k}`).toBe(v);
	}
	await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
});

test.describe('what the policy refuses is reported', () => {
	test.use({ expectCspViolations: true });

	test('an injected script, HTML, style and foreign script URL are refused and reported', async ({
		page,
		cspViolations
	}) => {
		await page.goto('/');
		await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
		const outcome = await page.evaluate(() => {
			const w = window as unknown as Record<string, unknown>;
			const tried: Record<string, string> = {};
			const attempt = (name: string, fn: () => void) => {
				try {
					fn();
					tried[name] = 'no error';
				} catch (e) {
					tried[name] = String(e);
				}
			};
			attempt('inline script', () => {
				const s = document.createElement('script');
				s.appendChild(document.createTextNode('window.__qqRan = true;'));
				document.head.appendChild(s);
			});
			attempt('innerHTML', () => {
				const div = document.createElement('div');
				document.body.appendChild(div);
				div.innerHTML = '<b>x</b>';
			});
			attempt('foreign script URL', () => {
				const s = document.createElement('script');
				s.src = 'https://evil.invalid/x.js';
				document.head.appendChild(s);
			});
			attempt('inline style', () => {
				const st = document.createElement('style');
				st.appendChild(document.createTextNode('body { --qq-injected: yes; }'));
				document.head.appendChild(st);
			});
			return {
				tried,
				ran: w.__qqRan === true,
				injected: getComputedStyle(document.body).getPropertyValue('--qq-injected')
			};
		});
		expect(outcome.ran, JSON.stringify(outcome.tried)).toBe(false);
		expect(outcome.injected).toBe('');
		expect(outcome.tried['innerHTML']).toMatch(/TrustedHTML/);
		expect(outcome.tried['foreign script URL']).toMatch(/TrustedScriptURL/);
		await expect.poll(() => cspViolations.join('\n')).toMatch(/require-trusted-types-for/);
		await expect.poll(() => cspViolations.join('\n')).toMatch(/style-src-elem refused inline/);
	});
});

test('the app’s own policy lets the default Trusted Types policy pass what the app needs', async ({ page }) => {
	await page.goto('/');
	await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
	const result = await page.evaluate(() => {
		const tt = (window as unknown as { trustedTypes?: { defaultPolicy: unknown } }).trustedTypes;
		const div = document.createElement('div');
		div.innerHTML = '';
		return { defaultPolicy: tt?.defaultPolicy != null, cleared: div.childNodes.length === 0 };
	});
	expect(result).toEqual({ defaultPolicy: true, cleared: true });
	expect(policy.trustedTypesPolicies).toContain('default');
});
