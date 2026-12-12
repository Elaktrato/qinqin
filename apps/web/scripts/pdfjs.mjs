// pdf.js for the Reader's PDF import (#469): the files the browser loads, copied from the pdfjs-dist package into one
// versioned folder of the client build, `_app/immutable/pdfjs-<version>/`, and served from node_modules by the dev
// server. Nothing of it is in the app's own chunks: the Reader loads the library on the PDF path only
// (lib/features/reader/pdf/pdfjs.ts), the service worker leaves the folder out of its precache (lib/pwa/sw/worker.ts),
// and a test holds what is copied (tests/repo/pdfjs.test.ts).
//
// Copied: the library and its worker (Apache-2.0), the Adobe CMaps (BSD-3-Clause: the text of CJK PDFs that use a
// predefined CMap, fetched by name only when a PDF needs one) and the JavaScript builds of the JBIG2 and JPEG 2000
// decoders (the PDFium JBIG2 decoder, BSD-3-Clause; OpenJPEG, BSD-2-Clause: scanned pages; the CSP allows no
// WebAssembly, so pdf.js runs with useWasm off and imports these instead). Left out: the WebAssembly builds, the
// standard fonts (no font is fetched: fonts are drawn from the PDF or not at all), the ICC profile, QuickJS (no PDF
// script runs) and the viewer. Licences: docs/sources.md "PDF reading (pdf.js)".
import { readFileSync, readdirSync } from 'node:fs';
import { createRequire } from 'node:module';
import { dirname, join } from 'node:path';

const require = createRequire(import.meta.url);
const root = join(dirname(require.resolve('pdfjs-dist/build/pdf.min.mjs')), '..');

/** The installed pdf.js version. */
export const PDFJS_VERSION = JSON.parse(readFileSync(join(root, 'package.json'), 'utf8')).version;

/** The folder of the client build holding pdf.js, below the app's root, with a trailing slash. */
export const PDFJS_DIR = `_app/immutable/pdfjs-${PDFJS_VERSION.replaceAll('.', '-')}/`;

/** The JavaScript decoders pdf.js imports from its wasmUrl when WebAssembly is off. */
export const DECODERS = ['jbig2_nowasm_fallback.js', 'openjpeg_nowasm_fallback.js'];

/**
 * pdfjsFiles: each copied file, its path in the build (below PDFJS_DIR) and its source. The library and the worker
 * are `.js` so the server serves them as scripts and the Trusted Types policy allows the worker
 * (lib/security/trustedTypes.ts).
 */
export function pdfjsFiles() {
	const cmaps = readdirSync(join(root, 'cmaps')).filter((f) => f.endsWith('.bcmap'));
	return [
		{ path: 'pdf.min.js', source: join(root, 'build', 'pdf.min.mjs') },
		{ path: 'pdf.worker.min.js', source: join(root, 'build', 'pdf.worker.min.mjs') },
		...cmaps.map((f) => ({ path: `cmaps/${f}`, source: join(root, 'cmaps', f) })),
		...DECODERS.map((f) => ({ path: `wasm/${f}`, source: join(root, 'wasm', f) }))
	];
}

const TYPES = { '.js': 'text/javascript; charset=utf-8', '.bcmap': 'application/octet-stream' };

/** The Vite plugin: emits the files in the client build and serves them in development. */
export function pdfjsPlugin() {
	const files = pdfjsFiles();
	const byUrl = new Map(files.map((f) => [`/${PDFJS_DIR}${f.path}`, f.source]));
	return {
		name: 'qinqin-pdfjs',
		configureServer(server) {
			server.middlewares.use((req, res, next) => {
				const source = byUrl.get((req.url ?? '').split('?')[0]);
				if (!source) return next();
				const ext = source.endsWith('.bcmap') ? '.bcmap' : '.js';
				res.setHeader('Content-Type', TYPES[ext]);
				res.end(readFileSync(source));
			});
		},
		generateBundle() {
			// SvelteKit builds the client and the server; only the client serves files.
			if (this.environment && this.environment.name !== 'client') return;
			for (const f of files)
				this.emitFile({ type: 'asset', fileName: `${PDFJS_DIR}${f.path}`, source: readFileSync(f.source) });
		}
	};
}
