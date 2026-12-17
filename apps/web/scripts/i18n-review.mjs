#!/usr/bin/env node
// Which interface strings a person has checked (docs/wiki/Translating-qinqin.md, "Reviewing a language").
//
// `docs/i18n/<lang>/reviewed.json` records, per key, what a reader of the language confirmed: a short hash of the
// English it was checked against, a short hash of the translation it approved, who and when. Everything else in the
// catalogue is agent work. A record goes stale on its own when either text changes, so nobody has to remember to
// clear it.
//
//   node scripts/i18n-review.mjs status [lang…]                      counts per language
//   node scripts/i18n-review.mjs list <lang> [--area a] [--state s] [--csv]
//                                                                    the strings to check, with English and notes
//   node scripts/i18n-review.mjs mark <lang> --by "Name" (--keys k1,k2 | --area a | --changed-since <ref> [--to <ref>])
//                                                                    record the current texts as checked by Name
//
// States: `missing` (no translation, English shows), `agent` (translated, no person has checked it), `english-changed`
// (checked, but the English changed since), `edited` (checked, but the translation changed since), `checked`.
import { execFileSync } from 'node:child_process';
import { createHash } from 'node:crypto';
import { existsSync, readdirSync, readFileSync, writeFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { pathToFileURL } from 'node:url';
import { MESSAGES_DIR, readCatalogue } from './catalogue.mjs';

const ROOT = join(import.meta.dirname, '..', '..', '..');

/** The repository's `docs/i18n` folder. */
export const REVIEW_DIR = join(ROOT, 'docs', 'i18n');

/** The server's mail catalogues (`<lang>.json`, keys `mail.*`): reviewed in the same record as the web strings. */
export const MAIL_DIR = join(ROOT, 'server', 'internal', 'mail', 'messages');

export const STATES = /** @type {const} */ (['missing', 'agent', 'english-changed', 'edited', 'checked']);

/** The short hash a review record keeps of a text: the first 10 hex digits of its SHA-256. */
export function textHash(text) {
	return createHash('sha256').update(text, 'utf8').digest('hex').slice(0, 10);
}

/** The review state of `key` given English, the language's catalogue and its review record. */
export function reviewState(key, en, catalogue, reviewed) {
	const text = catalogue[key];
	if (text === undefined) return 'missing';
	const rec = reviewed[key];
	if (!rec) return 'agent';
	if (rec.en !== textHash(en[key] ?? '')) return 'english-changed';
	if (rec.text !== textHash(text)) return 'edited';
	return 'checked';
}

/** Problems with a review record's shape or keys (catalogue tests hold this empty). */
export function recordProblems(reviewed, en) {
	const out = [];
	const hash = /^[0-9a-f]{10}$/;
	for (const [key, rec] of Object.entries(reviewed)) {
		if (!(key in en)) out.push(`${key}: not an English key (renamed or retired?)`);
		if (typeof rec !== 'object' || rec === null) {
			out.push(`${key}: not an object`);
			continue;
		}
		const extra = Object.keys(rec).filter((k) => !['en', 'text', 'by', 'on'].includes(k));
		if (extra.length) out.push(`${key}: unknown fields ${extra.join(', ')}`);
		if (!hash.test(rec.en ?? '') || !hash.test(rec.text ?? ''))
			out.push(`${key}: en and text must be 10 hex digits`);
		if (typeof rec.by !== 'string' || rec.by.trim() === '') out.push(`${key}: by must name the reviewer`);
		if (!/^\d{4}-\d{2}-\d{2}$/.test(rec.on ?? '')) out.push(`${key}: on must be a date (YYYY-MM-DD)`);
	}
	const keys = Object.keys(reviewed);
	if (keys.join('\n') !== [...keys].sort().join('\n')) out.push('keys are not sorted');
	return out;
}

/** Counts per state over every English key. */
export function summary(en, catalogue, reviewed) {
	const counts = Object.fromEntries(STATES.map((s) => [s, 0]));
	for (const key of Object.keys(en)) counts[reviewState(key, en, catalogue, reviewed)]++;
	return counts;
}

/** `reviewed` with `keys` recorded as checked now by `by` (keys without a translation are skipped). */
export function mark(reviewed, keys, en, catalogue, by, on) {
	const next = { ...reviewed };
	for (const key of keys) {
		if (catalogue[key] === undefined || en[key] === undefined) continue;
		next[key] = { en: textHash(en[key]), text: textHash(catalogue[key]), by, on };
	}
	return Object.fromEntries(
		Object.keys(next)
			.sort()
			.map((k) => [k, next[k]])
	);
}

/** One CSV field (RFC 4180). */
function csvField(s) {
	return /[",\n\r]/.test(s) ? `"${s.replaceAll('"', '""')}"` : s;
}

/** The rows `list` prints: key, state, English, translation, note. */
export function listRows(en, catalogue, reviewed, notes, { area, states }) {
	const rows = [];
	for (const key of Object.keys(en)) {
		if (area && !key.startsWith(`${area}.`)) continue;
		const state = reviewState(key, en, catalogue, reviewed);
		if (!states.includes(state)) continue;
		rows.push({ key, state, en: en[key], text: catalogue[key] ?? '', note: notes[key] ?? '' });
	}
	return rows;
}

export function formatCsv(rows) {
	const head = ['key', 'state', 'english', 'translation', 'note'];
	return [head, ...rows.map((r) => [r.key, r.state, r.en, r.text, r.note])]
		.map((cols) => cols.map(csvField).join(','))
		.join('\n')
		.concat('\n');
}

export function formatText(rows) {
	return rows
		.map((r) =>
			[
				`${r.key}  [${r.state}]`,
				`  en: ${r.en}`,
				`  →   ${r.text}`,
				...(r.note ? [`  note: ${r.note}`] : [])
			].join('\n')
		)
		.join('\n\n')
		.concat(rows.length ? '\n' : '');
}

// --- files ---

/** Interface languages besides English: catalogue folders with an `index.ts`. */
export function languages(messagesDir = MESSAGES_DIR) {
	return readdirSync(messagesDir, { withFileTypes: true })
		.filter((e) => e.isDirectory() && e.name !== 'en' && existsSync(join(messagesDir, e.name, 'index.ts')))
		.map((e) => e.name)
		.sort();
}

/** Every string of `lang` a reviewer sees: the web catalogue and the mail catalogue, keys sorted. */
export function readStrings(lang, messagesDir = MESSAGES_DIR, mailDir = MAIL_DIR) {
	const mail = join(mailDir, `${lang}.json`);
	const all = { ...readCatalogue(join(messagesDir, lang)), ...(existsSync(mail) ? readCatalogue(mail) : {}) };
	return Object.fromEntries(
		Object.keys(all)
			.sort()
			.map((k) => [k, all[k]])
	);
}

export function recordPath(lang, reviewDir = REVIEW_DIR) {
	return join(reviewDir, lang, 'reviewed.json');
}

export function readRecord(lang, reviewDir = REVIEW_DIR) {
	const path = recordPath(lang, reviewDir);
	return existsSync(path) ? JSON.parse(readFileSync(path, 'utf8')) : {};
}

export function writeRecord(lang, record, reviewDir = REVIEW_DIR) {
	writeFileSync(recordPath(lang, reviewDir), `${JSON.stringify(record, null, '\t')}\n`);
}

/**
 * Keys whose text in `lang` differs from the one where the current branch left git `ref` (`git merge-base ref HEAD`,
 * so commits that only `ref` has do not count), web and mail strings. A ref git does not know is an error.
 */
function changedSince(lang, ref, to, messagesDir, mailDir, current, en) {
	const git = (args, input) =>
		execFileSync('git', ['-C', messagesDir, ...args], {
			encoding: 'utf8',
			input,
			maxBuffer: 1 << 30,
			stdio: [input === undefined ? 'ignore' : 'pipe', 'pipe', 'pipe']
		});
	const known = (rev, flag) => {
		try {
			git(['rev-parse', '--verify', '--quiet', `${rev}^{commit}`]);
		} catch {
			throw new Error(`${flag}: git does not know ${rev} here (a typo, or not fetched?)`);
		}
	};
	known(ref, '--changed-since');
	if (to) known(to, '--to');
	const tip = to ?? 'HEAD';
	const base = git(['merge-base', ref, tip]).trim();
	const filesOf = (l) => {
		const dir = join(messagesDir, l);
		const out = readdirSync(dir)
			.filter((f) => f.endsWith('.json'))
			.map((f) => join(dir, f));
		if (existsSync(join(mailDir, `${l}.json`))) out.push(join(mailDir, `${l}.json`));
		return out;
	};
	/** Repository paths of the committed files among `files`. */
	const tracked = (files) =>
		files.flatMap((file) => {
			try {
				return [
					execFileSync('git', ['-C', dirname(file), 'ls-files', '--full-name', '--error-unmatch', file], {
						encoding: 'utf8',
						stdio: ['ignore', 'pipe', 'ignore']
					}).trim()
				];
			} catch {
				return []; // Not committed yet: every key in it is new.
			}
		});
	const langPaths = tracked(filesOf(lang));
	const enPaths = tracked(filesOf('en'));
	/** The strings of `paths` at each of `revs`, read with one `git cat-file --batch`; a missing file adds nothing. */
	const atRevs = (revs, paths) => {
		const specs = revs.flatMap((rev) => paths.map((path) => `${rev}:${path}`));
		const out = new Map(revs.map((rev) => [rev, {}]));
		if (!specs.length) return out;
		const buf = Buffer.from(git(['cat-file', '--batch'], `${specs.join('\n')}\n`), 'utf8');
		let pos = 0;
		for (const spec of specs) {
			const eol = buf.indexOf(10, pos);
			const header = buf.toString('utf8', pos, eol);
			pos = eol + 1;
			if (header.endsWith(' missing')) continue;
			const size = Number(header.split(' ')[2]);
			Object.assign(out.get(spec.slice(0, spec.indexOf(':'))), JSON.parse(buf.toString('utf8', pos, pos + size)));
			pos += size + 1;
		}
		return out;
	};
	const old = atRevs([base], langPaths).get(base);
	const final = to ? atRevs([to], langPaths).get(to) : current;
	const candidates = Object.keys(final).filter((k) => old[k] !== final[k] && current[k] === final[k]);
	// The English the translator saw: the English at the first commit of the branch where the key has its final
	// text (the working tree if no commit has it yet). A key whose English changed since, say because the branch
	// merged an English change in after the translation was written, is left out: it stays english-changed until
	// someone checks it against today's English (then mark it with --keys).
	const commits = git(['rev-list', '--reverse', '--topo-order', `${base}..${tip}`])
		.split('\n')
		.filter(Boolean);
	const langAt = atRevs(commits, langPaths);
	const enAt = atRevs(commits, enPaths);
	return candidates.filter((k) => {
		const first = commits.find((c) => langAt.get(c)[k] === final[k]);
		return (first ? enAt.get(first)[k] : en[k]) === en[k];
	});
}

function needLanguage(args) {
	if (!args[0] || args[0].startsWith('--')) throw new Error('name a language first, e.g. list es');
	return args[0];
}

function option(args, name) {
	const i = args.indexOf(name);
	if (i < 0) return undefined;
	const value = args[i + 1];
	if (value === undefined || value.startsWith('--')) throw new Error(`${name} needs a value`);
	return value;
}

/** The command line; returns what to print. Paths are parameters so the tests can point it at a fixture. */
export function run(argv, { messagesDir = MESSAGES_DIR, mailDir = MAIL_DIR, reviewDir = REVIEW_DIR, today } = {}) {
	const [command, ...args] = argv;
	const en = readStrings('en', messagesDir, mailDir);
	const load = (lang) => {
		if (!existsSync(join(messagesDir, lang, 'index.ts'))) throw new Error(`no interface language ${lang}`);
		return readStrings(lang, messagesDir, mailDir);
	};
	if (command === 'status') {
		const langs = args.length ? args : languages(messagesDir);
		const lines = [['language', ...STATES].join('\t')];
		for (const lang of langs) {
			const counts = summary(en, load(lang), readRecord(lang, reviewDir));
			lines.push([lang, ...STATES.map((s) => counts[s])].join('\t'));
		}
		return `${lines.join('\n')}\n`;
	}
	if (command === 'list') {
		const lang = needLanguage(args);
		const states = option(args, '--state')?.split(',') ?? ['agent', 'english-changed', 'edited', 'missing'];
		for (const s of states) if (!STATES.includes(s)) throw new Error(`unknown state ${s}`);
		const notesDir = join(messagesDir, 'notes');
		const notes = existsSync(notesDir) ? readCatalogue(notesDir) : {};
		const rows = listRows(en, load(lang), readRecord(lang, reviewDir), notes, {
			area: option(args, '--area'),
			states
		});
		return args.includes('--csv') ? formatCsv(rows) : formatText(rows);
	}
	if (command === 'mark') {
		const lang = needLanguage(args);
		const by = option(args, '--by');
		if (!by?.trim()) throw new Error('mark needs --by "Reviewer name"');
		const catalogue = load(lang);
		const area = option(args, '--area');
		const keysArg = option(args, '--keys');
		const ref = option(args, '--changed-since');
		const to = option(args, '--to');
		if ([keysArg, area, ref].filter(Boolean).length > 1)
			throw new Error('mark takes one of --keys, --area and --changed-since');
		if (to && !ref) throw new Error('--to goes with --changed-since');
		let keys;
		if (keysArg) keys = keysArg.split(',').map((k) => k.trim());
		else if (area) {
			keys = Object.keys(catalogue).filter((k) => k.startsWith(`${area}.`));
			if (!keys.length) throw new Error(`no ${lang} strings in area ${area}`);
		} else if (ref) keys = changedSince(lang, ref, to, messagesDir, mailDir, catalogue, en);
		else throw new Error('mark needs --keys, --area or --changed-since');
		const unknown = keys.filter((k) => catalogue[k] === undefined);
		if (unknown.length) throw new Error(`not translated in ${lang}: ${unknown.join(', ')}`);
		const on = today ?? new Date().toISOString().slice(0, 10);
		const known = keys.filter((k) => en[k] !== undefined);
		writeRecord(lang, mark(readRecord(lang, reviewDir), known, en, catalogue, by.trim(), on), reviewDir);
		return `${known.length} ${lang} strings recorded as checked by ${by.trim()}\n`;
	}
	throw new Error(
		'usage: i18n-review.mjs status [lang…] | list <lang> [--area a] [--state s,…] [--csv] | mark <lang> --by Name (--keys k,… | --area a | --changed-since ref)'
	);
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
	try {
		process.stdout.write(run(process.argv.slice(2)));
	} catch (e) {
		process.stderr.write(`${e instanceof Error ? e.message : e}\n`);
		process.exit(1);
	}
}
