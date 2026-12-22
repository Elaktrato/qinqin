// The shipped topic labels meet the coverage floors and are what their inputs build (#220):
//   node --test scripts/topic-coverage.test.mjs
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { test } from 'node:test';
import { LANGS, batchFiles, build, inputs, root } from './build-topic-labels.mjs';
import { report } from './topic-coverage.mjs';

test('the labels files are what the committed batches and pictures build', () => {
	const ins = inputs();
	for (const lang of LANGS) {
		const have = readFileSync(join(root, 'server/internal/topics/labels', `${lang}.json`), 'utf8');
		assert.equal(build(lang, ins), have, `${lang}: run node scripts/build-topic-labels.mjs`);
	}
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
		assert.match(l.key, /^[^|]+\|(noun|verb|adjective|other)$/, `${l.form}: a ru-words key is <stressed form>|<part of speech>`);
		assert.ok(l.reading, `${l.form}: a Russian label carries its stressed form`);
		assert.equal(l.sense, undefined, `${l.form}: Russian labels are whole words`);
	}
});
