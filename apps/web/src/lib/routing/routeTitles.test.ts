import { readdirSync, readFileSync, existsSync } from 'node:fs';
import { dirname, join, relative, resolve } from 'node:path';
import { describe, expect, it } from 'vitest';
import { APP_NAME } from '#lib/frame/app.ts';
import { STATS_ID, coreFeatures } from '#lib/features/index.ts';
import { featurePageImport, setsTitle } from '#lib/testing/routeTitles.ts';

// Route-walk (#12): every page in the route tree sets a document title
// with pageTitle(), itself or through an ancestor +layout.svelte, and so
// does every core feature page rendered by its feature route. A new route
// without a title fails here.
const web = resolve(__dirname, '../../..');
const routes = resolve(web, 'src/routes');

function pages(dir: string): string[] {
	return readdirSync(dir, { withFileTypes: true }).flatMap((d) => {
		const path = join(dir, d.name);
		if (d.isDirectory()) return pages(path);
		return d.name === '+page.svelte' ? [path] : [];
	});
}

function titledByLayout(page: string): boolean {
	for (let dir = dirname(page); dir.startsWith(routes); dir = dirname(dir)) {
		const layout = join(dir, '+layout.svelte');
		if (existsSync(layout) && setsTitle(readFileSync(layout, 'utf8'))) return true;
	}
	return false;
}

const all = pages(routes).sort();

describe('document titles on every route', () => {
	it('walks the whole route tree', () => {
		const names = all.map((p) => relative(routes, p));
		// The walk must see the routes of today; an empty or broken glob cannot pass.
		expect(names.length).toBeGreaterThanOrEqual(19);
		for (const known of [
			'+page.svelte',
			'stats/week/+page.svelte',
			'search/parts/+page.svelte',
			'lookups/+page.svelte',
			'account/two-factor-setup/+page.svelte',
			'journal/[...rest]/+page.svelte',
			'grammar/[...rest]/+page.svelte'
		]) {
			expect(names).toContain(known);
		}
	});

	it.each(all.map((p) => [relative(routes, p), p]))('%s sets a title', (_name, page) => {
		expect(setsTitle(readFileSync(page, 'utf8')) || titledByLayout(page)).toBe(true);
	});

	it('only the pinned pages rely on a layout title', () => {
		// A page that takes its title from a layout must be added here deliberately.
		const viaLayout = all.filter((p) => !setsTitle(readFileSync(p, 'utf8'))).map((p) => relative(routes, p));
		expect(viaLayout).toEqual([
			'stats/+page.svelte',
			'stats/characters/+page.svelte',
			'stats/forecast/+page.svelte',
			'stats/goals/+page.svelte',
			'stats/milestones/+page.svelte',
			'stats/week/+page.svelte',
			'stats/year/+page.svelte'
		]);
	});

	// Each core feature with a page shows it from its route (`routes/<slug>/[...rest]`) through FeaturePage.
	const featureRoutes = coreFeatures.map((f) => resolve(routes, f.slug, '[...rest]', '+page.svelte'));
	const featurePages = featureRoutes
		.filter((route) => existsSync(route))
		.map((route) => featurePageImport(readFileSync(route, 'utf8')))
		.filter((p): p is string => p !== null)
		.map((p) => resolve(web, 'src/lib', p));

	it('finds every core feature page', () => {
		// The source scan must see a page for every core feature but Stats, so a page shown in another form cannot
		// slip past the title check. Stats has no page component: its pages are routes (#295), checked above.
		expect(featurePages).toHaveLength(coreFeatures.filter((f) => f.id !== STATS_ID).length);
	});

	it.each(featurePages.map((p) => [relative(web, p), p]))('feature page %s sets a title', (_name, page) => {
		expect(setsTitle(readFileSync(page, 'utf8'))).toBe(true);
	});

	it('app.html has the app name as the default title', () => {
		expect(readFileSync(resolve(web, 'src/app.html'), 'utf8')).toContain(`<title>${APP_NAME}</title>`);
	});
});
