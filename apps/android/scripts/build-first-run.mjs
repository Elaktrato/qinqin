// Builds www/ (Capacitor's webDir), served in the app at http://localhost:
// - the web app (#456): apps/web/build, built before (`npm run build` in apps/web), with the bundled page's policy and
//   bundle.json (apps/web/scripts/android-bundle.mjs). The app runs it for a plain-http server on the home network;
//   every other server's own web app is loaded from the server (BundleMode.java).
// - the first-run screen in www/first-run/: the bundle of src/firstrun/main.ts, the page and its stylesheets.
// #405: the colours (tokens.css) and the words (the page's #messages block) come from the web app at this point —
// src/firstrun/generate.ts, bundled here with esbuild because it imports the web's TypeScript (lib/theme,
// lib/native/firstRunKeys.ts) — and the logo is the web's own outline.
import { build } from 'esbuild';
import { existsSync } from 'node:fs';
import { cp, copyFile, mkdir, readFile, rm, writeFile } from 'node:fs/promises';
import { fileURLToPath, pathToFileURL } from 'node:url';
import { readLanguage } from '../../web/scripts/catalogue.mjs';
import { bundledIndexHtml, contractVersion, skipInBundle } from '../../web/scripts/android-bundle.mjs';

const root = fileURLToPath(new URL('..', import.meta.url));
const web = fileURLToPath(new URL('../../web/', import.meta.url));
const www = `${root}www`;
const out = `${www}/first-run`;
await rm(www, { recursive: true, force: true });

// The web app's build, first: the first-run screen's folder goes beside it. QINQIN_WITHOUT_WEB_APP=1 leaves it out
// (the Java unit-test job, which needs the Gradle projects `cap sync` writes but no page): without www/bundle.json the
// app has no bundled web app and every server gets its own (BundleInfo.java).
const webBuild = `${web}build`;
if (process.env.QINQIN_WITHOUT_WEB_APP !== '1') {
	if (!existsSync(`${webBuild}/index.html`))
		throw new Error(`no web app build in ${webBuild}: run \`npm run build\` in apps/web first (#456)`);
	await cp(webBuild, www, { recursive: true, filter: (path) => !skipInBundle(path) });
	await writeFile(`${www}/index.html`, bundledIndexHtml(await readFile(`${webBuild}/index.html`, 'utf8')));
	const contract = contractVersion(
		fileURLToPath(new URL('../../../server/internal/api/version.go', import.meta.url))
	);
	await writeFile(`${www}/bundle.json`, `${JSON.stringify({ contract })}\n`);
} else {
	// `cap sync` wants a www/index.html; without the web app it only points at the first-run screen.
	await mkdir(www, { recursive: true });
	await writeFile(
		`${www}/index.html`,
		'<!doctype html><meta charset="utf-8"><meta http-equiv="refresh" content="0;url=/first-run/index.html">\n'
	);
}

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
