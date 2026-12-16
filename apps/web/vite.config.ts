import adapter from '@sveltejs/adapter-static';
import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig, searchForWorkspaceRoot } from 'vite';
import { buildId } from './build-id.js';
import { cataloguePlugin } from './scripts/catalogue.mjs';
import { PDFJS_DIR, pdfjsPlugin } from './scripts/pdfjs.mjs';
import { swCataloguesPlugin } from './scripts/sw-catalogues.mjs';

export default defineConfig({
	plugins: [
		// #477: each language's catalogue is built as one object from its key-area files (scripts/catalogue.mjs).
		cataloguePlugin(),
		// #469: pdf.js for the Reader's PDF import, copied into one folder of the build (scripts/pdfjs.mjs).
		pdfjsPlugin(),
		// The service worker learns which chunk holds which language's catalogue (scripts/sw-catalogues.mjs).
		swCataloguesPlugin(),
		// SvelteKit 3 takes its options here (svelte.config.js is gone).
		sveltekit({
			// SPA: one index.html plus hashed assets. The Go binary serves the
			// files and falls back to index.html for client-side routes.
			// Hand-written worker (src/service-worker/index.ts); registration is the
			// page's decision (lib/pwa/register.svelte.ts: secure contexts only).
			// Which static files it precaches is the worker's own filter
			// (lib/pwa/sw/shell.ts: no licence texts).
			serviceWorker: { register: false },
			// No polling for a new version (Kit 3 polls hourly by default): the
			// worker's update banner already tells the reader (lib/pwa).
			version: { name: buildId(), pollInterval: 0 },
			adapter: adapter({
				pages: 'build',
				assets: 'build',
				fallback: 'index.html',
				strict: false,
				// A .br and a .gz copy beside every text file (html, js, css, json, svg, txt): the Go server sends the one
				// the browser accepts (server/internal/webdist), so self-hosters need no compressing proxy. The worker's
				// precache lists come from the bundle, not from the folder, so the copies are never precached.
				precompress: true
			})
		})
	],
	// Workers are bundled apart from the app and take their own plugins: with the catalogue merged as one object,
	// a worker that never calls t() leaves the English catalogue out (scripts/catalogue.mjs).
	worker: { plugins: () => [cataloguePlugin()] },
	// Where the Reader loads pdf.js from (lib/features/reader/pdf/pdfjs.ts).
	define: { __PDFJS_DIR__: JSON.stringify(`/${PDFJS_DIR}`) },
	server: {
		fs: { allow: [searchForWorkspaceRoot('.')] },
		// The Go API on :8080 is the development backend.
		proxy: {
			'/api': 'http://127.0.0.1:8080',
			// Stroke data is a package the server serves (item 5), not a static file.
			'/hanzi': 'http://127.0.0.1:8080',
			// Font pack slices (#97) are served by the server from <data>/fonts.
			'/fonts/': 'http://127.0.0.1:8080'
		}
	}
	// No build.rolldownOptions.output.assetFileNames: SvelteKit names the client assets itself
	// ([name].[hash]) and overrides it. The ASCII names go:embed needs are checked on the build output
	// (tests/repo/bundleSize.test.ts).
});
