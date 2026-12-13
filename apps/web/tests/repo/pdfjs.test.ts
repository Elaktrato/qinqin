// pdf.js for the Reader's PDF import (#469, scripts/pdfjs.mjs): what is copied into the build, and that none of it is
// in the app's own chunks (the Reader loads it on the PDF path only, from its own folder).
import { existsSync, readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import { describe, expect, it } from 'vitest';
import { DECODERS, PDFJS_DIR, PDFJS_VERSION, pdfjsFiles } from '../../scripts/pdfjs.mjs';

const web = join(__dirname, '..', '..');

describe('pdf.js in the build (#469)', () => {
	it('copies the library, its worker, the CMaps and the JavaScript decoders, and nothing else', () => {
		const paths = pdfjsFiles().map((f) => f.path);
		expect(paths.filter((p) => !p.startsWith('cmaps/'))).toEqual([
			'pdf.min.js',
			'pdf.worker.min.js',
			...DECODERS.map((d) => `wasm/${d}`)
		]);
		expect(paths.filter((p) => p.startsWith('cmaps/')).length).toBeGreaterThan(150);
		expect(paths.every((p) => /\.(js|bcmap)$/.test(p))).toBe(true);
		// No WebAssembly (the CSP allows none), no standard fonts, no ICC profile, no QuickJS (no PDF script runs).
		expect(paths.filter((p) => /\.(wasm|pfb|ttf|icc)$|quickjs|sandbox/.test(p))).toEqual([]);
	});

	it('puts them in one folder named after the installed version, under the paths the Trusted Types policy allows', () => {
		const pkg = JSON.parse(readFileSync(join(web, 'node_modules/pdfjs-dist/package.json'), 'utf8')) as {
			version: string;
		};
		expect(PDFJS_VERSION).toBe(pkg.version);
		expect(PDFJS_DIR).toBe(`_app/immutable/pdfjs-${pkg.version.replaceAll('.', '-')}/`);
		expect(PDFJS_DIR).toMatch(/^_app\/immutable\/[A-Za-z0-9_-]+\/$/);
	});

	it('pins pdfjs-dist to an exact version (the folder and the licences name it)', () => {
		const pkg = JSON.parse(readFileSync(join(web, 'package.json'), 'utf8')) as {
			dependencies: Record<string, string>;
		};
		expect(pkg.dependencies['pdfjs-dist']).toMatch(/^\d+\.\d+\.\d+$/);
	});

	// Runs over the output of `npm run build` (skipped when there is none).
	const immutable = join(web, 'build', '_app', 'immutable');
	it.skipIf(!existsSync(immutable))('the build has the folder, and no app chunk holds pdf.js', () => {
		expect(existsSync(join(web, 'build', PDFJS_DIR, 'pdf.worker.min.js'))).toBe(true);
		const chunks = (dir: string): string[] =>
			readdirSync(dir, { withFileTypes: true }).flatMap((e) =>
				e.isDirectory()
					? e.name.startsWith('pdfjs-')
						? []
						: chunks(join(dir, e.name))
					: e.name.endsWith('.js')
						? [join(dir, e.name)]
						: []
			);
		const holding = chunks(immutable).filter((f) =>
			/pdfjsWorker|PDFDocumentProxy|WorkerMessageHandler/.test(readFileSync(f, 'utf8'))
		);
		expect(holding).toEqual([]);
	});
});
