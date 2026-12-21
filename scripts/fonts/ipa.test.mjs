// The render test of the IPA face (#739): the committed pack noto-sans-ipa covers IPA Extensions, Spacing Modifier
// Letters and Combining Diacritical Marks, and draws the transcriptions of European Portuguese and German the way
// Chromium draws them: shaped by HarfBuzz (harfbuzzjs, the shaper Chromium uses) from the committed WOFF2 slice, at
// the regular and the bold weight. A diacritic's ink must sit above (or below) its letter's, its middle over the
// letter; a second mark stacks on the first (ɐ̃́: the acute above the tilde), a mark below and a mark above share
// one letter (ɐ̰̃, ʊ̯̃); the stress marks ˈ and ˌ sit high and low. The interface font (Figtree) and Atkinson
// Hyperlegible fail the coverage, which is why IPA readings are set in the IPA face (docs/contracts/fonts/README.md,
// "The IPA face"); the last test notices when an update changes that.
//
// Needs the font tools: `npm --prefix scripts/fonts ci` (CI's "Font pack script" step runs it first).
import assert from 'node:assert/strict';
import { existsSync, readFileSync, readdirSync } from 'node:fs';
import { createRequire } from 'node:module';
import { join } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath, pathToFileURL } from 'node:url';
import { parseFaces } from './faces.mjs';
import { parseSfnt, readCmap } from './sfnt.mjs';

const root = fileURLToPath(new URL('../..', import.meta.url));
const require = createRequire(join(root, 'scripts/fonts/package.json'));
const fontverter = require('fontverter');
const hb = await import(pathToFileURL(join(root, 'scripts/fonts/node_modules/harfbuzzjs/dist/index.mjs')).href);

/** The blocks an IPA face covers in full (every assigned code point: all of them are assigned). */
const BLOCKS = [
	['IPA Extensions', 0x250, 0x2af],
	['Spacing Modifier Letters', 0x2b0, 0x2ff],
	['Combining Diacritical Marks', 0x300, 0x36f]
];
/** The letters and marks of the issue (#739): ɐ̃, ɨ, ʎ, ʁ, ˈ, ˌ and the combining tilde, and the rest of pt-PT and German IPA. */
const LETTERS = [...'ɐɨʎʁˈˌɾʃʒɲɛɔɫβɣðʊɪʏøœçŋʔəχʀ' + 'ː'];
const TILDE = '\u0303';

/** The committed faces of script Latn whose face is `face`, each with its decompressed font. */
async function committed(face) {
	const out = [];
	const data = join(root, 'plugins/data');
	for (const id of readdirSync(data).sort()) {
		const file = join(data, id, 'faces.json');
		if (!existsSync(file)) continue;
		for (const f of parseFaces(readFileSync(file, 'utf8'))) {
			if (f.face !== face) continue;
			assert.equal(f.slices.length, 1, `${id}: one slice`);
			const sfnt = Buffer.from(await fontverter.convert(readFileSync(join(data, id, f.slices[0].file)), 'sfnt'));
			out.push({ name: `${id} ${f.face}/${f.script} ${f.weight} ${f.style}`, face: f, sfnt });
		}
	}
	return out;
}

function shaper(sfnt, weight) {
	const face = new hb.Face(new hb.Blob(sfnt), 0);
	const font = new hb.Font(face);
	if (weight !== undefined) font.setVariations([hb.Variation.fromString(`wght=${weight}`)]);
	return {
		upem: face.upem,
		/** shape: the glyphs of `text`, each with its ink box in font units (y up). */
		shape(text) {
			const buf = new hb.Buffer();
			buf.addText(text);
			buf.guessSegmentProperties();
			hb.shape(font, buf);
			let x = 0;
			return buf.getGlyphInfosAndPositions().map((g) => {
				const e = font.glyphExtents(g.codepoint) ?? { xBearing: 0, yBearing: 0, width: 0, height: 0 };
				const ox = x + (g.xOffset ?? 0);
				const oy = g.yOffset ?? 0;
				x += g.xAdvance ?? 0;
				return { glyph: g.codepoint, x0: ox + e.xBearing, x1: ox + e.xBearing + e.width, top: oy + e.yBearing, bottom: oy + e.yBearing + e.height };
			});
		}
	};
}

/**
 * Each case: a letter and its marks, and where each mark goes: `above` the letter (and above the mark before it that
 * is also above), or `below` it. Portuguese: the nasal vowels and glides of -ão, -ãe, -õe, ɨ̃; German: the
 * non-syllabic ɐ̯ and ɪ̯, the syllabic n̩ and l̩. Stacks: two marks above, one below and one above.
 */
const CASES = [
	['ɐ' + TILDE, ['above']],
	['ɨ' + TILDE, ['above']],
	['w' + TILDE, ['above']],
	['j' + TILDE, ['above']],
	['ʎ' + TILDE, ['above']],
	['ə' + TILDE, ['above']],
	['ɐ\u032F', ['below']],
	['ɪ\u032F', ['below']],
	['n\u0329', ['below']],
	['l\u0329', ['below']],
	['ɐ' + TILDE + '\u0301', ['above', 'above']],
	['ɛ' + TILDE + '\u0300', ['above', 'above']],
	['ɐ\u0330' + TILDE, ['below', 'above']],
	['ʊ\u032F' + TILDE, ['below', 'above']]
];

/** markProblems: the cases whose marks are missing or not drawn where they go, with what was measured. */
function markProblems(s) {
	const problems = [];
	for (const [text, where] of CASES) {
		const glyphs = s.shape(text);
		if (glyphs.length !== where.length + 1 || glyphs.some((g) => g.glyph === 0)) {
			problems.push(`${text}: ${glyphs.length} glyph(s), a missing glyph or a precomposed form`);
			continue;
		}
		const [base, ...marks] = glyphs;
		let over = base.top;
		let under = base.bottom;
		marks.forEach((m, i) => {
			const middle = (m.x0 + m.x1) / 2;
			if (m.x1 <= m.x0 || m.top <= m.bottom) problems.push(`${text}: mark ${i + 1} has no ink`);
			else if (middle <= base.x0 || middle >= base.x1) problems.push(`${text}: mark ${i + 1} is not over or under the letter`);
			else if (where[i] === 'above') {
				if (m.bottom - over < 0) problems.push(`${text}: mark ${i + 1} overlaps what is below it (${((m.bottom - over) / s.upem).toFixed(3)} em)`);
				over = m.top;
			} else {
				if (under - m.top < 0) problems.push(`${text}: mark ${i + 1} overlaps what is above it (${((under - m.top) / s.upem).toFixed(3)} em)`);
				under = m.bottom;
			}
		});
	}
	return problems;
}

/** missing: the code points of the blocks and the letters a font has no glyph for, as U+ names. */
function missing(sfnt) {
	const cmap = new Set(readCmap(parseSfnt(sfnt).tables.get('cmap')));
	const want = [...BLOCKS.flatMap(([, lo, hi]) => Array.from({ length: hi - lo + 1 }, (_, i) => lo + i)), ...LETTERS.map((c) => c.codePointAt(0))];
	return [...new Set(want)].filter((c) => !cmap.has(c)).map((c) => `U+${c.toString(16).toUpperCase()}`);
}

const ipa = await committed('ipa');

test('the committed IPA face: noto-sans-ipa, one variable slice for every weight', () => {
	assert.deepEqual(
		ipa.map((c) => c.name),
		['noto-sans-ipa ipa/Latn 100 900 normal']
	);
});

test('the IPA face covers IPA Extensions, Spacing Modifier Letters, Combining Diacritical Marks and the letters of pt-PT and German IPA', () => {
	for (const c of ipa) assert.deepEqual(missing(c.sfnt), [], c.name);
});

test('the stress marks: ˈ sits high, ˌ low, both with ink', () => {
	for (const c of ipa) {
		const s = shaper(c.sfnt, 400);
		const [primary] = s.shape('ˈ');
		const [secondary] = s.shape('ˌ');
		const [x] = s.shape('x');
		assert.ok(primary.glyph !== 0 && secondary.glyph !== 0, c.name);
		assert.ok(primary.bottom >= x.top * 0.8, `${c.name}: ˈ starts at ${primary.bottom}, x-height ${x.top}`);
		assert.ok(secondary.top <= x.top * 0.3 && secondary.bottom < 0, `${c.name}: ˌ from ${secondary.bottom} to ${secondary.top}`);
	}
});

test('the diacritics sit over or under their letter and stack, regular and bold', () => {
	for (const c of ipa) {
		for (const weight of [400, 700]) assert.deepEqual(markProblems(shaper(c.sfnt, weight)), [], `${c.name} at ${weight}`);
	}
});

test('the measure fails a face without IPA: Figtree (the interface font) and Atkinson Hyperlegible lack the letters', async () => {
	const figtree = Buffer.from(await fontverter.convert(readFileSync(join(root, 'apps/web/src/lib/assets/fonts/Figtree-Variable.woff2')), 'sfnt'));
	const others = [{ name: 'Figtree', sfnt: figtree }, ...(await committed('legible'))];
	assert.equal(others.length, 5);
	for (const c of others) {
		// When an update of one of them covers IPA, the README's "The IPA face" may be revisited.
		assert.notDeepEqual(missing(c.sfnt), [], `${c.name} now covers IPA`);
		assert.notDeepEqual(markProblems(shaper(c.sfnt)), [], `${c.name} now draws the IPA cases`);
	}
});
