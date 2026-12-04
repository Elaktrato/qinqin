// The speaking lab (#213): `npm run speaking-lab` serves a page to try the pitch feedback with a real microphone
// (localhost is a secure context). Its own Vite config, outside SvelteKit, so it never enters the app build.
import { svelte } from '@sveltejs/vite-plugin-svelte';
import { fileURLToPath } from 'node:url';
import { defineConfig } from 'vite';

const web = fileURLToPath(new URL('..', import.meta.url));

export default defineConfig({
	root: fileURLToPath(new URL('.', import.meta.url)),
	plugins: [svelte()],
	resolve: { alias: { $lib: `${web}src/lib` } },
	server: { fs: { allow: [`${web}..`] } }
});
