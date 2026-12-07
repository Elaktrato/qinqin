// Tests of the estimated JLPT word list generator, on a synthetic fixture
// (made-up ranks and levels, no published JLPT list):
//   node --test scripts/prepare-jlpt-words.test.mjs
import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { existsSync, mkdirSync, mkdtempSync, readFileSync, readdirSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { after, test } from 'node:test';
import { fileURLToPath } from 'node:url';
import { gzipSync } from 'node:zlib';
import {
	JLPT_WORDS_NOTICE,
	LEVEL_NAMES,
	SHIPPED_CUTS,
	TARGET_CUMULATIVE,
	THRESHOLDS,
	buildLevels,
	calibrateWithBase,
	consistency,
	dropReason,
	fitThresholds,
	holdsOut,
	jmdictIndex,
	openjlptLevels,
	kanjiLevel,
	kanjiLevelMap,
	matchRank,
	matchWords,
	levelFor,
	listEntry,
	parseAnchors,
	parseCore,
	parseFloor,
	parseJunk,
	parseOverrides,
	refineEstimates,
	deinflect,
	parseGrammar,
	parseJMdict,
	parseJiten,
	prepareWord,
	priorityLift,
	rankLevel,
	wordEntry
} from './prepare-jlpt-words.mjs';
import { PackError, parseOpenJlptVocab } from './prepare-level-packs.mjs';

const script = fileURLToPath(new URL('./prepare-jlpt-words.mjs', import.meta.url));
const dirs = [];
after(() => dirs.forEach((d) => rmSync(d, { recursive: true, force: true })));

// ---- the fixture

/** A kanji levels pack in the jlpt-kanji shape; 橋, 犬 and 縡 have no level. */
const KANJI = {
	unit: 'character',
	levels: [
		{ name: 'N5', entries: ['日', '本', '学', '校', '人', '大', '食'] },
		{ name: 'N4', entries: ['風', '勉', '強', '事'] },
		{ name: 'N3', entries: ['猫'] },
		{ name: 'N2', entries: ['鳥'] },
		{ name: 'N1', entries: ['為', '此'] }
	]
};

const k = (keb, ...inf) => `<k_ele><keb>${keb}</keb>${inf.map((i) => `<ke_inf>&${i};</ke_inf>`).join('')}</k_ele>`;
const r = (reb, extra = '') => `<r_ele><reb>${reb}</reb>${extra}</r_ele>`;
const sense = (gloss, misc = '') => `<sense><pos>&n;</pos>${misc ? `<misc>&${misc};</misc>` : ''}<gloss>${gloss}</gloss></sense>`;
const entry = (seq, ...parts) => `<entry>\n<ent_seq>${seq}</ent_seq>\n${parts.join('\n')}\n</entry>`;

const JMDICT = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE JMdict [
<!ENTITY uk "word usually written using kana alone">
<!ENTITY n "noun">
<!ENTITY sK "search-only kanji form">
<!ENTITY exp "expressions (phrases, clauses, etc.)">
<!ENTITY ateji "ateji (phonetic) reading">
<!ENTITY int "interjection (kandoushi)">
<!ENTITY suf "suffix">
<!ENTITY sl "manga slang">
<!ENTITY prt "particle">
<!ENTITY obs "obsolete term">
<!ENTITY derog "derogatory">
<!ENTITY aux-v "auxiliary verb">
]>
<JMdict>
${[
	entry(101, k('為る', 'rK'), r('する', '<re_pri>ichi1</re_pri>'), sense('to do', 'uk')),
	entry(102, k('此れ'), r('これ', '<re_pri>ichi1</re_pri>'), '<sense><pos>&pn;</pos><misc>&uk;</misc><gloss>this</gloss></sense>'),
	entry(103, k('日本'), r('にほん', '<re_pri>news1</re_pri>'), r('にっぽん'), sense('Japan')),
	entry(104, k('学校'), r('がっこう'), sense('school')),
	entry(105, r('テレビ'), sense('television')),
	entry(106, k('風'), r('かぜ'), sense('wind')),
	entry(107, k('風'), r('ふう'), sense('method')),
	entry(108, k('食べる'), r('たべる'), sense('to eat')),
	entry(109, k('犬'), r('いぬ'), sense('dog')),
	entry(110, k('勉強'), r('べんきょう'), sense('study')),
	entry(111, k('猫'), r('ねこ'), sense('cat')),
	entry(112, k('橋'), r('はし'), sense('bridge')),
	entry(113, k('箸'), r('はし'), sense('chopsticks')),
	entry(114, k('鳥'), r('とり'), sense('bird')),
	entry(115, k('大人'), r('おとな'), sense('adult')),
	entry(116, k('事'), k('縡', 'sK'), r('こと'), sense('thing')),
	entry(117, r('のだ'), '<sense><pos>&exp;</pos><gloss>it is that</gloss></sense>', '<sense><gloss>the explanation is</gloss></sense>'),
	entry(118, k('有難う'), r('ありがとう', '<re_pri>ichi1</re_pri>'), '<sense><pos>&exp;</pos><misc>&uk;</misc><gloss>thank you</gloss></sense>'),
	entry(119, '<k_ele><keb>銀行</keb><ke_pri>ichi1</ke_pri><ke_pri>news1</ke_pri><ke_pri>nf01</ke_pri></k_ele>', r('ぎんこう'), sense('bank')),
	entry(120, k('綺麗', 'ateji'), r('きれい', '<re_pri>ichi1</re_pri>'), sense('pretty')),
	entry(121, r('あああ'), '<sense><pos>&int;</pos><gloss>aaah</gloss></sense>'),
	entry(122, r('げ'), '<sense><pos>&suf;</pos><gloss>-looking</gloss></sense>'),
	entry(123, k('５分'), r('ごふん'), sense('five minutes')),
	entry(124, k('言葉を失う'), r('ことばをうしなう'), '<sense><pos>&exp;</pos><gloss>to be lost for words</gloss></sense>'),
	entry(125, k('初めまして'), r('はじめまして'), '<sense><pos>&exp;</pos><gloss>nice to meet you</gloss></sense>'),
	entry(126, r('なんです'), '<sense><pos>&exp;</pos><gloss>it is that</gloss></sense>'),
	entry(127, r('やばい'), '<sense><pos>&n;</pos><misc>&sl;</misc><gloss>awesome</gloss></sense>'),
	entry(128, r('ね'), '<sense><pos>&prt;</pos><gloss>right?</gloss></sense>'),
	entry(129, k('寇する'), r('こうする'), sense('to invade', 'obs')),
	entry(130, r('やがる'), '<sense><pos>&aux-v;</pos><misc>&derog;</misc><gloss>to have the nerve to</gloss></sense>'),
	// Two entries share 駆ける/かける; the first outranks the second in the importer (news1 nf14 against nf23).
	entry(131, '<k_ele><keb>翔る</keb><ke_pri>news1</ke_pri><ke_pri>nf14</ke_pri></k_ele>', k('駆ける'), r('かける', '<re_pri>news1</re_pri><re_pri>nf14</re_pri>'), sense('to soar')),
	entry(132, '<k_ele><keb>駆ける</keb><ke_pri>nf23</ke_pri></k_ele>', k('駈ける'), r('かける', '<re_pri>nf23</re_pri>'), sense('to run'))
].join('\n')}
</JMdict>
`;

// Ranks: one rank is one word, every form and reading of it on its own row.
const JITEN = `term,reading,rank
為る,する,1
する,,1
此れ,これ,2
これ,,2
日本,にほん,3
日本,にっぽん,3
学校,がっこう,4
んだ,,5
テレビ,,6
風,かぜ,7
食べる,たべる,8
犬,いぬ,9
勉強,べんきょう,10
猫,ねこ,11
風,ふう,12
橋,はし,13
はし,,13
鳥,とり,14
箸,はし,15
縡,こと,16
事,こと,16
こと,,16
のだ,,17
有難う,ありがとう,18
ありがとう,,18
銀行,ぎんこう,30
`;

const TEST_THRESHOLDS = { R5: 4, R4: 8, R3: 11, R2: 13, R1: 14 };

/** The jōyō kanji of the fixture (a joyo-grades levels.json): 縡 and 為 are not jōyō. */
const JOYO = { unit: 'character', levels: [{ name: 'Grade 1', entries: [...'日本学校人大食風勉強事猫鳥此犬橋箸銀言葉失五分'] }] };

function fixture() {
	const entries = parseJMdict(JMDICT);
	const index = jmdictIndex(entries);
	const kanji = kanjiLevelMap(KANJI);
	const joyo = new Set(JOYO.levels.flatMap((l) => l.entries));
	const jiten = parseJiten(JITEN);
	const ctx = { kanji, joyo, core: new Map(), grammar: new Set() };
	return { entries, index, kanji, joyo, jiten, ctx };
}

const names = (levels) => levels.map((l) => l.name);
const forms = (level) => level.entries.map((e) => (typeof e === 'string' ? e : `${e.form}/${e.reading}`));

// ---- parsing

test('parseJiten groups the rows of one rank, ranks ascending', () => {
	const jiten = parseJiten(JITEN);
	assert.deepEqual(jiten[0], { rank: 1, rows: [{ term: '為る', reading: 'する' }, { term: 'する', reading: '' }] });
	assert.deepEqual(
		jiten.map((g) => g.rank),
		[...[...Array(18).keys()].map((i) => i + 1), 30]
	);
	assert.throws(() => parseJiten('word,rank\nx,1\n'), /missing column term/);
});

test('parseJMdict reads forms, readings, flags, usually-kana and priority', () => {
	const entries = parseJMdict(JMDICT);
	assert.equal(entries.length, 32);
	assert.equal(entries.find((e) => e.seq === 117).expOnly, true); // the second sense inherits exp
	assert.equal(entries.find((e) => e.seq === 104).expOnly, false);
	const suru = entries.find((e) => e.seq === 101);
	assert.deepEqual(suru.kebs, [{ text: '為る', inf: ['rK'] }]);
	assert.equal(suru.rebs[0].text, 'する');
	assert.equal(suru.uk, true);
	assert.ok(suru.pri > 0);
	assert.deepEqual([...entries.find((e) => e.seq === 119).tags].sort(), ['ichi1', 'news1', 'nf01']);
	assert.ok(entries.find((e) => e.seq === 120).kebs[0].inf.includes('ateji'));
	assert.ok(entries.find((e) => e.seq === 121).pos.has('int'));
	assert.ok(entries.find((e) => e.seq === 127).misc.has('sl'));
	const tv = entries.find((e) => e.seq === 105);
	assert.deepEqual(tv.kebs, []);
	assert.equal(tv.uk, false);
});

// ---- matching

test('matchRank picks the entry matching most rows by form and reading', () => {
	const { index, jiten } = fixture();
	const byRank = (n) => jiten.find((g) => g.rank === n).rows;
	assert.equal(matchRank(byRank(1), index).entry.seq, 101); // 為る/する and する
	assert.equal(matchRank(byRank(7), index).entry.seq, 106); // 風 かぜ, not 風 ふう
	assert.equal(matchRank(byRank(12), index).entry.seq, 107); // 風 ふう
	assert.equal(matchRank(byRank(13), index).entry.seq, 112); // 橋 and はし: the bridge, not 箸
	assert.equal(matchRank(byRank(6), index).entry.seq, 105); // kana only
	assert.equal(matchRank(byRank(5), index).entry, null); // んだ: no entry
});

test('a kana row alone that several entries share is matched and counted as ambiguous', () => {
	const { index } = fixture();
	const m = matchRank([{ term: 'はし', reading: '' }], index);
	assert.equal(m.entry.seq, 112); // equal scores: lowest sequence number
	assert.equal(m.ambiguous, true);
});

test('wordEntry writes a kanji word as {form, reading} and a kana-only word as its kana', () => {
	const { entries } = fixture();
	const bySeq = (n) => entries.find((e) => e.seq === n);
	assert.deepEqual(wordEntry(bySeq(103)), { form: '日本', reading: 'にほん' });
	assert.deepEqual(wordEntry(bySeq(101)), { form: '為る', reading: 'する' });
	assert.equal(wordEntry(bySeq(105)), 'テレビ');
	assert.deepEqual(wordEntry(bySeq(116)), { form: '事', reading: 'こと' }); // not the search-only 縡
});

test('listEntry names an entry by a form the importer resolves to it when its head form is shared (#350)', () => {
	const { entries, index } = fixture();
	const bySeq = (n) => entries.find((e) => e.seq === n);
	// 駆ける/かける is also a form of 131, which the importer ranks first: the list names 132 by 駈ける.
	assert.deepEqual(listEntry(bySeq(132), index), { form: '駈ける', reading: 'かける' });
	assert.deepEqual(listEntry(bySeq(131), index), { form: '翔る', reading: 'かける' }); // its head is its own
	assert.deepEqual(listEntry(bySeq(103), index), { form: '日本', reading: 'にほん' }); // not shared: the head
	assert.equal(listEntry(bySeq(105), index), 'テレビ');
});

// ---- the rules

test('kanjiLevel: the hardest jōyō kanji wins; kana, usually-kana, ateji and non-jōyō spellings have none', () => {
	const { entries, kanji, joyo } = fixture();
	const bySeq = (n) => entries.find((e) => e.seq === n);
	assert.equal(kanjiLevel(bySeq(104), kanji, joyo), 0); // 学校: N5 N5
	assert.equal(kanjiLevel(bySeq(110), kanji, joyo), 1); // 勉強: N4 N4
	assert.equal(kanjiLevel(bySeq(109), kanji, joyo), 4); // 犬: jōyō without a JLPT level → N1
	assert.equal(kanjiLevel(bySeq(105), kanji, joyo), null); // テレビ
	assert.equal(kanjiLevel(bySeq(101), kanji, joyo), null); // する is usually kana: 為 (N1) does not count
	assert.equal(kanjiLevel(bySeq(120), kanji, joyo), null); // 綺麗: ateji, read as a kana word
	assert.equal(kanjiLevel(bySeq(116), kanji, new Set(['日'])), null); // 事 outside the jōyō set: a kana word
	assert.equal(kanjiLevel({ kebs: [{ text: '人々', inf: [] }], rebs: [], uk: false }, kanji, joyo), 0); // 々 ignored
	// Only search-only kanji forms (the particle の, searchable as 乃): written in kana.
	assert.equal(kanjiLevel({ kebs: [{ text: '乃', inf: ['sK'] }], rebs: [{ text: 'の', inf: [], restr: [], nokanji: false }], uk: false }, kanji, joyo), null);
	// Usually kana in any sense (お婆ちゃん): the kanji do not count either (teacher review 2026-11-30).
	assert.equal(kanjiLevel({ kebs: [{ text: '鳥', inf: [] }], rebs: [], uk: false, misc: new Set(['uk']) }, kanji, joyo), null);
});

test('rankLevel follows the thresholds; beyond R1 is not listed', () => {
	assert.equal(rankLevel(1, TEST_THRESHOLDS), 0);
	assert.equal(rankLevel(4, TEST_THRESHOLDS), 0);
	assert.equal(rankLevel(5, TEST_THRESHOLDS), 1);
	assert.equal(rankLevel(11, TEST_THRESHOLDS), 2);
	assert.equal(rankLevel(13, TEST_THRESHOLDS), 3);
	assert.equal(rankLevel(14, TEST_THRESHOLDS), 4);
	assert.equal(rankLevel(15, TEST_THRESHOLDS), null);
});

test('priorityLift: basic (ichi1) words in nf01–nf06 two levels, in nf07–nf12 (or spec1, gai1) one, others none', () => {
	const tagged = (...t) => ({ tags: new Set(t) });
	assert.equal(priorityLift(tagged('ichi1', 'news1', 'nf06')), 2);
	assert.equal(priorityLift(tagged('ichi1', 'news1', 'nf07')), 1);
	assert.equal(priorityLift(tagged('ichi1', 'news1', 'nf12')), 1);
	assert.equal(priorityLift(tagged('spec1')), 1);
	assert.equal(priorityLift(tagged('gai1', 'ichi1')), 1); // タクシー
	assert.equal(priorityLift(tagged('news1', 'nf01')), 0); // newspaper words alone (株主, 東欧)
	assert.equal(priorityLift(tagged('ichi1')), 0);
	assert.equal(priorityLift(tagged('news2', 'nf30')), 0);
	assert.equal(priorityLift(tagged()), 0);
});

/** prepared builds a prepared word by hand: rank, kanji level, cap, priority, register floor. */
const prepared = (o) => ({ rank: 1, k: null, lift: 0, pri: false, floor: false, min: null, fn: true, drop: null, core: null, news: false, ...o });

test('levelFor: frequency first; kanji raise by one at most and never a priority word; lifts, floors and the core', () => {
	const t = TEST_THRESHOLDS;
	assert.equal(levelFor(prepared({ rank: 2 }), t), 0); // by rank alone
	assert.equal(levelFor(prepared({ rank: 2, k: 4 }), t), 1); // N1 kanji raise an N5-ranked word by one only
	assert.equal(levelFor(prepared({ rank: 2, k: 4, pri: true }), t), 0); // not at all with a priority tag
	assert.equal(levelFor(prepared({ rank: 9, k: 0 }), t), 2); // easy kanji never lower a word
	assert.equal(levelFor(prepared({ rank: 14, lift: 2, pri: true }), t), 2); // ≈ N1 by rank, two levels easier
	assert.equal(levelFor(prepared({ rank: 14, lift: 1, pri: true }), t), 3); // one level easier
	assert.equal(levelFor(prepared({ rank: 12, lift: 2, pri: true }), t), 2); // ≈ N2 by rank: lifted to ≈ N3, no easier
	assert.equal(levelFor(prepared({ rank: 9, lift: 2, pri: true }), t), 2); // ≈ N3 by rank: not lifted
	assert.equal(levelFor(prepared({ rank: 99, lift: 2, pri: true, news: true }), t), 2); // beyond R1: in by its tags, from ≈ N1
	assert.equal(levelFor(prepared({ rank: 2 }), t), 0); // see below: a function word
	assert.equal(levelFor(prepared({ rank: 2, fn: false }), t), 1); // outside the core, no easier than ≈ N4
	assert.equal(levelFor(prepared({ rank: 2, fn: true }), t), 0); // kana function words (は, これ) can be ≈ N5
	assert.equal(levelFor(prepared({ rank: 99, lift: 1, pri: true }), t), null); // beyond R1 without the newspaper tag: out
	assert.equal(levelFor(prepared({ rank: 1, floor: true }), t), 2); // slang, interjections: ≈ N3 or harder
	assert.equal(levelFor(prepared({ rank: 1, fn: true, floor: true }), t), 2); // a derogatory pronoun (あいつ) too
	assert.equal(levelFor(prepared({ rank: 1, min: 3 }), t), 3); // the reviewed floor list (殺す, 魔法): no easier than its level
	assert.equal(levelFor(prepared({ rank: 13, min: 2 }), t), 3); // never easier than the estimate
	assert.equal(levelFor(prepared({ rank: 1, min: 3, core: 0 }), t), 0); // the core still wins
	assert.equal(levelFor(prepared({ rank: 1, drop: 'noise' }), t), null);
	assert.equal(levelFor(prepared({ rank: 99, drop: 'noise', core: 0 }), t), 0); // the core always applies
	assert.equal(levelFor(prepared({ rank: 99, core: 1 }), t, { useCore: false }), null); // the estimate without it
});

test('dropReason: grammar, set phrases, numbers, noise and one-kana fragments go; particles and vocabulary stay', () => {
	const { entries, ctx } = fixture();
	const bySeq = (n) => entries.find((e) => e.seq === n);
	assert.equal(dropReason(bySeq(117), ctx), 'grammar'); // のだ: exp, starts with a particle, no kanji form
	assert.equal(dropReason({ ...bySeq(125), tags: new Set(['ichi1']) }, ctx), null); // 初めまして: exp starting with は, written with a kanji, common
	assert.equal(dropReason(bySeq(124), ctx), 'phrase'); // 言葉を失う
	assert.equal(dropReason(bySeq(123), ctx), 'number'); // ５分
	assert.equal(dropReason(bySeq(121), ctx), 'noise'); // あああ
	assert.equal(dropReason(bySeq(122), ctx), 'fragment'); // げ
	assert.equal(dropReason(bySeq(128), ctx), 'particle'); // ね: grammar, not vocabulary
	assert.equal(dropReason({ ...bySeq(104), kebs: [{ text: '十人', inf: [] }] }, ctx), 'number'); // a numeral and a counter
	assert.equal(dropReason({ ...bySeq(124), kebs: [{ text: 'もう無理', inf: [] }] }, ctx), 'expression'); // exp, no common-word tag
	const kana = (text, pos = 'int') => ({ seq: 1, kebs: [], rebs: [{ text, inf: [], restr: [], nokanji: false }], uk: false, expOnly: false, pos: new Set([pos]), firstPos: new Set([pos]) });
	assert.equal(dropReason(kana('っつ'), ctx), 'noise'); // a clipped sound
	assert.equal(dropReason(kana('ゲッ'), ctx), 'noise');
	assert.equal(dropReason(kana('ちょっと', 'adv'), ctx), null);
	assert.equal(dropReason(bySeq(118), ctx), null); // 有難う
	assert.equal(dropReason(bySeq(126), { ...ctx, grammar: new Set([126]) }), 'grammar list'); // なんです
	assert.equal(dropReason(bySeq(129), ctx), 'archaic'); // 寇する: first sense obsolete (#350)
	assert.equal(dropReason({ ...bySeq(129), firstMisc: new Set(['arch']) }, ctx), 'archaic');
	assert.equal(dropReason(bySeq(104), { ...ctx, junk: new Set([104]) }), 'junk list'); // the reviewed junk list
});

test('prepareWord reads the rules off the entry', () => {
	const { entries, ctx } = fixture();
	const bySeq = (n) => entries.find((e) => e.seq === n);
	const bank = prepareWord({ rank: 30, entry: bySeq(119) }, ctx);
	assert.deepEqual({ lift: bank.lift, pri: bank.pri, news: bank.news, floor: bank.floor }, { lift: 2, pri: true, news: true, floor: false });
	assert.equal(prepareWord({ rank: 5, entry: bySeq(127) }, ctx).floor, true); // やばい: slang
	assert.equal(prepareWord({ rank: 5, entry: bySeq(121) }, ctx).floor, true); // an interjection not on JMdict's basic lists
	assert.equal(prepareWord({ rank: 5, entry: bySeq(130) }, ctx).floor, true); // やがる: derogatory (#350)
	assert.equal(prepareWord({ rank: 5, entry: bySeq(104) }, ctx).min, null);
	assert.equal(prepareWord({ rank: 5, entry: bySeq(104) }, { ...ctx, floorList: new Map([[104, 2]]) }).min, 2);
	assert.equal(prepareWord({ rank: 5, entry: bySeq(104) }, { ...ctx, core: new Map([[104, 0]]) }).core, 0);
});

test('parseCore, parseGrammar and parseAnchors read the project lists and report what JMdict lacks', () => {
	const { index } = fixture();
	const core = parseCore('# comment\nN5\t学校\tがっこう\nN4\tテレビ\t\nN5\t未知語\tみちご\nN5\tはし\t\n', index);
	assert.deepEqual([...core.levelOf], [[104, 0], [105, 1]]);
	assert.deepEqual(core.unmatched, ['未知語/みちご']);
	assert.deepEqual(core.ambiguous, ['はし']); // 橋 or 箸: never guessed
	assert.throws(() => parseCore('N3\t猫\tねこ\n', index), /N5 or N4/);
	const grammar = parseGrammar('# x\nなんです\nのだ\n', index);
	assert.deepEqual([...grammar.seqs].sort(), [117, 126]);
	assert.deepEqual(parseAnchors('# x\n天気\tてんき\tN4\n'), [{ form: '天気', reading: 'てんき', max: 1, min: 0 }]);
	// #350: an easiest level too (殺す no easier than N3), and OUT for a word that must not be listed.
	assert.deepEqual(parseAnchors('殺す\tころす\tN1\tN3\n寇する\tこうする\tOUT\n'), [
		{ form: '殺す', reading: 'ころす', max: 4, min: 2 },
		{ form: '寇する', reading: 'こうする', max: null, min: 0 }
	]);
	assert.throws(() => parseAnchors('殺す\tころす\tN3\tN1\n'), /easiest/);
	const floor = parseFloor('# x\n学校\tがっこう\tN3\tviolence\nテレビ\t\tN2\n未知語\tみちご\tN3\nはし\t\tN3\n', index);
	assert.deepEqual([...floor.levelOf], [[104, 2], [105, 3]]);
	assert.deepEqual(floor.unmatched, ['未知語/みちご']);
	assert.deepEqual(floor.ambiguous, ['はし']);
	assert.throws(() => parseFloor('学校\tがっこう\tN6\n', index), /level/);
	const junk = parseJunk('# x\n寇する\tこうする\treason\n未知語\tみちご\nはし\t\n', index);
	assert.deepEqual([...junk.seqs], [129]);
	assert.deepEqual(junk.unmatched, ['未知語/みちご']);
	assert.deepEqual(junk.ambiguous, ['はし']);
});

test('buildLevels: levels easiest first, by rank; a newspaper-common word beyond R1 gets in; unmatched ranks reported', () => {
	const { index, jiten, ctx } = fixture();
	const matched = matchWords(jiten, index);
	assert.deepEqual(
		matched.unmatched.map((u) => u.rank),
		[5]
	);
	const { levels } = buildLevels({ words: matched.words, ctx: { ...ctx, thresholds: TEST_THRESHOLDS } });
	assert.deepEqual(names(levels), LEVEL_NAMES);
	assert.deepEqual(names(levels), ['≈ N5', '≈ N4', '≈ N3', '≈ N2', '≈ N1']);
	assert.deepEqual(forms(levels[0]), ['此れ/これ']); // outside the core only a kana function word is ≈ N5
	assert.deepEqual(forms(levels[1]), ['為る/する', '日本/にほん', '学校/がっこう', 'テレビ', '風/かぜ', '食べる/たべる']);
	assert.deepEqual(forms(levels[2]), ['勉強/べんきょう', '猫/ねこ', '銀行/ぎんこう']); // 銀行 (30): beyond R1, in by ichi1 nf01, lifted two levels
	assert.deepEqual(forms(levels[3]), ['犬/いぬ', '風/ふう']); // 犬: ≈ N3 by rank, its N1 kanji raise it one level
	assert.deepEqual(forms(levels[4]), ['橋/はし', '鳥/とり']); // 箸 (15) and 事 (16) beyond R1
});

test('buildLevels applies the core list: its words take its level, ranked or not', () => {
	const { index, jiten, ctx } = fixture();
	const { words } = matchWords(jiten, index);
	const core = new Map([[113, 0], [115, 1], [109, 0]]); // 箸 (beyond R1), 大人 (not ranked), 犬
	const { levels } = buildLevels({ words, ctx: { ...ctx, core, thresholds: TEST_THRESHOLDS }, entries: index.bySeq });
	assert.deepEqual(forms(levels[0]), ['此れ/これ', '犬/いぬ', '箸/はし']);
	assert.deepEqual(forms(levels[1]), ['為る/する', '日本/にほん', '学校/がっこう', 'テレビ', '風/かぜ', '食べる/たべる', '大人/おとな']);
});

test('fitThresholds cuts at the target-th listable word by rank and reports the placed sizes', () => {
	const { index, jiten, ctx } = fixture();
	const { words } = matchWords(jiten, index);
	const fit = fitThresholds({ words, ctx, targets: [4, 8, 10, 12, 14] });
	// Listable ranks: 1–4, 6–16, 18, 30 (5 matches nothing, 17 のだ is grammar).
	// R1 is fitted on the placed total: 13 words by rank and 銀行 (30) by its newspaper tag make 14.
	assert.deepEqual(fit.thresholds, { R5: 4, R4: 9, R3: 11, R2: 13, R1: 14 });
	assert.deepEqual(fit.rankCumulative, [4, 8, 10, 12, 13]);
	assert.equal(fit.cumulative[4], 14);
	assert.deepEqual(fit.short, []);
	// A target the data cannot reach takes every word and says so.
	const short = fitThresholds({ words, ctx, targets: [4, 8, 10, 12, 99] });
	assert.deepEqual(short.short, ['≈ N1']);
	assert.equal(short.thresholds.R1, 30);
});

test('the bundled thresholds are increasing and the targets are the commonly cited sizes', () => {
	const t = THRESHOLDS;
	assert.ok(t.R5 < t.R4 && t.R4 < t.R3 && t.R3 < t.R2 && t.R2 < t.R1);
	assert.deepEqual(TARGET_CUMULATIVE, [800, 1500, 3700, 6000, 10000]);
});

test('consistency: single-kanji agreement, the core estimate, monotonic levels, spot samples', () => {
	const { index, jiten, ctx } = fixture();
	const { words } = matchWords(jiten, index);
	const c0 = { ...ctx, thresholds: TEST_THRESHOLDS, core: new Map([[104, 0], [107, 0], [113, 0]]) };
	const built = buildLevels({ words, ctx: c0, entries: index.bySeq });
	const c = consistency({ built, ctx: c0, sample: 2 });
	// Single-kanji words with a JLPT kanji: 風 かぜ (N4/≈N4), 猫 (N3/≈N3), 風 ふう (core: ≈ N5), 鳥 (N2/≈N1).
	assert.deepEqual(c.singleKanji, { words: 4, agree: 2 });
	// The core words' levels without the core: 学校 ≈ N4 (one off), 風 ふう ≈ N2 (three off), 箸 not listed.
	assert.deepEqual(c.coreEstimate, { words: 3, exact: 0, withinOne: 1, unlisted: 1 });
	assert.equal(c.monotonic, true);
	assert.deepEqual(c.samples[0], ['これ', '風']); // evenly spaced through これ 学校 風 箸; a usually-kana word in kana
	assert.equal(c.samples.length, 5);
});

// ---- the base list: Waller's word levels from OpenJLPT

/**
 * OPENJLPT is an OpenJLPT-shaped vocabulary list (made-up levels, not
 * Waller's): matched by JMdict id, by form and reading when the id's entry
 * lacks the reading, or reported.
 */
const OPENJLPT = {
	n5: [
		{ word: '学校', reading: 'がっこう', level: 'N5', jmdict_id: 104 },
		{ word: '犬', reading: 'いぬ', level: 'N5', jmdict_id: 109 }
	],
	n4: [
		{ word: '風', reading: 'ふう', level: 'N4', jmdict_id: 106 }, // the id names 風 かぜ, which lacks ふう: by form and reading
		{ word: '勉強する', reading: 'べんきょうする', level: 'N4', jmdict_id: 110 } // a する verb: 勉強 read べんきょう
	],
	n3: [
		{ word: '未知語', reading: 'みちご', level: 'N3' }, // no id, no JMdict entry: unmatched
		{ word: '箸', reading: 'はし', level: 'N3', jmdict_id: 113 }
	],
	n2: [{ word: '鳥', reading: 'とり', level: 'N2', jmdict_id: 114 }],
	n1: [
		{ word: 'はし', reading: 'はし', level: 'N1' }, // no id; the kana alone names 橋 and 箸: ambiguous
		{ word: '学校', reading: 'がっこう', level: 'N1', jmdict_id: 104 } // listed again: keeps N5
	]
};
const openjlptVocab = () => parseOpenJlptVocab(Object.fromEntries(Object.entries(OPENJLPT).map(([n, list]) => [n, JSON.stringify(list)])));

test('openjlptLevels matches Waller words by JMdict id, then by form and reading, and reports the rest per level', () => {
	const { index } = fixture();
	const b = openjlptLevels(openjlptVocab(), index);
	assert.deepEqual([...b.levelOf], [[104, 0], [109, 0], [107, 1], [110, 1], [113, 2], [114, 3]]);
	assert.deepEqual(
		b.stats.map((s) => [s.name, s.words, s.byId, s.byForm, s.unmatched, s.ambiguous, s.repeats]),
		[
			['≈ N5', 2, 2, 0, [], [], 0],
			['≈ N4', 2, 1, 1, [], [], 0],
			['≈ N3', 2, 1, 0, ['未知語/みちご'], [], 0],
			['≈ N2', 1, 1, 0, [], [], 0],
			['≈ N1', 2, 1, 0, [], ['はし/はし'], 1]
		]
	);
});

test('holdsOut holds out about one in five JMdict sequence numbers (most end in 0)', () => {
	assert.equal(holdsOut(1000000), true);
	assert.equal(holdsOut(1000010), false);
	const seqs = Array.from({ length: 1000 }, (_, i) => 1000000 + 10 * i);
	assert.equal(seqs.filter(holdsOut).length, 200);
});

test('parseOverrides reads level, reason and the review mark, and reports what JMdict lacks', () => {
	const { index } = fixture();
	const o = parseOverrides('# comment\n犬\tいぬ\tN2\tthe dog, for the test; teacher review 2026-11-30\n未知語\tみちご\tN1\tnone; teacher review 2026-11-30\nはし\t\tN3\tambiguous; teacher review 2026-11-30\n', index);
	assert.deepEqual([...o.levelOf], [[109, 3]]);
	assert.deepEqual(o.unmatched, ['未知語/みちご']);
	assert.deepEqual(o.ambiguous, ['はし']);
	assert.throws(() => parseOverrides('犬\tいぬ\tN2\tno mark\n', index), (err) => err instanceof PackError && /teacher review/.test(err.message));
	assert.throws(() => parseOverrides('犬\tいぬ\tN9\treason; teacher review 2026-11-30\n', index), (err) => err instanceof PackError && /N9/.test(err.message));
});

test('buildLevels: an override beats the core, the base and the estimate, and brings in a word nothing else lists', () => {
	const { index, jiten, ctx } = fixture();
	const { words } = matchWords(jiten, index);
	const base = openjlptLevels(openjlptVocab(), index);
	const core = new Map([[109, 1]]); // 犬
	const override = new Map([[109, 3], [104, 2], [115, 0]]); // 犬 over the core, 学校 over the base, 大人 (not ranked, not listed)
	const { levels, placed } = buildLevels({ words, ctx: { ...ctx, core, override, thresholds: TEST_THRESHOLDS }, base, entries: index.bySeq });
	assert.ok(forms(levels[3]).includes('犬/いぬ'));
	assert.ok(forms(levels[2]).includes('学校/がっこう'));
	assert.ok(forms(levels[0]).includes('大人/おとな'));
	assert.equal(placed.find((p) => p.entry.seq === 109).src, 'override');
	assert.equal(placed.find((p) => p.entry.seq === 113).src, 'base');
	assert.equal(placed.find((p) => p.entry.seq === 111).src, 'estimate');
});

test('deinflect undoes one ja-lemma rule and names the class of the result', () => {
	const rules = { classes: { v1: { tags: ['v1'] }, v5: { prefixes: ['v5'] } }, rules: [{ from: 'た', to: 'る', in: ['ta'], out: 'v1' }, { from: 'って', to: 'る', in: ['te'], out: 'v5' }] };
	assert.deepEqual(deinflect('疲れた', rules), [{ text: '疲れる', out: 'v1' }]);
	assert.deepEqual(deinflect('頑張って', rules), [{ text: '頑張る', out: 'v5' }]);
	assert.deepEqual(deinflect('猫', rules), []);
});

test('refineEstimates drops inflected forms of listed words and gives a compound of listed words its hardest part', () => {
	const xml = `<JMdict>
<entry><ent_seq>1</ent_seq><k_ele><keb>疲れる</keb></k_ele><r_ele><reb>つかれる</reb></r_ele><sense><pos>&v1;</pos><gloss>to tire</gloss></sense></entry>
<entry><ent_seq>2</ent_seq><k_ele><keb>疲れた</keb></k_ele><r_ele><reb>つかれた</reb></r_ele><sense><pos>&adj-f;</pos><gloss>tired</gloss></sense></entry>
<entry><ent_seq>3</ent_seq><k_ele><keb>部屋</keb></k_ele><r_ele><reb>へや</reb></r_ele><sense><pos>&n;</pos><gloss>room</gloss></sense></entry>
<entry><ent_seq>4</ent_seq><k_ele><keb>お部屋</keb></k_ele><r_ele><reb>おへや</reb></r_ele><sense><pos>&n;</pos><gloss>room</gloss></sense></entry>
<entry><ent_seq>5</ent_seq><k_ele><keb>今度</keb></k_ele><r_ele><reb>こんど</reb></r_ele><sense><pos>&n;</pos><gloss>next time</gloss></sense></entry>
<entry><ent_seq>6</ent_seq><r_ele><reb>また</reb></r_ele><sense><pos>&adv;</pos><gloss>again</gloss></sense></entry>
<entry><ent_seq>7</ent_seq><k_ele><keb>又今度</keb></k_ele><r_ele><reb>またこんど</reb></r_ele><sense><pos>&exp;</pos><misc>&uk;</misc><gloss>another time</gloss></sense></entry>
<entry><ent_seq>8</ent_seq><k_ele><keb>猫</keb></k_ele><r_ele><reb>ねこ</reb></r_ele><sense><pos>&n;</pos><gloss>cat</gloss></sense></entry>
<entry><ent_seq>9</ent_seq><k_ele><keb>猫手</keb></k_ele><r_ele><reb>ねこて</reb></r_ele><sense><pos>&n;</pos><gloss>cat paw</gloss></sense></entry>
<entry><ent_seq>10</ent_seq><k_ele><keb>手</keb></k_ele><r_ele><reb>て</reb></r_ele><sense><pos>&n;</pos><gloss>hand</gloss></sense></entry>
</JMdict>`;
	const index = jmdictIndex(parseJMdict(xml));
	const e = (seq) => index.bySeq.get(seq);
	const rules = { classes: { v1: { tags: ['v1'] } }, rules: [{ from: 'た', to: 'る', in: ['ta'], out: 'v1' }] };
	const placed = [
		{ entry: e(1), level: 0, src: 'base' },
		{ entry: e(3), level: 0, src: 'base' },
		{ entry: e(5), level: 1, src: 'base' },
		{ entry: e(6), level: 0, src: 'core' },
		{ entry: e(8), level: 2, src: 'estimate' },
		{ entry: e(2), level: 2, src: 'estimate' }, // 疲れた: 疲れる is listed → dropped
		{ entry: e(4), level: 4, src: 'estimate' }, // お部屋: お + 部屋 → ≈ N5
		{ entry: e(7), level: 4, src: 'estimate' }, // またこんど: また + 今度 → ≈ N4
		{ entry: e(10), level: 0, src: 'base' },
		{ entry: e(9), level: 4, src: 'estimate' } // 猫手: two one-letter words, not split
	];
	const r = refineEstimates({ placed, index, rules });
	assert.deepEqual(r.dropped.map((d) => [d.entry.seq, d.lemma]), [[2, '疲れる']]);
	assert.deepEqual(r.compounds.map((c) => [c.entry.seq, c.level, c.parts]), [[4, 0, ['お', '部屋']], [7, 1, ['また', 'こんど']]]);
	const levelOf = new Map(r.placed.map((p) => [p.entry.seq, p.level]));
	assert.equal(levelOf.has(2), false);
	assert.equal(levelOf.get(4), 0);
	assert.equal(levelOf.get(7), 1);
	assert.equal(levelOf.get(9), 4);
	assert.equal(levelOf.get(8), 2);
});

test('buildLevels with a base list: the core first, then the base levels, the estimate for the rest', () => {
	const { index, jiten, ctx } = fixture();
	const { words } = matchWords(jiten, index);
	const base = openjlptLevels(openjlptVocab(), index);
	const core = new Map([[109, 1]]); // 犬: the core says ≈ N4, the base ≈ N5: the core wins
	const { levels, fromBase } = buildLevels({ words, ctx: { ...ctx, core, thresholds: TEST_THRESHOLDS }, base, entries: index.bySeq });
	assert.deepEqual(forms(levels[0]), ['此れ/これ', '学校/がっこう']);
	assert.deepEqual(forms(levels[1]), ['為る/する', '日本/にほん', 'テレビ', '風/かぜ', '食べる/たべる', '犬/いぬ', '勉強/べんきょう', '風/ふう']);
	assert.deepEqual(forms(levels[2]), ['猫/ねこ', '箸/はし', '銀行/ぎんこう']); // 箸 beyond R1 but in the base list
	assert.deepEqual(forms(levels[3]), ['鳥/とり']);
	assert.deepEqual(forms(levels[4]), ['橋/はし']);
	assert.equal(fromBase, 5);
});

test('fitThresholds with a base list fits R1 on the whole list, base words included', () => {
	const { index, jiten, ctx } = fixture();
	const { words } = matchWords(jiten, index);
	const base = openjlptLevels(openjlptVocab(), index);
	const without = fitThresholds({ words, ctx, targets: [4, 8, 10, 12, 14] });
	const withBase = fitThresholds({ words, ctx, base, targets: [4, 8, 10, 12, 14] });
	// The rank cuts R5–R2 do not depend on the base. 箸 (15) and 鳥 (14) are in by the base, so R1 drops from
	// 14 to 13, as low as it goes (R2): the whole list then holds 15 words.
	assert.deepEqual({ ...withBase.thresholds, R1: 0 }, { ...without.thresholds, R1: 0 });
	assert.equal(without.thresholds.R1, 14);
	assert.equal(withBase.thresholds.R1, 13);
	assert.equal(withBase.cumulative[4], 15);
});

test('calibrateWithBase fits R5–R2 on 80 % and reports train and held-out agreement for the fitted and the shipped cuts', () => {
	const { index, jiten, ctx } = fixture();
	const { words } = matchWords(jiten, index);
	const base = openjlptLevels(openjlptVocab(), index);
	const a = calibrateWithBase({ words, ctx, base, shipped: TEST_THRESHOLDS });
	const b = calibrateWithBase({ words, ctx, base, shipped: TEST_THRESHOLDS });
	assert.deepEqual(a, b);
	// The base words Jiten ranks: held out 学校 犬 風ふう (seq 104–109), training 勉強 箸 鳥 (110–114).
	assert.equal(a.holdout.words, 3);
	assert.equal(a.train.words, 3);
	assert.equal(a.shipped.holdout.words, 3);
	assert.equal(a.shipped.train.words, 3);
	assert.equal(a.holdout.perLevel.length, 5);
	assert.ok(a.thresholds.R5 <= a.thresholds.R4 && a.thresholds.R4 <= a.thresholds.R3 && a.thresholds.R3 <= a.thresholds.R2 && a.thresholds.R2 <= a.thresholds.R1);
	// R1 is not searched: it keeps the size fit on the whole list.
	assert.equal(a.thresholds.R1, fitThresholds({ words, ctx, base }).thresholds.R1);
});

// ---- the CLI

function packsDir({ jiten = true } = {}) {
	const root = mkdtempSync(join(tmpdir(), 'jlpt-words-'));
	dirs.push(root);
	const put = (rel, data) => {
		mkdirSync(join(root, rel, '..'), { recursive: true });
		writeFileSync(join(root, rel), data);
	};
	if (jiten) {
		put('jiten-frequency/freq.csv.gz', gzipSync(Buffer.from(JITEN)));
		put('jiten-frequency/LICENSE', 'CC BY-SA 4.0 legal code\n');
		put('jiten-frequency/manifest.json', JSON.stringify({ id: 'jiten-frequency', version: '2026-11-12' }));
	}
	put('jmdict/jmdict.xml.gz', gzipSync(Buffer.from(JMDICT)));
	put('jmdict/LICENSE', 'CC BY-SA 4.0 legal code\n');
	put('jmdict/manifest.json', JSON.stringify({ id: 'jmdict', version: '2026-11-11' }));
	put('jlpt-kanji/levels.json', JSON.stringify(KANJI));
	put('jlpt-kanji/LICENSE', 'CC BY-SA 4.0 legal code\n');
	put('jlpt-kanji/manifest.json', JSON.stringify({ id: 'jlpt-kanji', version: 'openjlpt@0d1d341+kanjidic2@2026-11-11' }));
	put('joyo-grades/levels.json', JSON.stringify(JOYO));
	put('joyo-grades/manifest.json', JSON.stringify({ id: 'joyo-grades', version: 'kanjidic2@2026-11-11' }));
	put('lists/core.tsv', 'N5\t学校\tがっこう\nN4\t大人\tおとな\n');
	put('lists/grammar.tsv', 'なんです\n');
	put('lists/anchors.tsv', '学校\tがっこう\tN5\n');
	put('lists/floor.tsv', '食べる\tたべる\tN3\n');
	put('lists/junk.tsv', '寇する\tこうする\n');
	put('lists/overrides.tsv', '犬\tいぬ\tN2\ta test override; teacher review 2026-11-30\n');
	put('ja-lemma/rules.json', JSON.stringify({ classes: { v1: { tags: ['v1'] } }, rules: [{ from: 'た', to: 'る', in: ['ta'], out: 'v1' }] }));
	for (const [n, list] of Object.entries(OPENJLPT)) put(`openjlpt/data/json/vocab/${n}.json`, JSON.stringify(list, null, 2));
	for (const n of ['n5', 'n4', 'n3', 'n2', 'n1']) put(`openjlpt/data/json/kanji/${n}.json`, '[]');
	put('openjlpt/LICENSE', 'CC BY-SA 4.0 legal code\n');
	return root;
}

const PACK_FILES = ['manifest.json', 'levels.json', 'LICENSE', 'ATTRIBUTION.md', 'UNMATCHED.tsv'];

test('the CLI writes the pack byte for byte the same on a re-run', () => {
	const packs = packsDir();
	const run = (out) => {
		const res = spawnSync(process.execPath, [script, '--packs', packs, '--lists', join(packs, 'lists'), '--openjlpt', join(packs, 'openjlpt'), '--out', out], { encoding: 'utf8' });
		assert.equal(res.status, 0, res.stderr);
		return PACK_FILES.map((f) => readFileSync(join(out, 'jlpt-words', f), 'utf8'));
	};
	const a = run(join(packs, 'a'));
	const b = run(join(packs, 'b'));
	assert.deepEqual(a, b);
	const manifest = JSON.parse(a[0]);
	assert.equal(manifest.id, 'jlpt-words');
	assert.equal(manifest.name, 'JLPT words (approximate)');
	assert.equal(manifest.type, 'levels');
	assert.equal(manifest.license, 'CC BY-SA 4.0');
	assert.equal(manifest.notice, JLPT_WORDS_NOTICE);
	assert.match(manifest.version, /\+openjlpt@0d1d341/);
	assert.match(manifest.attribution, /Jonathan Waller's JLPT Resources \(tanos\.co\.uk\), CC BY, https:\/\/web\.archive\.org\/web\/20251114165345\/https:\/\/www\.tanos\.co\.uk\/jlpt\/sharing\//);
	assert.match(manifest.attribution, /OpenJLPT \(CC BY-SA 4\.0\), https:\/\/github\.com\/evanclan\/OpenJLPT/);
	const lv = JSON.parse(a[1]);
	assert.equal(lv.unit, 'word');
	assert.deepEqual(names(lv.levels), LEVEL_NAMES);
	assert.ok(lv.levels[3].entries.some((e) => e.form === '犬'), 'lists/overrides.tsv puts 犬 at ≈ N2');
	assert.equal(a[2], 'CC BY-SA 4.0 legal code\n'); // JMdict's, Jiten's and OpenJLPT's licence
	assert.deepEqual(readdirSync(join(packs, 'a', 'jlpt-words')).sort(), [...PACK_FILES].sort()); // no kanjiapi.dev notice left
	assert.match(a[3], /No official JLPT vocabulary list has been published since 2010/);
	assert.match(a[3], /https:\/\/web\.archive\.org\/web\/20251114165345\/https:\/\/www\.tanos\.co\.uk\//);
	assert.doesNotMatch(a[3], /kanjiapi/);
	assert.doesNotMatch(manifest.attribution, /kanjiapi/);
	// UNMATCHED.tsv: the Jiten ranks within the cut and the Waller words JMdict lacks or cannot tell apart.
	assert.equal(a[4], 'source\tkey\tterms\njiten\t5\tんだ\nwaller\tN3\t未知語/みちご\nwaller\tN1\tはし/はし (ambiguous)\n');
});

test('the CLI fails clearly without the Jiten pack and writes nothing', () => {
	const packs = packsDir({ jiten: false });
	const res = spawnSync(process.execPath, [script, '--packs', packs, '--lists', join(packs, 'lists'), '--openjlpt', join(packs, 'openjlpt'), '--out', join(packs, 'out')], { encoding: 'utf8' });
	assert.equal(res.status, 1);
	assert.match(res.stderr, /jiten-frequency/);
	assert.equal(existsSync(join(packs, 'out')), false);
});

test('the CLI writes no pack without OpenJLPT: the shipped levels are Waller\'s', () => {
	const packs = packsDir();
	const res = spawnSync(process.execPath, [script, '--packs', packs, '--lists', join(packs, 'lists'), '--out', join(packs, 'out')], { encoding: 'utf8' });
	assert.equal(res.status, 1);
	assert.match(res.stderr, /--openjlpt/);
	assert.equal(existsSync(join(packs, 'out')), false);
});

test('the notice credits Waller, OpenJLPT and the estimate\'s inputs in the notice mini-markup', () => {
	assert.match(JLPT_WORDS_NOTICE, /^The JLPT word levels are approximate: no official JLPT vocabulary list has been published since 2010\./);
	for (const link of [
		"[Jonathan Waller's JLPT Resources](https://web.archive.org/web/20251114165345/https://www.tanos.co.uk/jlpt/sharing/)",
		'[OpenJLPT](https://github.com/evanclan/OpenJLPT)',
		'(https://jiten.moe/frequency-dictionaries)',
		'(https://www.edrdg.org/wiki/index.php/JMdict-EDICT_Dictionary_Project)'
	]) {
		assert.ok(JLPT_WORDS_NOTICE.includes(link), link);
	}
	assert.doesNotMatch(JLPT_WORDS_NOTICE, /kanjiapi/);
	assert.ok(Buffer.byteLength(JLPT_WORDS_NOTICE) <= 4000);
	assert.doesNotMatch(JLPT_WORDS_NOTICE, /\]\((?!https:)/);
});

// The committed pack needs OpenJLPT, which is never committed: set
// QINQIN_OPENJLPT to a clone at the pinned commit to run this check.
const OPENJLPT_DIR = process.env.QINQIN_OPENJLPT;
const noOpenjlpt = !OPENJLPT_DIR || !existsSync(join(OPENJLPT_DIR, 'data', 'json', 'vocab', 'n5.json'));

test('the committed pack is what the generator writes from the bundled data and OpenJLPT', { skip: noOpenjlpt && 'QINQIN_OPENJLPT is not set to an OpenJLPT clone' }, () => {
	const packs = fileURLToPath(new URL('../plugins/data', import.meta.url));
	const out = mkdtempSync(join(tmpdir(), 'jlpt-words-bundled-'));
	dirs.push(out);
	const res = spawnSync(process.execPath, [script, '--packs', packs, '--openjlpt', OPENJLPT_DIR, '--out', out], { encoding: 'utf8' });
	assert.equal(res.status, 0, res.stderr);
	for (const f of PACK_FILES) {
		assert.equal(readFileSync(join(out, 'jlpt-words', f), 'utf8'), readFileSync(join(packs, 'jlpt-words', f), 'utf8'), `${f} differs: re-run node scripts/prepare-jlpt-words.mjs --openjlpt <dir>`);
	}
	assert.match(res.stdout, new RegExp(`thresholds: R5 ${THRESHOLDS.R5}, R4 ${THRESHOLDS.R4}, R3 ${THRESHOLDS.R3}, R2 ${THRESHOLDS.R2}, R1 ${THRESHOLDS.R1}`));
});

test('the shipped cuts are the calibration --calibrate prints', { skip: noOpenjlpt && 'QINQIN_OPENJLPT is not set to an OpenJLPT clone' }, () => {
	const packs = fileURLToPath(new URL('../plugins/data', import.meta.url));
	const fit = spawnSync(process.execPath, [script, '--calibrate', '--packs', packs, '--openjlpt', OPENJLPT_DIR], { encoding: 'utf8' });
	assert.equal(fit.status, 0, fit.stderr);
	assert.match(fit.stdout, new RegExp(`^shipped: R5 ${THRESHOLDS.R5}, R4 ${THRESHOLDS.R4}, R3 ${THRESHOLDS.R3}, R2 ${THRESHOLDS.R2}, R1 ${THRESHOLDS.R1} \\(${SHIPPED_CUTS}-fitted\\)$`, 'm'));
	assert.match(fit.stdout, new RegExp(`^${SHIPPED_CUTS}-fitted: R5 ${THRESHOLDS.R5}, R4 ${THRESHOLDS.R4}, R3 ${THRESHOLDS.R3}, R2 ${THRESHOLDS.R2}, R1 ${THRESHOLDS.R1}$`, 'm'));
});

test('the anchors hold, the core list matches JMdict, and the estimate agrees with the core without it', () => {
	const packs = fileURLToPath(new URL('../plugins/data', import.meta.url));
	const res = spawnSync(process.execPath, [script, '--calibrate', '--packs', packs], { encoding: 'utf8' });
	assert.equal(res.status, 0, res.stderr);
	// Every core word is one JMdict entry: none unmatched, none ambiguous.
	assert.match(res.stdout, /^core: \d+ words, 0 unmatched, 0 ambiguous$/m);
	// Every anchor is in the pack at its level or easier.
	const anchors = /^anchors: (\d+) of (\d+) at or under their level/m.exec(res.stdout);
	assert.ok(anchors, res.stdout);
	assert.equal(anchors[1], anchors[2], res.stdout.split('\n').filter((l) => l.startsWith('anchor miss')).join('\n'));
	// The core N5/N4 words, placed by the rules alone (the core switched off): measured 73.0 % within one
	// level on 2026-11-28. The review asked for 90 %; the rules alone reached 87.8 % before the blind teacher
	// spot check showed the non-core words far too easy, and the fix (outside the core, ≈ N4 or harder; lifts
	// stop at ≈ N3) costs this measure. The days of the week, 切手, 晴れ and the like rank 10,000–35,000 in
	// Jiten, so frequency alone cannot place them: the core does. The floor keeps it from sliding.
	// 2026-11-30 (OpenJLPT): the cuts fitted on Waller's levels are tighter and place the core at 52.2 %
	// within one level (72.9 % before); the estimate now places only the words Waller does not list, and
	// basic words come from Waller or the core, so the floor is 50 %.
	const core = /^core estimate: (\d+) words, (\d+) exact, (\d+) within one level/m.exec(res.stdout);
	assert.ok(core, res.stdout);
	assert.ok(Number(core[3]) / Number(core[1]) >= 0.5, core[0]);
});
