// AGENTS.md stays true (#477): an entry file with wrong paths is worse than none. Every relative link resolves (its
// #anchor too, for a Markdown page), every backticked repository path exists (a tracked file or a directory), and
// every `make <target>` it names is a target of the Makefile. A backticked path may be written from the part of the
// repository its line is about (`lib/ui` for apps/web/src/lib/ui, `internal/api` for server/internal/api), a bare
// file name (`en.json`) is a tracked file somewhere, and local data the repository ignores (`plugins/upstream/`)
// counts as named on purpose.
import { execFileSync } from 'node:child_process';
import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { describe, expect, it } from 'vitest';
import { mdAnchors } from '#lib/testing/mdAnchors.ts';

const root = resolve(__dirname, '../../../..');

/** Where a backticked path may be read from: the repository root, then the web app's sources, the web app, the server. */
const BASES = ['', 'apps/web/src/', 'apps/web/', 'server/'];

/** Backticked text with a slash that names no repository path: an npm module, a branch name pattern. */
const NOT_PATHS = new Set(['svelte/store', 'feature/<name>']);

const FILE_EXT = /\.(md|ts|js|mjs|cjs|json|go|mod|svelte|ya?ml|txt|sh|toml|css|html)$/;

interface Repo {
	/** A tracked file or a directory holding one, as a path from the root (no trailing slash). */
	exists(path: string): boolean;
	/** A tracked file with this base name. */
	hasBaseName(name: string): boolean;
	/** The path is ignored by git (local data the doc names on purpose; a directory ends in a slash). */
	ignored(path: string): boolean;
	/** The root .gitignore's entries, without their leading and trailing slashes (for a pattern like `plugins/data-*`). */
	ignoredEntries: string[];
	/** The Markdown text of a tracked page, for its anchors. */
	page(path: string): string | null;
	makeTargets: Set<string>;
}

/** The text without its fenced code blocks, and the lines of those blocks. */
function splitFences(md: string): { prose: string; code: string[] } {
	const prose: string[] = [];
	const code: string[] = [];
	let fence = false;
	for (const line of md.split('\n')) {
		if (/^\s*(```|~~~)/.test(line)) {
			fence = !fence;
			continue;
		}
		(fence ? code : prose).push(line);
	}
	return { prose: prose.join('\n'), code };
}

/** Whether backticked text looks like a repository path: `dir/…` or a file with an extension. */
function isPathLike(text: string): boolean {
	if (NOT_PATHS.has(text) || /[\s()`:$]/.test(text)) return false;
	if (text.includes('/')) return /^[\w.@*-]+(\/[\w.@*-]*)*$/.test(text);
	return FILE_EXT.test(text) || /^\.[\w-]+$/.test(text);
}

function agentsFindings(md: string, repo: Repo): string[] {
	const out: string[] = [];
	const { prose, code } = splitFences(md);

	for (const m of prose.matchAll(/\]\(([^)\s]+)\)/g)) {
		const target = m[1];
		if (/^[a-z][a-z0-9+.-]*:/i.test(target) || target.startsWith('#')) continue;
		const [path, anchor] = target.split('#');
		const clean = path.replace(/\/$/, '');
		if (!repo.exists(clean)) {
			out.push(`link ${target}: no such file or directory`);
			continue;
		}
		if (anchor !== undefined && clean.endsWith('.md')) {
			const page = repo.page(clean);
			if (page !== null && !mdAnchors(page).has(anchor)) out.push(`link ${target}: no heading #${anchor}`);
		}
	}

	for (const m of prose.matchAll(/`([^`\n]+)`/g)) {
		const text = m[1];
		const make = /^make ([\w.-]+)/.exec(text);
		if (make) {
			if (!repo.makeTargets.has(make[1])) out.push(`\`${text}\`: no Makefile target ${make[1]}`);
			continue;
		}
		if (!isPathLike(text)) continue;
		const clean = text.replace(/\/$/, '');
		if (clean.includes('*')) {
			const glob = new RegExp(`^${clean.replace(/[.+?^${}()|[\]\\]/g, '\\$&').replace(/\*/g, '[^/]*')}$`);
			if (!repo.ignoredEntries.some((entry) => glob.test(entry)))
				out.push(`\`${text}\`: a pattern that matches no ignored path`);
			continue;
		}
		const found = BASES.some(
			(base) => repo.exists(base + clean) || repo.ignored(base + clean) || repo.ignored(`${base}${clean}/`)
		);
		if (found || (!clean.includes('/') && repo.hasBaseName(clean))) continue;
		if (!clean.includes('/')) {
			out.push(`\`${text}\`: no tracked file of that name`);
			continue;
		}
		out.push(`\`${text}\`: no such file or directory`);
	}

	for (const line of code) {
		const make = /^\s*make ([\w.-]+)/.exec(line);
		if (make && !repo.makeTargets.has(make[1]))
			out.push(`code line "${line.trim()}": no Makefile target ${make[1]}`);
	}
	return out;
}

function realRepo(): Repo {
	const files = execFileSync('git', ['ls-files', '-z'], { cwd: root, encoding: 'utf8' }).split('\0').filter(Boolean);
	const paths = new Set(files);
	for (const f of files) {
		const parts = f.split('/');
		for (let i = 1; i < parts.length; i++) paths.add(parts.slice(0, i).join('/'));
	}
	const baseNames = new Set(files.map((f) => f.slice(f.lastIndexOf('/') + 1)));
	const makefile = readFileSync(resolve(root, 'Makefile'), 'utf8');
	const gitignore = readFileSync(resolve(root, '.gitignore'), 'utf8');
	return {
		exists: (path) => paths.has(path),
		hasBaseName: (name) => baseNames.has(name),
		ignored: (path) => {
			try {
				// check-ignore exits 0 when the path is ignored and 1 when it is not (execFileSync throws on 1).
				execFileSync('git', ['check-ignore', '--no-index', '-q', path], { cwd: root });
				return true;
			} catch {
				return false;
			}
		},
		ignoredEntries: gitignore
			.split('\n')
			.map((line) => line.trim())
			.filter((line) => line !== '' && !line.startsWith('#') && !line.startsWith('!'))
			.map((line) => line.replace(/^\//, '').replace(/\/$/, '')),
		page: (path) => (files.includes(path) ? readFileSync(resolve(root, path), 'utf8') : null),
		makeTargets: new Set([...makefile.matchAll(/^([A-Za-z0-9][\w.-]*)\s*:(?!=)/gm)].map((m) => m[1]))
	};
}

describe('AGENTS.md', () => {
	const md = readFileSync(resolve(root, 'AGENTS.md'), 'utf8');
	const repo = realRepo();

	it('names only paths, links and make targets that exist', () => {
		expect(repo.makeTargets.has('test')).toBe(true);
		expect(agentsFindings(md, repo)).toEqual([]);
	});

	it('is read: it has links, backticked paths and make targets', () => {
		const { prose } = splitFences(md);
		expect([...prose.matchAll(/\]\(([^)\s#]+)/g)].length).toBeGreaterThan(5);
		expect([...prose.matchAll(/`([^`\n]+)`/g)].filter((m) => isPathLike(m[1])).length).toBeGreaterThan(10);
		expect(md).toMatch(/^make test\b/m);
	});
});

describe('the AGENTS.md check fails on a planted mistake', () => {
	const repo: Repo = {
		exists: (path) =>
			['AGENTS.md', 'docs', 'docs/wiki', 'docs/wiki/Development.md', 'apps/web/src/lib/ui', 'Makefile'].includes(
				path
			),
		hasBaseName: (name) => name === 'en.json',
		ignored: (path) => path === 'plugins/upstream/',
		ignoredEntries: ['plugins/data-local', 'plugins/upstream'],
		page: (path) => (path === 'docs/wiki/Development.md' ? '# Dev\n## Gates\n' : null),
		makeTargets: new Set(['test', 'lint'])
	};

	it('accepts what exists', () => {
		const md = [
			'See [Development › Gates](docs/wiki/Development.md#gates) and [the wiki](docs/wiki/).',
			'Code goes in `lib/ui`; a key into `en.json`; local `plugins/upstream/` and `plugins/data-*`; not `svelte/store`.',
			'Run `make test`.',
			'```sh',
			'make lint',
			'cd apps/web && npx vitest run src/lib/<folder>',
			'```'
		].join('\n');
		expect(agentsFindings(md, repo)).toEqual([]);
	});

	it('a broken link, anchor, path, file name or make target', () => {
		const md = [
			'[a](docs/wiki/Gone.md) [b](docs/wiki/Development.md#nope)',
			'`apps/web/src/lib/gone/` `nothere.json` `plugins/none-*`',
			'`make lnt`',
			'```',
			'make tset',
			'```'
		].join('\n');
		expect(agentsFindings(md, repo)).toEqual([
			'link docs/wiki/Gone.md: no such file or directory',
			'link docs/wiki/Development.md#nope: no heading #nope',
			'`apps/web/src/lib/gone/`: no such file or directory',
			'`nothere.json`: no tracked file of that name',
			'`plugins/none-*`: a pattern that matches no ignored path',
			'`make lnt`: no Makefile target lnt',
			'code line "make tset": no Makefile target tset'
		]);
	});
});
