import { test } from 'node:test';
import assert from 'node:assert/strict';
import { createHash } from 'node:crypto';
import { mkdtemp, mkdir, readFile, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';

import { MAX_SHORT, buildPacks, fileUnder, glossLine, parseGlossFixes, parseSkip, sentenceGroup, shortMeanings, tidyGloss } from './build-openjlpt-words.mjs';
import { jmdictIndex, parseJMdict } from './prepare-jlpt-words.mjs';

const sha = (s) => createHash('sha256').update(s).digest('hex');

const word = (over = {}) => ({
	id: 'ada066edfd',
	word: '会う',
	reading: 'あう',
	romaji: 'au',
	meanings: ['to meet'],
	level: 'N5',
	pos: ['v5u'],
	jmdict_id: 1198180,
	examples: [
		{ ja: 'もうスミスさんに会われましたね。', furigana: 'もうスミスさんに{会|あ}われましたね。', en: "You've met Mr. Smith already, haven't you?", tatoeba_id: 194412 },
		{ ja: '夏の通学服は白と青のチェックです。', en: 'My summer school dress is blue and white checkered.', tatoeba_id: 187219 }
	],
	...over
});

test('sentenceGroup files the sentences under word and reading with their Tatoeba id', () => {
	const g = sentenceGroup(word(), 'n5.json');
	assert.deepEqual(g, {
		word: '会う',
		reading: 'あう',
		sentences: [
			{ id: 194412, hanzi: 'もうスミスさんに会われましたね。', pinyin: 'もうスミスさんにあわれましたね。', translation: "You've met Mr. Smith already, haven't you?" },
			// No furigana: no reading (qinqin's own furigana applies), never a guess.
			{ id: 187219, hanzi: '夏の通学服は白と青のチェックです。', translation: 'My summer school dress is blue and white checkered.' }
		]
	});
	// Romaji is never read: nothing of it reaches the pack.
	assert.doesNotMatch(JSON.stringify(g), /\bau\b/);
});

test('sentenceGroup refuses a furigana whose base text is not the sentence, and drops a word without examples', () => {
	const g = sentenceGroup(word({ examples: [{ ja: '本です。', furigana: '{本|ほん}だ。', en: 'A book.', tatoeba_id: 5 }] }), 'n5.json');
	assert.equal(g.sentences[0].pinyin, undefined);
	assert.equal(sentenceGroup(word({ examples: [] }), 'n5.json'), null);
	assert.equal(sentenceGroup(word({ examples: undefined }), 'n5.json'), null);
	assert.throws(() => sentenceGroup(word({ examples: [{ ja: '本', en: 'book' }] }), 'n5.json'), /tatoeba_id/);
	assert.throws(() => sentenceGroup(word({ examples: [{ ja: '', en: 'book', tatoeba_id: 1 }] }), 'n5.json'), /ja/);
});

test('glossLine keeps Waller\'s meanings in order and checks them', () => {
	assert.deepEqual(glossLine(word({ meanings: ['plate', 'dish'] }), 'n5.json'), { word: '会う', reading: 'あう', glosses: ['plate', 'dish'] });
	assert.throws(() => glossLine(word({ meanings: [] }), 'n5.json'), /meanings/);
	assert.throws(() => glossLine(word({ meanings: ['a\u0007'] }), 'n5.json'), /control/);
});

async function fixture(levels = {}) {
	const oj = await mkdtemp(join(tmpdir(), 'oj-words-'));
	await mkdir(join(oj, 'data', 'json', 'vocab'), { recursive: true });
	const pins = {};
	for (const n of ['n5', 'n4', 'n3', 'n2', 'n1']) {
		const text = `${JSON.stringify(levels[n] ?? [], null, 2)}\n`;
		await writeFile(join(oj, 'data', 'json', 'vocab', `${n}.json`), text);
		pins[`data/json/vocab/${n}.json`] = sha(text);
	}
	await writeFile(join(oj, 'LICENSE'), 'Attribution-ShareAlike 4.0 International\n');
	pins.LICENSE = sha('Attribution-ShareAlike 4.0 International\n');
	const out = await mkdtemp(join(tmpdir(), 'oj-out-'));
	return { oj, out, pins };
}

test('buildPacks writes both packs reproducibly, counts per level, and --check finds them current, then stale', async () => {
	const f = await fixture({
		n5: [word(), word({ id: 'b', word: '青', reading: 'あお', meanings: ['blue'], examples: [] })],
		n4: [word({ id: 'c', level: 'N4' })]
	});
	const opts = { openjlptDir: f.oj, outDir: f.out, pins: f.pins, commit: '0d1d3410bec90bd4098a7c72de820543cb4f707c', release: '0.3.0' };
	const r = await buildPacks(opts);
	assert.deepEqual(r.perLevel, { N5: 2, N4: 1, N3: 0, N2: 0, N1: 0 });
	assert.equal(r.words, 3);
	assert.equal(r.withExamples, 2);
	// 会う at N4 repeats N5's word: its sentences and its gloss are kept once.
	assert.equal(r.groups, 1);
	assert.equal(r.sentences, 2);
	assert.equal(r.withReading, 1);
	assert.equal(r.glosses, 2);
	assert.equal(r.repeats, 1);

	const sentences = await readFile(join(f.out, 'ja-sentences-openjlpt', 'sentences.json'), 'utf8');
	assert.match(sentences, /^\{"entries":\[\n\{"word":"会う","reading":"あう","sentences":\[/);
	const glosses = JSON.parse(await readFile(join(f.out, 'ja-glosses-openjlpt', 'glosses.json'), 'utf8'));
	assert.deepEqual(glosses.entries, [
		{ word: '会う', reading: 'あう', glosses: ['to meet'] },
		{ word: '青', reading: 'あお', glosses: ['blue'] }
	]);
	const sm = JSON.parse(await readFile(join(f.out, 'ja-sentences-openjlpt', 'manifest.json'), 'utf8'));
	assert.equal(sm.type, 'sentences');
	assert.equal(sm.version, 'openjlpt@0d1d341');
	assert.match(sm.license, /CC BY-SA 4\.0/);
	assert.match(sm.license, /CC BY 2\.0 FR/);
	const gm = JSON.parse(await readFile(join(f.out, 'ja-glosses-openjlpt', 'manifest.json'), 'utf8'));
	assert.equal(gm.type, 'dictionary');
	assert.equal(gm.format, 'glosses-json');
	assert.match(gm.attribution, /tanos\.co\.uk/);
	for (const pack of ['ja-sentences-openjlpt', 'ja-glosses-openjlpt']) {
		assert.equal(await readFile(join(f.out, pack, 'LICENSE'), 'utf8'), 'Attribution-ShareAlike 4.0 International\n');
		assert.match(await readFile(join(f.out, pack, 'ATTRIBUTION.md'), 'utf8'), new RegExp(f.pins['data/json/vocab/n5.json']));
	}

	// The same input gives the same bytes.
	const first = sentences;
	await buildPacks(opts);
	assert.equal(await readFile(join(f.out, 'ja-sentences-openjlpt', 'sentences.json'), 'utf8'), first);
	await buildPacks({ ...opts, check: true });
	await writeFile(join(f.out, 'ja-glosses-openjlpt', 'glosses.json'), '{}\n');
	await assert.rejects(buildPacks({ ...opts, check: true }), /glosses\.json is stale/);
});

test('buildPacks refuses an input that is not the pinned one and a word filed under another level', async () => {
	const f = await fixture({ n5: [word()] });
	await assert.rejects(
		buildPacks({ openjlptDir: f.oj, outDir: f.out, pins: { ...f.pins, 'data/json/vocab/n5.json': '0'.repeat(64) }, commit: 'c'.repeat(40), release: '0' }),
		/n5\.json.*pin/
	);
	const g = await fixture({ n5: [word({ level: 'N4' })] });
	await assert.rejects(buildPacks({ openjlptDir: g.oj, outDir: g.out, pins: g.pins, commit: 'c'.repeat(40), release: '0' }), /n5\.json.*N4/);
});

test('parseSkip reads the reviewed list of sentences left out and refuses mistakes', () => {
	assert.deepEqual(parseSkip('# id\tword\twhy\n172502\tしょうがない\twrong translation\n'), new Map([[172502, { word: 'しょうがない', why: 'wrong translation' }]]));
	assert.throws(() => parseSkip('x\tw\twhy\n'), /line 1/);
	assert.throws(() => parseSkip('1\tw\n'), /line 1/);
	assert.throws(() => parseSkip('1\tw\twhy\n1\tw\twhy\n'), /twice/);
});

test('buildPacks leaves out a reviewed sentence and refuses a stale skip line', async () => {
	const f = await fixture({ n5: [word()] });
	const opts = { openjlptDir: f.oj, outDir: f.out, pins: f.pins, commit: 'c'.repeat(40), release: '0' };
	const r = await buildPacks({ ...opts, skip: new Map([[187219, { word: '会う', why: 'unsuitable' }]]) });
	assert.equal(r.sentences, 1);
	assert.equal(r.skipped, 1);
	assert.doesNotMatch(await readFile(join(f.out, 'ja-sentences-openjlpt', 'sentences.json'), 'utf8'), /187219/);
	await assert.rejects(buildPacks({ ...opts, skip: new Map([[999, { word: '会う', why: 'x' }]]) }), /999.*not a sentence of 会う/);
});

const JMDICT = `<JMdict>
<entry><ent_seq>1198180</ent_seq><k_ele><keb>会う</keb><ke_pri>ichi1</ke_pri></k_ele><k_ele><keb>逢う</keb></k_ele><r_ele><reb>あう</reb></r_ele><sense><pos>&v5u;</pos><gloss>to meet</gloss></sense></entry>
<entry><ent_seq>1250450</ent_seq><k_ele><keb>浴びる</keb><ke_pri>ichi1</ke_pri></k_ele><r_ele><reb>あびる</reb></r_ele><sense><pos>&v1;</pos><gloss>to bathe</gloss></sense></entry>
<entry><ent_seq>1157170</ent_seq><k_ele><keb>為る</keb><ke_inf>&rK;</ke_inf></k_ele><r_ele><reb>する</reb></r_ele><sense><misc>&uk;</misc><gloss>to do</gloss></sense></entry>
<entry><ent_seq>1288810</ent_seq><r_ele><reb>これ</reb></r_ele><sense><gloss>this</gloss></sense></entry>
</JMdict>`;

test('fileUnder names the JMdict word by the form and reading the import resolves to it', () => {
	const index = jmdictIndex(parseJMdict(JMDICT));
	// By jmdict_id: OpenJLPT writes あびる in kana, JMdict's word is 浴びる (not usually kana).
	assert.deepEqual(fileUnder(word({ word: 'あびる', reading: 'あびる', jmdict_id: 1250450 }), index), { word: '浴びる', reading: 'あびる', by: 'id' });
	assert.deepEqual(fileUnder(word({ word: 'する', reading: 'する', jmdict_id: 1157170 }), index), { word: '為る', reading: 'する', by: 'id' });
	// A kana-only word stays kana; an id whose entry lacks the reading falls back to form and reading.
	assert.deepEqual(fileUnder(word({ word: 'これ', reading: 'これ', jmdict_id: 1198180 }), index), { word: 'これ', reading: 'これ', by: 'form' });
	assert.deepEqual(fileUnder(word({ word: '会う', reading: 'あう', jmdict_id: undefined }), index), { word: '会う', reading: 'あう', by: 'form' });
	// No match: OpenJLPT's own form and reading.
	assert.deepEqual(fileUnder(word({ word: '無い語', reading: 'ないご', jmdict_id: 1 }), index), { word: '無い語', reading: 'ないご', by: 'none' });
	// No index (tests, a missing JMdict): OpenJLPT's own.
	assert.deepEqual(fileUnder(word(), null), { word: '会う', reading: 'あう', by: 'none' });
});

test('buildPacks files the sentences and meanings under the JMdict word', async () => {
	const f = await fixture({ n5: [word({ id: 'x', word: 'あびる', reading: 'あびる', jmdict_id: 1250450, meanings: ['to bathe'] })] });
	const r = await buildPacks({ openjlptDir: f.oj, outDir: f.out, pins: f.pins, commit: 'c'.repeat(40), release: '0', jmdict: jmdictIndex(parseJMdict(JMDICT)) });
	assert.deepEqual(r.filed, { id: 1, form: 0, none: 0 });
	const g = JSON.parse(await readFile(join(f.out, 'ja-glosses-openjlpt', 'glosses.json'), 'utf8'));
	assert.deepEqual(g.entries, [{ word: '浴びる', reading: 'あびる', glosses: ['to bathe'] }]);
	assert.match(await readFile(join(f.out, 'ja-sentences-openjlpt', 'sentences.json'), 'utf8'), /\{"word":"浴びる","reading":"あびる"/);
});

test('tidyGloss rewrites Waller\'s notation for a learner (#383)', () => {
	assert.equal(tidyGloss('(abbreviation) Friday'), 'Friday');
	assert.equal(tidyGloss('Sunday (abbreviation)'), 'Sunday');
	assert.equal(tidyGloss('good day (daytime greeting, id)'), 'good day (daytime greeting)');
	assert.equal(tidyGloss('as yet (id)'), 'as yet');
	assert.equal(tidyGloss('neither (neg)'), 'neither (with a negative)');
	// Anything else is Waller's text as it stands.
	assert.equal(tidyGloss('I (fem)'), 'I (fem)');
	assert.equal(tidyGloss('(male) (vulgar) to eat'), '(male) (vulgar) to eat');
});

test('shortMeanings keeps each meaning once, in order, at most MAX_SHORT', () => {
	assert.deepEqual(shortMeanings(['to open', 'To open', '(abbreviation) to open', 'to become open']), ['to open', 'to become open']);
	const many = ['a', 'b', 'c', 'd', 'e', 'f', 'g'];
	assert.deepEqual(shortMeanings(many), many.slice(0, MAX_SHORT));
	assert.deepEqual(glossLine(word({ meanings: ['(abbreviation) Friday', 'Friday'] }), 'n5.json').glosses, ['Friday']);
	assert.throws(() => glossLine(word({ meanings: ['(abbreviation)'] }), 'n5.json'), /nothing left/);
});

test('parseGlossFixes reads the reviewed corrections and refuses mistakes', () => {
	const fixes = parseGlossFixes('# a comment\n掛ける\tかける\tto hang | to put on\tone use of many\n佚\tいつ\t-\tnot a word\n');
	assert.deepEqual(fixes.get('掛ける\u0000かける'), { word: '掛ける', reading: 'かける', glosses: ['to hang', 'to put on'], why: 'one use of many' });
	assert.equal(fixes.get('佚\u0000いつ').glosses, null);
	assert.throws(() => parseGlossFixes('掛ける\tかける\tto hang\n'), /line 1: want/);
	assert.throws(() => parseGlossFixes('掛ける\tかける\tto hang\tx\n掛ける\tかける\tto put\ty\n'), /listed twice/);
	assert.throws(() => parseGlossFixes('掛ける\tかける\ta | b | c | d | e | f\tx\n'), /at most 5/);
	assert.throws(() => parseGlossFixes('掛ける\tかける\ta |  | c\tx\n'), /meaning 2: is required/);
});

test('buildPacks keeps one short meaning per word and reading as filed, and applies the reviewed fixes', async () => {
	const f = await fixture({
		n5: [word({ id: 'a', meanings: ['to meet'] }), word({ id: 'b', word: '青', reading: 'あお', meanings: ['dumb'], examples: [] })],
		// Another OpenJLPT word, filed under the same JMdict word and reading as N5's 会う: N5's line stays.
		n1: [word({ id: 'c', word: '逢う', reading: 'あう', level: 'N1', meanings: ['to encounter'], examples: [] })]
	});
	const opts = { openjlptDir: f.oj, outDir: f.out, pins: f.pins, commit: 'c'.repeat(40), release: '0', jmdict: jmdictIndex(parseJMdict(JMDICT)) };
	const fixes = parseGlossFixes('青\tあお\tblue\tdumb is another word\n');
	const r = await buildPacks({ ...opts, fixes });
	assert.equal(r.repeats, 1);
	assert.equal(r.fixed, 1);
	const g = JSON.parse(await readFile(join(f.out, 'ja-glosses-openjlpt', 'glosses.json'), 'utf8'));
	assert.deepEqual(g.entries, [
		{ word: '会う', reading: 'あう', glosses: ['to meet'] },
		{ word: '青', reading: 'あお', glosses: ['blue'] }
	]);
	assert.match(await readFile(join(f.out, 'ja-glosses-openjlpt', 'ATTRIBUTION.md'), 'utf8'), /1 lines a review found wrong/);

	const drop = await buildPacks({ ...opts, fixes: parseGlossFixes('青\tあお\t-\tx\n') });
	assert.equal(drop.dropped, 1);
	assert.equal(drop.glosses, 1);
	await assert.rejects(buildPacks({ ...opts, fixes: parseGlossFixes('赤\tあか\tred\tx\n') }), /赤 あか has no short meaning/);
});
