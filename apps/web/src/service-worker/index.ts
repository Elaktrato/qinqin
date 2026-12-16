// The SvelteKit service worker entry: thin on purpose. Every decision lives
// in the tested modules under src/lib/pwa/sw/ (see worker.ts).
import { version } from '$app/env';
import { assets, immutable } from '$app/manifest';
import catalogues, { incomplete } from 'virtual:qinqin-catalogue-files';
import { shellLists, startWorker, type SwScope } from '#lib/pwa/sw/worker.ts';

startWorker(self as unknown as SwScope, {
	version,
	catalogues,
	incompleteCatalogues: incomplete,
	...shellLists(immutable, assets)
});
