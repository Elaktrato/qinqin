// Tests of the topic-label generator (#220):
//   node --test scripts/topics-lib.test.mjs
// The lists, dictionaries, pictures and agent answers are small invented
// stand-ins shaped like what scripts/build-topic-labels.mjs reads.
import assert from 'node:assert/strict';
import { test } from 'node:test';
import {
	buildLabels,
	cedictSenses,
	coverage,
	decide,
	formatLabels,
	groupRows,
	groupTopics,
	jaTargets,
	koSuggest,
	koTargets,
	koTopics,
	exchangeFiles,
	overlayAnnotations,
	parseJsonLines,
	pictureTopics,
	ptPrune,
	ptRekey,
	ltTargets,
	enTargets,
	msTargets,
	ptTargets,
	ptWordInfo,
	readAnswers,
	ruTargets,
	senseRows,
	toneless,
	topicIds,
	topicsFor,
	topicsForKey,
	zhTargets
} from './topics-lib.mjs';

const LIST = { version: 1, rule: 'topics/list', topics: [{ id: 'food', scope: 'f' }, { id: 'drink', scope: 'd' }, { id: 'animals', scope: 'a' }, { id: 'work', scope: 'w' }, { id: 'function', scope: 'x' }, { id: 'feelings', scope: 'e' }] };
const IDS = topicIds(LIST);

test('topicIds reads the list and refuses a bad or repeated id', () => {
	assert.deepEqual(IDS, ['food', 'drink', 'animals', 'work', 'function', 'feelings']);
	assert.throws(() => topicIds({ topics: [{ id: 'Food' }] }), /id/);
	assert.throws(() => topicIds({ topics: [{ id: 'food' }, { id: 'food' }] }), /twice/);
});

const TABLE = [
	{ group: 'food-drink', subgroup: 'drink', topics: 'drink' },
	{ group: 'food-drink', subgroup: 'food-fruit', topics: 'food' },
	{ group: 'smileys-emotion', subgroup: '*', topics: 'feelings' },
	{ group: 'animals-nature', subgroup: 'animal-mammal', topics: 'animals' }
];

test('groupTopics maps a subgroup first, then the group wildcard, else nothing', () => {
	const of = groupTopics(TABLE, IDS);
	assert.deepEqual(of('food-drink', 'drink'), ['drink']);
	assert.deepEqual(of('smileys-emotion', 'face-smiling'), ['feelings']);
	assert.deepEqual(of('objects', 'other-object'), []);
	assert.throws(() => groupTopics([{ group: 'g', subgroup: 's', topics: 'nope' }], IDS), /nope/);
});

test('groupRows keeps only the mapped concepts, sorted, with their group and subgroup', () => {
	const om = [
		{ hexcode: '1F415', group: 'animals-nature', subgroups: 'animal-mammal' },
		{ hexcode: '1F34E', group: 'food-drink', subgroups: 'food-fruit' },
		{ hexcode: '2615', group: 'food-drink', subgroups: 'drink' }
	];
	assert.deepEqual(groupRows(om, new Set(['2615', '1F34E'])), [
		{ concept: '1F34E', group: 'food-drink', subgroup: 'food-fruit' },
		{ concept: '2615', group: 'food-drink', subgroup: 'drink' }
	]);
});

const GROUPS = [
	{ concept: '1F34E', group: 'food-drink', subgroup: 'food-fruit' },
	{ concept: '2615', group: 'food-drink', subgroup: 'drink' },
	{ concept: '1F415', group: 'animals-nature', subgroup: 'animal-mammal' },
	{ concept: '1F4BC', group: 'objects', subgroup: 'office' }
];
const MAP = [
	{ language: 'zh', target: '苹果', sense: '0', concept: '1F34E', score: '100', basis: 'manual', note: '' },
	{ language: 'zh', target: '茶', sense: '1', concept: '2615', score: '90', basis: 'name', note: '' },
	{ language: 'zh', target: '狗', sense: '1', concept: '1F415', score: '90', basis: 'name', note: '' },
	{ language: 'zh', target: '包', sense: '2', concept: '1F4BC', score: '80', basis: 'gloss', note: '' },
	{ language: 'ja', target: 'j:1', sense: '1', concept: '1F415', score: '100', basis: 'name+gloss', note: '犬' }
];

test('pictureTopics gives each mapped word the topics of its picture, per sense, for one language', () => {
	const p = pictureTopics(MAP, 'zh', GROUPS, groupTopics(TABLE, IDS));
	assert.deepEqual(p.get('苹果'), [{ sense: 0, topics: ['food'], note: '' }]);
	assert.deepEqual(p.get('茶'), [{ sense: 1, topics: ['drink'], note: '' }]);
	assert.equal(p.has('包'), false, 'an unmapped group gives no topic');
	assert.equal(p.has('j:1'), false);
});

const CEDICT = [
	'# CC-CEDICT',
	'茶 茶 [cha2] /tea/tea plant/',
	'狗 狗 [gou3] /dog/',
	'行 行 [hang2] /row/line/profession/',
	'行 行 [xing2] /to walk/to go/capable/',
	'蘋果 苹果 [ping2 guo3] /apple/'
].join('\n');

test('toneless folds marks, digits, spaces and ü', () => {
	assert.equal(toneless('bú kèqi'), 'bukeqi');
	assert.equal(toneless('bu2 ke4 qi5'), 'bukeqi');
	assert.equal(toneless('lǜ'), 'lv');
	assert.equal(toneless('lu:4'), 'lv');
});

test('cedictSenses keeps one sense per line with its pinyin, numbered from 1', () => {
	const s = cedictSenses(CEDICT);
	assert.deepEqual(s.get('行'), [
		{ n: 1, reading: 'hang2', glosses: ['row', 'line', 'profession'] },
		{ n: 2, reading: 'xing2', glosses: ['to walk', 'to go', 'capable'] }
	]);
});

const HSK = { unit: 'word', levels: [
	{ name: 'HSK 1', entries: [{ form: '茶', reading: 'chá' }, { form: '行', reading: 'xíng' }] },
	{ name: 'HSK 2', entries: [{ form: '狗', reading: 'gǒu' }, { form: '行', reading: 'háng' }] },
	{ name: 'HSK 5', entries: [{ form: '苹果', reading: 'píngguǒ' }] }
] };

test('zhTargets lists HSK 1-4 words once, in list order, with their senses (matching reading first) and picture hint', () => {
	const t = zhTargets(HSK, cedictSenses(CEDICT), pictureTopics(MAP, 'zh', GROUPS, groupTopics(TABLE, IDS)), 4);
	assert.deepEqual(t.map((w) => w.key), ['茶', '行', '狗']);
	assert.deepEqual(t[0], { key: '茶', form: '茶', reading: 'chá', senses: [{ n: 1, reading: 'cha2', glosses: ['tea', 'tea plant'] }], picture: ['drink'] });
	assert.deepEqual(t[1].senses.map((s) => s.n), [2, 1], 'the senses of the listed readings, xíng first');
	assert.equal(t[1].reading, 'xíng / háng');
});

const JMDICT = [
	{ target: 'j:10', forms: ['犬', 'いぬ'], senses: [['dog']], note: '犬', common: true, rank: 10 },
	{ target: 'j:20', forms: ['は'], senses: [['topic marker particle']], note: 'は', common: true, rank: 20 },
	{ target: 'j:21', forms: ['歯', 'は'], senses: [['tooth']], note: '歯', common: true, rank: 21 },
	{ target: 'j:30', forms: ['行く', '行く', 'いく', 'ゆく'], senses: [['to go'], ['to proceed'], ['to die']], note: '行く', common: true, rank: 30 }
];
const JLPT = { unit: 'word', levels: [
	{ name: '≈ N5', entries: [{ form: '犬', reading: 'いぬ' }, 'は', { form: '行く', reading: 'いく' }] },
	{ name: '≈ N4', entries: [{ form: '歯', reading: 'は' }, { form: '無い字', reading: 'ないじ' }] },
	{ name: '≈ N2', entries: [{ form: '猫', reading: 'ねこ' }] }
] };

test('jaTargets resolves each listed word to a JMdict entry (kana words to a kana-only entry) and keeps the rest unresolved', () => {
	const t = jaTargets(JLPT, JMDICT, new Map([['j:10', [{ sense: 1, topics: ['animals'] }]]]), ['≈ N5', '≈ N4', '≈ N3']);
	assert.deepEqual(t.map((w) => [w.form, w.reading, w.key]), [
		['犬', 'いぬ', 'j:10'],
		['は', undefined, 'j:20'],
		['行く', 'いく', 'j:30'],
		['歯', 'は', 'j:21'],
		['無い字', 'ないじ', '']
	]);
	assert.deepEqual(t[0].picture, ['animals']);
	assert.deepEqual(t[2].senses.map((s) => s.n), [1, 2, 3]);
});

test('parseJsonLines reads one object per line and skips fences and prose', () => {
	assert.deepEqual(parseJsonLines('```json\n{"i":1,"t":["food"]}\nnote\n{"i":2,"v":"ok"}\n```'), [{ i: 1, t: ['food'] }, { i: 2, v: 'ok' }]);
});

test('readAnswers keys answers by item, keeps only known topics and refuses an answer without any', () => {
	const a = readAnswers([{ i: 1, t: ['food', 'bogus', 'food'] }, { i: 2, t: [] }, { i: 3, v: 'ok' }, { i: 4, t: ['work'], s: { 2: ['animals'], x: ['food'] } }], IDS);
	assert.deepEqual(a.get(1), { t: ['food'] });
	assert.equal(a.has(2), false);
	assert.deepEqual(a.get(3), { ok: true });
	assert.deepEqual(a.get(4), { t: ['work'], s: { 2: ['animals'] } });
});

test('decide: two confirmations keep the suggestion', () => {
	const d = decide({ t: ['food'] }, { a: { ok: true }, b: { ok: true } });
	assert.deepEqual(d, { t: ['food'], confidence: 0.95, review: 'confirmed', note: '' });
});

test('decide: the same change by both teachers is applied', () => {
	const d = decide({ t: ['food'] }, { a: { t: ['drink'], n: 'a drink' }, b: { t: ['drink'], n: 'tea is a drink' } });
	assert.deepEqual(d, { t: ['drink'], confidence: 0.9, review: 'changed', note: 'a drink | tea is a drink' });
});

test('decide: a disagreement goes to the adjudicator; it picks a version or writes its own', () => {
	const picked = decide({ t: ['food'] }, { a: { ok: true }, b: { t: ['drink'], n: 'b' }, c: { t: ['drink'], n: 'c' } });
	assert.deepEqual(picked, { t: ['drink'], confidence: 0.8, review: 'adjudicated', note: 'b | c' });
	const own = decide({ t: ['food'] }, { a: { ok: true }, b: { t: ['drink'] }, c: { t: ['drink', 'food'], n: 'both' } });
	assert.equal(own.confidence, 0.7);
	assert.deepEqual(own.t, ['drink', 'food']);
});

test('decide: a disagreement without an adjudication keeps the suggestion at low confidence', () => {
	const d = decide({ t: ['food'] }, { a: { ok: true }, b: { t: ['drink'], n: 'b' } });
	assert.deepEqual(d, { t: ['food'], confidence: 0.5, review: 'disputed', note: 'b' });
});

test('decide: sense topics take part in the comparison', () => {
	const d = decide({ t: ['work'], s: { 2: ['movement'] } }, { a: { ok: true }, b: { t: ['work'], s: { 2: ['movement'] } } });
	assert.equal(d.review, 'confirmed');
});

const BATCH = {
	language: 'zh',
	batch: 1,
	reviewers: { suggest: 'zh-suggester', a: 'zh-teacher-1', b: 'zh-teacher-2', c: 'zh-teacher-3' },
	items: [{ i: 1, key: '茶', form: '茶', reading: 'chá' }, { i: 2, key: '行', form: '行', reading: 'xíng / háng' }, { i: 3, key: '狗', form: '狗' }],
	suggest: [{ i: 1, t: ['drink'] }, { i: 2, t: ['movement'], s: { 1: ['work'] } }, { i: 3, t: ['animals'] }],
	a: [{ i: 1, v: 'ok' }, { i: 2, v: 'ok' }, { i: 3, v: 'ok' }],
	b: [{ i: 1, v: 'ok' }, { i: 2, v: 'change', t: ['movement', 'qualities'], s: { 1: ['work'] }, n: 'also capable' }, { i: 3, v: 'ok' }],
	c: [{ i: 2, t: ['movement'], s: { 1: ['work'] }, n: 'keep' }]
};
const IDS2 = [...IDS, 'movement', 'qualities'];

test('buildLabels: words first in list order, sense rows after their word, then picture-only words; deterministic', () => {
	const picture = pictureTopics(MAP, 'zh', GROUPS, groupTopics(TABLE, IDS));
	const meta = { attribution: 'A', reviewers: [{ id: 'zh-teacher-1', role: 'r' }] };
	const file = buildLabels('zh', [BATCH], picture, IDS2, meta);
	assert.equal(file.version, 1);
	assert.equal(file.license, 'CC-BY-SA-4.0');
	assert.deepEqual(file.labels.map((l) => [l.key, l.sense ?? 0, l.topics.join(','), l.review, l.confidence]), [
		['茶', 0, 'drink', 'confirmed', 0.95],
		['行', 0, 'movement', 'adjudicated', 0.8],
		['行', 1, 'work', 'adjudicated', 0.8],
		['狗', 0, 'animals', 'confirmed', 0.95],
		['苹果', 0, 'food', 'picture', 0.6]
	]);
	assert.deepEqual(file.labels[1].by, ['zh-teacher-1', 'zh-teacher-2', 'zh-teacher-3']);
	assert.equal(file.labels[1].note, 'also capable | keep');
	assert.equal(file.labels[4].basis, 'picture');
	assert.ok(file.labels.every((l) => l.reading === undefined), 'Chinese labels carry no reading');
	assert.equal(formatLabels(file), formatLabels(buildLabels('zh', [BATCH], picture, IDS2, meta)));
});

test('formatLabels writes one label per line so a change is a one-line diff', () => {
	const text = formatLabels({ version: 1, language: 'zh', labels: [{ key: 'a', form: 'a', topics: ['food'] }, { key: 'b', form: 'b', topics: ['drink'] }] });
	const lines = text.split('\n');
	assert.ok(lines.includes('  {"key":"a","form":"a","topics":["food"]},'));
	assert.ok(lines.includes('  {"key":"b","form":"b","topics":["drink"]}'));
	assert.deepEqual(JSON.parse(text).labels.length, 2);
});

const FILE = { labels: [
	{ key: '茶', form: '茶', topics: ['drink'] },
	{ key: '行', form: '行', topics: ['movement'] },
	{ key: '行', form: '行', sense: 1, topics: ['work'] },
	{ key: 'j:20', form: 'は', topics: ['function'] },
	{ key: 'j:21', form: '歯', reading: 'は', topics: ['body'] }
] };

test('topicsFor: the word row first, then sense rows; form plus reading; a kana word also by reading', () => {
	assert.deepEqual(topicsFor(FILE, { form: '行' }), ['movement', 'work']);
	assert.deepEqual(topicsFor(FILE, { form: '歯', reading: 'は' }), ['body']);
	assert.deepEqual(topicsFor(FILE, { form: 'は' }), ['function']);
	assert.deepEqual(topicsFor(FILE, { form: '歯', reading: 'し' }), []);
	assert.deepEqual(topicsFor({ labels: [{ key: 'j:21', form: '歯', reading: 'は', topics: ['body'] }] }, { form: 'は' }), ['body']);
});

test('coverage counts the share of each level with a topic', () => {
	const levels = { levels: [{ name: 'HSK 1', entries: [{ form: '茶' }, { form: '行' }, { form: '无' }, { form: '无2' }] }, { name: 'HSK 2', entries: ['歯'] }] };
	assert.deepEqual(coverage(levels, FILE), [
		{ level: 'HSK 1', words: 4, labelled: 2, share: 0.5, missing: ['无', '无2'] },
		{ level: 'HSK 2', words: 1, labelled: 1, share: 1, missing: [] }
	]);
});

test('buildLabels: the sense check keeps only the sense rows it names and says which went', () => {
	const batch = { ...BATCH, reviewers: { ...BATCH.reviewers, d: 'zh-teacher-3' }, d: [{ i: 2, keep: [] }] };
	const file = buildLabels('zh', [batch], new Map(), IDS2, { attribution: 'A', reviewers: [] });
	const rows = file.labels.filter((l) => l.form === '行');
	assert.deepEqual(rows.map((l) => l.sense ?? 0), [0]);
	assert.deepEqual(rows[0].by, ['zh-teacher-1', 'zh-teacher-2', 'zh-teacher-3']);
	assert.match(rows[0].note, /sense check: sense 1 dropped/);
	const kept = buildLabels('zh', [{ ...batch, d: [{ i: 2, keep: [1] }] }], new Map(), IDS2, { attribution: 'A', reviewers: [] });
	assert.deepEqual(kept.labels.filter((l) => l.form === '行').map((l) => l.sense ?? 0), [0, 1]);
});

// Russian (#723): ru-words entries in dictionary order (the server resolves a level row to the first entry of its
// written form), the OpenRussian meanings per language, and ru-levels rows.
const RU_WORDS = [
	{ written: 'писать', key: 'писа́ть|verb', pos: ['verb'], readings: [{ type: 'stress', value: 'писа́ть' }] },
	{ written: 'писать', key: 'пи́сать|verb', pos: ['verb'], readings: [{ type: 'stress', value: 'пи́сать' }] },
	{ written: 'чай', key: 'чай|noun', pos: ['noun'], readings: [{ type: 'stress', value: 'чай' }] },
	{ written: 'яблоко', key: 'я́блоко|noun', pos: ['noun'], readings: [{ type: 'stress', value: 'я́блоко' }] },
	{ written: 'собака', key: 'соба́ка|noun', pos: ['noun'], readings: [{ type: 'stress', value: 'соба́ка' }] },
	{ written: 'ёж', key: 'ёж|noun', pos: ['noun'], readings: [{ type: 'stress', value: 'ёж' }] }
];
const RU_GLOSSES = {
	en: new Map([['писа́ть|verb', [['to write']]], ['чай|noun', [['tea']]], ['соба́ка|noun', [['dog']]], ['ёж|noun', [['hedgehog']]]]),
	de: new Map([['писа́ть|verb', [['schreiben']]], ['я́блоко|noun', [['Apfel']]], ['чай|noun', [['Tee']]]])
};
const RU_LEVELS = { unit: 'word', levels: [
	{ name: 'A1', entries: [{ form: 'чай', reading: 'чай' }] },
	{ name: 'A2', entries: [{ form: 'писать', reading: 'писа́ть' }, { form: 'нет-такого', reading: 'нет-тако́го' }] },
	{ name: 'B1', entries: [{ form: 'писать', reading: 'пи́сать' }, { form: 'яблоко', reading: 'я́блоко' }] },
	{ name: 'B2', entries: [{ form: 'собака', reading: 'соба́ка' }, { form: 'ёж', reading: 'ёж' }] }
] };

test('ruTargets: A1-B1 rows resolved to the first ru-words entry of their form, once per entry, then the other levels\' words with a picture', () => {
	const picture = new Map([['соба́ка|noun', [{ sense: 1, topics: ['animals'] }]], ['чай|noun', [{ sense: 1, topics: ['drink'] }]]]);
	const t = ruTargets(RU_LEVELS, RU_WORDS, RU_GLOSSES, picture, ['A1', 'A2', 'B1']);
	assert.deepEqual(t.map((w) => [w.key, w.form, w.reading]), [
		['чай|noun', 'чай', 'чай'],
		['писа́ть|verb', 'писать', 'писа́ть'],
		['я́блоко|noun', 'яблоко', 'я́блоко'],
		['соба́ка|noun', 'собака', 'соба́ка']
	], 'the twin пи́сать is the same card as писа́ть; ёж (B2) has no picture; a row naming no word is left out');
	assert.deepEqual(t[0], { key: 'чай|noun', form: 'чай', reading: 'чай', pos: 'noun', senses: [{ n: 1, glosses: ['tea'] }], de: [{ n: 1, glosses: ['Tee'] }], picture: ['drink'] });
	assert.deepEqual(t[2].senses, [], 'no English meaning: the German ones are still shown');
	assert.deepEqual(t[2].de, [{ n: 1, glosses: ['Apfel'] }]);
});

test('senseRows: Russian labels are whole words (its senses differ by meaning pack)', () => {
	assert.equal(senseRows('zh'), true);
	assert.equal(senseRows('ja'), true);
	assert.equal(senseRows('ru'), false);
	assert.equal(senseRows('de'), false);
});

test('readAnswers drops sense entries when the language has no sense rows; buildLabels writes no sense row for Russian', () => {
	const a = readAnswers([{ i: 1, t: ['work'], s: { 2: ['animals'] } }], IDS, { senses: false });
	assert.deepEqual(a.get(1), { t: ['work'] });
	const batch = {
		language: 'ru',
		batch: 1,
		reviewers: { suggest: 'ru-labeller', a: 'ru-teacher-1', b: 'ru-teacher-2', c: 'ru-adjudicator' },
		items: [{ i: 1, key: 'чай|noun', form: 'чай', reading: 'чай' }],
		suggest: [{ i: 1, t: ['drink'], s: { 1: ['food'] } }],
		a: [{ i: 1, v: 'ok' }],
		b: [{ i: 1, v: 'ok' }]
	};
	const file = buildLabels('ru', [batch], new Map(), IDS, { attribution: 'A', reviewers: [] });
	assert.deepEqual(file.labels, [
		{ key: 'чай|noun', form: 'чай', reading: 'чай', topics: ['drink'], confidence: 0.95, basis: 'agent', review: 'confirmed', by: ['ru-teacher-1', 'ru-teacher-2'] }
	]);
});

test('topicsForKey and coverage by key: a level row counts through the entry it resolves to', () => {
	const file = { labels: [{ key: 'писа́ть|verb', form: 'писать', reading: 'писа́ть', topics: ['communication'] }] };
	assert.deepEqual(topicsForKey(file, 'писа́ть|verb'), ['communication']);
	const keyOf = (e) => RU_WORDS.find((w) => w.written === e.form)?.key ?? '';
	const levels = { levels: [{ name: 'B1', entries: [{ form: 'писать', reading: 'пи́сать' }, { form: 'яблоко', reading: 'я́блоко' }] }] };
	assert.deepEqual(coverage(levels, file, keyOf), [{ level: 'B1', words: 2, labelled: 1, share: 0.5, missing: ['яблоко'] }]);
});

// Portuguese (#747): pt-words entries in dictionary order (a level row resolves to the first entry of its written form),
// English Wiktionary's meanings, and pt-levels rows (level names "≈ A1" …, no readings).
const PT_WORDS = [
	{ written: 'colher', key: 'colher|verb', pos: ['verb'] },
	{ written: 'colher', key: 'colher|noun', pos: ['noun'] },
	{ written: 'pão', key: 'pão|noun', pos: ['noun'] },
	{ written: 'cão', key: 'cão|noun', pos: ['noun'] },
	{ written: 'sede', key: 'sede|noun|2', pos: ['noun'] },
	{ written: 'sede', key: 'sede|noun', pos: ['noun'] },
	{ written: 'gato', key: 'gato|noun', pos: ['noun'] }
];
const PT_GLOSSES = new Map([['pão|noun', [['bread']]], ['cão|noun', [['dog']]], ['colher|verb', [['to pick'], ['to gather']]]]);
const PT_LEVELS = { unit: 'word', levels: [
	{ name: '≈ A1', entries: [{ form: 'pão', reading: '' }, { form: 'colher', reading: '' }] },
	{ name: '≈ A2', entries: [{ form: 'sede', reading: '' }, { form: 'nenhuma-palavra', reading: '' }] },
	{ name: '≈ B1', entries: [{ form: 'pão', reading: '' }] },
	{ name: '≈ B2', entries: [{ form: 'cão', reading: '' }, { form: 'gato', reading: '' }] }
] };

test('ptWordInfo: a built pt-words resolves each form to its first entry, with that entry\'s English meanings', () => {
	const info = ptWordInfo(PT_WORDS, PT_GLOSSES);
	assert.deepEqual(info.get('colher'), { key: 'colher|verb', pos: 'verb', senses: [['to pick'], ['to gather']] });
	assert.deepEqual(info.get('sede'), { key: 'sede|noun|2', pos: 'noun', senses: [] }, 'a numbered homograph key is kept as the build writes it');
});

test('ptTargets: the forms of ≈ A1-≈ B1 once, in list order, then the other levels\' forms with a picture; unknown forms left out', () => {
	const picture = new Map([['cão', [{ sense: 1, topics: ['animals'] }]], ['pão', [{ sense: 1, topics: ['food'] }]]]);
	const t = ptTargets(PT_LEVELS, ptWordInfo(PT_WORDS, PT_GLOSSES), picture, ['≈ A1', '≈ A2', '≈ B1']);
	assert.deepEqual(t.map((w) => [w.key, w.form]), [
		['pão|noun', 'pão'],
		['colher|verb', 'colher'],
		['sede|noun|2', 'sede'],
		['cão|noun', 'cão']
	], 'pão once; nenhuma-palavra names no word; gato (≈ B2) has no picture');
	assert.deepEqual(t[0], { key: 'pão|noun', form: 'pão', pos: 'noun', senses: [{ n: 1, glosses: ['bread'] }], picture: ['food'] });
});

test('ptRekey: items take the key of the entry their form resolves to in another build; the changes and the forms no entry has are reported', () => {
	const items = [
		{ i: 1, key: 'colher|noun', form: 'colher' },
		{ i: 2, key: 'pão|noun', form: 'pão', picture: ['food'] },
		{ i: 3, key: 'bom dia|phrase', form: 'bom dia' }
	];
	const r = ptRekey(items, ptWordInfo(PT_WORDS, PT_GLOSSES));
	assert.deepEqual(r.items, [
		{ i: 1, key: 'colher|verb', form: 'colher' },
		{ i: 2, key: 'pão|noun', form: 'pão', picture: ['food'] },
		{ i: 3, key: 'bom dia|phrase', form: 'bom dia' }
	]);
	assert.deepEqual(r.changed, [{ form: 'colher', from: 'colher|noun', to: 'colher|verb' }]);
	assert.deepEqual(r.missing, ['bom dia']);
});

test('ptRekey: a lone item moves to the entry its level row names; one stays where another item of its form holds it', () => {
	const info = ptWordInfo(PT_WORDS, PT_GLOSSES);
	// the level row of sede names sede|noun|2: a map of each form to its row's entry
	const rows = new Map(info);
	rows.byKey = info.byKey;
	rows.set('sede', info.byKey.get('sede|noun|2'));
	const lone = ptRekey([{ i: 1, key: 'sede|noun', form: 'sede' }], rows, new Set(['sede|noun']));
	assert.deepEqual(lone.items, [{ i: 1, key: 'sede|noun|2', form: 'sede' }]);
	const pair = ptRekey([{ i: 1, key: 'sede|noun', form: 'sede' }], rows, new Set(['sede|noun', 'sede|noun|2']));
	assert.deepEqual(pair.items, [{ i: 1, key: 'sede|noun', form: 'sede' }]);
});

test('overlayAnnotations: CLDR\'s pt-PT names and keywords win over pt\'s (Brazilian) ones, emoji by emoji', () => {
	const pt = { '🚌': { default: ['ônibus', 'veículo'], tts: ['ônibus'] }, '🍞': { default: ['pão'], tts: ['pão'] } };
	const ptPT = { '🚌': { default: ['autocarro', 'veículo'], tts: ['autocarro'] }, '🍞': { default: ['pão', 'torrada'] } };
	assert.deepEqual(overlayAnnotations(pt, ptPT), {
		'🚌': { default: ['autocarro', 'veículo'], tts: ['autocarro'] },
		'🍞': { default: ['pão', 'torrada'], tts: ['pão'] }
	});
});

test('senseRows: Portuguese labels are whole words too; buildLabels writes them without reading or sense', () => {
	assert.equal(senseRows('pt'), false);
	const batch = {
		language: 'pt',
		batch: 1,
		reviewers: { suggest: 'pt-labeller', a: 'pt-teacher-1', b: 'pt-teacher-2', c: 'pt-adjudicator' },
		items: [{ i: 1, key: 'pão|noun', form: 'pão', picture: ['food'] }],
		suggest: [{ i: 1, t: ['food'], s: { 1: ['shopping'] } }],
		a: [{ i: 1, v: 'ok' }],
		b: [{ i: 1, v: 'ok' }]
	};
	const file = buildLabels('pt', [batch], new Map(), IDS, { attribution: 'A', reviewers: [] });
	assert.deepEqual(file.labels, [{ key: 'pão|noun', form: 'pão', topics: ['food'], confidence: 0.95, basis: 'agent', review: 'confirmed', by: ['pt-teacher-1', 'pt-teacher-2'] }]);
});

// French: fr-words entries as the romancepacks build writes them (an elided form whole, a numbered homograph), fr-levels
// rows that name their entry when the form's first entry is not the one meant.
const FR_WORDS = [
	{ written: 'livre', key: 'livre|noun', pos: ['noun'] },
	{ written: 'livre', key: 'livre|noun|2', pos: ['noun'] },
	{ written: "aujourd'hui", key: "aujourd'hui|adverb", pos: ['adverb'] },
	{ written: 'glace', key: 'glace|noun', pos: ['noun'] },
	{ written: 'pas', key: 'pas|noun', pos: ['noun'] },
	{ written: 'pas', key: 'pas|adverb', pos: ['adverb'] }
];
const FR_GLOSSES = new Map([['livre|noun', [['book']]], ['livre|noun|2', [['pound']]], ['glace|noun', [['ice'], ['ice cream'], ['mirror']]]]);
const FR_LEVELS = { unit: 'word', levels: [
	{ name: '≈ A1', entries: [{ form: 'pas', reading: '', key: 'pas|adverb' }, { form: "aujourd'hui", reading: '' }, { form: 'livre', reading: '' }] },
	{ name: '≈ A2', entries: [{ form: 'glace', reading: '' }] },
	{ name: '≈ B2', entries: [{ form: 'livre', reading: '' }] }
] };

test('French: senseRows is false; ptTargets keys each ≈ A1-≈ B1 form once to its fr-words entry, the elided form whole', () => {
	assert.equal(senseRows('fr'), false);
	const t = ptTargets(FR_LEVELS, ptWordInfo(FR_WORDS, FR_GLOSSES), new Map(), ['≈ A1', '≈ A2', '≈ B1']);
	assert.deepEqual(t.map((w) => [w.key, w.form]), [
		['pas|adverb', 'pas'],
		["aujourd'hui|adverb", "aujourd'hui"],
		['livre|noun', 'livre'],
		['glace|noun', 'glace']
	], 'the row of pas names pas|adverb; livre once (its ≈ B2 row is the same form)');
	assert.deepEqual(t[3].senses.map((s) => s.glosses[0]), ['ice', 'ice cream', 'mirror']);
});

test('French: buildLabels writes whole-word labels without reading or sense (a sense entry is dropped), two topics kept in order', () => {
	const batch = {
		language: 'fr',
		batch: 1,
		reviewers: { suggest: 'fr-labeller', a: 'fr-teacher-1', b: 'fr-teacher-2', c: 'fr-adjudicator' },
		items: [{ i: 1, key: 'glace|noun', form: 'glace' }, { i: 2, key: "aujourd'hui|adverb", form: "aujourd'hui" }],
		suggest: [{ i: 1, t: ['food', 'feelings'], s: { 3: ['work'] } }, { i: 2, t: ['function'] }],
		a: [{ i: 1, v: 'ok' }, { i: 2, v: 'ok' }],
		b: [{ i: 1, v: 'ok' }, { i: 2, v: 'ok' }]
	};
	const file = buildLabels('fr', [batch], new Map(), IDS, { attribution: 'A', reviewers: [] });
	assert.deepEqual(file.labels, [
		{ key: 'glace|noun', form: 'glace', topics: ['food', 'feelings'], confidence: 0.95, basis: 'agent', review: 'confirmed', by: ['fr-teacher-1', 'fr-teacher-2'] },
		{ key: "aujourd'hui|adverb", form: "aujourd'hui", topics: ['function'], confidence: 0.95, basis: 'agent', review: 'confirmed', by: ['fr-teacher-1', 'fr-teacher-2'] }
	]);
});

test('exchangeFiles: a stage run by hand reads every answer file of a batch in order and names the next prompt', () => {
	assert.deepEqual(exchangeFiles('/x', 'suggest', 3, []), {
		answers: [],
		prompt: '/x/prompts/suggest/003.md',
		answer: '/x/answers/suggest/003.out'
	});
	// another batch's files and other names are not this batch's answers; a retry asks again under the next number
	assert.deepEqual(exchangeFiles('/x', 'a', 3, ['003-2.out', '004.out', '003.out', '003.md', '0033.out', 'notes.txt']), {
		answers: ['/x/answers/a/003.out', '/x/answers/a/003-2.out'],
		prompt: '/x/prompts/a/003-3.md',
		answer: '/x/answers/a/003-3.out'
	});
	assert.throws(() => exchangeFiles('/x', 'e', 1, []), /stage/);
});

test('buildLabels: a round-2 entry both teachers named replaces the label, and an empty one leaves the word out (#747)', () => {
	const batch = {
		language: 'pt',
		batch: 1,
		reviewers: { suggest: 'pt-labeller', a: 'pt-teacher-1', b: 'pt-teacher-2', c: 'pt-adjudicator' },
		items: [
			{ i: 1, key: 'pão|noun', form: 'pão' },
			{ i: 2, key: 'trem|noun', form: 'trem' },
			{ i: 3, key: 'vinho|noun', form: 'vinho' }
		],
		suggest: [{ i: 1, t: ['food'] }, { i: 2, t: ['work'] }, { i: 3, t: ['food'] }],
		a: [{ i: 1, v: 'ok' }, { i: 2, v: 'ok' }, { i: 3, v: 'ok' }],
		b: [{ i: 1, v: 'ok' }, { i: 2, v: 'ok' }, { i: 3, v: 'ok' }],
		round2: [
			{ i: 2, t: [], by: ['pt-teacher-1', 'pt-teacher-2'], n: 'Brazilian' },
			{ i: 3, t: ['drink', 'food'], by: ['pt-teacher-1', 'pt-teacher-2'], n: 'a drink first' }
		]
	};
	const file = buildLabels('pt', [batch], new Map(), IDS, { attribution: 'A', reviewers: [] });
	assert.deepEqual(file.labels, [
		{ key: 'pão|noun', form: 'pão', topics: ['food'], confidence: 0.95, basis: 'agent', review: 'confirmed', by: ['pt-teacher-1', 'pt-teacher-2'] },
		{ key: 'vinho|noun', form: 'vinho', topics: ['drink', 'food'], confidence: 0.9, basis: 'agent', review: 'changed', by: ['pt-teacher-1', 'pt-teacher-2'], note: 'round 2: a drink first' }
	]);
	// a point only one teacher named counts once the adjudicator decided it
	const one = { ...batch, round2: [{ i: 3, t: ['drink'], by: ['pt-teacher-1', 'pt-adjudicator'], n: 'drink' }] };
	assert.deepEqual(buildLabels('pt', [one], new Map(), IDS, { attribution: 'A', reviewers: [] }).labels[2], {
		key: 'vinho|noun',
		form: 'vinho',
		topics: ['drink'],
		confidence: 0.8,
		basis: 'agent',
		review: 'adjudicated',
		by: ['pt-teacher-1', 'pt-teacher-2', 'pt-adjudicator'],
		note: 'round 2: drink'
	});
	assert.throws(() => buildLabels('pt', [{ ...batch, round2: [{ i: 3, t: ['drink'], by: ['pt-teacher-1'], n: 'x' }] }], new Map(), IDS, { attribution: 'A', reviewers: [] }), /round 2/);
});

test('ptPrune: the words a new build no longer lists leave the batch with their answers', () => {
	const batch = {
		language: 'pt',
		batch: 1,
		items: [
			{ i: 1, key: 'pão|noun', form: 'pão' },
			{ i: 2, key: 'jack|noun', form: 'jack' }
		],
		suggest: [{ i: 1, t: ['food'] }, { i: 2, t: ['people'] }],
		a: [{ i: 1, v: 'ok' }, { i: 2, v: 'ok' }],
		b: [{ i: 1, v: 'ok' }, { i: 2, v: 'change', t: ['work'] }],
		c: [{ i: 2, t: ['people'] }],
		round2: [{ i: 2, t: [], by: ['pt-teacher-1', 'pt-teacher-2'] }]
	};
	const r = ptPrune(batch, new Set(['pão', 'vinho']));
	assert.deepEqual(r.dropped, ['jack|noun']);
	assert.deepEqual(r.batch, {
		language: 'pt',
		batch: 1,
		items: [{ i: 1, key: 'pão|noun', form: 'pão' }],
		suggest: [{ i: 1, t: ['food'] }],
		a: [{ i: 1, v: 'ok' }],
		b: [{ i: 1, v: 'ok' }],
		c: [],
		round2: []
	});
	assert.deepEqual(ptPrune(batch, new Set(['pão', 'jack'])).dropped, []);
});

test('buildLabels: a Spanish word no teacher has read yet is the labeller’s suggestion alone (disputed, by the labeller), and the teachers who answered decide it once they have (#207)', () => {
	assert.equal(senseRows('es'), false);
	const batch = {
		language: 'es',
		batch: 1,
		reviewers: { suggest: 'es-labeller', a: 'es-teacher-1', b: 'es-teacher-2', c: 'es-adjudicator' },
		items: [
			{ i: 1, key: 'pan|noun', form: 'pan' },
			{ i: 2, key: 'zumo|noun', form: 'zumo' }
		],
		suggest: [{ i: 1, t: ['food'] }, { i: 2, t: ['drink'] }]
	};
	const file = buildLabels('es', [batch], new Map(), IDS, { attribution: 'A', reviewers: [] });
	assert.deepEqual(file.labels, [
		{ key: 'pan|noun', form: 'pan', topics: ['food'], confidence: 0.5, basis: 'agent', review: 'disputed', by: ['es-labeller'] },
		{ key: 'zumo|noun', form: 'zumo', topics: ['drink'], confidence: 0.5, basis: 'agent', review: 'disputed', by: ['es-labeller'] }
	]);
	// one teacher has answered: still disputed, but the teacher who read it is named, not the labeller
	const half = { ...batch, a: [{ i: 1, v: 'ok' }] };
	assert.deepEqual(buildLabels('es', [half], new Map(), IDS, { attribution: 'A', reviewers: [] }).labels[0].by, ['es-teacher-1']);
	const both = { ...half, b: [{ i: 1, v: 'ok' }, { i: 2, v: 'ok' }], a: [{ i: 1, v: 'ok' }, { i: 2, v: 'ok' }] };
	assert.deepEqual(
		buildLabels('es', [both], new Map(), IDS, { attribution: 'A', reviewers: [] }).labels.map((l) => [l.review, l.by]),
		[
			['confirmed', ['es-teacher-1', 'es-teacher-2']],
			['confirmed', ['es-teacher-1', 'es-teacher-2']]
		]
	);
});

test('msTargets: A1-B1 placements in level then file order, each word once, keyed by its form, four meanings at most', () => {
	const placements = '# comment\nmakan\tA2\nsaya\tA1\nrumah\tA1\nmasyarakat\tB2\nsaya\tA2\nbaca\tB1\n';
	const senses = new Map([['makan', ['to eat', 'to consume', 'to take', 'to corrode', 'to bite']]]);
	const t = msTargets(placements, senses, ['A1', 'A2', 'B1']);
	assert.deepEqual(
		t.map((w) => w.form),
		['saya', 'rumah', 'makan', 'baca']
	);
	assert.ok(t.every((w) => w.key === w.form && w.picture.length === 0));
	assert.deepEqual(
		t[2].senses.map((s) => s.n),
		[1, 2, 3, 4]
	);
	assert.deepEqual(t[0].senses, []);
});

test('ltTargets: A1-B1 placements in level then file order, one item per entry key, four meanings at most', () => {
	const placements = '# comment\nvalgyti\tvalgýti\tvalgyti|verb\tA2\naš\tàš\taš|pronoun\tA1\nir\t\tir|conjunction\tA1\nir\t\tir|particle\tA1\nvisuomenė\t\tvisuomenė|noun\tB2\naš\tàš\taš|pronoun\tA2\nskaityti\t\tskaityti|verb\tB1\n';
	const senses = new Map([['valgyti|verb', ['to eat', 'to dine', 'to consume', 'to feed', 'to bite']]]);
	const t = ltTargets(placements, senses, ['A1', 'A2', 'B1']);
	assert.deepEqual(
		t.map((w) => w.key),
		['aš|pronoun', 'ir|conjunction', 'ir|particle', 'valgyti|verb', 'skaityti|verb']
	);
	assert.deepEqual(
		t.map((w) => w.form),
		['aš', 'ir', 'ir', 'valgyti', 'skaityti']
	);
	assert.equal(t[2].pos, 'particle');
	assert.deepEqual(
		t[3].senses.map((s) => s.n),
		[1, 2, 3, 4]
	);
	assert.ok(t.every((w) => w.picture.length === 0));
	assert.deepEqual(t[0].senses, []);
});

test('enTargets: A1-B1 placements in level then file order, keyed by the first en-words entry of the form', () => {
	const placements = '# comment\neat\tA2\nbook\tA1\nsociety\tB2\nbook\tA2\nfortnight\tA1\nread\tB1\n';
	const entries = [
		{ written: 'book', key: 'book|noun' },
		{ written: 'book', key: 'book|verb' },
		{ written: 'eat', key: 'eat|verb' },
		{ written: 'read', key: 'read|verb' },
		{ written: 'society', key: 'society|noun' }
	];
	const senses = new Map([['eat|verb', ['to consume', 'to dine', 'to corrode', 'to bother', 'to absorb']]]);
	const t = enTargets(placements, entries, senses, ['A1', 'A2', 'B1']);
	assert.deepEqual(
		t.map((w) => w.key),
		['book|noun', 'eat|verb', 'read|verb']
	);
	assert.equal(t[1].pos, 'verb');
	assert.deepEqual(
		t[1].senses.map((s) => s.n),
		[1, 2, 3, 4]
	);
	assert.deepEqual(t[0].senses, []);
});

test('decide: a batch without teachers keeps the suggestion as suggested (Korean, #209)', () => {
	const d = decide({ t: ['food'], n: 'the tables give drink' }, {}, { teachers: false });
	assert.deepEqual(d, { t: ['food'], confidence: 0.4, review: 'suggested', note: 'the tables give drink' });
});

test('decide: in a batch with teachers a word no teacher answered stays disputed', () => {
	const d = decide({ t: ['food'], n: 's' }, {});
	assert.equal(d.review, 'disputed');
	assert.equal(decide({ t: ['food'] }, { a: { ok: true } }).review, 'disputed');
});

test('buildLabels: suggested only in a batch without teachers, which needs a suggest reviewer', () => {
	const items = [{ i: 1, key: 'w', form: 'w' }];
	const batch = (reviewers, extra = {}) => ({ batch: 1, items, suggest: [{ i: 1, t: ['food'] }], reviewers, ...extra });
	const ids = ['food', 'drink'];
	const meta = { attribution: 'x', reviewers: [] };
	const only = buildLabels('ko', [batch({ suggest: 'ko-labeller' })], new Map(), ids, meta).labels;
	assert.deepEqual(
		only.map((l) => [l.review, l.by]),
		[['suggested', ['ko-labeller']]]
	);
	const unanswered = buildLabels('ko', [batch({ suggest: 'l', a: 't1', b: 't2' })], new Map(), ids, meta).labels;
	assert.deepEqual(
		unanswered.map((l) => l.review),
		['disputed']
	);
	assert.throws(() => buildLabels('ko', [batch({})], new Map(), ids, meta), /no suggest reviewer/);
});

test('koTargets: beginner then intermediate entries in dictionary order, keyed by entry, with category, topic and four meanings', () => {
	const entries = [
		{ key: 'krdict:3', written: '사과', pos: ['noun'], attrs: { level: 'intermediate', category: '사회 생활 > 언어 행위' } },
		{ key: 'krdict:1', written: '사과', pos: ['noun'], attrs: { level: 'beginner', category: '식생활 > 과일', topic: '음식 주문하기' } },
		{ key: 'krdict:2', written: '가결', pos: ['noun'], attrs: { level: 'advanced' } },
		{ key: 'krdict:4/가스 요금', written: '가스 요금', pos: ['phrase'], attrs: { level: 'intermediate' } }
	];
	const glosses = new Map([['krdict:1', [['apple'], ['b'], ['c'], ['d'], ['e']]]]);
	const t = koTargets(entries, glosses);
	assert.deepEqual(
		t.map((w) => w.key),
		['krdict:1', 'krdict:3', 'krdict:4/가스 요금']
	);
	assert.deepEqual(t[0], { key: 'krdict:1', form: '사과', pos: 'noun', senses: [1, 2, 3, 4].map((n) => ({ n, glosses: [['apple'], ['b'], ['c'], ['d']][n - 1] })), picture: [], category: '식생활 > 과일', topic: '음식 주문하기' });
	assert.equal(t[2].category, undefined);
});

test('koTopics: the category row for the part of speech wins over `*`; the krdict topic only stands in for a missing category', () => {
	const ids = ['food', 'drink', 'actions', 'function', 'qualities', 'greetings'];
	const of = koTopics(
		[
			{ category: '식생활 > 과일', pos: '*', topics: 'food' },
			{ category: '개념 > 정도', pos: '*', topics: 'qualities' },
			{ category: '개념 > 정도', pos: 'adverb', topics: 'function,qualities' }
		],
		[
			{ topic: '음식 주문하기', topics: 'food,drink' },
			{ topic: '인사하기', topics: 'greetings' },
			{ topic: '한국 생활', topics: '' }
		],
		ids
	);
	assert.deepEqual(of({ form: '사과', category: '식생활 > 과일', topic: '인사하기', pos: 'noun' }), ['food']);
	assert.deepEqual(of({ form: '너무', category: '개념 > 정도', pos: 'adverb' }), ['function', 'qualities']);
	assert.deepEqual(of({ form: '심하다', category: '개념 > 정도', pos: 'adjective' }), ['qualities']);
	assert.deepEqual(of({ form: '주문', topic: '음식 주문하기', pos: 'noun' }), ['food', 'drink']);
	assert.deepEqual(of({ form: '한국', topic: '한국 생활', pos: 'noun' }), []);
	assert.deepEqual(of({ form: '-가', pos: 'affix' }), []);
	assert.throws(() => of({ form: 'x', key: 'k', category: '새 범주', pos: 'noun' }), /not in ko-categories.tsv/);
	assert.throws(() => of({ form: 'x', key: 'k', topic: '새 주제', pos: 'noun' }), /not in ko-krdict-topics.tsv/);
	assert.throws(() => koTopics([{ category: 'a', pos: '*', topics: 'sports' }], [], ids), /unknown topic sports/);
});

test('koTopics: a row naming the word wins over the part of speech and `*`; a row with no topics leaves its words to the labeller', () => {
	const ids = ['money', 'business', 'shopping', 'actions', 'numbers', 'time', 'character'];
	const of = koTopics(
		[
			{ category: '경제 행위', pos: '*', words: '', topics: 'money,business' },
			{ category: '경제 행위', pos: '*', words: '사다, 팔다', topics: 'shopping,money' },
			{ category: '경제 행위', pos: 'verb', words: '빌리다', topics: 'money,actions' },
			{ category: '태도', pos: '*', words: '', topics: '' },
			{ category: '태도', pos: 'adjective', words: '', topics: 'character' }
		],
		[],
		ids
	);
	assert.deepEqual(of({ form: '투자', category: '경제 행위', pos: 'noun' }), ['money', 'business']);
	assert.deepEqual(of({ form: '팔다', category: '경제 행위', pos: 'verb' }), ['shopping', 'money']);
	assert.deepEqual(of({ form: '빌리다', category: '경제 행위', pos: 'verb' }), ['money', 'actions']);
	assert.deepEqual(of({ form: '빌리다', category: '경제 행위', pos: 'noun' }), ['money', 'business'], 'the word row is for its part of speech only');
	assert.deepEqual(of({ form: '착하다', category: '태도', pos: 'adjective' }), ['character']);
	assert.deepEqual(of({ form: '함부로', category: '태도', pos: 'adverb' }), [], 'the labeller labels it');
	assert.throws(
		() => koTopics([{ category: 'a', pos: '*', words: 'x', topics: 'money' }, { category: 'a', pos: '*', words: 'y,x', topics: 'time' }], [], ids),
		/a \(\*, x\) twice/
	);
});

test('koSuggest: the labeller\'s own answers stand; the tables suggest for the other items; a word they leave bare has none', () => {
	const batch = {
		language: 'ko',
		batch: 1,
		reviewers: { suggest: 'ko-labeller' },
		items: [
			{ i: 1, key: 'krdict:1', form: '사과', pos: 'noun', category: 'fruit' },
			{ i: 2, key: 'krdict:2', form: '사과', pos: 'noun', category: 'speech' },
			{ i: 3, key: 'krdict:3', form: '-가', pos: 'affix' }
		],
		suggest: [{ i: 2, t: ['feelings'], n: 'the tables give work' }]
	};
	const topicOf = (it) => (it.category === 'fruit' ? ['food'] : it.category === 'speech' ? ['work'] : []);
	const full = koSuggest(batch, topicOf);
	assert.deepEqual(full.suggest, [{ i: 1, t: ['food'] }, { i: 2, t: ['feelings'], n: 'the tables give work' }]);
	assert.equal(batch.suggest.length, 1, 'the batch itself is left as it is');
	const file = buildLabels('ko', [full], new Map(), IDS, { license: 'CC-BY-SA-2.0-KR', attribution: 'A', reviewers: [] });
	assert.equal(file.license, 'CC-BY-SA-2.0-KR');
	assert.deepEqual(file.labels, [
		{ key: 'krdict:1', form: '사과', topics: ['food'], confidence: 0.4, basis: 'agent', review: 'suggested', by: ['ko-labeller'] },
		{ key: 'krdict:2', form: '사과', topics: ['feelings'], confidence: 0.4, basis: 'agent', review: 'suggested', by: ['ko-labeller'], note: 'the tables give work' }
	]);
});
