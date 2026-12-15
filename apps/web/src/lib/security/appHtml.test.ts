// app.html under the content security policy (#326, docs/contracts/headers/README.md): no inline script, no inline
// style or event-handler attribute; the first-paint scripts are files, loaded in order before the app's own head.
import { existsSync, readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { describe, expect, it } from 'vitest';
import appHtml from '../../app.html?raw';

const web = resolve(__dirname, '../../..');

describe('app.html under the content security policy', () => {
	it('has no inline script', () => {
		for (const m of appHtml.matchAll(/<script\b([^>]*)>([\s\S]*?)<\/script>/g)) {
			expect(m[1], m[0]).toMatch(/\bsrc="/);
			expect(m[2].trim(), m[0]).toBe('');
		}
	});

	it('has no inline style or event-handler attribute and no <style> element', () => {
		expect(appHtml).not.toMatch(/\sstyle\s*=/i);
		expect(appHtml).not.toMatch(/\son[a-z]+\s*=/i);
		expect(appHtml).not.toMatch(/<style\b/i);
	});

	it('loads the three first-paint scripts as classic blocking scripts, in order, before the app’s head', () => {
		const srcs = [...appHtml.matchAll(/<script src="([^"]+)"><\/script>/g)].map((m) => m[1]);
		expect(srcs).toEqual(['/boot/theme.js', '/boot/reading.js', '/boot/retry.js']);
		for (const src of srcs) expect(existsSync(resolve(web, 'static', src.slice(1))), src).toBe(true);
		expect(appHtml.indexOf('/boot/retry.js')).toBeLessThan(appHtml.indexOf('%sveltekit.head%'));
		expect(appHtml).not.toMatch(/<script[^>]*\b(defer|async|type=)/);
	});

	it('the boot scripts make no script from text', () => {
		for (const name of ['theme', 'reading', 'retry']) {
			const text = readFileSync(resolve(web, 'static/boot', `${name}.js`), 'utf8');
			expect(text, name).not.toMatch(
				/\beval\s*\(|new Function|innerHTML|document\.write|setTimeout\s*\(\s*['"`]/
			);
		}
	});
});
