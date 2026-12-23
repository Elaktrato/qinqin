// The book reader's Words panel (#68, #418, from BookView): the open chapter's tally and coverage once every
// paragraph has its matches, the whole-book count (on demand, per book and variant, memory only), and adding or
// marking words from the panel in the book's workspace. Built by BookReader at the place its effects had in
// BookView (the counter reset on another book or script, a finished chapter tally into the book count).
import { untrack } from 'svelte';
import { UserError } from '#lib/api/userError.ts';
import { getChapter } from '#lib/api/library.ts';
import { segmentWithReadings } from '#lib/api/segment.ts';
import { loadEntryBases } from '#lib/api/entryBases.ts';
import { loadRawStudyData, withStudy } from '#lib/studycore/data.ts';
import { pushStudy } from '#lib/studycore/commands/write.ts';
import { setKnownMarks } from '#lib/studycore/commands/keyed.ts';
import { familiarity } from '#lib/studycore/known.ts';
import { stateLineText } from './wordsPanel';
import { coverageOf, mergeTallies, tallyChapter, unknownList, type ChapterTally } from './coverage';
import { createBookCounter, type BookCounter } from './bookCounter';
import { addWords, markWords } from './wordActions';
import { displayRuns, paragraphString } from './paragraphText';
import type { BookReader } from './bookReader.svelte';

/** The book reader's Words panel and word states (#68): what each word's familiarity is and the bulk actions. */
export class ReaderWords {
	readonly #r: BookReader;

	readonly stateOf = (entryId: number) =>
		familiarity(entryId, this.#r.index, this.#r.display.settings.smartThreshold);
	// The popup's state line, only while words are highlighted.
	readonly wordStateLine = $derived.by(() => {
		const display = this.#r.display.settings;
		if (!display.highlightWords) return null;
		const idx = this.#r.index;
		const threshold = display.smartThreshold;
		return (entryId: number) => stateLineText(entryId, idx, threshold);
	});
	readonly chapterKey = $derived.by(() => {
		const content = this.#r.content;
		return content ? `${this.#r.id}:${content.n}:${this.#r.variant}` : '';
	});
	// The open chapter's tally, once every paragraph of it has its matches.
	readonly chapterTally = $derived.by<ChapterTally | null>(() => {
		const r = this.#r;
		if (!r.rail.wordsPanelOpen || !r.book || !r.content || r.readings.key !== this.chapterKey) return null;
		if (r.readings.progress.done < r.readings.progress.total) return null;
		return tallyChapter(
			r.content.n,
			r.book.language,
			r.paragraphs.map((p) => paragraphString(p)),
			r.readings.matches
		);
	});
	readonly chapterCounted = $derived.by(() =>
		this.chapterTally === null
			? null
			: {
					coverage: coverageOf(this.chapterTally, this.stateOf),
					list: unknownList(this.chapterTally, this.stateOf)
				}
	);

	// The whole-book count: on demand, per book and variant, memory only.
	#counter: BookCounter | null = null;
	bookVersion = $state(0);
	bookProgress = $state.raw<{ done: number; total: number } | null>(null);
	bookFailed = $state(0);
	readonly bookCounted = $derived.by(() => {
		void this.bookVersion;
		const counter = this.#counter;
		if (counter === null || this.#r.chapterCount === 0 || counter.tallies.size < this.#r.chapterCount) return null;
		const t = mergeTallies(counter.tallies.values());
		return { coverage: coverageOf(t, this.stateOf), list: unknownList(t, this.stateOf) };
	});

	constructor(reader: BookReader) {
		this.#r = reader;
		const r = reader;
		$effect(() => {
			void r.id;
			void r.variant;
			untrack(() => {
				this.#counter?.abort();
				this.#counter = null;
				this.bookProgress = null;
				this.bookFailed = 0;
				this.bookVersion++;
			});
		});
		$effect(() => {
			const t = this.chapterTally;
			const n = r.content?.n;
			if (t === null || n === undefined) return;
			untrack(() => {
				this.bookCounter()?.put(n, t);
				this.bookVersion++;
			});
		});
	}

	bookCounter = (): BookCounter | null => {
		const r = this.#r;
		const b = r.book;
		if (!b) return null;
		const v = r.variant;
		const id = r.id;
		this.#counter ??= createBookCounter({
			getChapter: (n) => getChapter(id, n),
			segment: (text, signal) => segmentWithReadings(b.language, text, signal),
			displayRuns: (p) => displayRuns(p, v),
			lang: b.language
		});
		return this.#counter;
	};

	countBook = async (): Promise<void> => {
		const c = this.bookCounter();
		if (!c) return;
		const chapterCount = this.#r.chapterCount;
		this.bookProgress = { done: 0, total: chapterCount };
		const { failed } = await c.count(chapterCount, (done, total) => (this.bookProgress = { done, total }));
		if (this.#counter !== c) return;
		this.bookFailed = failed.length;
		this.bookProgress = null;
		this.bookVersion++;
	};

	cancelBook = (): void => {
		this.#counter?.abort();
		this.bookProgress = null;
	};

	bookWorkspace = (): number => {
		const wsId = this.#r.studyWorkspaceId;
		if (wsId === null) throw new UserError('reader.error.noWorkspace');
		return wsId;
	};

	addFromPanel = (ids: number[], target: { id: string; name: string }) => {
		const session = this.#r.session;
		const wsId = this.bookWorkspace();
		return this.#r.batched(() =>
			addWords({
				workspaceId: wsId,
				entryIds: ids,
				target,
				now: new Date(),
				bases: (x) => loadEntryBases(session.caches.entryBases, x),
				raw: () => loadRawStudyData(session.study, wsId),
				push: withStudy(session.study, pushStudy)
			})
		);
	};

	markFromPanel = (ids: number[]) => {
		const r = this.#r;
		const wsId = this.bookWorkspace();
		return r.batched(async () => {
			const res = await markWords({
				workspaceId: wsId,
				entryIds: ids,
				marked: r.index.marks,
				on: true,
				set: withStudy(r.session.study, setKnownMarks)
			});
			return { written: res.written, undo: () => r.batched(res.undo) };
		});
	};
}
