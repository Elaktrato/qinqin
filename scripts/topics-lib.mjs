// The topic-label generator's pure parts (#220): the topic list, the OpenMoji
// group -> topic table, the word lists the agents label (HSK 1-4, ≈ N5-N3, Russian A1-B1),
// the agents' answers, the review decision, the labels file and the coverage
// report. No I/O here, so scripts/topics-lib.test.mjs can test it on small
// fixtures; scripts/build-topic-labels.mjs and scripts/topic-coverage.mjs add
// the files. The format is docs/contracts/topics/README.md.

export const GROUPS_HEADER = ['concept', 'group', 'subgroup'];
export const GROUP_TOPICS_HEADER = ['group', 'subgroup', 'topics'];
export const TOPIC_ID = /^[a-z][a-z0-9]{1,23}$/;
/** Shown to the agents per sense; longer entries are cut (the label is about the common senses). */
export const MAX_SENSES = 6;
export const MAX_GLOSSES = 4;
export const MAX_TOPICS = 3;
const MAX_NOTE = 300;

/** Confidence of a label by how its review went (README "Confidence"). */
export const CONFIDENCE = { confirmed: 0.95, changed: 0.9, adjudicated: 0.8, adjudicatedOwn: 0.7, disputed: 0.5, suggested: 0.4, picture: 0.6 };

/** The ids of docs/contracts/topics/topics.json, in list order. */
export function topicIds(list) {
	const ids = [];
	for (const t of list.topics ?? []) {
		if (!TOPIC_ID.test(t.id ?? '')) throw new Error(`topic id ${JSON.stringify(t.id)} is not a lower-case id`);
		if (ids.includes(t.id)) throw new Error(`topic ${t.id} is listed twice`);
		ids.push(t.id);
	}
	return ids;
}

// ---- pictures

/** openmoji.json -> the group and subgroup of each concept in `concepts`, sorted by concept. */
export function groupRows(openmoji, concepts) {
	return openmoji
		.filter((o) => concepts.has(o.hexcode))
		.map((o) => ({ concept: o.hexcode, group: o.group, subgroup: o.subgroups }))
		.sort((x, y) => (x.concept < y.concept ? -1 : x.concept > y.concept ? 1 : 0));
}

/** The group -> topic table as a function; a subgroup row wins over the group's `*` row. */
export function groupTopics(table, ids) {
	const at = new Map();
	for (const r of table) {
		const topics = r.topics.split(',').map((s) => s.trim()).filter(Boolean);
		for (const t of topics) if (!ids.includes(t)) throw new Error(`group ${r.group}/${r.subgroup}: unknown topic ${t}`);
		at.set(`${r.group}/${r.subgroup}`, topics);
	}
	return (group, subgroup) => at.get(`${group}/${subgroup}`) ?? at.get(`${group}/*`) ?? [];
}

/** The picture mapping rows of one language -> key -> [{sense, topics, note}] (rows whose group maps to no topic are left out). */
export function pictureTopics(mapRows, language, groups, topicOf) {
	const byConcept = new Map(groups.map((g) => [g.concept, g]));
	const out = new Map();
	for (const r of mapRows) {
		if (r.language !== language) continue;
		const g = byConcept.get(r.concept);
		if (!g) continue;
		const topics = topicOf(g.group, g.subgroup);
		if (!topics.length) continue;
		const sense = Number(r.sense);
		const list = out.get(r.target) ?? [];
		const same = list.find((x) => x.sense === sense);
		if (same) {
			for (const t of topics) if (!same.topics.includes(t)) same.topics.push(t);
		} else list.push({ sense, topics: [...topics], note: r.note ?? '' });
		out.set(r.target, list);
	}
	for (const list of out.values()) list.sort((a, b) => a.sense - b.sense);
	return out;
}

const pictureHint = (list) => {
	const out = [];
	for (const p of list ?? []) for (const t of p.topics) if (!out.includes(t)) out.push(t);
	return out;
};

// ---- word lists

const MARKS = { ā: 'a', á: 'a', ǎ: 'a', à: 'a', ē: 'e', é: 'e', ě: 'e', è: 'e', ī: 'i', í: 'i', ǐ: 'i', ì: 'i', ō: 'o', ó: 'o', ǒ: 'o', ò: 'o', ū: 'u', ú: 'u', ǔ: 'u', ù: 'u', ǖ: 'v', ǘ: 'v', ǚ: 'v', ǜ: 'v', ü: 'v', ń: 'n', ň: 'n', ǹ: 'n', ḿ: 'm' };

/** Pinyin without tones, spaces or punctuation, ü as v: what two spellings of a reading share. */
export function toneless(pinyin) {
	return pinyin
		.toLowerCase()
		.replace(/u:/g, 'v')
		.replace(/[āáǎàēéěèīíǐìōóǒòūúǔùǖǘǚǜüńňǹḿ]/g, (c) => MARKS[c])
		.replace(/[^a-z]/g, '');
}

/** CC-CEDICT text -> simplified form -> senses, one per line in file order, numbered from 1 (the picture mapping's numbering). */
export function cedictSenses(text) {
	const out = new Map();
	for (const line of text.split('\n')) {
		if (!line || line.startsWith('#')) continue;
		const m = /^(\S+) (\S+) \[([^\]]*)\] \/(.*)\/\s*$/.exec(line);
		if (!m) continue;
		const glosses = m[4].split('/').map((g) => g.trim()).filter(Boolean);
		if (!glosses.length) continue;
		const list = out.get(m[2]) ?? [];
		list.push({ n: list.length + 1, reading: m[3], glosses });
		out.set(m[2], list);
	}
	return out;
}

const entriesOf = (level) => level.entries.map((e) => (typeof e === 'string' ? { form: e } : e));
const levelNumber = (name) => Number(/(\d+)/.exec(name)?.[1] ?? NaN);
const cut = (senses) => senses.slice(0, MAX_SENSES).map((s) => ({ ...s, glosses: s.glosses.slice(0, MAX_GLOSSES) }));

/** The HSK levels up to maxLevel -> one target per form, in list order; senses of the listed readings first. */
export function zhTargets(levels, senses, picture, maxLevel) {
	const out = [];
	const at = new Map();
	for (const level of levels.levels) {
		if (!(levelNumber(level.name) <= maxLevel)) continue;
		for (const e of entriesOf(level)) {
			const seen = at.get(e.form);
			if (seen) {
				if (e.reading && !seen.readings.includes(e.reading)) seen.readings.push(e.reading);
				continue;
			}
			const t = { key: e.form, form: e.form, readings: e.reading ? [e.reading] : [] };
			at.set(e.form, t);
			out.push(t);
		}
	}
	return out.map(({ key, form, readings }) => {
		const all = senses.get(key) ?? [];
		const first = [];
		for (const r of readings) for (const s of all) if (toneless(s.reading) === toneless(r) && !first.includes(s)) first.push(s);
		const ordered = [...first, ...all.filter((s) => !first.includes(s))];
		const t = { key, form, reading: readings.join(' / '), senses: cut(ordered), picture: pictureHint(picture.get(key)) };
		if (!t.reading) delete t.reading;
		return t;
	});
}

const KANA = /^[\u3040-\u30ff\u30fc]+$/u;

/** Which JMdict entry a listed Japanese word is (README "Japanese words"), or null. */
function jaEntry(byForm, form, reading) {
	const all = byForm.get(form) ?? [];
	const ok = (e) => !reading || e.forms.includes(reading);
	const order = (list) => [...list].sort((a, b) => a.rank - b.rank);
	const tries = KANA.test(form) && !reading
		? [all.filter((e) => !e.forms.some((f) => !KANA.test(f))), all]
		: [all.filter((e) => e.forms[0] === form && ok(e)), all.filter(ok)];
	for (const list of tries) if (list.length) return order(list)[0];
	return null;
}

/** The ≈ N5-N3 levels of a jlpt-words list -> one target per listed (form, reading), in list order. */
export function jaTargets(levels, jmdict, picture, levelNames) {
	const byForm = new Map();
	for (const e of jmdict) for (const f of new Set(e.forms)) byForm.set(f, [...(byForm.get(f) ?? []), e]);
	const out = [];
	const seen = new Set();
	for (const level of levels.levels) {
		if (!levelNames.includes(level.name)) continue;
		for (const e of entriesOf(level)) {
			const id = `${e.form}\t${e.reading ?? ''}`;
			if (seen.has(id)) continue;
			seen.add(id);
			const entry = jaEntry(byForm, e.form, e.reading);
			const senses = entry ? cut(entry.senses.map((glosses, i) => ({ n: i + 1, glosses }))) : [];
			out.push({ key: entry?.target ?? '', form: e.form, reading: e.reading, senses, picture: pictureHint(entry ? picture.get(entry.target) : []) });
		}
	}
	return out;
}

/**
 * Whether a language's labels may have sense rows. Russian (#723) and Portuguese (#747) labels are whole words: their
 * senses come from the meaning pack (openrussian-en or openrussian-de; enwiktionary-pt-en or dewiktionary-pt-de), so a
 * sense number would name another meaning in an English and a German workspace. German labels are whole words too: its
 * meanings come from two packs (dewiktionary-hr, de-hr-ai) that number their senses differently, and so do Malay's
 * (enwiktionary-ms-en, ms-en-ai, #210), and Lithuanian's (enwiktionary-lt-en or lt-en-ai, dewiktionary-lt-de or lt-de-ai,
 * #206). Spanish (#207) is as Portuguese (enwiktionary-es-en or dewiktionary-es-de).
 * Korean labels (#209) are whole words: they start from the Basic Korean Dictionary's classification of the entry, which
 * is not given per sense.
 */
export function senseRows(language) {
	return !['ru', 'de', 'pt', 'es', 'it', 'fr', 'ms', 'ko', 'lt', 'en'].includes(language);
}

const stressOf = (w) => w.readings?.find((r) => r.type === 'stress')?.value ?? w.written;
const numbered = (senses) => cut((senses ?? []).map((glosses, i) => ({ n: i + 1, glosses })));

/**
 * The Russian words to label (#723): the rows of the levels named (≈ A1-B1 of ru-levels), then the rows of the other
 * levels whose word has a picture, in list order. A row is the first ru-words entry of its written form, as the server
 * resolves a level row (ruling R5b.2), and each entry is one target: a rare homograph's row (пи́сать) is the same card
 * as the common word's. Rows naming no word are left out. `glosses` is {en, de}: ru-words key -> senses (lists of
 * glosses), the OpenRussian meanings the agents read.
 */
export function ruTargets(levels, words, glosses, picture, levelNames) {
	const first = new Map();
	for (const w of words) if (!first.has(w.written)) first.set(w.written, w);
	const out = [];
	const seen = new Set();
	const add = (e) => {
		const w = first.get(e.form);
		if (!w || seen.has(w.key)) return;
		seen.add(w.key);
		out.push({
			key: w.key,
			form: w.written,
			reading: stressOf(w),
			pos: (w.pos ?? []).join(', '),
			senses: numbered(glosses.en.get(w.key)),
			de: numbered(glosses.de.get(w.key)),
			picture: pictureHint(picture.get(w.key))
		});
	};
	for (const level of levels.levels) if (levelNames.includes(level.name)) for (const e of entriesOf(level)) add(e);
	for (const level of levels.levels) {
		if (levelNames.includes(level.name)) continue;
		for (const e of entriesOf(level)) if (pictureHint(picture.get(first.get(e.form)?.key)).length) add(e);
	}
	return out;
}

/**
 * Portuguese (#747), from a built pt-words and English Wiktionary's meanings (enwiktionary-pt-en: key -> senses): written
 * form -> {key, pos, senses} of the form's first entry, the entry the server resolves a level row to (no priorities, so
 * the first in dictionary order). Spanish (#207) uses it as it is, with es-words and enwiktionary-es-en.
 */
export function ptWordInfo(words, glosses) {
	const out = new Map();
	// byKey: every entry by its key, for a level row that names its entry (riso|noun|2, the rice, not the laughter)
	out.byKey = new Map();
	for (const w of words) {
		const info = { key: w.key, pos: w.key.split('|')[1] ?? '', senses: glosses.get(w.key) ?? [] };
		out.byKey.set(w.key, info);
		if (!out.has(w.written)) out.set(w.written, info);
	}
	return out;
}

/**
 * The Portuguese words to label (#747): the forms of the levels named (≈ A1-≈ B1 of pt-levels), then the forms of the
 * other levels whose word has a picture, in list order, once each. `info` (ptWordInfo) gives each form's
 * key, or the entry a row's own key names; a form it lacks is left out. `picture`: form -> the picture matcher's rows ({sense, topics}). Spanish (#207):
 * ≈ A1-≈ B1 of es-levels, with no pictures (an empty map).
 */
export function ptTargets(levels, info, picture, levelNames) {
	const out = [];
	const seen = new Set();
	const add = (e) => {
		// a row's key names its entry, as the level import reads it (levels.bestWord: KeyedWord first)
		const w = (e.key && info.byKey?.get(e.key)) || info.get(e.form);
		if (!w || seen.has(e.form)) return;
		seen.add(e.form);
		out.push({ key: w.key, form: e.form, pos: w.pos, senses: numbered(w.senses), picture: pictureHint(picture.get(e.form)) });
	};
	for (const level of levels.levels) if (levelNames.includes(level.name)) for (const e of entriesOf(level)) add(e);
	for (const level of levels.levels) {
		if (levelNames.includes(level.name)) continue;
		for (const e of entriesOf(level)) if (pictureHint(picture.get(e.form)).length) add(e);
	}
	return out;
}

/**
 * Batch items keyed from one pt-words build -> the keys of another (ptWordInfo, or a map of each form to the entry its
 * level row resolves to): each item takes the key of the entry its form resolves to. `held`: every key the batches hold;
 * an item stays when another item of its form already holds the target key and the build still has its own (a form can
 * have two items, the first entry and the entry a keyed level row names, pt a|noun and a|preposition, which a move by
 * form would merge). Returns the items, the keys that changed and the forms no entry has (left as they are).
 */
export function ptRekey(items, info, held = new Set()) {
	const changed = [];
	const missing = [];
	const out = items.map((it) => {
		const w = info.get(it.form);
		if (!w) {
			missing.push(it.form);
			return it;
		}
		if (w.key === it.key) return it;
		if (held.has(w.key) && info.byKey?.has(it.key)) return it;
		changed.push({ form: it.form, from: it.key, to: w.key });
		return { ...it, key: w.key };
	});
	return { items: out, changed, missing };
}

/**
 * A batch without the words a new build no longer lists (`keep`: the forms the build's targets name), each stage's
 * answers about them dropped too. Returns the batch and the keys it dropped.
 */
export function ptPrune(batch, keep) {
	const kept = new Set(batch.items.filter((it) => keep.has(it.form)).map((it) => it.i));
	const out = { ...batch, items: batch.items.filter((it) => kept.has(it.i)) };
	for (const stage of ['suggest', 'a', 'b', 'c', 'd', 'round2']) if (Array.isArray(batch[stage])) out[stage] = batch[stage].filter((x) => kept.has(x.i));
	return { batch: out, dropped: batch.items.filter((it) => !kept.has(it.i)).map((it) => it.key) };
}

/**
 * An agent stage run by hand (topic-agents.mjs run … --answers <dir>), where `claude -p` cannot be called: batch N's
 * prompt is written to <dir>/prompts/<stage>/<NNN>.md and its answer read from <dir>/answers/<stage>/<NNN>.out. `have`
 * names the files in <dir>/answers/<stage>/. Returns batch N's answer files in the order they were asked (<NNN>.out,
 * <NNN>-2.out, …) and the prompt and answer paths of the next question (a retry for the words still unanswered).
 */
export function exchangeFiles(dir, stage, batch, have) {
	if (!['suggest', 'a', 'b', 'c', 'd'].includes(stage)) throw new Error(`stage: suggest, a, b, c or d, not ${JSON.stringify(stage)}`);
	const nnn = String(batch).padStart(3, '0');
	const nth = (name) => {
		const m = new RegExp(`^${nnn}(?:-(\\d+))?\\.out$`).exec(name);
		return m ? Number(m[1] ?? 1) : 0;
	};
	const answers = have
		.filter(nth)
		.sort((x, y) => nth(x) - nth(y))
		.map((f) => `${dir}/answers/${stage}/${f}`);
	const name = answers.length ? `${nnn}-${answers.length + 1}` : nnn;
	return { answers, prompt: `${dir}/prompts/${stage}/${name}.md`, answer: `${dir}/answers/${stage}/${name}.out` };
}

/** CLDR annotations of pt (Brazil's names) with those of pt-PT over them, emoji by emoji and field by field. */
export function overlayAnnotations(pt, ptPT) {
	const out = {};
	for (const [e, a] of Object.entries(pt)) out[e] = { ...a };
	for (const [e, a] of Object.entries(ptPT)) out[e] = { ...(out[e] ?? {}), ...a };
	return out;
}

// ---- agent answers

/** One JSON object per line; code fences, prose and broken lines are skipped. */
export function parseJsonLines(text) {
	const out = [];
	for (const raw of text.split('\n')) {
		const line = raw.trim().replace(/,$/, '');
		if (!line.startsWith('{')) continue;
		try {
			out.push(JSON.parse(line));
		} catch {
			// a line the agent broke is answered again by the next run
		}
	}
	return out;
}

const cleanTopics = (list, ids) => {
	const out = [];
	for (const t of Array.isArray(list) ? list : []) if (ids.includes(t) && !out.includes(t)) out.push(t);
	return out.slice(0, MAX_TOPICS);
};

/**
 * Agent answers -> item number -> {ok: true} (a confirmation) or {t, s?, n?}: the topics of the word, of the senses
 * that differ, and the agent's note. Unknown topic ids are dropped; an answer left without a topic is no answer.
 */
export function readAnswers(lines, ids, { senses = true } = {}) {
	const out = new Map();
	for (const a of lines) {
		if (!Number.isInteger(a.i)) continue;
		if (a.v === 'ok') {
			out.set(a.i, { ok: true });
			continue;
		}
		const t = cleanTopics(a.t, ids);
		if (!t.length) continue;
		const answer = { t };
		const s = {};
		for (const [k, v] of Object.entries(senses ? (a.s ?? {}) : {})) {
			const topics = cleanTopics(v, ids);
			if (/^[1-9]\d?$/.test(k) && topics.length) s[k] = topics;
		}
		if (Object.keys(s).length) answer.s = s;
		if (typeof a.n === 'string' && a.n.trim()) answer.n = a.n.trim();
		out.set(a.i, answer);
	}
	return out;
}

const shape = (x) => JSON.stringify([x.t, Object.entries(x.s ?? {}).sort()]);
const notes = (...xs) => xs.map((x) => x?.n).filter(Boolean).join(' | ').slice(0, MAX_NOTE);

/**
 * The review decision of one word (README "Review"): the suggestion, two teachers' answers (a, b) and, where they
 * differ, an adjudicator's (c). Returns the topics, sense topics, confidence, review state and the notes. `teachers`
 * false: the batch has no teacher stage at all (Korean, #209, until its review), so the labeller's suggestion stands as
 * it is, review "suggested"; in a batch with teachers a missing answer leaves the word "disputed".
 */
export function decide(suggestion, { a, b, c }, { teachers = true } = {}) {
	if (!teachers) {
		if (a || b || c) throw new Error('decide: answers of teachers in a batch without a teacher stage');
		const d = { t: suggestion.t, confidence: CONFIDENCE.suggested, review: 'suggested', note: notes(suggestion) };
		if (suggestion.s && Object.keys(suggestion.s).length) d.s = suggestion.s;
		return d;
	}
	const va = a?.ok ? suggestion : a;
	const vb = b?.ok ? suggestion : b;
	const out = (v, confidence, review, note) => {
		const d = { t: v.t, confidence, review, note };
		if (v.s && Object.keys(v.s).length) d.s = v.s;
		return d;
	};
	if (va && vb && shape(va) === shape(vb)) {
		if (shape(va) === shape(suggestion)) return out(suggestion, CONFIDENCE.confirmed, 'confirmed', notes(a, b));
		return out(va, CONFIDENCE.changed, 'changed', notes(a, b));
	}
	if (c) {
		const picked = [va, vb].some((v) => v && shape(v) === shape(c));
		return out(c, picked ? CONFIDENCE.adjudicated : CONFIDENCE.adjudicatedOwn, 'adjudicated', notes(a, b, c));
	}
	return out(suggestion, CONFIDENCE.disputed, 'disputed', notes(a, b));
}

// ---- the labels file

/**
 * Batches (items, the suggestion, teacher answers a and b, adjudication c, the sense check d) and the picture topics -> the labels file of
 * a language. Words come in batch and item order, each followed by its sense rows; the words the pictures label and no
 * batch covers follow, by key. Same inputs, same file. `meta`: the file's licence (CC-BY-SA-4.0 unless given; Korean's is
 * CC-BY-SA-2.0-KR, its source's), attribution and reviewers.
 */
export function buildLabels(language, batches, picture, ids, meta) {
	const labels = [];
	const covered = new Set();
	for (const batch of [...batches].sort((x, y) => x.batch - y.batch)) {
		const opt = { senses: senseRows(language) };
		const suggest = readAnswers(batch.suggest ?? [], ids, opt);
		const a = readAnswers(batch.a ?? [], ids, opt);
		const b = readAnswers(batch.b ?? [], ids, opt);
		const c = readAnswers(batch.c ?? [], ids, opt);
		const senseCheck = new Map((batch.d ?? []).filter((x) => Number.isInteger(x.i) && Array.isArray(x.keep)).map((x) => [x.i, x.keep.map(Number)]));
		const round2 = new Map((batch.round2 ?? []).filter((x) => Number.isInteger(x.i)).map((x) => [x.i, x]));
		const r = batch.reviewers;
		// a batch without teachers (no reviewers a and b) keeps the labeller's suggestions, review "suggested"
		const teachers = Boolean(r.a || r.b);
		if (!teachers && !r.suggest) throw new Error(`batch ${batch.batch}: no teachers and no suggest reviewer`);
		for (const item of batch.items) {
			const s = suggest.get(item.i);
			if (!s || s.ok) continue;
			const d = decide(s, { a: a.get(item.i), b: b.get(item.i), c: c.get(item.i) }, { teachers });
			// `by` names who decided: the teachers who answered (and the adjudicator); a word no teacher has read yet
			// (a batch waiting for its review, #207) is the labeller's suggestion alone, review `disputed`; a batch with no
			// teacher stage at all (Korean, #209) is the labeller's suggestion, review `suggested`
			const read = [...(a.has(item.i) ? [r.a] : []), ...(b.has(item.i) ? [r.b] : [])];
			const by =
				d.review === 'suggested'
					? [r.suggest]
					: [...(read.length ? read : [r.suggest]), ...(c.has(item.i) && d.review === 'adjudicated' ? [r.c] : [])];
			// round 2 (the whole result read again): a point both teachers named, or one the adjudicator decided,
			// replaces the label; no topics leaves the word out
			const second = round2.get(item.i);
			if (second) {
				const named = second.by ?? [];
				const both = named.includes(r.a) && named.includes(r.b);
				if (!both && !named.includes(r.c)) throw new Error(`batch ${batch.batch}, word ${item.i}: a round 2 change needs both teachers or the adjudicator`);
				const t = cleanTopics(second.t ?? [], ids);
				if (t.length !== (second.t ?? []).length) throw new Error(`batch ${batch.batch}, word ${item.i}: round 2 names a topic the list lacks`);
				if (!t.length) continue;
				Object.assign(d, { t, confidence: both ? CONFIDENCE.changed : CONFIDENCE.adjudicated, review: both ? 'changed' : 'adjudicated', note: `round 2: ${second.n ?? ''}`.trim().slice(0, MAX_NOTE) });
				delete d.s;
				if (!both && !by.includes(r.c)) by.push(r.c);
			}
			// the sense check: a teacher keeps only the sense rows a learner of these levels needs
			const check = senseCheck.get(item.i);
			if (check && d.s) {
				const dropped = Object.keys(d.s).filter((n) => !check.includes(Number(n)));
				for (const n of dropped) delete d.s[n];
				if (dropped.length) {
					d.note = [d.note.slice(0, MAX_NOTE - 40), `sense check: sense ${dropped.join(', ')} dropped`].filter(Boolean).join(' | ');
					if (!by.includes(r.d)) by.push(r.d);
				}
			}
			const base = { key: item.key || item.form, form: item.form };
			// a Chinese label is the whole simplified-form entry: its readings are only shown to the agents
			if (item.reading && language !== 'zh') base.reading = item.reading;
			const row = (sense, topics) => {
				const l = { ...base };
				if (sense) l.sense = sense;
				Object.assign(l, { topics, confidence: d.confidence, basis: 'agent', review: d.review, by });
				if (d.note) l.note = d.note;
				return l;
			};
			labels.push(row(0, d.t));
			for (const [n, topics] of Object.entries(d.s ?? {}).sort((x, y) => Number(x[0]) - Number(y[0]))) labels.push(row(Number(n), topics));
			covered.add(item.key || item.form);
		}
	}
	const rest = [...picture.keys()].filter((k) => !covered.has(k)).sort();
	for (const key of rest) {
		for (const p of picture.get(key)) {
			const l = { key, form: language === 'ja' ? p.note || key : key };
			if (p.sense) l.sense = p.sense;
			Object.assign(l, { topics: p.topics.slice(0, MAX_TOPICS), confidence: CONFIDENCE.picture, basis: 'picture', review: 'picture' });
			labels.push(l);
		}
	}
	return {
		version: 1,
		language,
		license: meta.license ?? 'CC-BY-SA-4.0',
		attribution: meta.attribution,
		humanReviewed: false,
		reviewers: meta.reviewers,
		labels
	};
}

/** The labels file as text: the header fields as usual JSON, one label per line, so a changed label is a one-line diff. */
export function formatLabels(file) {
	const { labels, ...head } = file;
	const top = JSON.stringify(head, null, 1).replace(/\n}$/, '');
	return `${top},\n "labels": [\n${labels.map((l) => '  ' + JSON.stringify(l)).join(',\n')}\n ]\n}\n`;
}

// ---- lookup and coverage (the rule of docs/contracts/topics/README.md "Looking up a word")

/** The topics of a listed word: rows with its form (and reading, when both have one); for a kana word without such a row, rows with that reading. */
export function topicsFor(file, { form, reading }) {
	let rows = file.labels.filter((l) => l.form === form && (!reading || !l.reading || l.reading === reading));
	if (!rows.length && KANA.test(form) && !reading) rows = file.labels.filter((l) => l.reading === form);
	rows = [...rows].sort((x, y) => (x.sense ?? 0) - (y.sense ?? 0));
	const out = [];
	for (const r of rows) for (const t of r.topics) if (!out.includes(t)) out.push(t);
	return out;
}

/** The topics of a dictionary entry by its key, as the course fill reads them: the word row first, then sense rows. */
export function topicsForKey(file, key) {
	const rows = file.labels.filter((l) => l.key === key).sort((x, y) => (x.sense ?? 0) - (y.sense ?? 0));
	const out = [];
	for (const r of rows) for (const t of r.topics) if (!out.includes(t)) out.push(t);
	return out;
}

/**
 * Per level: how many listed words have a topic, the share, and the forms without one. With `keyOf` (a listed word ->
 * the key of the entry it resolves to), a word counts through its entry's labels (Russian, where a homograph's row
 * resolves to the common word's entry).
 */
export function coverage(levels, file, keyOf) {
	const has = (e) => (keyOf ? topicsForKey(file, keyOf(e)) : topicsFor(file, e)).length > 0;
	return levels.levels.map((level) => {
		const entries = entriesOf(level);
		const missing = entries.filter((e) => !has(e)).map((e) => e.form);
		const words = entries.length;
		const labelled = words - missing.length;
		return { level: level.name, words, labelled, share: words ? labelled / words : 0, missing };
	});
}

/**
 * The Malay words to label (#210): the words the ms-levels placements (a TSV: word, tab, level; # comments) give the
 * levels named, in level then file order, each once, keyed by its written form as the Malay dictionaries are.
 * `senses`: word -> its English meanings (one string per sense), the first four shown to the agents.
 */
export function msTargets(placements, senses, levelNames) {
	const byLevel = new Map(levelNames.map((l) => [l, []]));
	const seen = new Set();
	for (const line of placements.split('\n')) {
		if (line === '' || line.startsWith('#')) continue;
		const [word, level] = line.split('\t');
		if (!byLevel.has(level) || seen.has(word)) continue;
		seen.add(word);
		byLevel.get(level).push(word);
	}
	return [...byLevel.values()].flat().map((word) => ({
		key: word,
		form: word,
		senses: (senses.get(word) ?? []).slice(0, 4).map((g, i) => ({ n: i + 1, glosses: [g] })),
		picture: []
	}));
}

/**
 * The Lithuanian words to label (#206): the words the lt-levels placements (a TSV: word, accented, entry key, level;
 * # comments) give the levels named, in level and file order, one item per lt-words entry (a homograph `|2` is its own
 * item), keyed by the entry key, with up to four of its English meanings (`senses`: entry key -> meanings) for the prompt.
 */
export function ltTargets(placements, senses, levelNames) {
	const byLevel = new Map(levelNames.map((l) => [l, []]));
	const seen = new Set();
	for (const line of placements.split('\n')) {
		if (line === '' || line.startsWith('#')) continue;
		const [word, , key, level] = line.split('\t');
		if (!byLevel.has(level) || !key || seen.has(key)) continue;
		seen.add(key);
		byLevel.get(level).push({ word, key });
	}
	return [...byLevel.values()].flat().map(({ word, key }) => ({
		key,
		form: word,
		pos: key.split('|')[1] ?? '',
		senses: (senses.get(key) ?? []).slice(0, 4).map((g, i) => ({ n: i + 1, glosses: [g] })),
		picture: []
	}));
}

/**
 * The English words to label: the A1-B1 words of the en-levels placements (`<word>\t<level>` lines, in level then
 * file order), each keyed by the en-words entry its form resolves to: the first entry of the dictionary with that
 * written form (en-words writes a word's main part of speech first, and the level import picks that entry), with its
 * first four meanings from `senses` (key -> meaning strings). A form no entry writes is left out.
 */
export function enTargets(placements, entries, senses, levelNames) {
	const keyOf = new Map();
	for (const e of entries) if (!keyOf.has(e.written)) keyOf.set(e.written, e.key);
	const byLevel = new Map(levelNames.map((l) => [l, []]));
	const seen = new Set();
	for (const line of placements.split('\n')) {
		if (line === '' || line.startsWith('#')) continue;
		const [word, level] = line.split('\t');
		const key = keyOf.get(word);
		if (!byLevel.has(level) || !key || seen.has(key)) continue;
		seen.add(key);
		byLevel.get(level).push({ word, key });
	}
	return [...byLevel.values()].flat().map(({ word, key }) => ({
		key,
		form: word,
		pos: key.split('|')[1] ?? '',
		senses: (senses.get(key) ?? []).slice(0, 4).map((g, i) => ({ n: i + 1, glosses: [g] })),
		picture: []
	}));
}

// ---- Korean (#209)

export const KO_CATEGORIES_HEADER = ['category', 'pos', 'words', 'topics'];
export const KO_TOPICS_HEADER = ['topic', 'topics'];
export const KO_LEVELS = ['beginner', 'intermediate'];

/**
 * The Korean words to label (#209): the ko-words entries (the Basic Korean Dictionary) whose own learner level is one
 * of `levelNames`, in level then dictionary order, each keyed by its entry key (`krdict:<id>`: homographs are separate
 * entries), with its first part of speech, the dictionary's semantic category and topic (when it has them) and, from
 * `glosses` (key -> senses, as krdict-en writes them), the first four meanings shown to the agents.
 */
export function koTargets(entries, glosses, levelNames = KO_LEVELS) {
	const byLevel = new Map(levelNames.map((l) => [l, []]));
	for (const e of entries) byLevel.get(e.attrs?.level)?.push(e);
	return [...byLevel.values()].flat().map((e) => {
		const w = { key: e.key, form: e.written, pos: e.pos?.[0] ?? '', senses: numbered(glosses.get(e.key)).slice(0, 4), picture: [] };
		if (e.attrs.category) w.category = e.attrs.category;
		if (e.attrs.topic) w.topic = e.attrs.topic;
		return w;
	});
}

/**
 * The project's tables from the Basic Korean Dictionary's classification to topics (scripts/topics/ko-categories.tsv and
 * ko-krdict-topics.tsv) as a function of a batch item: the topics of its semantic category, where a row naming the
 * word (`words`, a comma-separated list of forms) wins over a row for its part of speech, and that over the category's
 * `*` row; for a word without a category, those of its krdict topic (a situation such as "ordering food", given to
 * fewer words and often loosely); [] when it has neither. A row with no topics gives its words none: the labeller
 * labels them (a category too mixed for one answer). A category or krdict topic the tables lack is an error, so a new
 * one is never labelled by accident.
 */
export function koTopics(categories, krdictTopics, ids) {
	const listOf = (r, what) => {
		const t = r.topics.split(',').map((s) => s.trim()).filter(Boolean);
		for (const x of t) if (!ids.includes(x)) throw new Error(`${what}: unknown topic ${x}`);
		return t;
	};
	const cat = new Map();
	for (const r of categories) {
		const words = (r.words ?? '').split(',').map((s) => s.trim()).filter(Boolean);
		for (const w of words.length ? words : ['']) {
			const k = `${r.category}\t${r.pos}\t${w}`;
			if (cat.has(k)) throw new Error(`ko-categories.tsv: ${r.category} (${r.pos}${w ? `, ${w}` : ''}) twice`);
			cat.set(k, listOf(r, `ko-categories.tsv ${r.category}`));
		}
	}
	const top = new Map();
	for (const r of krdictTopics) {
		if (top.has(r.topic)) throw new Error(`ko-krdict-topics.tsv: ${r.topic} twice`);
		top.set(r.topic, listOf(r, `ko-krdict-topics.tsv ${r.topic}`));
	}
	return (item) => {
		const c = item.category;
		const pos = item.pos ?? '';
		const fromCategory = c
			? (cat.get(`${c}\t${pos}\t${item.form}`) ?? cat.get(`${c}\t*\t${item.form}`) ?? cat.get(`${c}\t${pos}\t`) ?? cat.get(`${c}\t*\t`))
			: [];
		if (!fromCategory) throw new Error(`${item.form} (${item.key}): category ${c} is not in ko-categories.tsv`);
		const fromTopic = item.topic ? top.get(item.topic) : [];
		if (!fromTopic) throw new Error(`${item.form} (${item.key}): krdict topic ${item.topic} is not in ko-krdict-topics.tsv`);
		return (c ? fromCategory : fromTopic).slice(0, MAX_TOPICS);
	};
}

/**
 * A Korean batch with its whole suggestion: the labeller's own answers (`suggest`: the words the tables leave without
 * a topic, and the words where the labeller overrode them) and, for every other item, the topics the tables give.
 */
export function koSuggest(batch, topicOf) {
	const own = new Set((batch.suggest ?? []).map((x) => x.i));
	const fromTables = batch.items.filter((it) => !own.has(it.i)).map((it) => ({ i: it.i, t: topicOf(it) })).filter((x) => x.t.length);
	return { ...batch, suggest: [...(batch.suggest ?? []), ...fromTables].sort((x, y) => x.i - y.i) };
}
