import { test } from 'node:test';
import assert from 'node:assert/strict';
import { createHash } from 'node:crypto';
import { mkdtemp, mkdir, readFile, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';

import {
	OpenJlptError,
	buildPack,
	deriveFocus,
	parseCorrections,
	parseOverlaps,
	patternLines,
	readingFromFurigana,
	toLesson
} from './build-openjlpt-grammar.mjs';

const point = (over = {}) => ({
	id: 'te-mo-ii',
	pattern: '〜てもいい',
	romaji: 'te mo ii',
	level: 'N5',
	meaning: 'may; it is okay to',
	formation: 'Verb-te + もいい / Verb-te + も構わない',
	examples: [
		{ ja: '写真を撮ってもいいですか。', furigana: '{写真|しゃしん}を{撮|と}ってもいいですか。', en: 'May I take a photo?' },
		{ ja: 'ここに座ってもいいよ。', en: 'You can sit here.' }
	],
	tags: ['permission'],
	notes: 'Add ですか to ask for permission politely.',
	...over
});

test('readingFromFurigana turns ruby into kana and checks the base text', () => {
	assert.equal(readingFromFurigana('{写真|しゃしん}を{撮|と}って', '写真を撮って'), 'しゃしんをとって');
	// The base text must be the sentence; else no reading.
	assert.equal(readingFromFurigana('{写真|しゃしん}を', '写真が'), '');
	// Kanji left outside the ruby: no reading rather than a mixed one.
	assert.equal(readingFromFurigana('写真を', '写真を'), '');
	// A kana-only sentence needs no reading line.
	assert.equal(readingFromFurigana('', 'これはペンです。'), '');
	assert.equal(readingFromFurigana(undefined, 'これはペンです。'), '');
	// No furigana on a sentence with kanji: none.
	assert.equal(readingFromFurigana(undefined, '本です。'), '');
	// Malformed ruby.
	assert.equal(readingFromFurigana('{本|ほん', '本'), '');
});

test('deriveFocus marks the pattern only where it occurs once, two characters or more', () => {
	assert.equal(deriveFocus('〜てもいい', '写真を撮ってもいいですか。'), 'てもいい');
	assert.equal(deriveFocus('〜てください / 〜ないでください', '見ないでください。'), 'ないでください');
	// A meaning note is dropped.
	assert.equal(deriveFocus('〜に対して（contrast）', '先生に対して失礼だ。'), 'に対して');
	// One character is too likely to hit inside a word (の in この).
	assert.equal(deriveFocus('〜の', 'この本の名前'), '');
	// Twice, or a discontinuous pattern: nothing.
	assert.equal(deriveFocus('〜ても', '雨が降っても、寒くても行く。'), '');
	assert.equal(deriveFocus('〜の方が〜より', '犬の方が猫より好きです。'), '');
	assert.equal(deriveFocus('〜くなる', '寒くなりました。'), '');
});

// Teacher review (Task B): the longest alternative wins, so a shorter one inside it never cuts the word.
test('deriveFocus tries the alternatives longest first', () => {
	assert.equal(deriveFocus('ここ / そこ / あそこ / どこ', 'トイレはあそこです。'), 'あそこ');
	assert.equal(deriveFocus('〜せる / 〜させる', '母は毎日弟に野菜を食べさせる。'), 'させる');
	assert.equal(deriveFocus('〜くない / 〜かった / 〜くなかった', '先週見た映画はおもしろくなかったです。'), 'くなかった');
	assert.equal(deriveFocus('〜に至る / 〜に至って / 〜に至っては', '弟に至っては、一度も来ない。'), 'に至っては');
	assert.equal(deriveFocus('〜たとたん / 〜たとたんに', '立ち上がったとたんに、めまいがした。'), 'たとたんに');
	assert.equal(deriveFocus('〜つつ / 〜つつも', '体に悪いと分かりつつも、やめられない。'), 'つつも');
	assert.equal(deriveFocus('〜わりに / 〜わりには', 'よく食べるわりには、やせている。'), 'わりには');
	// The longer one is absent: the shorter one still marks.
	assert.equal(deriveFocus('〜たとたん / 〜たとたんに', 'ドアを開けたとたん、猫が出た。'), 'たとたん');
});

// Teacher review (Task B): a formation is split into lines only when every piece names the grammar point and never
// inside brackets; otherwise OpenJLPT's line stays whole (a slot's alternatives or a brace layout).
test('patternLines splits only into pieces that each carry the point', () => {
	assert.deepEqual(patternLines('〜が好き / 〜が嫌い', 'Noun + が好き / Noun + が嫌い / Verb-dict + の + が好き'), [
		'Noun + が好き',
		'Noun + が嫌い',
		'Verb-dict + の + が好き'
	]);
	assert.deepEqual(patternLines('ここ / そこ / あそこ / どこ', 'ここ / そこ / あそこ / どこ'), ['ここ', 'そこ', 'あそこ', 'どこ']);
	assert.deepEqual(patternLines('〜に（destination）', 'Noun + に + 行く / 来る / 帰る'), ['Noun + に + 行く / 来る / 帰る']);
	assert.deepEqual(patternLines('〜に（place of existence）', 'Noun + に + ある / いる'), ['Noun + に + ある / いる']);
	assert.deepEqual(patternLines('〜にあって', 'Noun + にあって(は / も)'), ['Noun + にあって(は / も)']);
	assert.deepEqual(patternLines('〜ほど〜ない', 'Noun / Verb-plain + ほど + i-Adj-ku + ない / na-Adj + ではない'), [
		'Noun / Verb-plain + ほど + i-Adj-ku + ない / na-Adj + ではない'
	]);
	assert.deepEqual(patternLines('〜ともなると / 〜ともなれば', 'Noun / Verb-dict + ともなると / Noun / Verb-dict + ともなれば'), [
		'Noun / Verb-dict + ともなると / Noun / Verb-dict + ともなれば'
	]);
	assert.deepEqual(
		patternLines('〜気がする', 'Verb-plain / i-Adj / na-Adj + な + 気がする / Verb-plain / Noun + の + ような + 気がする'),
		['Verb-plain / i-Adj / na-Adj + な + 気がする / Verb-plain / Noun + の + ような + 気がする']
	);
	assert.deepEqual(patternLines('〜でしょう', 'Verb-plain / i-Adj / na-Adj / Noun + でしょう'), ['Verb-plain / i-Adj / na-Adj / Noun + でしょう']);
	// A te-form slot supplies the て of the pattern.
	assert.deepEqual(patternLines('〜てもいい', 'Verb-te + もいい / Verb-te + も構わない'), ['Verb-te + もいい / Verb-te + も構わない']);
	assert.deepEqual(patternLines('〜てもいい', 'Verb-te + もいい / i-Adj-ku + てもいい'), ['Verb-te + もいい', 'i-Adj-ku + てもいい']);
	// Brackets stay balanced in every line, and no line repeats.
	for (const [pattern, formation] of [
		['〜にあって', 'Noun + にあって(は / も)'],
		['〜に至る / 〜に至って / 〜に至っては', 'Noun / Verb-dict + に至る / Noun / Verb-dict + に至って / Noun + に至っては']
	]) {
		const lines = patternLines(pattern, formation);
		assert.equal(new Set(lines).size, lines.length);
		for (const l of lines) assert.equal((l.match(/[(（]/g) ?? []).length, (l.match(/[)）]/g) ?? []).length, l);
	}
});

test('parseCorrections reads the marked changes to OpenJLPT text', () => {
	const c = parseCorrections(JSON.stringify([{ example: 'toki-3', field: 'translation', from: 'a', to: 'b', why: 'w' }]));
	assert.deepEqual(c, [{ example: 'toki-3', field: 'translation', from: 'a', to: 'b', why: 'w' }]);
	assert.throws(() => parseCorrections('[{"example":"toki-3","field":"text","from":"a","to":"b","why":"w"}]'), /field/);
	assert.throws(() => parseCorrections('[{"example":"toki-3","field":"translation","from":"a","to":"a","why":"w"}]'), /changes nothing/);
	assert.throws(() => parseCorrections('[{"example":"toki-3","field":"translation","from":"a","to":"b"}]'), /why/);
});

test('parseOverlaps reads the curated table and refuses mistakes', () => {
	const m = parseOverlaps('# comment\nwa\tn5-wa-ga\thigh\twhy\nni-time\tn5-ni-he,n5-time\thigh\twhy\n');
	assert.deepEqual([...m], [['wa', ['n5-wa-ga']], ['ni-time', ['n5-ni-he', 'n5-time']]]);
	assert.throws(() => parseOverlaps('wa\tn5-wa-ga\n'), OpenJlptError);
	assert.throws(() => parseOverlaps('wa\tn5-wa-ga\thigh\tx\nwa\tn5-mo\thigh\tx\n'), /twice/);
	assert.throws(() => parseOverlaps('wa\tN5\thigh\tx\n'), /not a lesson id/);
	assert.throws(() => parseOverlaps('wa\tn5-a\tsure\tx\n'), /confidence/);
});

test('toLesson maps a point onto the grammar pack format', () => {
	const lesson = toLesson(point({ reading: '〜てもいい' }), ['n5-temoii']);
	assert.deepEqual(lesson, {
		id: 'te-mo-ii',
		level: 'n5',
		title: '〜てもいい',
		summary: 'may; it is okay to',
		pattern: ['Verb-te + もいい / Verb-te + も構わない'],
		body: ['Reading: 〜てもいい', 'Add ですか to ask for permission politely.'],
		examples: [
			{
				id: 'te-mo-ii-1',
				text: '写真を撮ってもいいですか。',
				reading: 'しゃしんをとってもいいですか。',
				translation: 'May I take a photo?',
				focus: 'てもいい',
				distractors: []
			},
			{ id: 'te-mo-ii-2', text: 'ここに座ってもいいよ。', reading: '', translation: 'You can sit here.', focus: 'てもいい', distractors: [] }
		],
		sameAs: ['ja-grammar:n5-temoii'],
		tags: ['permission']
	});
	// No notes: the meaning is the body; no overlap: no sameAs; no tags: none.
	const bare = toLesson(point({ notes: undefined, tags: undefined }), undefined);
	assert.deepEqual(bare.body, ['may; it is okay to']);
	assert.equal('sameAs' in bare, false);
	assert.equal('tags' in bare, false);
	// #373: OpenJLPT's tags keep their order.
	assert.deepEqual(toLesson(point({ tags: ['written', 'formal', 'emphasis'] })).tags, ['written', 'formal', 'emphasis']);
});

test('toLesson refuses data the server would refuse', () => {
	assert.throws(() => toLesson(point({ id: 'Te Mo' })), /id/);
	assert.throws(() => toLesson(point({ level: 'N9' })), /level/);
	assert.throws(() => toLesson(point({ pattern: '' })), /pattern/);
	assert.throws(() => toLesson(point({ meaning: 'x'.repeat(301) })), /meaning/);
	assert.throws(() => toLesson(point({ examples: [] })), /examples/);
	assert.throws(() => toLesson(point({ examples: [{ ja: 'a', en: '' }] })), /en/);
	assert.throws(() => toLesson(point({ notes: 'bad\u0000' })), /control/);
	// #373: a tag is a lowercase id, at most 10 of them, none twice.
	assert.throws(() => toLesson(point({ tags: ['Giving Receiving'] })), /tags/);
	assert.throws(() => toLesson(point({ tags: ['time', 'time'] })), /tags/);
	assert.throws(() => toLesson(point({ tags: Array.from({ length: 11 }, (_, i) => `t${'a'.repeat(i + 1)}`) })), /tags/);
	assert.throws(() => toLesson(point({ tags: 'time' })), /tags/);
});

async function fixture({ n5 = [point()], overlaps = 'te-mo-ii\tn5-temoii\thigh\twhy\n', lessons = ['n5-temoii'], corrections = '[]' } = {}) {
	const root = await mkdtemp(join(tmpdir(), 'openjlpt-'));
	const oj = join(root, 'openjlpt');
	await mkdir(join(oj, 'data', 'json', 'grammar'), { recursive: true });
	const files = {};
	for (const lv of ['n5', 'n4', 'n3', 'n2', 'n1']) {
		const body = JSON.stringify(lv === 'n5' ? n5 : []);
		await writeFile(join(oj, 'data', 'json', 'grammar', `${lv}.json`), body);
		files[`data/json/grammar/${lv}.json`] = createHash('sha256').update(body).digest('hex');
	}
	const pin = { source: 'x', commit: '0d1d3410bec90bd4098a7c72de820543cb4f707c', release: '0.3.0', files };
	await writeFile(join(root, 'overlaps.tsv'), overlaps);
	await writeFile(join(root, 'corrections.json'), corrections);
	const ja = join(root, 'ja-grammar');
	await mkdir(ja);
	await writeFile(join(ja, 'lessons.json'), JSON.stringify({ levels: [], lessons: lessons.map((id) => ({ id })) }));
	return { root, oj, pin, overlaps: join(root, 'overlaps.tsv'), corrections: join(root, 'corrections.json'), ja, out: join(root, 'out') };
}

test('buildPack writes the pack and --check finds it current, then stale', async () => {
	const f = await fixture();
	const opts = { openjlptDir: f.oj, overlapsFile: f.overlaps, correctionsFile: f.corrections, jaGrammarDir: f.ja, outDir: f.out, pin: f.pin };
	const result = await buildPack(opts);
	assert.deepEqual(result, { lessons: 1, perLevel: { n5: 1, n4: 0, n3: 0, n2: 0, n1: 0 }, overlaps: 1, focus: 2, corrections: 0 });
	const lessons = JSON.parse(await readFile(join(f.out, 'lessons.json'), 'utf8'));
	assert.deepEqual(lessons.levels.map((l) => l.id), ['n5', 'n4', 'n3', 'n2', 'n1']);
	assert.deepEqual(lessons.levels[0].schemeLevels, [{ scheme: 'jlpt-kanji', level: 'N5' }]);
	assert.equal(lessons.lessons[0].sameAs[0], 'ja-grammar:n5-temoii');
	const manifest = JSON.parse(await readFile(join(f.out, 'manifest.json'), 'utf8'));
	assert.equal(manifest.id, 'ja-grammar-openjlpt');
	assert.equal(manifest.version, 'openjlpt@0d1d341');
	assert.equal(manifest.license, 'CC-BY-SA-4.0');
	assert.match(manifest.notice, /\[OpenJLPT\]\(https:\/\/github\.com\/evanclan\/OpenJLPT\)/);
	assert.match(await readFile(join(f.out, 'COVERAGE.md'), 'utf8'), /\| 1 \| 〜てもいい \| te-mo-ii \| n5-temoii \| permission \|/);

	await buildPack({ ...opts, check: true });
	await writeFile(join(f.out, 'lessons.json'), '{}\n');
	await assert.rejects(buildPack({ ...opts, check: true }), /stale/);
});

test('buildPack refuses an input that is not the pinned one', async () => {
	const f = await fixture();
	const pin = { ...f.pin, files: { ...f.pin.files, 'data/json/grammar/n5.json': '0'.repeat(64) } };
	await assert.rejects(
		buildPack({ openjlptDir: f.oj, overlapsFile: f.overlaps, correctionsFile: f.corrections, jaGrammarDir: f.ja, outDir: f.out, pin }),
		/n5\.json.*pin/
	);
});

test('buildPack refuses an overlap that names an unknown point or lesson', async () => {
	const unknownLesson = await fixture({ lessons: ['n5-other'] });
	await assert.rejects(
		buildPack({ openjlptDir: unknownLesson.oj, overlapsFile: unknownLesson.overlaps, correctionsFile: unknownLesson.corrections, jaGrammarDir: unknownLesson.ja, outDir: unknownLesson.out, pin: unknownLesson.pin }),
		/n5-temoii.*not a ja-grammar lesson/
	);
	const unknownPoint = await fixture({ overlaps: 'nope\tn5-temoii\thigh\twhy\n' });
	await assert.rejects(
		buildPack({ openjlptDir: unknownPoint.oj, overlapsFile: unknownPoint.overlaps, correctionsFile: unknownPoint.corrections, jaGrammarDir: unknownPoint.ja, outDir: unknownPoint.out, pin: unknownPoint.pin }),
		/nope.*not an OpenJLPT point/
	);
});

test('buildPack refuses a point filed under another level or an id used twice', async () => {
	const wrong = await fixture({ n5: [point({ level: 'N4' })] });
	await assert.rejects(
		buildPack({ openjlptDir: wrong.oj, overlapsFile: wrong.overlaps, correctionsFile: wrong.corrections, jaGrammarDir: wrong.ja, outDir: wrong.out, pin: wrong.pin }),
		/n5\.json.*N4/
	);
	const twice = await fixture({ n5: [point(), point()] });
	await assert.rejects(
		buildPack({ openjlptDir: twice.oj, overlapsFile: twice.overlaps, correctionsFile: twice.corrections, jaGrammarDir: twice.ja, outDir: twice.out, pin: twice.pin }),
		/te-mo-ii.*twice/
	);
});

test('buildPack applies a correction only to the text it was written for', async () => {
	const fix = JSON.stringify([{ example: 'te-mo-ii-1', field: 'translation', from: 'May I take a photo?', to: 'May I take a picture?', why: 'w' }]);
	const f = await fixture({ corrections: fix });
	const opts = { openjlptDir: f.oj, overlapsFile: f.overlaps, correctionsFile: f.corrections, jaGrammarDir: f.ja, outDir: f.out, pin: f.pin };
	await buildPack(opts);
	const lessons = JSON.parse(await readFile(join(f.out, 'lessons.json'), 'utf8'));
	assert.equal(lessons.lessons[0].examples[0].translation, 'May I take a picture?');
	const stale = await fixture({ corrections: fix.replace('May I take a photo?', 'Something else') });
	await assert.rejects(
		buildPack({ ...opts, openjlptDir: stale.oj, correctionsFile: stale.corrections, outDir: stale.out }),
		/te-mo-ii-1.*no longer reads/
	);
	const unknown = await fixture({ corrections: fix.replace('te-mo-ii-1', 'te-mo-ii-9') });
	await assert.rejects(buildPack({ ...opts, correctionsFile: unknown.corrections, outDir: unknown.out }), /te-mo-ii-9.*not an example/);
});
