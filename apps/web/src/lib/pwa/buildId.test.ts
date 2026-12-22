// One build, one id. Vite evaluates its config, and with it build-id.js, several
// times in a single `vite build` (once per vite environment, then again for the
// postbuild analysis and prerender, each import cache-busted with a query).
// When each evaluation minted its own `Date.now()` id, index.html carried a
// different `__sveltekit_<hash>` global than the chunks did and the served
// app was a blank page.
import { execFileSync } from 'node:child_process';
import { existsSync, readdirSync, readFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { pathToFileURL } from 'node:url';
import { describe, expect, it } from 'vitest';

const web = join(__dirname, '..', '..', '..');
const moduleUrl = pathToFileURL(join(web, 'build-id.js')).href;

/** Evaluates the module twice in one fresh node process, as a build does. */
function twoEvaluations(env: NodeJS.ProcessEnv): [string, string] {
	const script = `
		const url = ${JSON.stringify(moduleUrl)};
		const a = (await import(url + '?a')).buildId();
		const until = Date.now() + 5; while (Date.now() < until);
		const b = (await import(url + '?b')).buildId();
		console.log(JSON.stringify([a, b]));
	`;
	const out = execFileSync(process.execPath, ['--input-type=module', '-e', script], { cwd: web, env });
	return JSON.parse(out.toString()) as [string, string];
}

function envWithout(...names: string[]): NodeJS.ProcessEnv {
	const env = { ...process.env };
	for (const n of names) delete env[n];
	return env;
}

describe('build-id.js build id', () => {
	it('vite.config.ts names the build id as the SvelteKit version', () => {
		expect(readFileSync(join(web, 'vite.config.ts'), 'utf8')).toMatch(/version: \{ name: buildId\(\)/);
	});
	it('every evaluation in one process gets the same id', () => {
		const [a, b] = twoEvaluations(envWithout('QINQIN_BUILD_ID'));
		expect(a).toMatch(/^[0-9a-z]+\.[0-9a-z]+$/);
		expect(b).toBe(a);
	});
	it('QINQIN_BUILD_ID still wins', () => {
		const [a, b] = twoEvaluations({ ...process.env, QINQIN_BUILD_ID: 'release-1' });
		expect([a, b]).toEqual(['release-1', 'release-1']);
	});
	it('outside a git checkout the id names QINQIN_COMMIT (the Docker build), else nogit', () => {
		const outside = (env: NodeJS.ProcessEnv) => {
			const script = `console.log((await import(${JSON.stringify(moduleUrl)})).buildId())`;
			return execFileSync(process.execPath, ['--input-type=module', '-e', script], {
				cwd: tmpdir(),
				env: { ...envWithout('QINQIN_BUILD_ID', 'QINQIN_COMMIT'), GIT_CEILING_DIRECTORIES: tmpdir(), ...env }
			})
				.toString()
				.trim();
		};
		expect(outside({ QINQIN_COMMIT: '9612D0347AB1C2D3E4F5061728394A5B6C7D8E9F' })).toMatch(
			/^9612d0347\.[0-9a-z]+$/
		);
		expect(outside({ QINQIN_COMMIT: '' })).toMatch(/^nogit\.[0-9a-z]+$/);
		expect(outside({ QINQIN_COMMIT: 'not a sha' })).toMatch(/^nogit\.[0-9a-z]+$/);
	});
	it('two separate builds still get different ids', () => {
		const [a] = twoEvaluations(envWithout('QINQIN_BUILD_ID'));
		const until = Date.now() + 5;
		while (Date.now() < until);
		const [b] = twoEvaluations(envWithout('QINQIN_BUILD_ID'));
		expect(b).not.toBe(a);
	});
});

// When a build exists (the CI web job builds after the tests, so this mostly
// guards local runs), it must agree on one app global and one version. Since
// SvelteKit 3 (#428) the chunks no longer name the __sveltekit_<hash> global:
// index.html defines it and hands it to kit.init(), and the version travels in
// it. So: one global, defined and initialised by index.html, no chunk naming
// another, and index.html, _app/version.json and the service worker carrying
// the same version.
const build = join(web, 'build');
describe.skipIf(!existsSync(join(build, 'index.html')))('build output agrees on one version', () => {
	const tokens = (s: string) => new Set(s.match(/__sveltekit_[0-9a-z]+/g) ?? []);
	const indexHtml = () => readFileSync(join(build, 'index.html'), 'utf8');

	it('index.html defines one __sveltekit_ global and initialises the app with it', () => {
		const html = indexHtml();
		const index = [...tokens(html)];
		expect(index).toHaveLength(1);
		expect(html).toContain(`${index[0]} = {`);
		expect(html).toContain(`kit.init(${index[0]})`);
	});

	it('no immutable chunk names a different __sveltekit_ global', () => {
		const index = tokens(indexHtml());
		const chunks = new Set<string>();
		const walk = (dir: string) => {
			for (const e of readdirSync(dir, { withFileTypes: true })) {
				const p = join(dir, e.name);
				if (e.isDirectory()) walk(p);
				else if (p.endsWith('.js')) for (const t of tokens(readFileSync(p, 'utf8'))) chunks.add(t);
			}
		};
		walk(join(build, '_app', 'immutable'));
		expect([...chunks].filter((t) => !index.has(t))).toEqual([]);
	});

	it('index.html, _app/version.json and the service worker carry the same version', () => {
		const fromIndex = indexHtml().match(/version: "([^"]+)"/)?.[1];
		expect(fromIndex, 'index.html names a version').toMatch(/^\S+$/);
		const json = JSON.parse(readFileSync(join(build, '_app', 'version.json'), 'utf8')) as { version: string };
		expect(json.version).toBe(fromIndex);
		const worker = readFileSync(join(build, 'service-worker.js'), 'utf8');
		expect(worker.match(/version:\s*[`"']([^`"']+)[`"']/)?.[1]).toBe(fromIndex);
	});
});
