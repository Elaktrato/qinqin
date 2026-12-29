<script lang="ts">
	// The practice exams (#659) under Practice: loads the language's exam packs, the learner's handed-in exams (their
	// `exam` events) and the exam being taken, and shows the screen the address names (route.ts). Exams are drawn,
	// timed and graded here; handing one in writes its `exam` event through the outbox.
	import { untrack } from 'svelte';
	import { goto } from '$app/navigation';
	import { getLanguage, t } from '#lib/i18n/index.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { useSession } from '#lib/context/context.ts';
	import type { StudyEventBody, Workspace } from '#lib/api/types.ts';
	import { loadStudyHistory } from '#lib/studycore/data.ts';
	import { readHanScript } from '#lib/languages/hanScript.ts';
	import { PageHead, Skeleton, StateNote } from '#lib/ui/index.ts';
	import { practiceHref, type PracticeRoute } from '../route';
	import { getExamPack, listExamPacks } from './api';
	import {
		drawExam,
		examEvent,
		examHistory,
		examNoteEvent,
		planMinutes,
		questionsOf,
		seenItems,
		type ExamHistory,
		type ExamNote,
		type ExamPlan
	} from './exam';
	import type { ExamPack, ExamPackInfo } from './pack';
	import { scriptedExam } from './examScript';
	import { clearRunning, examStorage, loadRunning, saveRunning, secondsLeft, type RunningExam } from './running';
	import { missedQuestions } from './report';
	import { defaultExamPack, studiedLevels } from './level';
	import ExamHome from './ExamHome.svelte';
	import ExamStart from './ExamStart.svelte';
	import ExamRun from './ExamRun.svelte';
	import ExamReport from './ExamReport.svelte';
	import ExamReports from './ExamReports.svelte';
	import ExamPrint from './ExamPrint.svelte';

	let { workspace, route }: { workspace: Workspace; route: PracticeRoute } = $props();

	const session = useSession();
	const storage = examStorage();

	let packs = $state.raw<ExamPackInfo[] | null>(null);
	let history = $state.raw<ExamHistory | null>(null);
	let running = $state.raw<RunningExam | null>(null);
	// The running exam is in storage: when it is gone from there, another tab handed it in or dropped it.
	let persisted = false;
	let full = $state.raw<ReadonlyMap<string, ExamPack>>(new Map());
	// The scopes of the learner's known-mark declarations ("JLPT words (approximate) · ≈ N4"): the home opens on the
	// level after the one declared known (./level.ts).
	let declared = $state.raw<readonly string[]>([]);
	// The level decks the learner works through (most cards reviewed): the home opens on the highest (./level.ts).
	let studied = $state.raw<readonly string[]>([]);
	let error = $state('');
	let seq = 0;

	$effect(() => {
		const ws = workspace;
		const mine = ++seq;
		packs = null;
		history = null;
		declared = [];
		studied = [];
		error = '';
		handInError = '';
		// A local, so the effect depends on the workspace only (reading `running` back would loop).
		const kept = loadRunning(storage, ws.id);
		running = kept;
		persisted = kept !== null;
		// Loaded apart: a report needs only the history, so a failed pack list (offline) still shows it.
		const failed = (err: unknown) => {
			if (mine === seq) error = errorText(err, t('practice.exam.loadFailed'));
		};
		listExamPacks(ws.language).then((list) => {
			if (mine !== seq) return;
			packs = list;
			// Every level fetched while online, so the service worker keeps it and an exam starts offline (README,
			// Routes); the pack a screen wants comes through `wanted`, with its errors, and both share one fetch.
			void keepPacks(list, mine);
		}, failed);
		loadStudyHistory(session.study, ws.id).then((h) => {
			// Merged with what a hand-in meanwhile added: the snapshot may be older than its event.
			if (mine !== seq) return;
			history = mergeHistory(examHistory(h.examEvents ?? []), history);
			declared = (h.knownDeclared ?? []).map((d) => d.batch.scope);
			const reviewed = new Set<string>();
			for (const r of h.reviews) reviewed.add(r.payload.cardId);
			studied = studiedLevels(h.decks, h.cards, reviewed);
		}, failed);
	});

	// Pack fetches in flight by id, shared by keepPacks and the `wanted` effect so a pack is fetched once at a time.
	const fetching = new Map<string, Promise<ExamPack | null>>();
	function fetchPack(id: string): Promise<ExamPack | null> {
		const inFlight = fetching.get(id);
		if (inFlight !== undefined) return inFlight;
		const p = getExamPack(id).then((pack) => {
			if (pack !== null) {
				full = new Map([...full, [id, pack]]);
				// An earlier failure of this pack no longer stands (keepPacks may load it after the screen's fetch failed).
				if (packErrors.has(id)) setPackError(id, '');
			}
			return pack;
		});
		const done = () => fetching.delete(id);
		p.then(done, done);
		fetching.set(id, p);
		return p;
	}

	async function keepPacks(list: readonly ExamPackInfo[], mine: number) {
		for (const info of list) {
			if (mine !== seq) return;
			if (full.has(info.packId)) continue;
			try {
				await fetchPack(info.packId);
			} catch {
				// Fetched again when its level is opened; that fetch shows the error.
			}
		}
	}

	function mergeHistory(loaded: ExamHistory, current: ExamHistory | null): ExamHistory {
		if (current === null) return loaded;
		const exams = [...loaded.exams];
		for (const e of current.exams) if (!exams.some((x) => x.id === e.id)) exams.push(e);
		exams.sort((a, b) => (a.ts < b.ts ? 1 : a.ts > b.ts ? -1 : a.id < b.id ? 1 : -1));
		return { exams, notes: new Map([...loaded.notes, ...current.notes]) };
	}

	// The level the home shows (a tab per pack): the one picked, else the learner's own level (./level.ts).
	let selected = $state<string | null>(null);
	const lastPack = $derived(
		history === null || history.exams.length === 0
			? null
			: history.exams.reduce((a, b) => (b.ts > a.ts ? b : a)).pack
	);
	const ownLevel = $derived(packs === null ? null : defaultExamPack(packs, { lastPack, declared, studied }));
	const homePack = $derived(
		packs?.find((p) => p.packId === selected) ?? packs?.find((p) => p.packId === ownLevel) ?? packs?.[0] ?? null
	);
	const record = $derived(
		route.view === 'examReport' || route.view === 'examPrint'
			? (history?.exams.find((e) => e.id === route.id) ?? null)
			: null
	);
	// The pack a screen needs in full (its items): the start screen's, else the home's for its counts.
	// A report needs it only for explanations its event has not kept (examPayload); without the pack it shows none.
	const wanted = $derived(
		route.view === 'examStart'
			? route.pack
			: route.view === 'exam'
				? (homePack?.packId ?? null)
				: record !== null && missedQuestions(record).some(({ q }) => !q.explanation[getLanguage()])
					? record.pack
					: null
	);
	const installed = $derived(
		new Map(questionsOf((record && full.get(record.pack)?.items) ?? []).map(({ q }) => [q.id, q]))
	);
	// A failed fetch's error belongs to its pack only, and is retried when that pack is wanted again.
	let packErrors = $state.raw<ReadonlyMap<string, string>>(new Map());
	const packError = $derived(wanted === null ? '' : (packErrors.get(wanted) ?? ''));
	const setPackError = (id: string, text: string) => {
		const next = new Map(packErrors);
		if (text === '') next.delete(id);
		else next.set(id, text);
		packErrors = next;
	};
	$effect(() => {
		const id = wanted;
		// Untracked: keepPacks adds other levels, which must not refetch (and re-announce) a pack that failed.
		if (id === null || untrack(() => full.has(id))) return;
		untrack(() => setPackError(id, ''));
		fetchPack(id).then(
			(p) => {
				if (p === null) setPackError(id, t('practice.exam.packUnreadable'));
			},
			(err) => setPackError(id, errorText(err, t('practice.exam.loadFailed')))
		);
	});

	// An exam whose hand-in was cut off (README, Exams) is due as it was handed in; one whose time is up, as it stands.
	const due = (exam: RunningExam) => exam.handIn !== undefined || secondsLeft(exam, Date.now()) === 0;

	// A due exam is handed in whenever the exams open or the screen
	// changes, before a start screen could offer to replace it; its report opens when it was on the exam screen. A
	// microtask, so the hand-in's state is not read by this effect.
	$effect(() => {
		const view = route.view;
		const exam = running;
		if (exam !== null && due(exam)) {
			queueMicrotask(() => void handIn(exam, view === 'examRun'));
		}
	});

	async function start(pack: ExamPack, plan: ExamPlan, translated: boolean) {
		// An open exam whose time is up, or that is being handed in, is handed in, not replaced.
		if (running !== null && (due(running) || saving(running))) {
			// False and still running: it could not be kept (the error shows); gone: another tab handed it in.
			if (!(await handIn(running, false)) && running !== null) return;
		}
		const { items, instructions } = await scriptedExam(
			{
				items: drawExam(pack, plan, seenItems(history?.exams ?? [], pack.packId)),
				instructions: Object.fromEntries(pack.types.map((x) => [x.type, x.instruction]))
			},
			pack.language,
			readHanScript(workspace.settings)
		);
		const exam: RunningExam = {
			pack: pack.packId,
			version: pack.version,
			level: pack.level,
			scoring: pack.scoring,
			mode: plan.mode,
			...(plan.part !== undefined ? { part: plan.part } : {}),
			minutes: planMinutes(pack, plan),
			startedAt: Date.now(),
			items,
			answers: {},
			flagged: [],
			translated,
			instructions
		};
		running = exam;
		handInError = '';
		// The replaced exam goes from storage first, so a failed write cannot leave it behind.
		clearRunning(storage, workspace.id);
		persisted = saveRunning(storage, workspace.id, exam);
		void goto(practiceHref({ view: 'examRun' }));
	}

	/**
	 * gone: the stored copy of a kept exam is missing or another exam (another tab handed it in, dropped it or started
	 * one); then `running` follows storage. An exam storage never kept (none, full or blocked) lives in memory only.
	 */
	function gone(exam: RunningExam): boolean {
		const stored = loadRunning(storage, workspace.id);
		const same = stored !== null && stored.startedAt === exam.startedAt && stored.pack === exam.pack;
		if (!persisted || same) return false;
		running = stored;
		return true;
	}

	function change(exam: RunningExam) {
		if (gone(exam)) return;
		running = exam;
		// Once kept, the exam counts as kept even if a later write fails (the older copy is still there).
		persisted = saveRunning(storage, workspace.id, exam) || persisted;
	}

	async function discard() {
		// An exam whose time is up, or that is being handed in, is handed in as it stands, never dropped.
		if (running !== null && (due(running) || saving(running))) {
			if (!(await handIn(running, false)) && running !== null) return;
		} else {
			running = null;
			clearRunning(storage, workspace.id);
		}
		void goto(practiceHref({ view: 'exam' }));
	}

	let handInError = $state('');
	// Hand-ins in flight by exam (workspace, pack, start): a second call for the same exam (button, clock, Start,
	// Discard, or the same workspace opened again while it saves) waits for its answer instead of keeping it twice.
	const pending = new Map<string, Promise<boolean>>();
	let flying = $state.raw<ReadonlySet<string>>(new Set());
	const examKey = (ws: number, exam: RunningExam) => `${ws}:${exam.pack}:${exam.startedAt}`;
	const saving = (exam: RunningExam) => flying.has(examKey(workspace.id, exam));
	const handingIn = $derived(running !== null && saving(running));

	/** handIn writes the exam's event and opens its report when `open`; false when it could not be kept or was gone. */
	function handIn(exam: RunningExam, open = true): Promise<boolean> {
		const key = examKey(workspace.id, exam);
		const inFlight = pending.get(key);
		if (inFlight !== undefined) return inFlight;
		if (gone(exam)) return Promise.resolve(false);
		const me = save(exam, open).finally(() => {
			pending.delete(key);
			flying = new Set(pending.keys());
		});
		pending.set(key, me);
		flying = new Set(pending.keys());
		return me;
	}

	async function save(exam: RunningExam, open: boolean): Promise<boolean> {
		handInError = '';
		// The exam's own workspace: a switch while it saves must not touch the next workspace's exam or history.
		const wsId = workspace.id;
		const now = Date.now();
		const seconds = Math.min(exam.minutes * 60, Math.max(0, Math.round((now - exam.startedAt) / 1000)));
		const {
			flagged: _flagged,
			startedAt: _startedAt,
			translated: _translated,
			instructions: _instructions,
			handIn: _handIn,
			...rest
		} = exam;
		// A hand-in begun before (cut off by a reload or a closed app) is sent again as it was, with the same id.
		const event =
			exam.handIn?.workspaceId === wsId
				? exam.handIn
				: examEvent(wsId, { ...rest, seconds }, now, ['en', getLanguage()]);
		// Kept with the exam before it is sent: a hand-in cut off from here on repeats this event, never a second one.
		if (exam.handIn !== event) {
			const marked = { ...exam, handIn: event };
			if (saveRunning(storage, wsId, marked) && running === exam) running = marked;
		}
		// In flight until the exam is cleared, so neither the button nor the clock hands it in twice meanwhile.
		return keep(event, exam, wsId, open);
	}

	async function keep(event: StudyEventBody, exam: RunningExam, wsId: number, open: boolean): Promise<boolean> {
		// By workspace, not load: the same workspace loaded again meanwhile (a reload, a switch back) still has this
		// exam open from storage, and it must close.
		const here = () => wsId === workspace.id;
		const kept = await session.outbox.recordEvent(event);
		if (kept === null) {
			if (here()) handInError = t('practice.exam.run.handInFailed');
			return false;
		}
		// Cleared only while storage holds this exam or none: never another tab's newer exam.
		const left = loadRunning(storage, wsId);
		if (left === null || (left.startedAt === exam.startedAt && left.pack === exam.pack))
			clearRunning(storage, wsId);
		if (!here()) return true;
		const before = history;
		try {
			const loaded = examHistory([...((await loadStudyHistory(session.study, wsId)).examEvents ?? []), kept]);
			if (!here()) return true;
			history = loaded;
		} catch {
			if (!here()) return true;
			// The event is kept; the report still opens from it.
			history = mergeHistory(examHistory([kept]), before);
		}
		// Cleared last, so the exam screen does not flash its "no exam" state before the report opens; only while it is
		// still this exam (a new one may not be started meanwhile, but never lose one).
		if (running !== null && running.startedAt === exam.startedAt && running.pack === exam.pack) running = null;
		if (open) void goto(practiceHref({ view: 'examReport', id: kept.id }));
		return true;
	}

	async function saveNote(note: Omit<ExamNote, 'ts'>): Promise<boolean> {
		// Only into the exam's own workspace: after a switch during the AI call its exam is no longer in the history.
		if (!history?.exams.some((e) => e.id === note.exam)) return false;
		const mine = seq;
		const kept = await session.outbox.recordEvent(examNoteEvent(workspace.id, note));
		if (kept === null || history === null || mine !== seq) return kept !== null;
		const notes = new Map(history.notes);
		notes.set(note.exam, { ...note, ts: kept.ts });
		history = { exams: history.exams, notes };
		return true;
	}

	const startPack = $derived(route.view === 'examStart' ? (full.get(route.pack) ?? null) : null);
</script>

{#if route.view === 'examRun'}
	{#if running === null}
		<PageHead title={t('practice.exam.title')} back={practiceHref({ view: 'exam' })} />
		<StateNote
			kind="empty"
			layout="inline"
			icon="test"
			title={t('practice.exam.run.noneTitle')}
			text={t('practice.exam.run.none')}
		/>
	{:else}
		{#key `${workspace.id}:${running.pack}:${running.startedAt}`}
			<ExamRun
				exam={running}
				lang={workspace.language}
				busy={handingIn}
				error={handInError}
				onchange={change}
				onhandin={(exam) => void handIn(exam)}
				onleave={() => void goto(practiceHref({ view: 'exam' }))}
			/>
		{/key}
	{/if}
{:else if record !== null && route.view === 'examPrint'}
	<ExamPrint {record} {installed} lang={workspace.language} />
{:else if record !== null}
	{#key record.id}
		<ExamReport
			{record}
			{installed}
			note={history?.notes.get(record.id) ?? null}
			lang={workspace.language}
			onnote={saveNote}
		/>
	{/key}
{:else if route.view === 'examReports' && history !== null}
	<ExamReports {history} />
{:else if error}
	<PageHead title={t('practice.exam.title')} back={practiceHref({ view: 'list' })} />
	<StateNote kind="error" text={error} />
{:else if packs === null || history === null}
	<PageHead title={t('practice.exam.title')} back={practiceHref({ view: 'list' })} />
	<Skeleton count={4} />
{:else if route.view === 'examStart'}
	{#if startPack !== null}
		<ExamStart
			pack={startPack}
			plan={route.plan}
			{running}
			onstart={(plan, translated) => void start(startPack, plan, translated)}
			ondiscard={() => void discard()}
		/>
	{:else}
		<PageHead title={t('practice.exam.title')} back={practiceHref({ view: 'exam' })} />
		{#if packError}<StateNote kind="error" text={packError} />{:else}<Skeleton count={4} />{/if}
	{/if}
{:else if route.view === 'examReport' || route.view === 'examPrint'}
	<PageHead title={t('practice.exam.report.title')} back={practiceHref({ view: 'exam' })} />
	<StateNote
		kind="not-found"
		layout="inline"
		icon="test"
		title={t('practice.exam.report.missingTitle')}
		text={t('practice.exam.report.missing')}
	/>
{:else}
	<ExamHome
		{packs}
		selected={homePack?.packId ?? ''}
		onselect={(id) => (selected = id)}
		pack={homePack === null ? null : (full.get(homePack.packId) ?? null)}
		{packError}
		{history}
		{running}
		onresume={() => void goto(practiceHref({ view: 'examRun' }))}
	/>
{/if}
