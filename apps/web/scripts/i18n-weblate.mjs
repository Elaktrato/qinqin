#!/usr/bin/env node
// The repository side of qinqin's Weblate project (docs/wiki/Translating-qinqin.md, "Translating on Weblate").
// Weblate reads and writes the catalogues through git; two things do not travel that way, and this script carries
// them over its REST API:
//
//   node scripts/i18n-weblate.mjs notes [--dry-run]
//       Translator notes (`messages/notes/`) become the explanations of Weblate's source strings, so translators see
//       them beside the string. The repository is the source of truth: an explanation written only in Weblate is
//       replaced. Needs WEBLATE_TOKEN (a project admin's API token). CI runs it when notes change (weblate-notes.yml).
//   node scripts/i18n-weblate.mjs approved <lang…> [--dry-run]
//       Strings a Weblate reviewer approved, and whose text is still what the repository has, are recorded as checked
//       in docs/i18n/<lang>/reviewed.json (by "Weblate review"). Reads only, but set WEBLATE_TOKEN anyway: Weblate
//       allows anonymous callers about 100 requests a day, and one language takes about one per component.
//
// WEBLATE_URL (default https://hosted.weblate.org) and WEBLATE_PROJECT (default qinqin) name the project.
import { join } from 'node:path';
import { pathToFileURL } from 'node:url';
import { MESSAGES_DIR, readCatalogue } from './catalogue.mjs';
import { MAIL_DIR, REVIEW_DIR, mark, readRecord, readStrings, reviewState, writeRecord } from './i18n-review.mjs';

/** Who `approved` names as the reviewer: Weblate's units do not say which person approved them. */
export const WEBLATE_REVIEWER = 'Weblate review';

/**
 * The language of a translation file, read against its component's file mask (`*` stands for the language):
 * `apps/web/src/lib/i18n/messages/de/admin.json` under `apps/web/src/lib/i18n/messages/*\/admin.json` is `de`.
 */
export function languageOf(filemask, filename) {
	const [before, after, ...rest] = filemask.split('*');
	if (after === undefined || rest.length) return null;
	if (!filename.startsWith(before) || !filename.endsWith(after)) return null;
	const lang = filename.slice(before.length, filename.length - after.length);
	return lang && !lang.includes('/') ? lang : null;
}

/** A client for one Weblate project; `fetchFn` is the global fetch outside tests. */
export function client({ url, project, token, fetchFn = fetch }) {
	const base = url.replace(/\/+$/, '');
	const headers = { Accept: 'application/json', ...(token ? { Authorization: `Token ${token}` } : {}) };
	const origin = new URL(base).origin;
	const call = async (target, init = {}) => {
		const url = new URL(target, `${base}/`);
		// The token goes only to the configured server: a link in an answer that names another host or http:// (a
		// self-hosted Weblate with a wrong SITE_DOMAIN) is refused rather than followed with the token.
		if (url.origin !== origin) throw new Error(`Weblate answered with a link outside ${origin}: ${url.origin}`);
		const res = await fetchFn(url.href, {
			...init,
			headers: { ...headers, ...(init.body ? { 'Content-Type': 'application/json' } : {}) }
		});
		if (!res.ok) throw new Error(`Weblate ${init.method ?? 'GET'} ${target}: HTTP ${res.status}`);
		return res.json();
	};
	/** Every result of a list, following `next`; asks for pages of 1000 (the most a unit list allows). */
	async function* all(target) {
		const first = new URL(target, `${base}/`);
		first.searchParams.set('page_size', '1000');
		for (let next = first.href; next;) {
			const page = await call(next);
			yield* page.results;
			next = page.next;
		}
	}
	return {
		/** Components with their file mask and translations (glossaries left out). */
		async translations() {
			const out = [];
			for await (const c of all(`api/projects/${encodeURIComponent(project)}/components/`)) {
				if (c.is_glossary) continue;
				for await (const t of all(c.translations_url)) {
					const lang = languageOf(c.filemask, t.filename);
					if (lang)
						out.push({ component: c.slug, lang, isSource: Boolean(t.is_source), units: t.units_list_url });
				}
			}
			return out;
		},
		units: (unitsUrl, query) => {
			const url = new URL(unitsUrl, `${base}/`);
			if (query) url.searchParams.set('q', query);
			return all(url.href);
		},
		setExplanation: (unitUrl, explanation) =>
			call(unitUrl, { method: 'PATCH', body: JSON.stringify({ explanation }) })
	};
}

/** A monolingual unit's key: Weblate keeps it as the context. */
const keyOf = (unit) => unit.context || unit.source?.[0] || '';

/** Make every source string's explanation the repository's note (or empty). Returns the keys changed. */
export async function syncNotes(api, notes, { dryRun = false } = {}) {
	const changed = [];
	for (const t of (await api.translations()).filter((t) => t.isSource)) {
		for await (const unit of api.units(t.units)) {
			const key = keyOf(unit);
			const want = notes[key] ?? '';
			// The API trims what it stores, so compare trimmed.
			if ((unit.explanation ?? '').trim() === want.trim()) continue;
			changed.push(key);
			if (!dryRun) await api.setExplanation(unit.url, want);
		}
	}
	return changed.sort();
}

/**
 * Keys of `lang` approved in Weblate whose approved text is the repository's current text, approved against the
 * repository's current English (Weblate may not have pulled an English change yet). `translations` is
 * `api.translations()`, fetched once for all languages.
 */
export async function approvedKeys(api, translations, lang, en, current) {
	const keys = [];
	for (const t of translations.filter((t) => t.lang === lang && !t.isSource)) {
		for await (const unit of api.units(t.units, 'state:approved')) {
			const key = keyOf(unit);
			const target = Array.isArray(unit.target) ? unit.target[0] : unit.target;
			const source = Array.isArray(unit.source) ? unit.source[0] : unit.source;
			if (current[key] !== undefined && target === current[key] && source === en[key]) keys.push(key);
		}
	}
	return keys.sort();
}

export async function run(
	argv,
	{
		env = process.env,
		fetchFn = fetch,
		messagesDir = MESSAGES_DIR,
		mailDir = MAIL_DIR,
		reviewDir = REVIEW_DIR,
		today
	} = {}
) {
	const [command, ...rest] = argv;
	const dryRun = rest.includes('--dry-run');
	const args = rest.filter((a) => a !== '--dry-run');
	const api = client({
		url: env.WEBLATE_URL || 'https://hosted.weblate.org',
		project: env.WEBLATE_PROJECT || 'qinqin',
		token: env.WEBLATE_TOKEN,
		fetchFn
	});
	if (command === 'notes') {
		if (!env.WEBLATE_TOKEN) throw new Error('notes needs WEBLATE_TOKEN');
		const changed = await syncNotes(api, readCatalogue(join(messagesDir, 'notes')), { dryRun });
		return `${changed.length} explanations ${dryRun ? 'would change' : 'updated'}\n${changed.join('\n')}${changed.length ? '\n' : ''}`;
	}
	if (command === 'approved') {
		if (!args.length) throw new Error('approved needs one or more languages');
		const en = readStrings('en', messagesDir, mailDir);
		const lines = [];
		const translations = await api.translations();
		for (const lang of args) {
			const current = readStrings(lang, messagesDir, mailDir);
			const keys = await approvedKeys(api, translations, lang, en, current);
			const before = readRecord(lang, reviewDir);
			// A string a person already recorded keeps that person's name.
			const fresh = keys.filter((k) => reviewState(k, en, current, before) !== 'checked');
			if (!dryRun && fresh.length) {
				const on = today ?? new Date().toISOString().slice(0, 10);
				writeRecord(lang, mark(before, fresh, en, current, WEBLATE_REVIEWER, on), reviewDir);
			}
			lines.push(`${lang}: ${fresh.length} approved strings ${dryRun ? 'would be recorded' : 'recorded'}`);
		}
		return `${lines.join('\n')}\n`;
	}
	throw new Error('usage: i18n-weblate.mjs notes [--dry-run] | approved <lang…> [--dry-run]');
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
	run(process.argv.slice(2)).then(
		(out) => process.stdout.write(out),
		(e) => {
			process.stderr.write(`${e instanceof Error ? e.message : e}\n`);
			process.exit(1);
		}
	);
}
