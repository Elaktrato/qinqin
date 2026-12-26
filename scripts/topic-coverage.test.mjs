// The shipped topic labels meet the coverage floors and are what their inputs build (#220):
//   node --test scripts/topic-coverage.test.mjs
import assert from 'node:assert/strict';
import { existsSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import { test } from 'node:test';
import { LANGS, NOT_YET, batchFiles, build, inputs, root } from './build-topic-labels.mjs';
import { report } from './topic-coverage.mjs';

test('the labels files are what the committed batches and pictures build', () => {
	const ins = inputs();
	for (const lang of LANGS) {
		const file = join(root, 'server/internal/topics/labels', `${lang}.json`);
		const text = build(lang, ins);
		// a language whose batches wait for their first answers (French, labelled by agents with run fr … --answers) has no file
		if (text === NOT_YET) {
			assert.ok(!existsSync(file), `${lang}: no answers yet, so no labels file: remove ${file}`);
			continue;
		}
		assert.equal(text, readFileSync(file, 'utf8'), `${lang}: run node scripts/build-topic-labels.mjs`);
	}
});

test('a Portuguese picture row adds no label: Portuguese labels come only from the reviewed batches (ruling P13.3)', () => {
	const map = readFileSync(join(root, 'scripts/images/openmoji/map.tsv'), 'utf8');
	assert.match(map, /\npt\t/, 'the picture map has Portuguese rows');
	assert.equal(inputs().picture('pt').size, 0);
	// Spanish too (#207): the Starter set's picture rows label no word
	assert.match(map, /\nes\t/, 'the picture map has Spanish rows');
	assert.equal(inputs().picture('es').size, 0);
	const file = JSON.parse(readFileSync(join(root, 'server/internal/topics/labels/pt.json'), 'utf8'));
	assert.deepEqual(
		file.labels.filter((l) => l.basis === 'picture').map((l) => l.key),
		[]
	);
});

test('HSK 1-4: at least 90 % of each level has a topic', () => {
	for (const r of report('zh')) assert.ok(r.share >= 0.9, `${r.level}: ${r.labelled}/${r.words}`);
});

test('≈ N5-N3: at least 85 % of each level has a topic, once jlpt-words is bundled (#219)', (t) => {
	const rows = report('ja');
	if (!rows) return t.skip('plugins/data/jlpt-words is not on this branch');
	for (const r of rows) assert.ok(r.share >= 0.85, `${r.level}: ${r.labelled}/${r.words}`);
});

test('Russian: every word of the batches (A1-B1 and the words with a picture) has a label, keyed to its ru-words entry (#723)', () => {
	const file = JSON.parse(readFileSync(join(root, 'server/internal/topics/labels/ru.json'), 'utf8'));
	const keys = new Set(file.labels.map((l) => l.key));
	const items = batchFiles('ru').flatMap((f) => JSON.parse(readFileSync(f, 'utf8')).items);
	assert.ok(items.length > 1000, `${items.length} words`);
	const missing = items.filter((it) => !keys.has(it.key)).map((it) => it.form);
	assert.deepEqual(missing, [], 'run the agent stages again for these words (scripts/topic-agents.mjs run ru …)');
	for (const l of file.labels) {
		assert.match(
			l.key,
			/^[^|]+\|(noun|verb|adjective|other)$/,
			`${l.form}: a ru-words key is <stressed form>|<part of speech>`
		);
		assert.ok(l.reading, `${l.form}: a Russian label carries its stressed form`);
		assert.equal(l.sense, undefined, `${l.form}: Russian labels are whole words`);
	}
});

test('Portuguese: every word of the batches has a label keyed to a pt-words entry of its form, and every ≈ A1 and ≈ A2 placement has one (#747)', () => {
	const file = JSON.parse(readFileSync(join(root, 'server/internal/topics/labels/pt.json'), 'utf8'));
	const keys = new Set(file.labels.map((l) => l.key));
	const batches = batchFiles('pt').map((f) => JSON.parse(readFileSync(f, 'utf8')));
	const items = batches.flatMap((b) => b.items);
	assert.ok(items.length > 2000, `${items.length} words`);
	// round 2 took these words out of every unit (both teachers: no topic at A1-B1 in Portugal)
	const none = new Set(
		batches.flatMap((b) => (b.round2 ?? []).filter((x) => !x.t?.length).map((x) => `${b.batch}/${x.i}`))
	);
	const noTopic = batches.flatMap((b) => b.items.filter((it) => none.has(`${b.batch}/${it.i}`)).map((it) => it.form));
	assert.deepEqual(
		noTopic,
		['trem'],
		'scripts/topics/pt/REVIEW.md, "Round 2", lists the words round 2 left without a topic'
	);
	const missing = items.filter((it) => !keys.has(it.key) && !noTopic.includes(it.form)).map((it) => it.form);
	assert.deepEqual(missing, [], 'run the agent stages again for these words (scripts/topic-agents.mjs run pt …)');
	for (const l of file.labels) {
		assert.ok(l.key.startsWith(`${l.form}|`), `${l.form}: a pt-words key is <headword>|<part of speech>`);
		assert.equal(l.reading, undefined, `${l.form}: pt-levels names no reading`);
		assert.equal(l.sense, undefined, `${l.form}: Portuguese labels are whole words`);
	}
	// the teachers' placements are in git (pt-levels itself is not): ≈ A1 and ≈ A2 are exactly these words
	const placed = readFileSync(join(root, 'server/tools/ptfrequency/levels-placements.tsv'), 'utf8')
		.split('\n')
		.map((l) => l.split('\t'))
		.filter((r) => r[1] === 'A1' || r[1] === 'A2')
		.map((r) => r[0]);
	assert.ok(placed.length > 1200, `${placed.length} placements`);
	const forms = new Set(file.labels.map((l) => l.form));
	// pt-words has no entry for these placements (pt-levels' report, "no word of pt-words"), so pt-levels and the
	// batches lack them; when a build has them, plan pt adds them and they leave this list
	const noEntry = ['em frente', 'grelhado', 'calções', 'melhor', 'pior', 'vários'];
	assert.deepEqual(
		placed.filter((w) => !forms.has(w)),
		noEntry,
		'every ≈ A1 and ≈ A2 word pt-words has needs a label'
	);
});

test('Korean: every word of the batches has a whole-word label keyed to its krdict entry, from the tables or the labeller, not yet reviewed (#209)', () => {
	const file = JSON.parse(readFileSync(join(root, 'server/internal/topics/labels/ko.json'), 'utf8'));
	assert.equal(file.license, 'CC-BY-SA-2.0-KR', 'labels adapted from the Basic Korean Dictionary keep its licence');
	const keys = new Set(file.labels.map((l) => l.key));
	const items = batchFiles('ko').flatMap((f) => JSON.parse(readFileSync(f, 'utf8')).items);
	assert.ok(items.length > 10000, `${items.length} words`);
	assert.deepEqual(
		items.filter((it) => !keys.has(it.key)).map((it) => it.form),
		[],
		'give these words an answer in the batch (scripts/topic-agents.mjs run ko suggest …)'
	);
	for (const l of file.labels) {
		assert.match(l.key, /^krdict:\d+(\/.+)?$/, `${l.form}: a ko-words key is krdict:<id>`);
		assert.equal(l.reading, undefined, `${l.form}: Korean labels carry no reading`);
		assert.equal(l.sense, undefined, `${l.form}: Korean labels are whole words`);
	}
	// until the teacher review: a file that says "reviewed" must have the teachers' answers in its batches
	const reviewed = batchFiles('ko').some((f) => JSON.parse(readFileSync(f, 'utf8')).a);
	if (!reviewed) assert.deepEqual([...new Set(file.labels.map((l) => l.review))], ['suggested']);
});

test('Spanish: every word of the batches has a label keyed to an es-words entry of its form, and every ≈ A1 and ≈ A2 placement has one (#207)', () => {
	const file = JSON.parse(readFileSync(join(root, 'server/internal/topics/labels/es.json'), 'utf8'));
	const keys = new Set(file.labels.map((l) => l.key));
	const items = batchFiles('es').flatMap((f) => JSON.parse(readFileSync(f, 'utf8')).items);
	assert.ok(items.length > 2500, `${items.length} words`);
	const missing = items.filter((it) => !keys.has(it.key)).map((it) => it.form);
	assert.deepEqual(missing, [], 'run the agent stages again for these words (scripts/topic-agents.mjs run es …)');
	for (const l of file.labels) {
		assert.ok(l.key.startsWith(`${l.form}|`), `${l.form}: an es-words key is <headword>|<part of speech>`);
		assert.equal(l.reading, undefined, `${l.form}: es-levels names no reading`);
		assert.equal(l.sense, undefined, `${l.form}: Spanish labels are whole words`);
	}
	// the teachers' placements are in git (es-levels itself is not): ≈ A1 and ≈ A2 are exactly these words
	const placed = readFileSync(join(root, 'server/tools/ptfrequency/es/levels-placements.tsv'), 'utf8')
		.split('\n')
		.filter((l) => !l.startsWith('#'))
		.map((l) => l.split('\t'))
		.filter((r) => r[1] === 'A1' || r[1] === 'A2')
		.map((r) => r[0]);
	assert.ok(placed.length > 1300, `${placed.length} placements`);
	const forms = new Set(file.labels.map((l) => l.form));
	assert.deepEqual(
		placed.filter((w) => !forms.has(w)),
		[],
		'every ≈ A1 and ≈ A2 word needs a label'
	);
});
