// Static checks behind the route-walk title test (#12): every page sets a
// document title, built with pageTitle() so the format stays consistent.

/** setsTitle: the Svelte source has a <svelte:head> holding <title>{pageTitle(…)}. */
export function setsTitle(source: string): boolean {
	const code = source.replace(/<!--[\s\S]*?-->/g, '');
	for (const head of code.matchAll(/<svelte:head>([\s\S]*?)<\/svelte:head>/g)) {
		if (/<title>\s*\{\s*pageTitle\(/.test(head[1])) return true;
	}
	return false;
}

/**
 * featurePageImport: the page component a core feature's route shows through FeaturePage
 * (`<FeaturePage … page={X} …/>` with `import X from '#lib/...'`), as a path under src/lib; null for a route that
 * shows no FeaturePage.
 */
export function featurePageImport(routeSource: string): string | null {
	const use = /<FeaturePage\b[^>]*\bpage=\{\s*(\w+)\s*\}/.exec(routeSource);
	if (use === null) return null;
	const imported = new RegExp(`^\\s*import\\s+${use[1]}\\s+from\\s+'([^']+)';`, 'm').exec(routeSource);
	if (!imported?.[1].startsWith('#lib/'))
		throw new Error(`feature page component ${use[1]} has no #lib default import`);
	return imported[1].slice('#lib/'.length);
}
