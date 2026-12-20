// The render test of the Cyrillic faces (#713): every committed font pack face with script Cyrl covers the Russian
// alphabet, and every reading face (sans, serif) draws the stress mark U+0301 over each vowel, capitals included, the
// way Chromium draws it: shaped by HarfBuzz (harfbuzzjs, the shaper Chromium uses) from the committed WOFF2 slice, the
// mark's ink must sit above the letter's ink and its middle over the letter. OpenDyslexic (the Latin dyslexic face,
// which has Cyrillic letters) fails that, and Marck Script (the handwriting face) has no U+0301, which is why Russian
// study text is never set in OpenDyslexic and the script trainer shows Marck Script without stress marks
// (docs/contracts/fonts/README.md, "Cyrillic faces"); the last test notices when an update changes that.
//
// Needs the font tools: `npm --prefix scripts/fonts ci` (CI's "Font pack script" step runs it first).
import assert from 'node:assert/strict';
import { readFileSync, readdirSync, existsSync } from 'node:fs';
import { createRequire } from 'node:module';
import { join } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath, pathToFileURL } from 'node:url';
import { parseFaces } from './faces.mjs';

const root = fileURLToPath(new URL('../..', import.meta.url));
const require = createRequire(join(root, 'scripts/fonts/package.json'));
const fontverter = require('fontverter');
const hb = await import(pathToFileURL(join(root, 'scripts/fonts/node_modules/harfbuzzjs/dist/index.mjs')).href);

const ALPHABET = [...'АБВГДЕЁЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЫЬЭЮЯабвгдеёжзийклмнопрстуфхцчшщъыьэюя'];
/** The vowels a stress mark goes on (never ё, which is always stressed: Ruling 8.4). */
const VOWELS = [...'аеиоуыэюяАЕИОУЫЭЮЯ'];
const ACUTE = '\u0301';

/** The faces of the committed font packs, each with its decompressed font. */
async function committedFaces(filter) {
	const out = [];
	const data = join(root, 'plugins/data');
	for (const id of readdirSync(data).sort()) {
		const facesFile = join(data, id, 'faces.json');
		if (!existsSync(facesFile)) continue;
		for (const f of parseFaces(readFileSync(facesFile, 'utf8'))) {
			if (!filter(f)) continue;
			assert.equal(f.slices.length, 1, `${id}: a whole-file face has one slice`);
			const woff2 = readFileSync(join(data, id, f.slices[0].file));
			const sfnt = Buffer.from(await fontverter.convert(woff2, 'sfnt'));
			out.push({ name: `${id} ${f.face}/${f.script} ${f.weight} ${f.style}`, face: f, sfnt });
		}
	}
	return out;
}

function shaper(sfnt) {
	const face = new hb.Face(new hb.Blob(sfnt), 0);
	const font = new hb.Font(face);
	return {
		upem: face.upem,
		/** shape: the glyphs of `text` in Russian, each with its ink box in font units (y up). */
		shape(text) {
			const buf = new hb.Buffer();
			buf.addText(text);
			buf.guessSegmentProperties();
			buf.setLanguage('ru');
			hb.shape(font, buf);
			let x = 0;
			return buf.getGlyphInfosAndPositions().map((g) => {
				const e = font.glyphExtents(g.codepoint) ?? { xBearing: 0, yBearing: 0, width: 0, height: 0 };
				const ox = x + (g.xOffset ?? 0);
				const oy = g.yOffset ?? 0;
				x += g.xAdvance ?? 0;
				return {
					glyph: g.codepoint,
					x0: ox + e.xBearing,
					x1: ox + e.xBearing + e.width,
					top: oy + e.yBearing,
					bottom: oy + e.yBearing + e.height
				};
			});
		}
	};
}

/** stressProblems: the vowels whose stress mark is missing or not drawn over the letter, with what was measured. */
function stressProblems(sfnt) {
	const s = shaper(sfnt);
	const problems = [];
	for (const v of VOWELS) {
		const glyphs = s.shape(v + ACUTE);
		if (glyphs.length !== 2 || glyphs.some((g) => g.glyph === 0)) {
			problems.push(`${v}: ${glyphs.length} glyph(s), a missing glyph or a precomposed form without the mark`);
			continue;
		}
		const [base, mark] = glyphs;
		const gap = (mark.bottom - base.top) / s.upem;
		const middle = (mark.x0 + mark.x1) / 2;
		if (mark.x1 <= mark.x0 || mark.top <= mark.bottom) problems.push(`${v}: the mark has no ink`);
		else if (gap <= 0) problems.push(`${v}: the mark overlaps the letter (${gap.toFixed(3)} em)`);
		else if (middle <= base.x0 || middle >= base.x1) problems.push(`${v}: the mark is not over the letter`);
	}
	return problems;
}

const cyrillic = await committedFaces((f) => f.script === 'Cyrl');

test('the committed Cyrillic faces: PT Sans in four styles, PT Serif with its italic, Marck Script', () => {
	assert.deepEqual(
		cyrillic.map((c) => c.name),
		[
			'marck-script hand/Cyrl 400 normal',
			'pt-sans sans/Cyrl 400 normal',
			'pt-sans sans/Cyrl 400 italic',
			'pt-sans sans/Cyrl 700 normal',
			'pt-sans sans/Cyrl 700 italic',
			'pt-serif serif/Cyrl 400 normal',
			'pt-serif serif/Cyrl 400 italic'
		]
	);
});

test('every Cyrillic face covers the Russian alphabet; the reading faces also the stress mark', () => {
	for (const c of cyrillic) {
		const s = shaper(c.sfnt);
		for (const ch of c.face.face === 'hand' ? ALPHABET : [...ALPHABET, ACUTE]) {
			assert.ok(s.shape(ch).every((g) => g.glyph !== 0), `${c.name}: no glyph for ${ch} (U+${ch.codePointAt(0).toString(16).toUpperCase()})`);
		}
	}
});

test('the reading faces draw the stress mark over every vowel, capitals included', () => {
	const reading = cyrillic.filter((c) => c.face.face === 'sans' || c.face.face === 'serif');
	assert.equal(reading.length, 6);
	for (const c of reading) assert.deepEqual(stressProblems(c.sfnt), [], c.name);
});

test('the measure fails a missing or misplaced mark: OpenDyslexic and Marck Script do not draw it over every vowel', async () => {
	const misplaced = [...(await committedFaces((f) => f.face === 'dyslexic')), ...cyrillic.filter((c) => c.face.face === 'hand')];
	assert.equal(misplaced.length, 5);
	for (const c of misplaced) {
		// When an update of a pinned face passes, Russian study text may use it: revisit the README's "Cyrillic faces".
		assert.notDeepEqual(stressProblems(c.sfnt), [], `${c.name} now draws the stress mark over every vowel`);
	}
});
