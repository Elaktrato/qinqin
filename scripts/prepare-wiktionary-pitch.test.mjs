// The Wiktionary pitch extraction (#451).
//   node --test scripts/prepare-wiktionary-pitch.test.mjs
//
// scripts/testdata/enwiktionary-ja-pron-sample.xml is a hand-made stand-in for English Wiktionary's pages-articles
// dump (MediaWiki XML export, wikitext XML-escaped as in the real file): Japanese entries whose ja-pron templates
// state the accent as acc=, and pages the extractor must leave alone. Written for the tests (CC BY-SA 4.0, qinqin
// contributors), not copied from Wiktionary; the accents of the well-formed words are those of common dictionaries,
// facts.
import assert from 'node:assert/strict';
import { execFileSync, spawnSync } from 'node:child_process';
import { createHash } from 'node:crypto';
import { existsSync, mkdirSync, mkdtempSync, readFileSync, readdirSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';
import { gunzipSync } from 'node:zlib';
import { noticeProblems } from './check-sources.mjs';
import { accents, args, decodeEntities, japaneseSection, readPages, rows, splitParams, templates, tsv } from './prepare-wiktionary-pitch.mjs';

const script = fileURLToPath(new URL('./prepare-wiktionary-pitch.mjs', import.meta.url));
const fixture = fileURLToPath(new URL('./testdata/enwiktionary-ja-pron-sample.xml', import.meta.url));
const fixtureText = readFileSync(fixture, 'utf8');

const EXPECTED_ROWS = [
	['雨', 'あめ', '1'],
	['川', 'かわ', '2'],
	['木', 'き', '1'],
	['今日', 'きょう', '1'],
	['さくら', 'さくら', '0'],
	['桜', 'さくら', '0'],
	['精神分裂病', 'せいしんぶんれつびょう', '0'],
	['月読', 'つきよみ', '0,1'],
	['月読', 'つくよみ', '2'],
	['猫', 'ねこ', '1'],
	['橋', 'はし', '2'],
	['箸', 'はし', '1'],
	['羽根突き', 'はねつき', '4,2'],
	['カリフラワー', 'カリフラワー', '4'],
	['Ｑ&Ａ', 'キューアンドエー', '5'],
	['スペイン', 'スペイン', '2']
];
const EXPECTED_STATS = {
	pages: 23,
	japanese: 20,
	templates: 23,
	values: 28,
	taken: 21,
	dropped: { 'not-tokyo': 1, 'not-kana': 2, complex: 1, 'bad-value': 1, 'past-end': 1, term: 1, unclosed: 0 },
	rows: 16
};
const EXPECTED_SUMMARY =
	'wiktionary-pitch: 16 rows from 21 accents (28 accent values in 23 ja-pron templates of 20 Japanese pages, 23 pages read; dropped: not-tokyo 1, not-kana 2, complex 1, bad-value 1, past-end 1, term 1, unclosed 0)';

test('decodeEntities decodes the XML entities and numeric references', () => {
	assert.equal(decodeEntities('&lt;ref&gt;a &amp;amp; &quot;b&quot; &#39;c&#39; &apos;d&apos;&lt;/ref&gt;'), '<ref>a &amp; "b" \'c\' \'d\'</ref>');
	assert.equal(decodeEntities('&#x306D;&#12371; &#128049;'), 'ねこ 🐱');
	assert.equal(decodeEntities('a & b &unknown;'), 'a & b &unknown;');
});

test('japaneseSection takes the level-2 Japanese section, sub-headings included', () => {
	const text = '==English==\nx\n==Japanese==\n===Pronunciation===\nA\n====Noun====\nB\n==Korean==\nC\n';
	assert.equal(japaneseSection(text), '===Pronunciation===\nA\n====Noun====\nB\n');
	assert.equal(japaneseSection('== Japanese ==\nA'), 'A');
	assert.equal(japaneseSection('==English==\n===Japanese===\nA\n'), null, 'a level-3 heading is no language section');
	assert.equal(japaneseSection('==Old Japanese==\nA\n'), null);
});

test('templates finds every ja-pron with balanced braces, and no other template', () => {
	const text = 'a {{ja-pron|ねこ|acc_ref={{R:x|{{y}}}}}} b {{ja-pronunciation|x}} {{ja-pron}} {{ ja-pron\n|はし}} {{ja-pron|broken';
	assert.deepEqual(templates(text, 'ja-pron'), ['ja-pron|ねこ|acc_ref={{R:x|{{y}}}}', 'ja-pron', ' ja-pron\n|はし', null], 'null: an unclosed one');
});

test('templates matches the name as MediaWiki does: first letter in either case, spaces around it, _ for a space', () => {
	const text = '{{Ja-pron|a}} {{ ja-pron |b}} {{ja-pron\n}} {{JA-pron|x}} {{jA-pron|y}} {{ja-pronx|z}}';
	assert.deepEqual(templates(text, 'ja-pron'), ['Ja-pron|a', ' ja-pron |b', 'ja-pron\n']);
	assert.deepEqual(templates('{{R:ja NHK|1}} {{R:ja_NHK|2}} {{r:ja  NHK|3}} {{R:jaNHK|4}}', 'R:ja NHK'), ['R:ja NHK|1', 'R:ja_NHK|2', 'r:ja  NHK|3']);
	const { rows: list } = rows([{ title: '猫', ns: 0, redirect: false, text: '==Japanese==\n{{Ja-pron|ねこ|acc=1}}\n' }]);
	assert.deepEqual(list, [['猫', 'ねこ', '1']]);
});

test('templates skips refs, nowiki and comments when it looks for the closing braces', () => {
	const text = '{{ja-pron|つき|acc=2|acc_ref=<ref>x }} y</ref>|acc2=1}} {{ja-pron|a<ref name="n"/>|b=<nowiki>}}</nowiki>}} {{ja-pron|c<!-- }} -->}}';
	assert.deepEqual(templates(text, 'ja-pron'), ['ja-pron|つき|acc=2|acc_ref=<ref>x }} y</ref>|acc2=1', 'ja-pron|a<ref name="n"/>|b=<nowiki>}}</nowiki>', 'ja-pron|c<!-- }} -->']);
	assert.deepEqual(splitParams('ja-pron|a<nowiki>|</nowiki>|b<!--|-->|c'), ['ja-pron', 'a<nowiki>|</nowiki>', 'b<!--|-->', 'c']);
	assert.deepEqual(accents(args(splitParams(templates(text, 'ja-pron')[0])), '月'), [{ reading: 'つき', downstep: 2 }, { reading: 'つき', downstep: 1 }]);
});

test('an unclosed ja-pron is counted, and the templates after it are still read', () => {
	const text = '==Japanese==\n{{ja-pron|あ|acc=1 {{ja-pron|ねこ|acc=1}}\n{{ja-pron|はし|acc=1}}\n';
	const { rows: list, stats } = rows([{ title: '猫', ns: 0, redirect: false, text }]);
	assert.deepEqual(list, [['猫', 'ねこ', '1'], ['猫', 'はし', '1']]);
	assert.equal(stats.templates, 3);
	assert.equal(stats.values, 2);
	assert.equal(stats.dropped.unclosed, 1);
});

test('splitParams splits on top-level | only', () => {
	assert.deepEqual(splitParams('ja-pron|ねこ|acc=1|acc_ref=<ref>{{cite|a=1|b}} p. 1|2</ref>|x=[[w:Q|Q]]|<ref name="n"/>y'), [
		'ja-pron',
		'ねこ',
		'acc=1',
		'acc_ref=<ref>{{cite|a=1|b}} p. 1|2</ref>',
		'x=[[w:Q|Q]]',
		'<ref name="n"/>y'
	]);
	assert.deepEqual(splitParams('ja-pron'), ['ja-pron']);
});

test('args numbers the positional params and trims the named ones', () => {
	assert.deepEqual(args(['ja-pron', ' ねこ ', 'acc = 1 ', 'b{{x|y=1}}', '3=ほ', 'acc_ref={{R|a=b}}']), {
		positional: { 1: 'ねこ', 2: 'b{{x|y=1}}', 3: 'ほ' },
		named: { acc: '1', acc_ref: '{{R|a=b}}' }
	});
});

const acc = (params, title = '猫') => accents(args(['ja-pron', ...params]), title);

test('accents: the value forms h, a, o and numbers', () => {
	assert.deepEqual(acc(['ねこ', 'acc=1']), [{ reading: 'ねこ', downstep: 1 }]);
	assert.deepEqual(acc(['さくら', 'acc=h']), [{ reading: 'さくら', downstep: 0 }]);
	assert.deepEqual(acc(['さくら', 'acc=0']), [{ reading: 'さくら', downstep: 0 }]);
	assert.deepEqual(acc(['ねこ', 'acc=a']), [{ reading: 'ねこ', downstep: 1 }]);
	assert.deepEqual(acc(['きょう', 'acc=o']), [{ reading: 'きょう', downstep: 2 }], 'きょ is one mora');
	assert.deepEqual(acc(['はし', 'accent= 2 ']), [{ reading: 'はし', downstep: 2 }]);
	assert.deepEqual(acc(['ねこ', 'acc=', 'acc2= ']), [], 'an empty value is no accent');
	assert.deepEqual(acc(['ねこ']), []);
});

test('accents: accent N takes reading N, or the last reading', () => {
	assert.deepEqual(acc(['つくよみ', 'つきよみ', 'acc=2', 'acc2=0', 'acc3=1']), [
		{ reading: 'つくよみ', downstep: 2 },
		{ reading: 'つきよみ', downstep: 0 },
		{ reading: 'つきよみ', downstep: 1 }
	]);
	assert.deepEqual(acc(['はねつき', 'acc2=2', 'acc=o']), [
		{ reading: 'はねつき', downstep: 4 },
		{ reading: 'はねつき', downstep: 2 }
	]);
	assert.deepEqual(acc(['', 'かわ', 'acc=2']), [{ reading: 'かわ', downstep: 2 }], 'an empty positional param is skipped');
	assert.deepEqual(acc(['acc=h'], 'さくら'), [{ reading: 'さくら', downstep: 0 }], 'no reading: the title');
});

test('accents: respellings, dots and spaces leave the reading', () => {
	assert.deepEqual(acc(['きょう<resp:きょお>', 'acc=1']), [{ reading: 'きょう', downstep: 1 }]);
	assert.deepEqual(acc(['スペ.イン', 'acc=2']), [{ reading: 'スペイン', downstep: 2 }]);
	assert.deepEqual(acc(['せいしん ぶんれつ びょう', 'acc=0']), [{ reading: 'せいしんぶんれつびょう', downstep: 0 }]);
});

test('accents: only Tokyo accents count', () => {
	assert.deepEqual(acc(['あめ', 'acc=1', 'acc_loc=Tokyo', 'acc2=2', 'acc2_loc=Kyoto']), [{ reading: 'あめ', downstep: 1 }, { drop: 'not-tokyo' }]);
	for (const loc of ['tokyo', 'Tōkyō', '東京', 'TOKYO']) assert.deepEqual(acc(['あめ', 'acc=1', `acc_loc=${loc}`]), [{ reading: 'あめ', downstep: 1 }], loc);
	assert.deepEqual(acc(['あめ', 'accent=1', 'accent_loc=Osaka']), [{ drop: 'not-tokyo' }]);
	assert.deepEqual(acc(['あめ', 'accent2=1', 'accent2_loc=東京']), [{ reading: 'あめ', downstep: 1 }]);
});

test('accents: the place is compared by its display text, exactly', () => {
	for (const loc of ['[[w:Tokyo dialect|Tokyo]]', '[[Tokyo]]', '{{w|Tokyo dialect}}', 'Tokyo dialect', ' Tōkyō dialect ', "'''Tokyo'''"]) {
		assert.deepEqual(acc(['あめ', 'acc=1', `acc_loc=${loc}`]), [{ reading: 'あめ', downstep: 1 }], loc);
	}
	for (const loc of ['{{w|Tokyo-type accent|Tokyo-type}} (Nagoya)', '[[w:Tokyo dialect|Tokyo-type]]', 'Tokyo, Osaka', 'Kyoto', 'non-Tokyo', '[[Kyoto|Tokyo-like]]']) {
		assert.deepEqual(acc(['あめ', 'acc=1', `acc_loc=${loc}`]), [{ drop: 'not-tokyo' }], loc);
	}
});

test('accents: refs and comments in a value are not part of it', () => {
	assert.deepEqual(acc(['ねこ', 'acc=1<ref name="a"/>']), [{ reading: 'ねこ', downstep: 1 }]);
	assert.deepEqual(acc(['はし', 'acc=2<ref>{{R:ja:NHK}} p. 1</ref>']), [{ reading: 'はし', downstep: 2 }]);
	assert.deepEqual(acc(['はし', 'acc= 2 <REF NAME=b /> <!-- NHK --> ']), [{ reading: 'はし', downstep: 2 }]);
	assert.deepEqual(acc(['はし', 'acc=<ref>x</ref>']), [], 'nothing left: no accent');
	assert.deepEqual(acc(['はし', 'accent=2', 'acc=<ref>x</ref>']), [{ reading: 'はし', downstep: 2 }], 'an empty acc leaves accent');
	assert.deepEqual(acc(['はし', 'acc=2', 'acc_loc=Tokyo<ref>x</ref>']), [{ reading: 'はし', downstep: 2 }]);
});

test('accents: drops by reason', () => {
	assert.deepEqual(acc(['ちんし もっこう', 'acc=ちんし+もっこう 1+0']), [{ drop: 'complex' }]);
	for (const v of ['1+0', '1>>0', 'p', '1 0', 'のp']) assert.deepEqual(acc(['あめ', `acc=${v}`]), [{ drop: 'complex' }], v);
	for (const v of ['1?', 'x', '-1', 'H']) assert.deepEqual(acc(['あめ', `acc=${v}`]), [{ drop: 'bad-value' }], v);
	assert.deepEqual(acc(['き', 'acc=2']), [{ drop: 'past-end' }]);
	assert.deepEqual(acc(['acc=2'], '犬'), [{ drop: 'not-kana' }]);
	assert.deepEqual(acc(['neko', 'acc=1']), [{ drop: 'not-kana' }]);
	assert.deepEqual(acc(['ゃや', 'acc=0']), [{ drop: 'not-kana' }], 'a small kana first');
	assert.deepEqual(acc(['ね・こ', 'acc=1']), [{ drop: 'not-kana' }]);
});

test('readPages streams the pages, whatever the chunk size', async () => {
	const whole = await Array.fromAsync(readPages([fixtureText]));
	assert.equal(whole.length, 23);
	assert.deepEqual(
		{ ...whole[0], text: whole[0].text.slice(0, 16) },
		{ title: '猫', ns: 0, redirect: false, text: '==Translingual==' }
	);
	assert.equal(whole[18].title, 'Ｑ&Ａ');
	assert.match(whole[18].text, /acc_ref=\[\[w:Q\|Q\]\] &quot;x&quot;/, 'the text stays escaped until it is needed');
	assert.deepEqual([whole[20].redirect, whole[21].ns], [true, 10]);
	const chunks = [];
	for (let i = 0; i < fixtureText.length; i += 7) chunks.push(fixtureText.slice(i, i + 7));
	assert.deepEqual(await Array.fromAsync(readPages(chunks)), whole);
	await assert.rejects(Array.fromAsync(readPages(['<page><title>a</title>', '</pa'])), /no <\/page>/);
});

test('the fixture gives the expected rows, merged, sorted, with counts', async () => {
	const { rows: list, stats } = rows(await Array.fromAsync(readPages([fixtureText])));
	assert.deepEqual(list, EXPECTED_ROWS);
	assert.deepEqual(stats, EXPECTED_STATS);
});

test('a Japanese heading with a trailing comment or spaces still counts', () => {
	const page = (text) => ({ title: '猫', ns: 0, redirect: false, text });
	for (const head of ['==Japanese== &lt;!-- x --&gt;', '==Japanese==  ', '== Japanese ==&lt;!--a--&gt; &lt;!--b--&gt;']) {
		const { rows: list, stats } = rows([page(`${head}\n{{ja-pron|ねこ|acc=1}}\n==Korean==\n{{ja-pron|ねこ|acc=2}}\n`)]);
		assert.deepEqual(list, [['猫', 'ねこ', '1']], head);
		assert.equal(stats.japanese, 1, head);
	}
	assert.equal(japaneseSection('==Japanese== <!-- x -->\nA'), 'A');
	assert.equal(rows([page('==Japanese language==\n{{ja-pron|ねこ|acc=1}}\n')]).stats.japanese, 0);
});

test('at most 16 accents per reading, in first-seen order', () => {
	const kana = 'あ'.repeat(21);
	const params = Array.from({ length: 20 }, (_, i) => `acc${i + 1}=${i + 1}`).join('|');
	const { rows: list } = rows([{ title: '亜', ns: 0, redirect: false, text: `==Japanese==\n{{ja-pron|${kana}|${params}}}\n` }]);
	assert.deepEqual(list, [['亜', kana, Array.from({ length: 16 }, (_, i) => String(i + 1)).join(',')]]);
});

test('tsv writes the header with the dump date and one row per line', () => {
	const text = tsv([['猫', 'ねこ', '1']], '2026-12-01');
	assert.equal(text, '# term\treading\taccents — Wiktionary contributors, CC BY-SA 4.0; Wikimedia dump of 2026-12-01; see ATTRIBUTION.md\n猫\tねこ\t1\n');
	assert.throws(() => tsv([], '2026-1-1'), /dump date/);
});

test('the command reads a file or stdin, writes the same gzip bytes twice and prints the counts', () => {
	const dir = mkdtempSync(join(tmpdir(), 'wikt-pitch-'));
	try {
		const log = execFileSync(process.execPath, [script, fixture, '2026-12-01', join(dir, 'a.tsv.gz')], { encoding: 'utf8' });
		execFileSync(process.execPath, [script, '-', '2026-12-01', join(dir, 'b.tsv.gz')], { input: readFileSync(fixture), encoding: 'utf8' });
		const a = readFileSync(join(dir, 'a.tsv.gz'));
		assert.deepEqual(a, readFileSync(join(dir, 'b.tsv.gz')));
		const text = gunzipSync(a).toString('utf8');
		assert.equal(text, tsv(EXPECTED_ROWS, '2026-12-01'));
		assert.equal(log.trim(), EXPECTED_SUMMARY);
		const none = spawnSync(process.execPath, [script, '-', '2026-12-01', join(dir, 'c.tsv.gz')], { input: '<mediawiki></mediawiki>', encoding: 'utf8' });
		assert.notEqual(none.status, 0);
		assert.match(none.stderr, /no accents found/);
		assert.equal(existsSync(join(dir, 'c.tsv.gz')), false);
	} finally {
		rmSync(dir, { recursive: true, force: true });
	}
});

// The fetch script, end to end, with no network: the "dump site" is a local directory read through curl's file://.
const fetchScript = fileURLToPath(new URL('./fetch-wiktionary-pitch.sh', import.meta.url));
const repoFile = (p) => readFileSync(new URL('../' + p, import.meta.url));
const shippedPin = JSON.parse(repoFile('scripts/wiktionary-pitch.pin.json').toString('utf8'));
const DUMP = 'enwiktionary-20261201-pages-articles.xml.bz2';
const DUMP_URL = 'https://dumps.wikimedia.org/enwiktionary/20261201/' + DUMP;
const sum = (algo, buf) => createHash(algo).update(buf).digest('hex');

/** pinTemplate is an unpinned pin as the tests start from, whatever the shipped pin holds; statement replaces the placeholder. */
const pinTemplate = (statement = 'To fill at pin time: the licence pages (a placeholder for the tests).') => ({
	source: 'https://dumps.wikimedia.org/enwiktionary/',
	licence: { checked: '', statement },
	dump: { date: '', url: '', sha1: '', sha256: '' },
	packs: ['wiktionary-pitch']
});

/** site makes a temporary dump site (dumps/20261201/: the bzip2'd fixture and its sha1sums) and a pin to fill. */
function site({ sha1 } = {}) {
	const dir = mkdtempSync(join(tmpdir(), 'wikt-pitch-'));
	const day = join(dir, 'dumps', '20261201');
	mkdirSync(day, { recursive: true });
	const bz2 = execFileSync('bzip2', ['-c', '-9', fixture]);
	writeFileSync(join(day, DUMP), bz2);
	writeFileSync(
		join(day, 'enwiktionary-20261201-sha1sums.txt'),
		`${'1'.repeat(40)}  enwiktionary-20261201-pages-articles-multistream.xml.bz2\n${sha1 ?? sum('sha1', bz2)}  ${DUMP}\n${'2'.repeat(40)}  enwiktionary-20261201-pages-meta-current.xml.bz2\n`
	);
	const pin = join(dir, 'pin.json');
	writeFileSync(pin, JSON.stringify(pinTemplate('Test statement: CC BY-SA 4.0 and GFDL, as Wiktionary states.'), null, 2) + '\n');
	const env = { ...process.env, WIKTIONARY_PIN: pin, WIKTIONARY_UPSTREAM: join(dir, 'upstream'), WIKTIONARY_DUMPS: 'file://' + join(dir, 'dumps') };
	const run = (...a) => spawnSync('bash', [fetchScript, ...a], { encoding: 'utf8', env });
	return { dir, pin, bz2, env, run };
}

const DATE = /^\d{4}-\d{2}-\d{2}$/;

/**
 * pinProblems is the rule the shipped pin and the committed pack follow (as in the Go tests): a pinned dump (SHA-256
 * and date set) has a recorded licence check, a dumps.wikimedia.org URL of that date, SHA-1 and SHA-256, and the pack
 * at version = the dump date; an unpinned one has the placeholder statement, empty fields and no pack. packVersion
 * is the committed manifest's version, or null when there is no pack.
 */
function pinProblems(pin, packVersion) {
	const out = [];
	const d = pin.dump ?? {};
	const placeholder = /^to fill/i.test(String(pin.licence?.statement ?? '').trim()) || String(pin.licence?.statement ?? '').trim() === '';
	if (pin.source !== 'https://dumps.wikimedia.org/enwiktionary/') out.push('source');
	if (JSON.stringify(pin.packs) !== '["wiktionary-pitch"]') out.push('packs');
	if (/^[0-9a-f]{64}$/.test(d.sha256 ?? '') && d.date) {
		if (placeholder) out.push('statement is the placeholder');
		if (!DATE.test(pin.licence?.checked ?? '')) out.push('licence.checked');
		if (!DATE.test(d.date)) out.push('date');
		const day = String(d.date).replaceAll('-', '');
		if (d.url !== `https://dumps.wikimedia.org/enwiktionary/${day}/enwiktionary-${day}-pages-articles.xml.bz2`) out.push('url does not match the date');
		if (!/^[0-9a-f]{40}$/.test(d.sha1 ?? '')) out.push('sha1');
		if (packVersion !== d.date) out.push(`pack version ${packVersion}, dump date ${d.date}`);
	} else {
		if (!placeholder) out.push('unpinned but the statement is filled');
		if (pin.licence?.checked || d.date || d.url || d.sha1 || d.sha256) out.push('unpinned but fields are set');
		if (packVersion !== null) out.push('unpinned but the pack exists');
	}
	return out;
}

test('pinProblems: the rule for the shipped pin and the pack', () => {
	const day = '2026-12-01';
	const pinned = {
		...pinTemplate('Read: CC BY-SA 4.0 and GFDL.'),
		licence: { checked: '2026-12-13', statement: 'Read: CC BY-SA 4.0 and GFDL.' },
		dump: { date: day, url: DUMP_URL, sha1: 'a'.repeat(40), sha256: 'b'.repeat(64) }
	};
	assert.deepEqual(pinProblems(pinTemplate(), null), []);
	assert.deepEqual(pinProblems(pinned, day), []);
	assert.deepEqual(pinProblems(pinTemplate(), day), ['unpinned but the pack exists']);
	assert.deepEqual(pinProblems(pinTemplate('Read: x'), null), ['unpinned but the statement is filled']);
	assert.deepEqual(pinProblems(pinned, null), ['pack version null, dump date 2026-12-01']);
	assert.deepEqual(pinProblems(pinned, '2026-11-01'), ['pack version 2026-11-01, dump date 2026-12-01']);
	assert.deepEqual(pinProblems({ ...pinned, licence: pinTemplate().licence }, day), ['statement is the placeholder', 'licence.checked']);
	assert.deepEqual(pinProblems({ ...pinned, dump: { ...pinned.dump, url: DUMP_URL.replaceAll('20261201', '20261101') } }, day), ['url does not match the date']);
	assert.deepEqual(pinProblems({ ...pinned, dump: { ...pinned.dump, sha1: '' } }, day), ['sha1']);
});

test('the shipped pin and plugins/data/wiktionary-pitch agree', () => {
	const manifest = new URL('../plugins/data/wiktionary-pitch/manifest.json', import.meta.url);
	const version = existsSync(manifest) ? JSON.parse(readFileSync(manifest, 'utf8')).version : null;
	assert.deepEqual(pinProblems(shippedPin, version), []);
	if (version !== null) {
		const attr = repoFile('plugins/data/wiktionary-pitch/ATTRIBUTION.md').toString('utf8');
		for (const want of [shippedPin.dump.url, shippedPin.dump.sha1, shippedPin.dump.sha256]) assert.ok(attr.includes(want), want);
	}
});

test('fetch-wiktionary-pitch.sh refuses a placeholder statement, to build and to pin', () => {
	const dir = mkdtempSync(join(tmpdir(), 'wikt-pitch-'));
	try {
		const pin = join(dir, 'pin.json');
		// Unpinned, and pinned but with the placeholder: the statement is checked first.
		for (const p of [pinTemplate(), { ...pinTemplate(), dump: { date: '2026-12-01', url: DUMP_URL, sha1: 'a'.repeat(40), sha256: 'b'.repeat(64) } }]) {
			const text = JSON.stringify(p, null, 2) + '\n';
			writeFileSync(pin, text);
			for (const a of [[join(dir, 'data')], ['--pin', '20261201', '--licence-checked', '2026-12-13', '--repin']]) {
				const r = spawnSync('bash', [fetchScript, ...a], { encoding: 'utf8', env: { ...process.env, WIKTIONARY_PIN: pin, WIKTIONARY_UPSTREAM: join(dir, 'upstream'), WIKTIONARY_DUMPS: 'file:///nonexistent' } });
				assert.notEqual(r.status, 0, a.join(' '));
				assert.match(r.stderr, /placeholder/);
			}
			assert.equal(readFileSync(pin, 'utf8'), text);
		}
		assert.deepEqual(readdirSync(dir), ['pin.json']);
	} finally {
		rmSync(dir, { recursive: true, force: true });
	}
});

test('fetch-wiktionary-pitch.sh --pin checks the SHA-1 Wikimedia publishes and records the dump', () => {
	const s = site();
	try {
		for (const a of [['--pin', '2026-12-01', '--licence-checked', '2026-12-13'], ['--pin', '20261201'], ['--pin', '20261201', '--licence-checked', '13.12.2026']]) {
			const r = s.run(...a);
			assert.notEqual(r.status, 0, a.join(' '));
			assert.match(r.stderr, /usage/);
		}
		const before = s.run(s.dir);
		assert.notEqual(before.status, 0);
		assert.match(before.stderr, /not pinned/);

		const r = s.run('--pin', '20261201', '--licence-checked', '2026-12-13');
		assert.equal(r.status, 0, r.stderr);
		const text = readFileSync(s.pin, 'utf8');
		const pin = JSON.parse(text);
		assert.deepEqual(pin.dump, { date: '2026-12-01', url: DUMP_URL, sha1: sum('sha1', s.bz2), sha256: sum('sha256', s.bz2) });
		assert.equal(pin.licence.checked, '2026-12-13');
		assert.equal(pin.licence.statement, 'Test statement: CC BY-SA 4.0 and GFDL, as Wiktionary states.');
		assert.ok(text.endsWith('  },\n  "packs": ["wiktionary-pitch"]\n}\n'), 'two-space indent, a short array inline');
		assert.deepEqual(readFileSync(join(s.dir, 'upstream', DUMP)), s.bz2);

		const again = s.run('--pin', '20261201', '--licence-checked', '2026-12-14');
		assert.notEqual(again.status, 0);
		assert.match(again.stderr, /already pinned.*--repin/);
		assert.equal(readFileSync(s.pin, 'utf8'), text);
		const repin = s.run('--pin', '20261201', '--licence-checked', '2026-12-14', '--repin');
		assert.equal(repin.status, 0, repin.stderr);
		assert.equal(JSON.parse(readFileSync(s.pin, 'utf8')).licence.checked, '2026-12-14');
	} finally {
		rmSync(s.dir, { recursive: true, force: true });
	}
});

test('fetch-wiktionary-pitch.sh --pin refuses a dump whose SHA-1 is not the published one', () => {
	const s = site({ sha1: 'f'.repeat(40) });
	try {
		const before = readFileSync(s.pin, 'utf8');
		const r = s.run('--pin', '20261201', '--licence-checked', '2026-12-13');
		assert.notEqual(r.status, 0);
		assert.match(r.stderr, new RegExp(`SHA-1 ${sum('sha1', s.bz2)}.*publishes f{40}; refusing`));
		assert.equal(readFileSync(s.pin, 'utf8'), before);
	} finally {
		rmSync(s.dir, { recursive: true, force: true });
	}
});

test('fetch-wiktionary-pitch.sh builds the pack from the pinned dump, the same bytes twice, and refuses a changed dump', () => {
	const s = site();
	try {
		const pinned = s.run('--pin', '20261201', '--licence-checked', '2026-12-13');
		assert.equal(pinned.status, 0, pinned.stderr);
		const ok = s.run(join(s.dir, 'data'));
		assert.equal(ok.status, 0, ok.stderr);
		assert.ok(ok.stdout.includes(EXPECTED_SUMMARY), ok.stdout);
		const pack = join(s.dir, 'data', 'wiktionary-pitch');
		assert.deepEqual(readdirSync(pack).sort(), ['ATTRIBUTION.md', 'LICENSE', 'manifest.json', 'pitch.tsv.gz']);
		assert.deepEqual(readdirSync(join(s.dir, 'data')), ['wiktionary-pitch'], 'no staging directory left');
		const m = JSON.parse(readFileSync(join(pack, 'manifest.json'), 'utf8'));
		assert.deepEqual(
			{ id: m.id, name: m.name, version: m.version, type: m.type, language: m.language, format: m.format, license: m.license },
			{ id: 'wiktionary-pitch', name: 'Wiktionary pitch accents', version: '2026-12-01', type: 'pitch', language: 'ja', format: 'pitch-tsv', license: 'CC BY-SA 4.0' }
		);
		assert.equal(m.attribution, 'Wiktionary contributors (https://en.wiktionary.org), Japanese entries; from the Wikimedia dump of 2026-12-01 (https://dumps.wikimedia.org/enwiktionary/)');
		assert.deepEqual(noticeProblems(m.notice), []);
		for (const want of ['[Wiktionary](https://en.wiktionary.org)', 'Wiktionary contributors', '[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/)', '(https://dumps.wikimedia.org/enwiktionary/)', '2026-12-01', 'page history', 'same licence (ShareAlike)', 'Tokyo accent', 'UniDic', 'may contain errors']) {
			assert.ok(m.notice.includes(want), want);
		}
		assert.deepEqual(readFileSync(join(pack, 'LICENSE')), repoFile('server/tools/wiktionary/templates/CC-BY-SA-4.0.txt'));
		const attr = readFileSync(join(pack, 'ATTRIBUTION.md'), 'utf8');
		for (const want of [DUMP_URL, sum('sha1', s.bz2), sum('sha256', s.bz2), '2026-12-01', 'read on 2026-12-13: Test statement', 'ShareAlike', EXPECTED_SUMMARY]) assert.ok(attr.includes(want), want);
		for (const text of [m.notice, m.attribution, attr]) assert.doesNotMatch(text, /kaikki|wiktextract/);
		const tsvText = gunzipSync(readFileSync(join(pack, 'pitch.tsv.gz'))).toString('utf8');
		assert.equal(tsvText, tsv(EXPECTED_ROWS, '2026-12-01'));

		// A rebuild gives the same files.
		const again = s.run(join(s.dir, 'again'));
		assert.equal(again.status, 0, again.stderr);
		for (const f of ['ATTRIBUTION.md', 'LICENSE', 'manifest.json', 'pitch.tsv.gz']) {
			assert.deepEqual(readFileSync(join(s.dir, 'again', 'wiktionary-pitch', f)), readFileSync(join(pack, f)), f);
		}

		// A dump that is not the pinned one is refused, and the built pack stays.
		const p = JSON.parse(readFileSync(s.pin, 'utf8'));
		writeFileSync(s.pin, JSON.stringify({ ...p, dump: { ...p.dump, sha256: '0'.repeat(64) } }));
		const bad = s.run(join(s.dir, 'data'));
		assert.notEqual(bad.status, 0);
		assert.match(bad.stderr, /pinned 0{64}; refusing/);
		assert.deepEqual(readFileSync(join(pack, 'pitch.tsv.gz')), readFileSync(join(s.dir, 'again', 'wiktionary-pitch', 'pitch.tsv.gz')));
	} finally {
		rmSync(s.dir, { recursive: true, force: true });
	}
});

test('fetch-wiktionary-pitch.sh downloads a pinned dump that is not there yet', () => {
	const s = site();
	try {
		assert.equal(s.run('--pin', '20261201', '--licence-checked', '2026-12-13').status, 0);
		rmSync(join(s.dir, 'upstream'), { recursive: true });
		const ok = s.run(join(s.dir, 'data'));
		assert.equal(ok.status, 0, ok.stderr);
		assert.deepEqual(readFileSync(join(s.dir, 'upstream', DUMP)), s.bz2);
		assert.ok(existsSync(join(s.dir, 'data', 'wiktionary-pitch', 'pitch.tsv.gz')));
	} finally {
		rmSync(s.dir, { recursive: true, force: true });
	}
});
