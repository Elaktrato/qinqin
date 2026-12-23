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

// The per-string review record (docs/i18n/<lang>/reviewed.json) and its tool, scripts/i18n-review.mjs. The scripts/
// folder is outside vitest's include, so its tests live here.

describe('the review records in the repository', () => {
	const en = readStrings('en');
	it.each(languages())('%s has a well-formed record of English keys', (lang) => {
		expect(recordProblems(readRecord(lang), en)).toEqual([]);
	});

	it('every interface language has a record', () => {
		expect(languages().filter((lang) => !existsSync(recordPath(lang)))).toEqual([]);
	});
});

describe('catalogue files are tab-indented with sorted keys', () => {
	// One fixed layout (tabs, case-sensitive key sort), so a translation pull request changes only the strings it
	// changed and its diff is easy to review.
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
