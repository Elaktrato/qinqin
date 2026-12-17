import { execFileSync } from 'node:child_process';
import { existsSync, mkdirSync, mkdtempSync, readdirSync, readFileSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { describe, expect, it } from 'vitest';
import { MESSAGES_DIR } from '../../../scripts/catalogue.mjs';
import {
	formatCsv,
	languages,
	listRows,
	mark,
	MAIL_DIR,
	readRecord,
	recordPath,
	readStrings,
	recordProblems,
	reviewState,
	run,
	summary,
	textHash
} from '../../../scripts/i18n-review.mjs';
import { approvedKeys, client, languageOf, run as runWeblate, syncNotes } from '../../../scripts/i18n-weblate.mjs';

// The per-string review record (docs/i18n/<lang>/reviewed.json) and its tools, scripts/i18n-review.mjs and
// scripts/i18n-weblate.mjs. The scripts/ folder is outside vitest's include, so their tests live here.

describe('the review records in the repository', () => {
	const en = readStrings('en');
	it.each(languages())('%s has a well-formed record of English keys', (lang) => {
		expect(recordProblems(readRecord(lang), en)).toEqual([]);
	});

	it('every interface language has a record', () => {
		expect(languages().filter((lang) => !existsSync(recordPath(lang)))).toEqual([]);
	});
});

describe('catalogue files are written the way Weblate writes them', () => {
	// Weblate's "JSON file" format with indent 1, tabs and case-sensitive key sort (docs/wiki/Translating-qinqin.md)
	// writes exactly this, so a Weblate commit changes only the strings it changed.
	const files = [
		...readdirSync(MESSAGES_DIR, { withFileTypes: true })
			.filter((e) => e.isDirectory())
			.flatMap((e) =>
				readdirSync(join(MESSAGES_DIR, e.name))
					.filter((f) => f.endsWith('.json'))
					.map((f) => join(MESSAGES_DIR, e.name, f))
			),
		...readdirSync(MAIL_DIR)
			.filter((f) => f.endsWith('.json'))
			.map((f) => join(MAIL_DIR, f))
	];
	it.each(files)('%s is tab-indented with sorted keys', (file) => {
		const text = readFileSync(file, 'utf8');
		const data = JSON.parse(text) as Record<string, string>;
		const sorted = Object.fromEntries(
			Object.keys(data)
				.sort()
				.map((k) => [k, data[k]])
		);
		expect(text).toBe(`${JSON.stringify(sorted, null, '\t')}\n`);
	});
});

const en = { 'app.a': 'Apple', 'app.b': 'Bread', 'app.c': 'Cheese', 'nav.home': 'Home' };
const de = { 'app.a': 'Apfel', 'app.b': 'Brot', 'nav.home': 'Start' };

describe('reviewState', () => {
	const checked = mark({}, ['app.a', 'app.b'], en, de, 'Ana', '2026-12-17');
	it('tells missing, agent and checked strings apart', () => {
		expect(reviewState('app.c', en, de, checked)).toBe('missing');
		expect(reviewState('nav.home', en, de, checked)).toBe('agent');
		expect(reviewState('app.a', en, de, checked)).toBe('checked');
	});

	it('a checked string goes stale when the English or the translation changes', () => {
		expect(reviewState('app.a', { ...en, 'app.a': 'An apple' }, de, checked)).toBe('english-changed');
		expect(reviewState('app.a', en, { ...de, 'app.a': 'Ein Apfel' }, checked)).toBe('edited');
	});

	it('summary counts every English key once', () => {
		expect(summary(en, de, checked)).toEqual({ missing: 1, agent: 1, 'english-changed': 0, edited: 0, checked: 2 });
	});
});

describe('mark', () => {
	it('records hashes, reviewer and date, keys sorted, skipping untranslated keys', () => {
		const rec = mark({}, ['nav.home', 'app.c', 'app.a'], en, de, 'Ana', '2026-12-17');
		expect(Object.keys(rec)).toEqual(['app.a', 'nav.home']);
		expect(rec['app.a']).toEqual({ en: textHash('Apple'), text: textHash('Apfel'), by: 'Ana', on: '2026-12-17' });
		expect(recordProblems(rec, en)).toEqual([]);
	});

	it('the hash is 10 hex digits of SHA-256', () => {
		expect(textHash('Apple')).toBe('f223faa96f');
	});
});

describe('recordProblems', () => {
	it('names unknown keys, bad fields and unsorted keys', () => {
		const good = { en: textHash('x'), text: textHash('y'), by: 'Ana', on: '2026-12-17' };
		expect(
			recordProblems({ 'nav.home': { ...good, by: ' ' }, 'app.gone': good, 'app.a': { ...good, extra: 1 } }, en)
		).toEqual([
			'nav.home: by must name the reviewer',
			'app.gone: not an English key (renamed or retired?)',
			'app.a: unknown fields extra',
			'keys are not sorted'
		]);
	});
});

describe('listRows and CSV', () => {
	it('lists the chosen states of an area with English and notes', () => {
		const rows = listRows(en, de, {}, { 'app.a': 'The fruit' }, { area: 'app', states: ['agent', 'missing'] });
		expect(rows.map((r) => [r.key, r.state])).toEqual([
			['app.a', 'agent'],
			['app.b', 'agent'],
			['app.c', 'missing']
		]);
		expect(formatCsv(rows.slice(0, 1))).toBe(
			'key,state,english,translation,note\napp.a,agent,Apple,Apfel,The fruit\n'
		);
	});

	it('quotes CSV fields with commas, quotes and line breaks', () => {
		const row = { key: 'k', state: 'agent' as const, en: 'a, "b"', text: 'x\ny', note: '' };
		expect(formatCsv([row])).toBe('key,state,english,translation,note\nk,agent,"a, ""b""","x\ny",\n');
	});
});

/** A fixture tree: messages/{en,de,notes}, mail/{en,de}.json and docs/i18n/de. */
function fixture() {
	const root = mkdtempSync(join(tmpdir(), 'i18n-review-'));
	const messagesDir = join(root, 'messages');
	const mailDir = join(root, 'mail');
	const reviewDir = join(root, 'review');
	const write = (path: string, data: unknown) => {
		mkdirSync(join(path, '..'), { recursive: true });
		writeFileSync(path, typeof data === 'string' ? data : `${JSON.stringify(data, null, '\t')}\n`);
	};
	write(join(messagesDir, 'en', 'app.json'), { 'app.a': 'Apple', 'app.b': 'Bread' });
	write(join(messagesDir, 'en', 'index.ts'), '');
	write(join(messagesDir, 'de', 'app.json'), { 'app.a': 'Apfel', 'app.b': 'Brot' });
	write(join(messagesDir, 'de', 'index.ts'), '');
	write(join(messagesDir, 'notes', 'app.json'), { 'app.a': 'The fruit' });
	write(join(mailDir, 'en.json'), { 'mail.x.subject': 'Hi' });
	write(join(mailDir, 'de.json'), { 'mail.x.subject': 'Hallo' });
	write(join(reviewDir, 'de', 'reviewed.json'), {});
	return { root, messagesDir, mailDir, reviewDir, write };
}

describe('i18n-review command line', () => {
	it('status counts web and mail strings, mark records them, list leaves them out', () => {
		const f = fixture();
		const opts = { messagesDir: f.messagesDir, mailDir: f.mailDir, reviewDir: f.reviewDir, today: '2026-12-17' };
		expect(run(['status'], opts)).toBe(
			'language\tmissing\tagent\tenglish-changed\tedited\tchecked\nde\t0\t3\t0\t0\t0\n'
		);
		expect(run(['mark', 'de', '--by', 'Ana', '--keys', 'app.a,mail.x.subject'], opts)).toBe(
			'2 de strings recorded as checked by Ana\n'
		);
		expect(run(['status', 'de'], opts)).toContain('de\t0\t1\t0\t0\t2\n');
		expect(run(['list', 'de'], opts)).toBe('app.b  [agent]\n  en: Bread\n  →   Brot\n');
		expect(run(['list', 'de', '--state', 'checked', '--csv'], opts)).toBe(
			'key,state,english,translation,note\napp.a,checked,Apple,Apfel,The fruit\nmail.x.subject,checked,Hi,Hallo,\n'
		);
	});

	it('mark --area and --changed-since pick keys; mark refuses untranslated keys and a missing name', () => {
		const f = fixture();
		const opts = { messagesDir: f.messagesDir, mailDir: f.mailDir, reviewDir: f.reviewDir, today: '2026-12-17' };
		const git = (...a: string[]) => execFileSync('git', ['-C', f.root, ...a], { encoding: 'utf8' });
		git('init', '-q');
		git('-c', 'user.name=t', '-c', 'user.email=t@example.com', 'add', '.');
		git('-c', 'user.name=t', '-c', 'user.email=t@example.com', 'commit', '-qm', 'base');
		f.write(join(f.messagesDir, 'de', 'app.json'), { 'app.a': 'Apfel', 'app.b': 'Brötchen' });
		f.write(join(f.mailDir, 'de.json'), { 'mail.x.subject': 'Guten Tag' });
		expect(run(['mark', 'de', '--by', 'Ben', '--changed-since', 'HEAD'], opts)).toBe(
			'2 de strings recorded as checked by Ben\n'
		);
		expect(Object.keys(readRecord('de', f.reviewDir))).toEqual(['app.b', 'mail.x.subject']);
		expect(run(['mark', 'de', '--by', 'Ana', '--area', 'app'], opts)).toBe(
			'2 de strings recorded as checked by Ana\n'
		);
		expect(() => run(['mark', 'de', '--by', 'Ana', '--keys', 'app.zzz'], opts)).toThrow(
			/not translated in de: app\.zzz/
		);
		expect(() => run(['mark', 'de', '--keys', 'app.a'], opts)).toThrow(/--by/);
		expect(() => run(['list', 'fr'], opts)).toThrow(/no interface language fr/);
		expect(() => run(['list', '--csv'], opts)).toThrow(/name a language/);
		expect(() => run(['mark', 'de', '--by', 'Ana', '--changed-since', 'no-such-ref'], opts)).toThrow(
			/git does not know no-such-ref/
		);
	});

	it('mark --changed-since counts only what the branch changed since it left the ref', () => {
		const f = fixture();
		const opts = { messagesDir: f.messagesDir, mailDir: f.mailDir, reviewDir: f.reviewDir, today: '2026-12-17' };
		const git = (...a: string[]) =>
			execFileSync('git', ['-C', f.root, '-c', 'user.name=t', '-c', 'user.email=t@example.com', ...a], {
				encoding: 'utf8'
			});
		git('init', '-q', '-b', 'main');
		git('add', '.');
		git('commit', '-qm', 'base');
		git('checkout', '-qb', 'translation');
		f.write(join(f.messagesDir, 'de', 'app.json'), { 'app.a': 'Apfel', 'app.b': 'Brötchen' });
		git('commit', '-qam', 'translate');
		git('checkout', '-q', 'main');
		f.write(join(f.mailDir, 'de.json'), { 'mail.x.subject': 'Guten Tag' });
		git('commit', '-qam', 'main moves on');
		git('checkout', '-q', 'translation');
		// main changed the mail since the branch left it; only app.b is the branch's own change.
		expect(run(['mark', 'de', '--by', 'Ben', '--changed-since', 'main'], opts)).toBe(
			'1 de strings recorded as checked by Ben\n'
		);
		expect(Object.keys(readRecord('de', f.reviewDir))).toEqual(['app.b']);

		// After the merge more lands; --to names the merge, so only what it brought counts.
		git('checkout', '-q', 'main');
		git('merge', '-q', '--no-edit', 'translation');
		const merge = git('rev-parse', 'HEAD').trim();
		f.write(join(f.messagesDir, 'de', 'app.json'), { 'app.a': 'Ein Apfel', 'app.b': 'Brötchen' });
		git('commit', '-qam', 'later change');
		expect(run(['mark', 'de', '--by', 'Cleo', '--changed-since', `${merge}^1`, '--to', merge], opts)).toBe(
			'1 de strings recorded as checked by Cleo\n'
		);
		expect(readRecord('de', f.reviewDir)['app.b'].by).toBe('Cleo');

		// The English of app.b changes after the merge: marking that merge now leaves app.b alone.
		f.write(join(f.messagesDir, 'en', 'app.json'), { 'app.a': 'Apple', 'app.b': 'Bread roll' });
		git('commit', '-qam', 'english reworded');
		expect(run(['mark', 'de', '--by', 'Dan', '--changed-since', `${merge}^1`, '--to', merge], opts)).toBe(
			'0 de strings recorded as checked by Dan\n'
		);
		expect(readRecord('de', f.reviewDir)['app.b'].by).toBe('Cleo');
	});

	it('mark --changed-since leaves out a key whose English the branch took in after the base', () => {
		const f = fixture();
		const opts = { messagesDir: f.messagesDir, mailDir: f.mailDir, reviewDir: f.reviewDir, today: '2026-12-17' };
		const git = (...a: string[]) =>
			execFileSync('git', ['-C', f.root, '-c', 'user.name=t', '-c', 'user.email=t@example.com', ...a], {
				encoding: 'utf8'
			});
		git('init', '-q', '-b', 'main');
		git('add', '.');
		git('commit', '-qm', 'base');
		git('checkout', '-qb', 'translation');
		f.write(join(f.messagesDir, 'de', 'app.json'), { 'app.a': 'Ein Apfel', 'app.b': 'Brötchen' });
		git('commit', '-qam', 'translate');
		git('checkout', '-q', 'main');
		f.write(join(f.messagesDir, 'en', 'app.json'), { 'app.a': 'Apple', 'app.b': 'Bread roll' });
		git('commit', '-qam', 'english reworded');
		git('checkout', '-q', 'translation');
		git('merge', '-q', '--no-edit', 'main');
		git('checkout', '-q', 'main');
		git('merge', '-q', '--no-ff', '--no-edit', 'translation');
		const merge = git('rev-parse', 'HEAD').trim();
		// app.b's translation was written against "Bread"; only app.a counts.
		expect(run(['mark', 'de', '--by', 'Eve', '--changed-since', `${merge}^1`, '--to', merge], opts)).toBe(
			'1 de strings recorded as checked by Eve\n'
		);
		expect(Object.keys(readRecord('de', f.reviewDir))).toEqual(['app.a']);
	});

	it('mark refuses a missing value, two selectors, an empty area and --to alone', () => {
		const f = fixture();
		const opts = { messagesDir: f.messagesDir, mailDir: f.mailDir, reviewDir: f.reviewDir, today: '2026-12-17' };
		expect(() => run(['mark', 'de', '--by', '--area', 'app'], opts)).toThrow(/--by needs a value/);
		expect(() => run(['mark', 'de', '--by', 'Ana', '--area', 'app', '--keys', 'app.a'], opts)).toThrow(/one of/);
		expect(() => run(['mark', 'de', '--by', 'Ana', '--area', 'ap'], opts)).toThrow(/no de strings in area ap/);
		expect(() => run(['mark', 'de', '--by', 'Ana', '--keys', 'app.a', '--to', 'HEAD'], opts)).toThrow(
			/--to goes with/
		);
	});
});

describe('languageOf', () => {
	it('reads the language where the file mask has its star', () => {
		expect(
			languageOf(
				'apps/web/src/lib/i18n/messages/*/admin.json',
				'apps/web/src/lib/i18n/messages/zh-Hans/admin.json'
			)
		).toBe('zh-Hans');
		expect(languageOf('server/internal/mail/messages/*.json', 'server/internal/mail/messages/de.json')).toBe('de');
		expect(languageOf('server/internal/mail/messages/*.json', 'other/de.json')).toBeNull();
		expect(languageOf('a/*/b/*.json', 'a/x/b/y.json')).toBeNull();
	});
});

/** A fake Weblate: one web component and the mail component, English source and German, paged by one. */
function fakeWeblate(
	units: Record<string, { context: string; source?: string; target: string; explanation?: string; state?: string }[]>
) {
	const patches: { url: string; body: unknown }[] = [];
	const seen: string[] = [];
	const W = 'https://weblate.test';
	const pages = (path: string, items: unknown[]): Record<string, unknown> => {
		const out: Record<string, unknown> = {};
		items.forEach((item, i) => {
			out[i === 0 ? path : `${path}${path.includes('?') ? '&' : '?'}page=${i + 1}`] = {
				results: [item],
				next: i + 1 < items.length ? `${W}${path}${path.includes('?') ? '&' : '?'}page=${i + 2}` : null
			};
		});
		return out;
	};
	const routes: Record<string, unknown> = {
		...pages('/api/projects/qinqin/components/', [
			{ slug: 'app', filemask: 'm/*/app.json', translations_url: `${W}/t/app/`, is_glossary: false },
			{ slug: 'glossary', filemask: 'g/*.tbx', translations_url: `${W}/t/glossary/`, is_glossary: true }
		]),
		...pages('/t/app/', [
			{ filename: 'm/en/app.json', is_source: true, units_list_url: `${W}/u/app/en/` },
			{ filename: 'm/de/app.json', is_source: false, units_list_url: `${W}/u/app/de/` }
		])
	};
	for (const [lang, list] of Object.entries(units)) {
		const withUrls = list.map((u, i) => ({
			...u,
			url: `${W}/api/units/${lang}${i}/`,
			source: [u.source ?? en[u.context as keyof typeof en] ?? ''],
			target: [u.target]
		}));
		Object.assign(routes, pages(`/u/app/${lang}/`, withUrls));
		Object.assign(
			routes,
			pages(
				`/u/app/${lang}/?q=state:approved`,
				withUrls.filter((u) => u.state === 'approved')
			)
		);
	}
	const fetchFn = async (url: string, init?: RequestInit) => {
		const u = new URL(url);
		u.searchParams.delete('page_size');
		const path = decodeURIComponent(u.href.replace(W, ''));
		seen.push(
			`${init?.method ?? 'GET'} ${path} ${(init?.headers as Record<string, string>)?.Authorization ?? '-'}`
		);
		if (init?.method === 'PATCH') {
			patches.push({ url: path, body: JSON.parse(String(init.body)) });
			return new Response('{}');
		}
		if (!(path in routes)) return new Response('{}', { status: 404 });
		return new Response(JSON.stringify(routes[path]));
	};
	return { fetchFn, patches, seen, url: W };
}

describe('i18n-weblate', () => {
	it('syncNotes makes each source explanation the repository note, following pages', async () => {
		const w = fakeWeblate({
			en: [
				{ context: 'app.a', target: 'Apple', explanation: '' },
				{ context: 'app.b', target: 'Bread', explanation: 'old note' },
				{ context: 'app.c', target: 'Cheese', explanation: 'same' }
			]
		});
		const api = client({ url: w.url, project: 'qinqin', token: 'tok', fetchFn: w.fetchFn });
		expect(await syncNotes(api, { 'app.a': 'The fruit', 'app.c': 'same' })).toEqual(['app.a', 'app.b']);
		expect(w.patches).toEqual([
			{ url: '/api/units/en0/', body: { explanation: 'The fruit' } },
			{ url: '/api/units/en1/', body: { explanation: '' } }
		]);
		expect(w.seen.every((s) => s.endsWith('Token tok'))).toBe(true);
		expect(w.seen.some((s) => s.includes('glossary') && !s.startsWith('GET /api/projects'))).toBe(false);
	});

	it('asks for large pages, refuses links to another origin and compares notes trimmed', async () => {
		const w = fakeWeblate({ en: [{ context: 'app.a', target: 'Apple', explanation: 'note' }] });
		const urls: string[] = [];
		const api = client({
			url: w.url,
			project: 'qinqin',
			token: 'tok',
			fetchFn: (url, init) => {
				urls.push(url);
				return w.fetchFn(url, init);
			}
		});
		expect(await syncNotes(api, { 'app.a': 'note ' })).toEqual([]);
		expect(urls[0]).toBe(`${w.url}/api/projects/qinqin/components/?page_size=1000`);
		const evil = client({
			url: w.url,
			project: 'qinqin',
			token: 'tok',
			fetchFn: async () =>
				new Response(JSON.stringify({ results: [], next: 'http://weblate.test/api/x/?page=2' }))
		});
		const sub: string[] = [];
		const nested = client({
			url: 'https://example.test/weblate/',
			project: 'qinqin',
			fetchFn: async (url) => {
				sub.push(url);
				return new Response(JSON.stringify({ results: [], next: null }));
			}
		});
		expect(await nested.translations()).toEqual([]);
		expect(sub).toEqual(['https://example.test/weblate/api/projects/qinqin/components/?page_size=1000']);
		await expect(evil.translations()).rejects.toThrow(/outside https:\/\/weblate\.test/);
	});

	it('a dry run changes nothing; notes refuses to run without a token', async () => {
		const w = fakeWeblate({ en: [{ context: 'app.a', target: 'Apple', explanation: '' }] });
		const api = client({ url: w.url, project: 'qinqin', fetchFn: w.fetchFn });
		expect(await syncNotes(api, { 'app.a': 'x' }, { dryRun: true })).toEqual(['app.a']);
		expect(w.patches).toEqual([]);
		await expect(runWeblate(['notes'], { env: {}, fetchFn: w.fetchFn })).rejects.toThrow(/WEBLATE_TOKEN/);
	});

	it('approvedKeys keeps approved strings whose text and English are still the repository ones', async () => {
		const w = fakeWeblate({
			de: [
				{ context: 'app.a', target: 'Apfel', state: 'approved' },
				{ context: 'app.b', target: 'Brot alt', state: 'approved' },
				{ context: 'nav.home', target: 'Start', source: 'Home page', state: 'approved' },
				{ context: 'app.c', target: 'Käse' }
			]
		});
		const api = client({ url: w.url, project: 'qinqin', fetchFn: w.fetchFn });
		expect(await approvedKeys(api, await api.translations(), 'de', en, de)).toEqual(['app.a']);
	});

	it('approved records Weblate approvals and keeps a person already recorded', async () => {
		const f = fixture();
		const opts = { messagesDir: f.messagesDir, mailDir: f.mailDir, reviewDir: f.reviewDir, today: '2026-12-17' };
		run(['mark', 'de', '--by', 'Ana', '--keys', 'app.b'], opts);
		const w = fakeWeblate({
			de: [
				{ context: 'app.a', target: 'Apfel', state: 'approved' },
				{ context: 'app.b', target: 'Brot', state: 'approved' }
			]
		});
		const env = { WEBLATE_URL: w.url };
		expect(await runWeblate(['approved', 'de', '--dry-run'], { ...opts, env, fetchFn: w.fetchFn })).toBe(
			'de: 1 approved strings would be recorded\n'
		);
		expect(Object.keys(readRecord('de', f.reviewDir))).toEqual(['app.b']);
		expect(await runWeblate(['approved', 'de'], { ...opts, env, fetchFn: w.fetchFn })).toBe(
			'de: 1 approved strings recorded\n'
		);
		const rec = readRecord('de', f.reviewDir);
		expect([rec['app.a'].by, rec['app.b'].by]).toEqual(['Weblate review', 'Ana']);
	});
});
