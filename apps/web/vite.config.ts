import adapter from '@sveltejs/adapter-static';
import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig, searchForWorkspaceRoot } from 'vite';
import { buildId } from './build-id.js';

export default defineConfig({
	plugins: [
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
				strict: false
			})
		})
	],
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
	},
	build: {
		rolldownOptions: {
			output: {
				// ASCII-only, hash-only asset names: go:embed rejects some
				// non-Latin file names, so no asset name may carry source text.
				assetFileNames: 'assets/[hash][extname]'
			}
		}
	}
});
