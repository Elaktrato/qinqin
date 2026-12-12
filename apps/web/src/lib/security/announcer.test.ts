// The one inline style attribute the content security policy allows (#326, docs/contracts/headers/policy.json):
// SvelteKit's route announcer in its root component (SvelteKit 3 ships it as runtime/components/root.svelte;
// SvelteKit 2 generated it in core/sync/write_root.js). Recomputed from the installed SvelteKit, so an upgrade
// that changes the announcer's style fails here rather than as a refused style in the browser.
import { createHash } from 'node:crypto';
import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { describe, expect, it } from 'vitest';
import policy from '../../../../../docs/contracts/headers/policy.json';

const root = readFileSync(
	resolve(__dirname, '../../../node_modules/@sveltejs/kit/src/runtime/components/root.svelte'),
	'utf8'
);

describe('the route announcer’s inline style', () => {
	it('is the one style attribute in SvelteKit’s root component, and its hash is the policy’s', () => {
		const styles = [...root.matchAll(/\sstyle="([^"]*)"/g)].map((m) => m[1]);
		expect(styles).toHaveLength(1);
		expect(root).toMatch(/id="svelte-announcer"[^>]*style="/);
		const hash = `'sha256-${createHash('sha256').update(styles[0]).digest('base64')}'`;
		const attr = policy.app.find((d) => d[0] === 'style-src-attr');
		expect(attr).toEqual(['style-src-attr', "'unsafe-hashes'", hash]);
	});
});
