import { existsSync, readdirSync, readFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { describe, expect, it } from 'vitest';
import { mdAnchors } from '#lib/testing/mdAnchors.ts';

// The security pages stay true (#424 follow-up): the threat model (docs/security/threat-model.md) points reviewers at
// code, so a path it names that was renamed or deleted sends the next review to the wrong place. Every relative link of
// SECURITY.md and docs/security/*.md resolves (its #anchor too), every backticked full repository path (one that starts
// at a top-level folder) exists, and the threat model keeps the sections a review starts from.
const root = resolve(__dirname, '../../../..');
const dir = resolve(root, 'docs/security');

const pages = [
	resolve(root, 'SECURITY.md'),
	...(existsSync(dir)
		? readdirSync(dir)
				.filter((f) => f.endsWith('.md'))
				.sort()
				.map((f) => resolve(dir, f))
		: [])
];

/** Text outside fenced code blocks and code spans. */
const prose = (md: string): string => md.replace(/^```[\s\S]*?^```/gm, '').replace(/`[^`\n]*`/g, '');

/** Relative link targets (no scheme) as path and optional anchor; a bare #anchor has path ''. */
function linkTargets(md: string): { path: string; anchor?: string }[] {
	return [...prose(md).matchAll(/\[[^\]]*\]\(([^)\s]+)\)/g)]
		.map((m) => m[1])
		.filter((t) => !/^[a-z][a-z0-9+.-]*:/i.test(t))
		.map((t) => {
			const [path, anchor] = t.split('#');
			return anchor === undefined ? { path } : { path, anchor };
		});
}

/** The top-level folders (and root files) a backticked path must start with to count as a repository path. */
const ROOTS =
	/^(?:(?:server|apps|docs|scripts|deploy|plugins|\.github|speech-engine)\/|Dockerfile$|docker-compose\.yml$)/;

/** Backticked repository paths: `server/internal/api/api.go`, `docs/contracts/features/`. */
function repoPaths(md: string): string[] {
	return [...md.matchAll(/`([^`\s]+)`/g)].map((m) => m[1]).filter((p) => ROOTS.test(p));
}

/** A path exists; a glob (`server/cmd/qinqin/*_env.go`) needs a matching file in its folder. */
function pathExists(p: string): boolean {
	const clean = p
		.replace(/[:#].*$/, '')
		.replace(/\/\.\.\.$/, '')
		.replace(/\/$/, '');
	if (!clean.includes('*')) return existsSync(resolve(root, clean));
	const folder = resolve(root, dirname(clean));
	if (!existsSync(folder)) return false;
	const base = clean.slice(clean.lastIndexOf('/') + 1);
	const re = new RegExp(`^${base.replace(/[.+?^${}()|[\]\\]/g, '\\$&').replace(/\*/g, '.*')}$`);
	return readdirSync(folder).some((f) => re.test(f));
}

const name = (file: string): string => file.slice(root.length + 1);

describe('the security pages', () => {
	it('include the threat model', () => {
		expect(pages.map(name)).toContain('docs/security/threat-model.md');
	});

	it.each(pages.map((f) => [name(f), f]))('%s links only files and headings that exist', (_, file) => {
		const md = readFileSync(file, 'utf8');
		for (const { path, anchor } of linkTargets(md)) {
			const target = path === '' ? file : resolve(dirname(file), path);
			expect(existsSync(target), path).toBe(true);
			if (anchor !== undefined && target.endsWith('.md'))
				expect(mdAnchors(readFileSync(target, 'utf8')).has(anchor), `${path}#${anchor}`).toBe(true);
		}
	});

	it.each(pages.map((f) => [name(f), f]))('%s names only repository paths that exist', (_, file) => {
		const missing = repoPaths(readFileSync(file, 'utf8')).filter((p) => !pathExists(p));
		expect(missing).toEqual([]);
	});
});

describe('docs/security/threat-model.md', () => {
	const md = existsSync(resolve(dir, 'threat-model.md')) ? readFileSync(resolve(dir, 'threat-model.md'), 'utf8') : '';
	const sections = [...md.matchAll(/^## (.+?)\s*$/gm)].map((m) => m[1]);
	/** The body of one `## name` section ('' when missing). */
	const section = (title: string): string => {
		const from = md.indexOf(`\n## ${title}\n`);
		if (from < 0) return '';
		const end = md.indexOf('\n## ', from + 1);
		return md.slice(from, end < 0 ? undefined : end);
	};

	it('keeps the sections a review starts from', () => {
		for (const s of [
			'Assets',
			'Actors',
			'Trust boundaries',
			'Existing controls',
			'Threats by boundary',
			'Accepted risks',
			'Keeping this model current',
			'In scope',
			'Out of scope',
			'Focus areas for the review'
		])
			expect(sections, s).toContain(s);
	});

	it('has a threat table for every trust boundary', () => {
		const boundaries = [...section('Trust boundaries').matchAll(/^(\d+)\. \*\*/gm)].map((m) => Number(m[1]));
		const tables = [...section('Threats by boundary').matchAll(/^### (\d+)\. /gm)].map((m) => Number(m[1]));
		expect(boundaries.length).toBeGreaterThan(0);
		for (const n of boundaries) expect(tables, `### ${n}. under Threats by boundary`).toContain(n);
		for (const part of section('Threats by boundary').split(/^### /m).slice(1))
			expect(part, `### ${part.split('\n')[0]} has a table with rows`).toMatch(/^\| [STRIDE] \|/m);
	});
});
