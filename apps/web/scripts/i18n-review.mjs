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
//   node scripts/i18n-review.mjs mark <lang> --by "Name" (--keys k1,k2 | --area a | --changed-since <git ref>)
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
function changedSince(lang, ref, messagesDir, mailDir, current) {
	const git = (cwd, ...a) =>
		execFileSync('git', ['-C', cwd, ...a], { encoding: 'utf8', stdio: ['ignore', 'pipe', 'pipe'] });
	let base;
	try {
		git(messagesDir, 'rev-parse', '--verify', '--quiet', `${ref}^{commit}`);
		base = git(messagesDir, 'merge-base', ref, 'HEAD').trim();
	} catch {
		throw new Error(`--changed-since: git does not know ${ref} here (a typo, or not fetched?)`);
	}
	const dir = join(messagesDir, lang);
	const files = readdirSync(dir)
		.filter((f) => f.endsWith('.json'))
		.map((f) => join(dir, f));
	if (existsSync(join(mailDir, `${lang}.json`))) files.push(join(mailDir, `${lang}.json`));
	const old = {};
	for (const file of files) {
		const cwd = dirname(file);
		let path;
		try {
			path = git(cwd, 'ls-files', '--full-name', '--error-unmatch', file).trim();
		} catch {
			continue; // Not committed yet: every key in it is new.
		}
		try {
			git(cwd, 'cat-file', '-e', `${base}:${path}`);
		} catch {
			continue; // Not there at the base: every key in it is new.
		}
		Object.assign(old, JSON.parse(git(cwd, 'show', `${base}:${path}`)));
	}
	return Object.keys(current).filter((k) => old[k] !== current[k]);
}

function needLanguage(args) {
	if (!args[0] || args[0].startsWith('--')) throw new Error('name a language first, e.g. list es');
	return args[0];
}

function option(args, name) {
	const i = args.indexOf(name);
	return i >= 0 ? args[i + 1] : undefined;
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
		let keys;
		if (keysArg) keys = keysArg.split(',').map((k) => k.trim());
		else if (area) keys = Object.keys(catalogue).filter((k) => k.startsWith(`${area}.`));
		else if (ref) keys = changedSince(lang, ref, messagesDir, mailDir, catalogue);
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
