#!/usr/bin/env node
// Coverage as a CI job summary (#416): a report, no threshold. It reads
//   - vitest's json-summary (apps/web/coverage/coverage-summary.json, `vitest run --coverage`), or
//   - a Go cover profile (`go test -coverprofile`),
// and writes a Markdown table to stdout: the total, then one row per area (a folder under apps/web/src/lib or
// lib/features, the routes, the add-on; a Go package), lowest first, so a thin spot shows at the top.
//
// Usage: node scripts/coverage-summary.mjs vitest <coverage-summary.json> [repo root]
//        node scripts/coverage-summary.mjs go <cover profile>
import { readFileSync } from 'node:fs';
import { dirname, join, relative, sep } from 'node:path';
import { fileURLToPath } from 'node:url';

const repoRoot = join(dirname(fileURLToPath(import.meta.url)), '..');

const pct = (covered, total) => (total === 0 ? 100 : (100 * covered) / total);
const fmt = (n) => `${n.toFixed(1)} %`;

/** areaOf: the row a web or add-on file counts in. */
export function areaOf(path) {
	const parts = path.split('/');
	if (parts[0] === 'apps' && parts[1] === 'extension') return 'apps/extension';
	if (parts[0] === 'apps' && parts[1] === 'web' && parts[2] === 'src') {
		if (parts[3] === 'lib' && parts[4] === 'features' && parts.length > 6) return `lib/features/${parts[5]}`;
		if (parts[3] === 'lib' && parts.length > 5) return `lib/${parts[4]}`;
		if (parts[3] === 'routes') return 'routes';
		if (parts[3] === 'lib') return 'lib';
		return 'src';
	}
	return parts.slice(0, -1).join('/') || '.';
}

/** vitestRows: { total, rows } of lines covered, from vitest's json-summary. */
export function vitestRows(summary, root = repoRoot) {
	const areas = new Map();
	for (const [file, m] of Object.entries(summary)) {
		if (file === 'total') continue;
		const area = areaOf(relative(root, file).split(sep).join('/'));
		const a = areas.get(area) ?? { covered: 0, total: 0, files: 0 };
		a.covered += m.lines.covered;
		a.total += m.lines.total;
		a.files += 1;
		areas.set(area, a);
	}
	const t = summary.total;
	return {
		total: {
			lines: t.lines.pct,
			statements: t.statements.pct,
			functions: t.functions.pct,
			branches: t.branches.pct
		},
		rows: [...areas].map(([name, a]) => ({ name, files: a.files, pct: pct(a.covered, a.total) })).sort(byPct)
	};
}

/**
 * goRows: { total, rows } of statements covered, from a Go cover profile (mode line, then
 * `file:startLine.col,endLine.col numStmts count`). A block listed twice (several test binaries) counts once,
 * covered when any run covered it.
 */
export function goRows(profile) {
	const blocks = new Map();
	for (const line of profile.split('\n')) {
		const m = /^(.+):(\d+\.\d+,\d+\.\d+) (\d+) (\d+)$/.exec(line.trim());
		if (!m) continue;
		const key = `${m[1]}:${m[2]}`;
		const prev = blocks.get(key);
		const covered = Number(m[4]) > 0 || (prev?.covered ?? false);
		blocks.set(key, { file: m[1], stmts: Number(m[3]), covered });
	}
	const pkgs = new Map();
	let covered = 0;
	let total = 0;
	for (const b of blocks.values()) {
		const pkg = b.file.slice(0, b.file.lastIndexOf('/'));
		const p = pkgs.get(pkg) ?? { covered: 0, total: 0 };
		p.total += b.stmts;
		total += b.stmts;
		if (b.covered) {
			p.covered += b.stmts;
			covered += b.stmts;
		}
		pkgs.set(pkg, p);
	}
	return {
		total: { statements: pct(covered, total) },
		rows: [...pkgs].map(([name, p]) => ({ name, pct: pct(p.covered, p.total) })).sort(byPct)
	};
}

function byPct(a, b) {
	return a.pct - b.pct || a.name.localeCompare(b.name);
}

/** markdown: the summary table. */
export function markdown(title, { total, rows }, unit) {
	const out = [`### ${title}`, ''];
	out.push(
		Object.entries(total)
			.map(([k, v]) => `**${k}** ${fmt(v)}`)
			.join(' · ')
	);
	out.push('', `<details><summary>By ${unit}, lowest first</summary>`, '', `| ${unit} | covered |`, '|---|---|');
	for (const r of rows) out.push(`| \`${r.name}\` | ${fmt(r.pct)} |`);
	out.push('', '</details>', '');
	return out.join('\n');
}

function main(argv) {
	const [kind, file, root] = argv;
	if (kind === 'vitest' && file) {
		const summary = JSON.parse(readFileSync(file, 'utf8'));
		return markdown('Web and add-on test coverage (vitest, lines by area)', vitestRows(summary, root), 'area');
	}
	if (kind === 'go' && file) {
		return markdown('Go test coverage (statements)', goRows(readFileSync(file, 'utf8')), 'package');
	}
	throw new Error('usage: coverage-summary.mjs vitest <coverage-summary.json> [root] | go <cover profile>');
}

if (process.argv[1] && fileURLToPath(import.meta.url) === process.argv[1]) {
	process.stdout.write(main(process.argv.slice(2)));
}
