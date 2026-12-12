// The README gallery's demo learner (gallery.spec.ts): a server with the bundled Chinese packs only, and a made-up
// learner with ten weeks of history. Every date is counted back from NOW, the instant the pages' clock is pinned
// to, so nothing on screen shows the day the gallery was rendered.
//
// The server holds CC-CEDICT, the Unihan database and the 通用规范汉字表 levels from plugins/data (the packs the
// app bundles; credits in docs/sources.md), not the suite's fixture packs. The journal entries, the review of the
// newest and the book come in through a personal backup restore (docs/contracts/backup/), the one route that keeps
// their own dates; the cards, a second deck, reviews and reading time through the sync push, like the other specs;
// three sentences of the book saved on the word 故乡 through the entry's sentences route, as the reader saves them.

import { createHash } from 'node:crypto';
import { cpSync, mkdirSync } from 'node:fs';
import { join } from 'node:path';
import { Api, login, ulid } from '../support/api';
import { makeTemplate, repoRoot } from '../support/build';
import { zip } from '../support/epub';
import { settled } from '../support/study';
import type { Learner } from '../support/fixtures';

/** The pages' clock: a Wednesday evening in the middle of the month (UTC, the suite's time zone). */
export const NOW = Date.parse('2026-11-18T18:30:00Z');
const DAY = 86_400_000;
const HOUR = 3_600_000;

/** The opening of 故乡 (Lu Xun, 1921; public domain). */
export const HOMETOWN = [
	'我冒了严寒，回到相隔二千余里，别了二十余年的故乡去。',
	'时候既然是深冬；渐近故乡时，天气又阴晦了，冷风吹进船舱中，呜呜的响，从篷隙向外一望，苍黄的天底下，远近横着几个萧索的荒村，没有一些活气。我的心禁不住悲凉起来了。',
	'阿！这不是我二十年来时时记得的故乡？',
	'我所记得的故乡全不如此。我的故乡好得多了。但要我记起他的美丽，说出他的佳处来，却又没有影像，没有言辞了。仿佛也就如此。于是我自己解释说：故乡本也如此，——虽然没有进步，也未必有如我所感的悲凉，这只是我自己心情的改变罢了，因为我这次回乡，本没有什么好心绪。',
	'我这次是专为了别他而来的。我们多年聚族而居的老屋，已经公同卖给别姓了，交屋的期限，只在本年，所以必须赶在正月初一以前，永别了熟识的老屋，而且远离了熟识的故乡，搬家到我在谋食的异地去。'
];

/** The words the learner studies, in the order they were added (each in CC-CEDICT). */
const WORDS = [
	'你好',
	'谢谢',
	'学习',
	'中国',
	'朋友',
	'老师',
	'学生',
	'学校',
	'喜欢',
	'吃饭',
	'喝茶',
	'咖啡',
	'米饭',
	'面条',
	'水果',
	'苹果',
	'天气',
	'今天',
	'明天',
	'昨天',
	'早上',
	'晚上',
	'时间',
	'工作',
	'医生',
	'医院',
	'商店',
	'东西',
	'衣服',
	'漂亮',
	'高兴',
	'认识',
	'知道',
	'觉得',
	'希望',
	'准备',
	'开始',
	'已经',
	'一起',
	'每天',
	'经常',
	'可能',
	'因为',
	'所以',
	'但是',
	'虽然',
	'如果',
	'还是',
	'或者',
	'电脑',
	'手机',
	'电影',
	'音乐',
	'运动',
	'跑步',
	'游泳',
	'旅游',
	'飞机',
	'火车',
	'出租车',
	'地铁',
	'公园',
	'房间',
	'厨房',
	'椅子',
	'桌子',
	'帮助',
	'问题',
	'回答',
	'考试',
	'作业',
	'汉字',
	'句子',
	'意思',
	'容易',
	'简单',
	'重要',
	'健康',
	'生日',
	'礼物',
	'照片',
	'鸡蛋',
	'牛奶',
	'面包',
	'饺子',
	'爬山',
	'风景',
	'故乡',
	'美丽',
	'心情',
	'严寒',
	'悲凉',
	'萧索',
	'荒村',
	'期限',
	'异地',
	'好'
];

/** The journal: two drafts and the newest entry, reviewed. */
const ENTRIES = [
	{ daysAgo: 8, title: '第一次做饺子', text: '今天我第一次做饺子。饺子不太好看，可是很好吃。' },
	{ daysAgo: 4, title: '我的新工作', text: '我开始了新的工作。同事们都很友好，我很高兴。' },
	{
		daysAgo: 2,
		title: '周末去爬山',
		text: '上个周末我和朋友们去爬山了。天气非常好，但是山很高，我们爬山了三个小时才到山顶。在山顶上我们看见了一个很漂亮的风景。我觉得非常累可是很开心。下山的时候，我的朋友扭伤了他的脚，所以我们走得很慢。回家以后我马上就睡觉。'
	}
];

/** The review of the newest entry: what a teacher would mark, three mistakes and two suggestions. */
const REVIEW = {
	annotations: [
		{
			quote: '爬山了三个小时',
			correction: '爬了三个小时山',
			kind: 'mistake',
			category: 'grammar',
			explanation: 'A duration comes after the verb and before its object.'
		},
		{
			quote: '一个很漂亮的风景',
			correction: '很漂亮的风景',
			kind: 'mistake',
			category: 'grammar',
			explanation: '风景 is not counted with 个; leave the measure word out.'
		},
		{
			quote: '非常累可是',
			correction: '很累，但是',
			kind: 'suggestion',
			category: 'style',
			explanation: '但是 reads more naturally in writing, and a comma marks the turn.'
		},
		{
			quote: '扭伤了他的脚',
			correction: '把脚扭伤了',
			kind: 'suggestion',
			category: 'style',
			explanation: 'With 把 the result comes last, as people usually say it.'
		},
		{
			quote: '就睡觉',
			correction: '就睡觉了',
			kind: 'mistake',
			category: 'grammar',
			explanation: 'The action is finished: add 了.'
		}
	],
	overall: {
		summary: 'A clear, lively account of the hike that is easy to follow.',
		strengths: ['Good time words: 上个周末, 下山的时候, 回家以后', '得 used well in 走得很慢'],
		focus: ['Where a duration goes: verb, duration, then the object', '了 after an action that is finished']
	},
	/** A neutral label: no real model or provider is named in the gallery. */
	model: 'Demo reviewer'
};

/** The bundled packs the gallery's server holds: the dictionaries first, then the levels that point into them. */
const PACK_ROOTS = [['cedict', 'unihan'], ['tgh-chars']];

/** readmeTemplate builds the gallery server's template in `work`: the bundled Chinese packs and the admin. */
export function readmeTemplate(bin: string, work: string): string {
	const roots = PACK_ROOTS.map((ids, i) => {
		const root = join(work, `packs-${i + 1}`);
		mkdirSync(root, { recursive: true });
		for (const id of ids) cpSync(join(repoRoot, 'plugins', 'data', id), join(root, id), { recursive: true });
		return root;
	});
	return makeTemplate(bin, work, roots);
}

/** A small deterministic generator: the same history on every run. */
function generator(seed: number): () => number {
	let a = seed >>> 0;
	return () => {
		a = (Math.imul(a, 1664525) + 1013904223) >>> 0;
		return a / 4294967296;
	};
}

const iso = (ms: number) => new Date(ms).toISOString().replace(/\.\d{3}Z$/, 'Z');

/** The journal's text hash (server/internal/journal/hash.go): FNV-1a 64 over the UTF-8 bytes. */
function textHash(text: string): string {
	let h = 0xcbf29ce484222325n;
	for (const b of Buffer.from(text, 'utf8')) {
		h ^= BigInt(b);
		h = (h * 0x100000001b3n) & 0xffffffffffffffffn;
	}
	return `fnv1a64:${h.toString(16).padStart(16, '0')}`;
}

/** The archive: the zh workspace, the journal documents and the book (format v2, docs/contracts/backup/). */
function demoArchive(username: string): Buffer {
	const ws = 1;
	const rows: unknown[] = [];
	for (const [i, e] of ENTRIES.entries()) {
		const written = NOW - e.daysAgo * DAY - 4 * HOUR + i;
		const id = ulid(written);
		const entry = {
			id,
			date: iso(written).slice(0, 10),
			title: e.title,
			text: e.text,
			source: 'typed',
			createdAt: iso(written),
			updatedAt: iso(written)
		};
		rows.push({
			workspaceId: ws,
			key: `journal:entry:${id}`,
			data: entry,
			version: 1,
			updatedAt: iso(written),
			modifiedAt: iso(written)
		});
		if (i !== ENTRIES.length - 1) continue;
		const reviewed = iso(written + HOUR);
		const runes = [...e.text];
		const annotations = REVIEW.annotations.map((a, k) => {
			const at = [...e.text.slice(0, e.text.indexOf(a.quote))].length;
			if (e.text.indexOf(a.quote) < 0)
				throw new Error(`the review quotes ${a.quote}, which the entry does not hold`);
			const end = at + [...a.quote].length;
			return {
				id: `a${k + 1}`,
				quote: a.quote,
				prefix: runes.slice(Math.max(0, at - 8), at).join(''),
				suffix: runes.slice(end, end + 8).join(''),
				correction: a.correction,
				explanation: a.explanation,
				category: a.category,
				kind: a.kind
			};
		});
		const review = {
			entryId: id,
			textHash: textHash(e.text),
			annotations,
			overall: REVIEW.overall,
			model: REVIEW.model,
			dropped: { notFound: 0, wrongScript: 0, noChange: 0, overlap: 0, empty: 0, tooMany: 0 },
			createdAt: reviewed
		};
		rows.push({
			workspaceId: ws,
			key: `journal:review:${id}`,
			data: review,
			version: 1,
			updatedAt: reviewed,
			modifiedAt: reviewed
		});
	}
	const added = iso(NOW - 40 * DAY);
	const books = [
		{
			id: 1,
			workspaceId: ws,
			language: 'zh',
			title: '故乡',
			author: '鲁迅',
			source: '',
			sourceId: '',
			sourceUrl: '',
			attribution: 'Lu Xun (鲁迅), 故乡 (1921). Public domain.',
			licenseNote: '',
			chapterCount: 1,
			position: '0:0',
			createdAt: added
		}
	];
	const chapters = [{ title: '故乡', paragraphs: HOMETOWN.map((text) => [{ text }]) }];
	const json = (v: unknown) => Buffer.from(JSON.stringify(v), 'utf8');
	const files = [
		{
			name: 'account.json',
			data: json({ username, timeZones: [{ zone: 'UTC', from: null, createdAt: added }], features: [] })
		},
		{ name: 'workspaces.json', data: json([{ id: ws, language: 'zh', name: '', settings: {}, updatedAt: added }]) },
		{ name: 'refs/entries.json', data: json([]) },
		{ name: 'refs/dictionaries.json', data: json([]) },
		{ name: 'refs/sentences.json', data: json([]) },
		{ name: 'library/books.json', data: json(books) },
		{ name: 'library/books/1.json', data: json(chapters) },
		{ name: 'rows/000001.jsonl', data: Buffer.from(rows.map((r) => JSON.stringify(r)).join('\n') + '\n', 'utf8') }
	];
	const manifest = {
		format: 'qinqin-user-backup',
		formatVersion: 2,
		appVersion: '0.3.0',
		schemaVersion: 'readme-demo',
		createdAt: iso(NOW),
		user: { id: 1, username },
		counts: { workspaces: 1, books: 1, rows: rows.length },
		files: files.map((f) => ({
			name: f.name,
			bytes: f.data.length,
			sha256: createHash('sha256').update(f.data).digest('hex')
		}))
	};
	return zip([...files, { name: 'manifest.json', data: json(manifest) }]);
}

/** Polls `read` until `done` holds, at most `ms` (the restore is staged: it validates, then runs). */
async function until<T>(read: () => Promise<T>, done: (v: T) => boolean, ms: number, what: string): Promise<T> {
	const deadline = Date.now() + ms;
	for (;;) {
		const v = await read();
		if (done(v)) return v;
		if (Date.now() > deadline) throw new Error(`${what}: still ${JSON.stringify(v)}`);
		await new Promise((r) => setTimeout(r, 200));
	}
}

/** Restores the demo archive into the account (POST /api/account/restore, then apply with the password). */
async function restoreArchive(api: Api, username: string, password: string): Promise<void> {
	const res = await fetch(`${api.base}/api/account/restore`, {
		method: 'POST',
		headers: { authorization: `Bearer ${api.token}`, 'content-type': 'application/zip' },
		body: new Uint8Array(demoArchive(username))
	});
	if (res.status !== 202) throw new Error(`restore upload: ${res.status} ${await res.text()}`);
	const { token } = (await res.json()) as { token: string };
	type Stage = { status: string; error?: unknown; report?: unknown };
	const stage = () => api.get<Stage>(`/api/account/restore/${token}`);
	const ready = await until(stage, (s) => s.status !== 'validating', 30_000, 'restore validation');
	if (ready.status !== 'ready') throw new Error(`restore: ${JSON.stringify(ready)}`);
	await api.post(`/api/account/restore/${token}`, { confirm: username, password });
	const done = await until(stage, (s) => s.status === 'done' || s.status === 'failed', 60_000, 'restore');
	if (done.status !== 'done') throw new Error(`restore: ${JSON.stringify(done)}`);
}

export interface DemoData {
	api: Api;
	workspaces: Record<string, number>;
	entryId: Learner['entryId'];
	bookId: number;
	journalId: string;
}

/**
 * seedDemo gives the account its history: the archive first (a restore replaces everything), then qinqin Night,
 * the cards and ten weeks of reviews and reading, today's included.
 */
export async function seedDemo(
	base: string,
	username: string,
	password: string,
	theme: { id: string; scheme: string }
): Promise<DemoData> {
	await restoreArchive(new Api(base, await login(base, username, password)), username, password);
	const api = new Api(base, await login(base, username, password));
	const list = await api.get<{ id: number; language: string }[]>('/api/workspaces');
	const workspaces = Object.fromEntries(list.map((w) => [w.language, w.id]));
	const ws = workspaces.zh;
	const entryId = async (language: string, written: string) => {
		const hits = await api.get<{ id: number; written: string }[]>(
			`/api/search?q=${encodeURIComponent(written)}&lang=${language}`
		);
		const hit = hits.find((h) => h.written === written);
		if (!hit) throw new Error(`no ${language} entry ${written} in the packs`);
		return hit.id;
	};
	const books = await api.get<{ id: number; title: string }[] | { books: { id: number; title: string }[] }>(
		`/api/library/books?workspace=${ws}`
	);
	const book = (Array.isArray(books) ? books : books.books).find((b) => b.title === '故乡');
	if (!book) throw new Error('the restored book is missing');
	const journal = await api.get<{ id: string; title: string }[]>(`/api/journal/entries?workspace=${ws}`);
	const reviewed = journal.find((e) => e.title === ENTRIES[ENTRIES.length - 1].title);
	if (!reviewed) throw new Error('the restored journal entry is missing');

	// qinqin Night in the dark slot, accent null: the theme's own default, cyan.
	await api.call('PUT', '/api/rows/appearance', {
		version: 1,
		mode: theme.scheme,
		[theme.scheme]: { theme: theme.id, accent: null }
	});

	// Three sentences of 故乡 saved from the reader on the word 故乡, as a learner keeps them (the entry page lists
	// them with the book as their source).
	const hometown = await entryId('zh', '故乡');
	for (const [paragraph, hanzi] of [
		[0, HOMETOWN[0]],
		[2, HOMETOWN[2]],
		[3, '我所记得的故乡全不如此。']
	] as const) {
		const start = [...HOMETOWN[paragraph].slice(0, HOMETOWN[paragraph].indexOf('故乡'))].length;
		await api.post(`/api/entries/${hometown}/sentences`, {
			hanzi,
			source: { bookId: book.id, chapter: 0, paragraph, start, end: start + 2 }
		});
	}

	const random = generator(402);
	const events: unknown[] = [];
	const event = (ts: number, type: string, payload: unknown) =>
		events.push({ id: ulid(ts), workspaceId: ws, device: 'web', ts: new Date(ts).toISOString(), type, payload });
	// The learner skips about one day in nine; a session is in the morning or the evening, today's in the morning.
	const days = 70;
	const skipped = new Set<number>();
	for (let d = days; d >= 1; d--) if (random() < 0.11) skipped.add(d);
	const sessionStart = (d: number) => NOW - d * DAY - 18.5 * HOUR + (d === 0 || random() < 0.5 ? 7.5 : 19) * HOUR;
	const starts = new Map<number, number>();
	const startOf = (d: number) => {
		if (!starts.has(d)) starts.set(d, sessionStart(d));
		return starts.get(d)!;
	};
	const perDay = new Map<number, number>();

	// The words from 故乡 at the end of the list have a deck of their own beside the general one, made the day the
	// first of them was added.
	const storyFrom = WORDS.indexOf('故乡');
	const storyDeck = {
		workspaceId: ws,
		id: ulid(NOW - 20 * DAY),
		name: '故乡 · Lu Xun',
		createdAt: '',
		source: null,
		extra: {},
		updatedAt: iso(NOW),
		deletedAt: null
	};

	const cards = [];
	const stamp = iso(NOW);
	for (const [i, written] of WORDS.entries()) {
		const entry = await entryId('zh', written);
		const id = `c-vocab-${entry}`;
		// About one and a half words a day, the last ones this week.
		let d = Math.max(1, Math.round(days - (i * (days - 2)) / WORDS.length));
		while (skipped.has(d) && d > 1) d--;
		const inStory = i >= storyFrom && written !== '好';
		if (i === storyFrom) storyDeck.createdAt = iso(startOf(d) - 120_000);
		// About one word in eight, met for a while, was forgotten a few days ago (Again) and not reviewed since: these
		// are due at NOW, so today's session has a queue to show.
		let lapse = i % 8 === 3 ? 3 + (i % 3) : 0;
		while (lapse > 0 && skipped.has(lapse)) lapse++;
		if (lapse > 0 && d < lapse + 6) lapse = 0;
		cards.push({
			workspaceId: ws,
			id,
			kind: 'vocab',
			entryId: entry,
			written,
			entryKind: null,
			sentenceId: null,
			skipKinds: [],
			deckIds: inStory ? [storyDeck.id] : ['general'],
			createdAt: iso(startOf(d) - 60_000),
			extra: {},
			updatedAt: stamp,
			deletedAt: null
		});
		// Reviews at growing intervals; about one answer in ten is Again and starts the card over.
		let interval = 1;
		while (d >= 0) {
			while (skipped.has(d) && d > 0) d--;
			const forgotten = lapse > 0 && d <= lapse;
			if (forgotten) d = lapse;
			const again = forgotten || random() < 0.1;
			const n = perDay.get(d) ?? 0;
			perDay.set(d, n + 1);
			const ts = startOf(d) + n * 25_000;
			if (ts >= NOW) break;
			event(ts, 'review', {
				cardId: id,
				mode: 'vocab',
				grade: again ? 1 : random() < 0.15 ? 4 : 3,
				meta: { durationMs: 3000 + Math.floor(random() * 9000) }
			});
			if (forgotten) break;
			interval = again ? 1 : Math.max(1, Math.round(interval * (1.6 + random() * 0.8)));
			d -= interval;
			if (lapse > 0 && d < lapse) d = lapse;
		}
	}
	// Reading 故乡 on most days, in the evening; today at lunch.
	for (let d = days; d >= 0; d--) {
		if (d > 0 && (skipped.has(d) || random() < 0.3)) continue;
		const ts = d === 0 ? NOW - 6 * HOUR : NOW - d * DAY + 2.5 * HOUR;
		event(ts, 'read', { bookId: book.id, seconds: 600 + Math.floor(random() * 1500) });
	}
	await api.post('/api/sync/push', { cards, decks: [storyDeck], events });
	await settled(
		{ api, workspaces } as unknown as Learner,
		ws,
		cards.map((c) => c.id),
		false
	);
	return { api, workspaces, entryId, bookId: book.id, journalId: reviewed.id };
}
