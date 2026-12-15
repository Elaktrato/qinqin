import { describe, expect, it } from 'vitest';
import { featurePageImport, setsTitle } from './routeTitles';

describe('setsTitle', () => {
	it('accepts a head title built with pageTitle', () => {
		expect(setsTitle("<svelte:head>\n\t<title>{pageTitle('Search')}</title>\n</svelte:head>")).toBe(true);
		expect(setsTitle('<svelte:head><meta name="x" /><title>{pageTitle()}</title></svelte:head>')).toBe(true);
	});

	it('refuses a page without a head title', () => {
		expect(setsTitle('<main><h1>Search</h1></main>')).toBe(false);
		expect(setsTitle('<svelte:head><meta name="x" /></svelte:head>')).toBe(false);
	});

	it('refuses a title outside svelte:head or not built with pageTitle', () => {
		expect(setsTitle('<title>{pageTitle("x")}</title>')).toBe(false);
		expect(setsTitle('<svelte:head><title>Search</title></svelte:head>')).toBe(false);
		expect(setsTitle('<svelte:head><title>{`Search · qinqin`}</title></svelte:head>')).toBe(false);
	});

	it('ignores a commented-out head', () => {
		expect(setsTitle('<!-- <svelte:head><title>{pageTitle()}</title></svelte:head> -->')).toBe(false);
	});
});

describe('featurePageImport', () => {
	const route = `<script lang="ts">
	import FeaturePage from '#lib/features/FeaturePage.svelte';
	import APage from '#lib/features/a/APage.svelte';
	import W from '#lib/features/a/Widget.svelte';
</script>

<FeaturePage {feature} page={APage} rest={page.params.rest ?? ''} />`;

	it('resolves the component a feature route shows as its page to a path under src/lib', () => {
		expect(featurePageImport(route)).toBe('features/a/APage.svelte');
	});

	it('is null for a route without FeaturePage', () => {
		expect(featurePageImport('<script lang="ts">\n</script>\n\n<p>x</p>')).toBeNull();
	});

	it('fails loudly when a page component has no #lib import', () => {
		expect(() => featurePageImport('<FeaturePage {feature} page={Missing} rest="" />')).toThrow(/Missing/);
	});
});
