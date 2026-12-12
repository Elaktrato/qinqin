// Builds the first-run screen into www/ (Capacitor's webDir): the bundle of src/firstrun/main.ts, the page and its
// stylesheets. Nothing else goes into the APK's web assets; the web app comes from the server.
// #405: the colours (tokens.css) and the words (the page's #messages block) come from the web app at this point —
// src/firstrun/generate.ts, bundled here with esbuild because it imports the web's TypeScript (lib/theme,
// lib/native/firstRunKeys.ts) — and the logo is the web's own outline.
import { build } from 'esbuild';
import { copyFile, mkdir, readFile, rm, writeFile } from 'node:fs/promises';
import { fileURLToPath, pathToFileURL } from 'node:url';
import { readLanguage } from '../../web/scripts/catalogue.mjs';

const root = fileURLToPath(new URL('..', import.meta.url));
const web = fileURLToPath(new URL('../../web/', import.meta.url));
const out = `${root}www`;
await rm(out, { recursive: true, force: true });
await mkdir(out, { recursive: true });

// The generator as one ES module in a scratch folder of the output, imported, then removed.
const gen = `${out}/.generate.mjs`;
await build({
	entryPoints: [`${root}src/firstrun/generate.ts`],
	outfile: gen,
	bundle: true,
	format: 'esm',
	platform: 'node',
	target: 'node22',
	legalComments: 'none'
});
const { inlineLogo, inlineMessages, pickMessages, tokensCss, FIRST_RUN_LANGUAGES } = await import(
	pathToFileURL(gen).href
);
await rm(gen);

// The web catalogue of each language, its key-area files merged (#477).
const catalogues = Object.fromEntries(FIRST_RUN_LANGUAGES.map((lang) => [lang, readLanguage(lang)]));
const logo = await readFile(`${web}src/lib/assets/qinqin-logo.svg`, 'utf8');
const page = await readFile(`${root}src/firstrun/index.html`, 'utf8');
await writeFile(`${out}/index.html`, inlineLogo(inlineMessages(page, pickMessages(catalogues)), logo));
await writeFile(`${out}/tokens.css`, tokensCss());
await copyFile(`${root}src/firstrun/style.css`, `${out}/style.css`);

await build({
	entryPoints: [`${root}src/firstrun/main.ts`],
	outfile: `${out}/main.js`,
	bundle: true,
	format: 'esm',
	target: 'es2020',
	minify: true,
	legalComments: 'none'
});
