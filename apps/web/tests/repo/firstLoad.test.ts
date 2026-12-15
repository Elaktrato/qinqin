// What the first page loads: the static import graph of the root layout, the client hooks and the error page is in
// every first load, so it must not reach a core feature's page, the drills, the feature widgets or a Settings screen. Those load with their own route (a
// feature page, Home, Stats, Sources) or on demand (`import()`: a Settings screen in the Settings route's load). The
// walk follows static imports only; a dynamic `import()` starts a chunk of its own. With a build, the first load (what
// index.html preloads) also stays under a budget.
import { existsSync, readdirSync, readFileSync, statSync } from 'node:fs';
import { join, relative, resolve } from 'node:path';
import { describe, expect, it } from 'vitest';
import { resolveSpec, stripComments, type SourceFile } from './folderRules';

const web = resolve(__dirname, '..', '..');
const src = join(web, 'src');

function sources(): SourceFile[] {
	const out: SourceFile[] = [];
	const walk = (d: string): void => {
		for (const e of readdirSync(d, { withFileTypes: true })) {
			const p = join(d, e.name);
			if (e.isDirectory()) walk(p);
			else if (/\.(ts|js|svelte)$/.test(e.name))
				out.push({ path: relative(src, p).split('\\').join('/'), text: readFileSync(p, 'utf8') });
		}
	};
	walk(src);
	return out;
}

/** The specifiers a file imports statically (`from`, side-effect imports); type-only imports are erased. */
function staticImportSpecs(text: string): string[] {
	const code = stripComments(text);
	const specs: string[] = [];
	for (const m of code.matchAll(/\b(import|export)(\s+type\b)?[^'"`;]*?\bfrom\s*['"]([^'"\n]+)['"]/g)) {
		if (m[2] === undefined) specs.push(m[3]);
	}
	for (const m of code.matchAll(/\bimport\s+['"]([^'"\n]+)['"]/g)) specs.push(m[1]);
	return specs;
}

/** Every source file the entries reach through static imports. */
function staticReach(files: SourceFile[], entries: string[]): Set<string> {
	const known = new Set(files.map((f) => f.path));
	const text = new Map(files.map((f) => [f.path, f.text]));
	const seen = new Set<string>();
	const queue = entries.filter((e) => known.has(e));
	while (queue.length > 0) {
		const path = queue.pop()!;
		if (seen.has(path)) continue;
		seen.add(path);
		for (const spec of staticImportSpecs(text.get(path) ?? '')) {
			const target = resolveSpec(path, spec, known);
			if (target !== null && !seen.has(target)) queue.push(target);
		}
	}
	return seen;
}

/** A Settings screen's component: the folders the Settings list opens screens from. */
const SETTINGS_COMPONENT = /^lib\/(settings|account|admin|placement|safety|starter)\/[A-Z]\w*\.svelte$/;
/** The components of those folders the frame shows itself: the Settings list, sign-out, the first workspace. */
const FRAME_COMPONENTS = new Set([
	'lib/settings/SettingsList.svelte',
	'lib/account/LogoutDialog.svelte',
	'lib/starter/FirstWorkspace.svelte'
]);

/** What only its own screens load: the feature pages, the drills, the feature widgets, the Settings screens. */
const NOT_FIRST_LOAD: ((path: string) => boolean)[] = [
	...[
		/^lib\/features\/[^/]+\/[A-Z]\w*Page\.svelte$/,
		/^lib\/features\/practice\/drills\.ts$/,
		/^lib\/features\/[^/]+\/manifest\.ts$/,
		/^lib\/stats\/manifest\.ts$/,
		/^lib\/features\/defs\.ts$/,
		/^lib\/admin\//
	].map((re) => (p: string) => re.test(p)),
	(p) => SETTINGS_COMPONENT.test(p) && !FRAME_COMPONENTS.has(p)
];

/** The modules every first page loads: the root layout, the client hooks and the error page. */
const FIRST_LOAD_ENTRIES = ['routes/+layout.svelte', 'routes/+layout.ts', 'hooks.client.ts', 'routes/+error.svelte'];

function firstLoadFindings(files: SourceFile[]): string[] {
	const reached = staticReach(files, FIRST_LOAD_ENTRIES);
	return [...reached].filter((p) => NOT_FIRST_LOAD.some((matches) => matches(p))).sort();
}

const tree = sources();
const file = (path: string, text = ''): SourceFile => ({ path, text });

describe('the first load', () => {
	it('the root layout, the client hooks and the error page reach no feature page, drill, feature widget, Settings screen or admin screen', () => {
		expect(firstLoadFindings(tree)).toEqual([]);
	});

	it('Settings loads each screen on demand: the page reaches no screen of its list, the admin console included', () => {
		const reached = staticReach(tree, ['routes/settings/+page.svelte', 'routes/settings/+page.ts']);
		const screens = [...reached].filter(
			(p) => SETTINGS_COMPONENT.test(p) && p !== 'lib/settings/SettingsList.svelte'
		);
		expect(screens).toEqual([]);
	});

	it('finds a page, the drills, a widget or a Settings screen reached statically, and not through import()', () => {
		const planted = [
			file(
				'routes/+layout.svelte',
				`<script lang="ts">import { coreFeatures } from '#lib/features/index.ts';</script>`
			),
			file(
				'lib/features/index.ts',
				[
					`import type { WidgetDef } from '#lib/features/a/manifest.ts';`,
					`import APage from './a/APage.svelte';`,
					`export { drills } from './practice/drills';`,
					`import Study from '#lib/settings/StudySettings.svelte';`,
					`import Logout from '#lib/account/LogoutDialog.svelte';`,
					`const later = () => import('#lib/admin/Console.svelte');`,
					`// import B from './b/BPage.svelte';`
				].join('\n')
			),
			file('lib/features/a/APage.svelte'),
			file('lib/features/a/manifest.ts'),
			file('lib/features/b/BPage.svelte'),
			file('lib/features/practice/drills.ts'),
			file('lib/admin/Console.svelte'),
			file('lib/settings/StudySettings.svelte'),
			file('lib/account/LogoutDialog.svelte')
		];
		expect(firstLoadFindings(planted)).toEqual([
			'lib/features/a/APage.svelte',
			'lib/features/practice/drills.ts',
			'lib/settings/StudySettings.svelte'
		]);
	});
});

// Runs over the output of `npm run build` (skipped when there is none): the scripts and stylesheets index.html
// preloads or imports, uncompressed. 1,660 KB after the feature pages, drills, widgets and Settings screens left the
// first load (2,826 KB before); the budget leaves room for ordinary growth, not for a feature page coming back.
const FIRST_LOAD_BUDGET_KB = 1900;
// The files it fetches: 193 (most of them small shared chunks, fetched in parallel). Grouping the small ones with the
// bundler's code splitting moved code of other screens into the first load (+26 KB at 179 files), so they stay; the
// cap catches a split that multiplies them.
const FIRST_LOAD_MAX_FILES = 230;
const build = join(web, 'build');

describe('the first load of the build', () => {
	it.skipIf(!existsSync(join(build, 'index.html')))(
		`stays under ${FIRST_LOAD_BUDGET_KB} KB in at most ${FIRST_LOAD_MAX_FILES} files`,
		() => {
			const html = readFileSync(join(build, 'index.html'), 'utf8');
			const urls = new Set([
				...[...html.matchAll(/href="\/([^"]+\.(?:js|css))"/g)].map((m) => m[1]),
				...[...html.matchAll(/import\("\/([^"]+)"\)/g)].map((m) => m[1])
			]);
			expect(urls.size).toBeGreaterThan(0);
			expect(urls.size).toBeLessThanOrEqual(FIRST_LOAD_MAX_FILES);
			const bytes = [...urls].reduce((n, url) => n + statSync(join(build, url)).size, 0);
			expect(bytes / 1024).toBeLessThan(FIRST_LOAD_BUDGET_KB);
		}
	);
});
