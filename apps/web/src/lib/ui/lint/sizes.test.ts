// The size walk (#404): every literal font size, radius and spacing value in src/ (sizes.ts), counted per file
// against the baseline sizes.json, which may only go down.
//
// - Scanned: the files of the colour walk (every `.svelte` and `.css` under src/ but the theme machinery
//   `lib/theme/**` and the test support `*.test.svelte`, `testing/`).
// - sizes.json: per rule, per file, the count of literal values not justified. A file above its count fails
//   ("rose": use a token, or justify it); a file below it fails too ("lower the baseline"), so the baseline follows
//   every clean-up: `UPDATE_SIZE_BASELINE=1 npx vitest run src/lib/ui/lint/sizes.test.ts` rewrites it and can only
//   lower a number (lowerBaseline). The rule totals are pinned here too (SIZE_TOTAL): lower both together.
// - sizes.justified.json: `{rule, file, text, count, reason}` — a literal value that must stay, with its reason
//   (`text` is the declaration as found, `prop: value`; exactly `count` findings match). Justified findings are not
//   counted. #369 reviews every entry and ends v0.11.0 with the baseline at zero or every value justified.
import { readdirSync, readFileSync, writeFileSync } from 'node:fs';
import { join, resolve } from 'node:path';
import { describe, expect, it } from 'vitest';
import baseline from './sizes.json';
import justified from './sizes.justified.json';
import { lowerBaseline, SIZE_RULES, sizeFindings, type SizeFinding, type SizeRule } from './sizes';

/** The pinned totals of sizes.json: each restyle lowers them, none raises them. */
const SIZE_TOTAL: Record<SizeRule, number> = {
	'font-size': 133,
	radius: 37,
	spacing: 185
};

const src = resolve(__dirname, '../../..');

const isScanned = (rel: string): boolean =>
	/\.(svelte|css)$/.test(rel) &&
	!/\.test\.svelte$/.test(rel) &&
	!/(^|\/)testing\//.test(rel) &&
	!rel.startsWith('lib/theme/');

function walk(dir: string): string[] {
	const out: string[] = [];
	for (const e of readdirSync(dir, { withFileTypes: true })) {
		const p = join(dir, e.name);
		if (e.isDirectory()) out.push(...walk(p));
		else out.push(p.slice(src.length + 1));
	}
	return out;
}

type Entry = { rule: string; file: string; text: string; count: number; reason: string };
const entries: Entry[] = justified;
const base = baseline as Record<SizeRule, Record<string, number>>;

const files = walk(src).filter(isScanned).sort();
const found = new Map<string, SizeFinding[]>(
	files.map((rel) => [
		rel,
		sizeFindings(readFileSync(join(src, rel), 'utf8'), rel.endsWith('.css') ? 'css' : 'svelte')
	])
);
const isJustified = (rel: string, f: SizeFinding): boolean =>
	entries.some((e) => e.rule === f.rule && e.file === rel && e.text === f.text);

/** The current count of unjustified findings per file, for one rule. */
function counts(rule: SizeRule): Record<string, number> {
	const out: Record<string, number> = {};
	for (const rel of files) {
		const n = found.get(rel)!.filter((f) => f.rule === rule && !isJustified(rel, f)).length;
		if (n > 0) out[rel] = n;
	}
	return out;
}

if (process.env.UPDATE_SIZE_BASELINE === '1') {
	const next = Object.fromEntries(SIZE_RULES.map((rule) => [rule, lowerBaseline(base[rule] ?? {}, counts(rule))]));
	writeFileSync(join(__dirname, 'sizes.json'), JSON.stringify(next, null, '\t') + '\n');
}

const sum = (r: Record<string, number>): number => Object.values(r).reduce((a, b) => a + b, 0);

describe('the size walk', () => {
	it('covers the components and the global CSS', () => {
		expect(files.length).toBeGreaterThan(150);
		expect(files).toContain('app.css');
	});
});

describe.each(SIZE_RULES)('%s sizes', (rule) => {
	const now = counts(rule);
	const was = base[rule] ?? {};

	it('no file has more literal values than its baseline (use a token, or justify it)', () => {
		const rose = Object.entries(now)
			.filter(([rel, n]) => n > (was[rel] ?? 0))
			.map(([rel, n]) => {
				const lines = found
					.get(rel)!
					.filter((f) => f.rule === rule && !isJustified(rel, f))
					.map((f) => `${f.line}: ${f.text}`);
				return `${rel}: ${n} > ${was[rel] ?? 0} (${lines.join('; ')})`;
			});
		expect(rose).toEqual([]);
	});

	it('the baseline follows every clean-up (UPDATE_SIZE_BASELINE=1 lowers it)', () => {
		const lower = Object.entries(was)
			.filter(([rel, n]) => (now[rel] ?? 0) < n)
			.map(([rel, n]) => `${rel}: ${now[rel] ?? 0} < ${n}`);
		expect(lower, 'lower the baseline').toEqual([]);
		expect(Object.keys(was)).toEqual(Object.keys(was).sort());
	});

	it('the baseline total is pinned and only goes down', () => {
		expect(sum(was)).toBe(SIZE_TOTAL[rule]);
	});

	it('every justified value has a reason and matches exactly its count', () => {
		for (const e of entries.filter((x) => x.rule === rule)) {
			expect(e.reason.trim().length, `${e.file} ${e.text}`).toBeGreaterThan(10);
			expect(Number.isInteger(e.count) && e.count > 0, `${e.file} ${e.text} count`).toBe(true);
			const matched = (found.get(e.file) ?? []).filter((f) => f.rule === rule && f.text === e.text);
			expect(matched.length, `${e.file} ${e.text}`).toBe(e.count);
		}
	});
});

describe('the justification list', () => {
	it('names only the three rules and no entry twice', () => {
		expect(entries.filter((e) => !(SIZE_RULES as readonly string[]).includes(e.rule))).toEqual([]);
		const keys = entries.map((e) => `${e.rule} ${e.file} ${e.text}`);
		expect(new Set(keys).size).toBe(keys.length);
	});
});
