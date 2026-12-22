<script lang="ts">
	// The lesson player (#222): a full-screen flow like the study session (the frame hides the bottom bar under
	// /courses/play), a thin progress line, the step, docked actions, and a summary at the end. It hosts every lesson
	// kind (flow.ts), the unit tests, section exams and placement exams (tests.ts, #224), whose summary shows what to
	// review and offers Try again. Steps push no history: Back leaves the lesson (Ruling 5).
	import { goto } from '$app/navigation';
	import { onMount, tick } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { readAudioSettings } from '#lib/audio/settings.ts';
	import { useSession } from '#lib/context/context.ts';
	import { getLanguage, t } from '#lib/i18n/index.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import { contextForData } from '#lib/studycore/currentContext.ts';
	import { EMPTY_KNOWN_INDEX } from '#lib/studycore/known.ts';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import { Button, IconButton, ProgressLine, Skeleton } from '#lib/ui/index.ts';
	import { splitPoint } from '#lib/studycore/grammarRuns.ts';
	import { grammarHref } from '#lib/features/grammar/route.ts';
	import { explanationPrefs } from '#lib/features/grammar/review/review.ts';
	import { systemLabel } from '#lib/features/scripts/labels.ts';
	import { scriptsHref } from '#lib/features/scripts/route.ts';
	import type { CourseLesson, CourseUnit } from '#lib/api/courses.ts';
	import { readHanScript } from '#lib/languages/hanScript.ts';
	import { addCourseCards, courseDeckId, recordFirstReviews } from './cards';
	import BuildQuestion from './BuildQuestion.svelte';
	import ChoiceQuestion from './ChoiceQuestion.svelte';
	import ChooseStep from './ChooseStep.svelte';
	import {
		convertGaps,
		convertInfo,
		scriptConverter,
		scriptVariant,
		testReading,
		type Convert
	} from './courseScript';
	import NotePage from './NotePage.svelte';
	import { CourseView } from './courseView.svelte';
	import { buildLessonFlow, scoreOf, wordGrades, type Step, type WordInfo } from './flow';
	import GrammarStep from './GrammarStep.svelte';
	import { courseGlosses, courseKnownIndex, loadCharacterInfo, loadGrammarItems, loadWordInfo } from './lessonData';
	import LessonStart from './LessonStart.svelte';
	import { lessonParts, lessonWords } from './lessonStart';
	import { courseEvent, recordCourseEvent } from './progress';
	import ReadingStep from './ReadingStep.svelte';
	import { reachedEntries } from './readingText';
	import { lessonLabel, roadmap, titleText } from './roadmap';
	import { courseHref, type CourseRoute } from './route';
	import { FlowRun } from './run.svelte';
	import {
		buildSectionExam,
		buildUnitTest,
		decide,
		judge,
		placementNext,
		reviewOf,
		wordsToLoad,
		type GapItem,
		type PlacementStep,
		type Review
	} from './tests';
	import PlayerResult from './PlayerResult.svelte';
	import WordCard from './WordCard.svelte';

	let { route }: { route: Exclude<CourseRoute, { view: 'roadmap' }> } = $props();

	const session = useSession();
	const workspace = session.workspaces.current;
	// The page is keyed on its route (CoursesPage).
	// svelte-ignore state_referenced_locally
	const view = workspace === null ? null : new CourseView(session, workspace, route.course);
	const deviceVoice = readAudioSettings(workspace?.settings).deviceVoice;
	const roman = useRomanisation();
	const back = courseHref({ view: 'roadmap', course: null });

	type Found = { unit: CourseUnit | null; lesson: CourseLesson | null; title: string; locked: boolean };
	let status = $state<'loading' | 'ready' | 'gone' | 'locked' | 'error' | 'unavailable'>('loading');
	let found = $state.raw<Found | null>(null);
	let info = $state.raw<Map<string, WordInfo>>(new Map());
	// The words as stored (simplified): cards keep these, `info` is what the lesson shows.
	let stored = new Map<string, WordInfo>();
	let characters = $state.raw<Map<string, WordInfo>>(new Map());
	// The course's Chinese in the learner's script (simplified as written, or converted to traditional).
	let convert = $state.raw<Convert>((text: string) => text);
	let run = $state<FlowRun | null>(null);
	let words = $state.raw<string[]>([]);
	let cards = false;
	let passPercent = $state(0);
	let grammarScore = $state<{ score: number; total: number } | null>(null);
	let summary = $state<{
		score: number;
		total: number;
		passed: boolean | null;
		added: number;
		error: string;
		skipped: boolean;
	} | null>(null);
	// A test's questions, its grammar items, what to review, and placement's next step (#224).
	let testSteps = $state.raw<Step[]>([]);
	let grammarItems = $state.raw<Map<string, GapItem[]>>(new Map());
	let review = $state.raw<Review | null>(null);
	let placement = $state.raw<PlacementStep | null>(null);
	let attempt = 0;
	let saving = $state(false);
	let stepHeading = $state<HTMLElement | null>(null);
	let continueButton = $state<HTMLElement | undefined>(undefined);
	// A lesson opens on its start page (#360, LessonStart); tests and exams start at once.
	let begun = $state(false);
	let planned = $state.raw<Step[]>([]);
	const language = $derived(view?.course?.language ?? workspace?.language ?? '');

	onMount(() => {
		void start();
	});

	/**
	 * moveOn (#488): a lesson this device does not offer (no voice for a listening lesson, a stale link) or one with
	 * nothing to practise is never shown as an empty screen: the player goes on to the next step, or back to the course.
	 */
	async function moveOn(): Promise<void> {
		const course = view?.course;
		const state = view?.state;
		const here = route.view === 'lesson' ? courseHref(route) : '';
		const next = course && state ? roadmap(course, state, getLanguage()).next : null;
		await goto(next !== null && next.href !== here ? next.href : back, { replace: true });
	}

	async function start(): Promise<void> {
		if (view === null) {
			status = 'error';
			return;
		}
		await view.load();
		const course = view.course;
		const state = view.state;
		if (view.status !== 'ready' || course === null || state === null) {
			status = view.status === 'error' ? 'error' : 'gone';
			return;
		}
		const units = course.sections.flatMap((s) => s.units);
		// This workspace's glosses, in its effective dictionary order once the installed dictionaries are known.
		await session.dictionaries.ready();
		const glossWorkspace = session.workspaces.current?.id === view.workspaceId ? session.workspaces.current : null;
		const order = session.dictionaries.prefs(glossWorkspace).order;
		const glosses = courseGlosses(session.caches.courses, glossWorkspace ?? { id: view.workspaceId }, order);
		const met = new Set(state.met);
		const seed = `${route.course}:${Date.now()}`;
		// The voice the course view found (AI voice or device voice, shown.ts).
		const voice = view.voice ?? false;
		const current = session.workspaces.current;
		convert = await scriptConverter(
			course.language,
			readHanScript(current?.id === view.workspaceId ? current.settings : null)
		);
		let steps: Step[];
		attempt += 1;
		if (route.view !== 'lesson') {
			const history = view.history;
			const index =
				history === null
					? EMPTY_KNOWN_INDEX
					: courseKnownIndex(history, contextForData(session.zone, history, view.workspaceId).clock);
			const unit = route.view === 'test' ? (units.find((u) => u.id === route.unit) ?? null) : null;
			const section =
				route.view === 'test' ? null : (course.sections.find((s) => s.id === route.section) ?? null);
			if (unit === null && section === null) return void (status = 'gone');
			const testSeed = `${seed}:${attempt}`;
			// A test whose words or grammar could not load (offline, a server error) is not one with nothing to ask
			// (Ruling 9): it neither passes nor records anything; the learner can try again.
			const report = { failed: false };
			const points = (unit ? [unit] : section!.units).flatMap((u) =>
				u.lessons.flatMap((l) => (l.kind === 'grammar' && l.available ? [l.point] : []))
			);
			// The words and the grammar items load side by side.
			[info, grammarItems] = await Promise.all([
				loadWordInfo(
					wordsToLoad(course, unit ? { unit: unit.id } : { section: section!.id }, index, testSeed),
					undefined,
					report,
					glosses,
					order
				),
				loadGrammarItems(points, undefined, report)
			]);
			stored = info;
			info = convertInfo(info, convert);
			const input = {
				course,
				info,
				index,
				voice,
				readingOf: (w: WordInfo) => testReading(w, course.language, convert, roman),
				grammar: grammarItems,
				seed: testSeed
			};
			const flow = unit
				? buildUnitTest({ ...input, unit: unit.id })!
				: buildSectionExam({ ...input, section: section!.id })!;
			steps = convertGaps(flow.steps, convert);
			testSteps = steps;
			passPercent = flow.passPercent;
			const title = unit
				? t('courses.player.test', { unit: titleText(unit.title, getLanguage()) })
				: t(route.view === 'placement' ? 'courses.player.placement' : 'courses.player.exam', {
						section: titleText(section!.title, getLanguage())
					});
			found = { unit, lesson: null, title, locked: false };
			if (report.failed) return void (status = 'unavailable');
		} else {
			const unit = units.find((u) => u.id === route.unit);
			if (!unit)
				return void (view.filledLesson(route.unit, route.lesson) !== null ? await moveOn() : (status = 'gone'));
			const unitState = state.sections.flatMap((s) => s.units).find((u) => u.id === unit.id)!;
			const lesson =
				unit.lessons.find((l) => l.id === route.lesson) ??
				unitState.catchUp.find((c) => c.id === route.lesson) ??
				null;
			if (lesson === null) {
				// A lesson the server filled that this device leaves out: on to the next step (#488).
				if (view.filledLesson(unit.id, route.lesson) !== null) return void (await moveOn());
				return void (status = 'gone');
			}
			const ls = unitState.lessons.find((l) => l.id === lesson.id);
			found = { unit, lesson, title: lessonLabel(lesson), locked: ls?.status === 'locked' };
			if (found.locked) return void (status = 'locked');
			// One read of the unit's words (a words lesson adds its own from other units) beside a script lesson's
			// characters; glosses read this session are not asked for again.
			const all = units.flatMap((u) => u.words);
			const extra =
				lesson.kind === 'words'
					? lesson.words.map((k) => all.find((w) => w.key === k)).filter((w) => w !== undefined)
					: [];
			[info, characters] = await Promise.all([
				loadWordInfo([...unit.words, ...extra], undefined, undefined, glosses, order),
				lesson.kind === 'script'
					? loadCharacterInfo(course.language, lesson.characters, undefined, order)
					: characters
			]);
			stored = info;
			info = convertInfo(info, convert);
			characters = convertInfo(characters, convert);
			const uiLanguage = getLanguage();
			// The grammar lesson in the workspace's explanation language (#766): its choice, its meaning language, the interface's.
			const here = session.workspaces.current;
			const grammarLanguages =
				here?.id === view.workspaceId
					? explanationPrefs(session, here).filter((l): l is string => l !== null)
					: [uiLanguage];
			const flow = buildLessonFlow({
				course,
				info,
				met,
				voice,
				seed,
				characters,
				uiLanguage,
				grammarLanguages,
				convert,
				unit: unit.id,
				lesson
			})!;
			// Nothing to practise (a unit without words, a voice gone since): never an empty lesson (#488).
			if (flow.steps.length === 0) return void (await moveOn());
			steps = flow.steps;
			words = flow.words;
			cards = flow.cards;
			void recordCourseEvent(
				session,
				courseEvent(view.workspaceId, {
					kind: 'lesson-started',
					course: course.id,
					unit: unit.id,
					lesson: lesson.id
				})
			).catch(() => undefined);
		}
		const total = steps.length;
		planned = steps;
		run = new FlowRun(steps, {
			retry: route.view === 'lesson',
			// A placement exam stops once decided (Ruling 14).
			stopWhen:
				route.view === 'placement'
					? (r) => decide(scoreOf(r).score, scoreOf(r).total, total, passPercent) !== null
					: undefined
		});
		status = 'ready';
		if (run.done) await finish();
		await tick();
		if (showStart) document.querySelector<HTMLElement>('.lesson-start h1')?.focus();
		else stepHeading?.focus();
	}

	async function begin(): Promise<void> {
		begun = true;
		await tick();
		stepHeading?.focus();
	}

	async function choose(choice: string): Promise<void> {
		run?.answer(choice);
		await tick();
		continueButton?.focus();
	}

	async function next(): Promise<void> {
		if (run === null) return;
		run.next();
		if (run.done) {
			await finish();
			return;
		}
		await tick();
		stepHeading?.focus();
	}

	async function grammarDone(score: number, total: number): Promise<void> {
		grammarScore = { score, total };
		await next();
	}

	async function finish(): Promise<void> {
		const course = view?.course;
		const state = view?.state;
		if (!view || !course || !state || run === null || summary !== null || saving) return;
		saving = true;
		const results = run.results;
		const { score, total } = grammarScore ?? scoreOf(results);
		let added = 0;
		let error = '';
		let passed: boolean | null = null;
		let skipped = false;
		try {
			if (route.view === 'lesson' && found?.unit && found.lesson) {
				// The lesson counts first (the outbox keeps it offline); its cards need the server.
				await recordCourseEvent(
					session,
					courseEvent(view.workspaceId, {
						kind: 'lesson-finished',
						course: course.id,
						unit: found.unit.id,
						lesson: found.lesson.id,
						score,
						total,
						words
					})
				);
				if (cards && words.length > 0) {
					try {
						const created = await addCourseCards(
							session.study,
							view.workspaceId,
							course,
							words.map((k) => stored.get(k)).filter((w): w is WordInfo => w !== undefined)
						);
						added = created.length;
						const grades = wordGrades(words, results);
						const byEntry = new Map([...grades].map(([k, g]) => [info.get(k)?.entryId ?? -1, g]));
						await recordFirstReviews(session, view.workspaceId, created, byEntry);
					} catch (err) {
						error = errorText(err, t('courses.summary.cardsFailed'));
					}
				}
			} else if (route.view === 'test' && found?.unit) {
				passed = judge(score, total, passPercent);
				review = reviewOf(course, testSteps, results);
				const us = state.sections.flatMap((s) => s.units).find((u) => u.id === found!.unit!.id);
				const early = us === undefined || us.lessons.some((l) => l.status !== 'done');
				skipped = passed && early;
				await recordCourseEvent(
					session,
					courseEvent(view.workspaceId, {
						kind: 'unit-test',
						course: course.id,
						unit: found.unit.id,
						score,
						total,
						passed,
						early
					})
				);
			} else if (route.view === 'exam' || route.view === 'placement') {
				passed = judge(score, total, passPercent);
				review = reviewOf(course, testSteps, results);
				skipped = passed;
				await recordCourseEvent(
					session,
					courseEvent(view.workspaceId, {
						kind: 'section-exam',
						course: course.id,
						section: route.section,
						score,
						total,
						passed
					})
				);
				if (route.view === 'placement') {
					placement = placementNext(course.sections, route.section, passed);
					if ('place' in placement)
						await recordCourseEvent(
							session,
							courseEvent(view.workspaceId, {
								kind: 'placement',
								course: course.id,
								section: placement.place
							})
						);
				}
			}
			await view.reread();
		} catch (err) {
			error = errorText(err, t('courses.summary.saveFailed'));
		}
		summary = { score, total, passed, added, error, skipped };
		saving = false;
		await tick();
		stepHeading?.focus();
	}

	/** Try again: a new test with a new seed (Ruling 10). */
	async function retry(): Promise<void> {
		summary = null;
		review = null;
		placement = null;
		run = null;
		status = 'loading';
		await start();
	}

	/** Start here: placement into the section after the passed exam (Ruling 13). */
	async function startHere(section: string): Promise<void> {
		const course = view?.course;
		if (!view || !course || saving) return;
		saving = true;
		try {
			await recordCourseEvent(
				session,
				courseEvent(view.workspaceId, { kind: 'placement', course: course.id, section })
			);
			await goto(back);
		} catch (err) {
			if (summary) summary = { ...summary, error: errorText(err, t('courses.summary.saveFailed')) };
		} finally {
			saving = false;
		}
	}

	const stoppedEarly = $derived(route.view === 'placement' && summary !== null && summary.total < testSteps.length);
	const nextStep = $derived(
		view?.course && view.state && summary ? roadmap(view.course, view.state, getLanguage()).next : null
	);
	const step = $derived(run?.step ?? null);
	const isTest = $derived(route.view !== 'lesson');
	const variant = $derived(scriptVariant(convert));
	const lang = $derived(studyLang(language, { variant }) ?? language);
	const reached = $derived(reachedEntries(view?.course, view?.state?.met, view?.history?.known));
	const unitText = $derived.by(() => {
		const text = found?.unit?.text ?? null;
		return text === null ? null : { ...text, title: convert(text.title), body: convert(text.body) };
	});
	const showStart = $derived(
		route.view === 'lesson' && !begun && status === 'ready' && run !== null && summary === null
	);
	// The start page's content: where the lesson sits, its words or characters, its grammar point and its parts.
	const opening = $derived.by(() => {
		const unit = found?.unit;
		const lesson = found?.lesson;
		if (!showStart || !unit || !lesson || run === null) return null;
		const unitTitle = titleText(unit.title, getLanguage());
		const n = unit.lessons.findIndex((l) => l.id === lesson.id);
		const point = lesson.kind === 'grammar' && lesson.available ? splitPoint(lesson.point) : null;
		return {
			kicker: n < 0 ? unitTitle : t('courses.start.where', { unit: unitTitle, n: n + 1 }),
			words: lesson.kind === 'script' ? lessonWords(lesson.characters, characters) : lessonWords(words, info),
			grammar: point ? grammarHref({ view: 'lesson', pack: point.packId, lesson: point.lessonId }) : null,
			parts: lessonParts(planned)
		};
	});
</script>

<svelte:head>
	<title>{pageTitle(found?.title ?? t('features.courses.title'), t('features.courses.title'))}</title>
</svelte:head>

<div class="player">
	{#if !showStart && !summary}
		<header class="top">
			<IconButton icon="close" label={t('courses.player.close')} href={back} tooltip={false} />
			{#if isTest && found}
				<span class="test-title" aria-hidden="true">{found.title}</span>
			{:else}
				<div class="line">
					<ProgressLine
						label={t('courses.player.progress')}
						value={Math.round((run?.progress ?? 0) * 100)}
						max={100}
					/>
				</div>
			{/if}
		</header>
		{#if isTest && run && step}
			<div class="test-line">
				<ProgressLine
					label={t('courses.player.question', { n: run.position.n, of: run.position.of })}
					value={run.position.n - 1}
					max={run.position.of}
				/>
				<p class="meta">
					{t('courses.player.question', { n: run.position.n, of: run.position.of })}{#if passPercent > 0}
						· {t('courses.player.passWith', { percent: passPercent })}{/if}
				</p>
			</div>
		{/if}
	{/if}

	<div class="stage">
		{#if status === 'loading'}
			<!-- Loading (#403 States): the lesson's shape in grey lines, announced once; shown after a short delay so a
			     fast load does not flash. Close stays usable above. -->
			<h1 class="visually-hidden" tabindex="-1">{t('features.courses.title')}</h1>
			<div class="loading">
				<Skeleton shape="rows" count={4} label={t('common.loading')} />
			</div>
		{:else if status === 'error'}
			<h1 tabindex="-1">{t('features.courses.title')}</h1>
			<p class="error" role="alert">{t('courses.roadmap.loadFailed')}</p>
			<Button href={back}>{t('courses.player.backToCourse')}</Button>
		{:else if status === 'gone'}
			<h1 tabindex="-1">{t('features.courses.title')}</h1>
			<p>{t('courses.player.gone')}</p>
			<Button href={back}>{t('courses.player.backToCourse')}</Button>
		{:else if status === 'unavailable'}
			<h1 tabindex="-1">{found?.title}</h1>
			<p class="error" role="alert">{t('courses.player.testUnavailable')}</p>
		{:else if status === 'locked'}
			<h1 tabindex="-1">{found?.title}</h1>
			<p>{t('courses.player.locked')}</p>
			<Button href={back}>{t('courses.player.backToCourse')}</Button>
		{:else if showStart && opening && found}
			<LessonStart
				title={found.title}
				kicker={opening.kicker}
				{back}
				{variant}
				{language}
				words={opening.words}
				grammar={opening.grammar}
				parts={opening.parts}
				onstart={() => void begin()}
			/>
		{:else if summary}
			<PlayerResult
				bind:heading={stepHeading}
				{variant}
				kind={route.view}
				title={found?.title ?? ''}
				{summary}
				{passPercent}
				{stoppedEarly}
				{placement}
				{review}
				course={view?.course ?? null}
				state={view?.state ?? null}
				{info}
				grammar={grammarItems}
				{words}
				deck={summary.added > 0 && view?.course
					? {
							href: `/flashcards/deck/${encodeURIComponent(courseDeckId(view.course.id))}`,
							name: titleText(view.course.title, getLanguage())
						}
					: null}
				next={nextStep}
				{saving}
				{back}
				onretry={() => void retry()}
				onstarthere={(section) => void startHere(section)}
			/>
		{:else if run && step}
			<h1 class="visually-hidden" tabindex="-1" bind:this={stepHeading}>{found?.title}</h1>
			{#if route.view === 'placement' && run.progress === 0}<p class="intro">
					{t('courses.placement.intro')}
				</p>{/if}
			{#if step.kind === 'intro'}
				{@const w = info.get(step.word)}
				{#if w}<WordCard
						word={w}
						{language}
						{variant}
						{deviceVoice}
						heading={t('courses.player.newWord')}
					/>{:else}<p {lang}>
						{step.word}
					</p>{/if}
			{:else if step.kind === 'character'}
				{@const c = characters.get(step.char) ?? {
					key: step.char,
					form: convert(step.char),
					reading: '',
					entryId: 0,
					gloss: null
				}}
				<WordCard word={c} {language} {variant} {deviceVoice} heading={t('courses.player.newCharacter')} />
			{:else if step.kind === 'scripts'}
				<p>{t('courses.player.scripts')}</p>
				<ul class="links">
					{#each step.scripts as id (id)}<li>
							<a href={scriptsHref({ view: 'overview', system: id })}>{systemLabel(id)}</a>
						</li>{/each}
				</ul>
			{:else if step.kind === 'say'}
				{@const w = info.get(step.word)}
				<p>{t('courses.player.say')}</p>
				{#if w}<WordCard
						word={w}
						{language}
						{variant}
						{deviceVoice}
						heading={t('courses.player.sayWord')}
					/>{/if}
			{:else if step.kind === 'reading'}
				{#if unitText}<ReadingStep text={unitText} {language} {variant} {reached} />{:else}<p>
						{t('courses.player.noText')}
					</p>{/if}
			{:else if step.kind === 'grammar' && view}
				<GrammarStep
					point={step.point}
					available={step.available}
					workspaceId={view.workspaceId}
					{variant}
					ondone={(s, n) => void grammarDone(s, n)}
				/>
			{:else if step.kind === 'page'}
				<NotePage {step} {language} {deviceVoice} {convert} />
			{:else if step.kind === 'choose' && view}
				<ChooseStep
					choice={step.choice}
					{language}
					workspaceId={view.workspaceId}
					onpick={(v) => run?.pick(v)}
				/>
			{:else if step.kind === 'question' && step.question.type === 'build'}
				{#key step.question.id + String(run.retrying)}
					<BuildQuestion
						question={step.question}
						{language}
						{convert}
						chosen={run.chosen}
						retry={run.retrying}
						onchoose={(c) => void choose(c)}
					/>
				{/key}
			{:else if step.kind === 'question'}
				<ChoiceQuestion
					question={step.question}
					word={info.get(step.question.word) ?? characters.get(step.question.word)}
					{language}
					{variant}
					{deviceVoice}
					chosen={run.chosen}
					retry={run.retrying}
					onchoose={(c) => void choose(c)}
				/>
			{/if}
		{/if}
	</div>

	{#if status === 'unavailable'}
		<footer class="dock">
			<Button variant="primary" onclick={() => void retry()}>{t('courses.summary.tryAgain')}</Button>
			<Button href={back}>{t('courses.player.backToCourse')}</Button>
		</footer>
	{/if}
	{#if status === 'ready' && !showStart && !summary}
		<footer class="dock">
			{#if run && step && step.kind !== 'grammar'}
				<Button
					variant="primary"
					bind:element={continueButton}
					disabled={!run.canContinue || saving}
					busy={saving}
					onclick={() => void next()}
				>
					{step.kind === 'say' ? t('courses.player.saidIt') : t('courses.player.continue')}
				</Button>
			{/if}
		</footer>
	{/if}
</div>

<style>
	.player {
		display: flex;
		flex-direction: column;
		min-block-size: calc(100dvh - var(--space-6));
		max-inline-size: 40rem;
		margin-inline: auto;
		padding-inline: var(--space-3);
		box-sizing: border-box;
	}

	.top {
		display: flex;
		align-items: center;
		gap: var(--space-3);
		padding-block: var(--space-2);
	}

	.line {
		flex: 1;
		min-inline-size: 0;
	}

	.stage {
		flex: 1;
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
		padding-block: var(--space-3);
		min-inline-size: 0;
	}

	.stage :global(h1:focus) {
		outline: none;
	}

	/* Not drawn for the first moment (an instant step, not motion): a fast load shows no flash of grey lines. */
	.loading {
		animation: appear 0s linear 200ms both;
	}

	@keyframes appear {
		from {
			opacity: 0;
		}
	}

	.stage p {
		margin: 0;
		overflow-wrap: anywhere;
	}

	.intro,
	.meta {
		color: var(--readable-muted);
	}

	.test-title {
		flex: 1;
		min-inline-size: 0;
		font-size: var(--font-size-m);
		font-weight: var(--weight-heavy);
		overflow-wrap: anywhere;
	}

	.test-line {
		display: grid;
		gap: var(--space-2);
	}

	.meta {
		margin: 0;
		font-size: var(--font-size-label);
	}

	.links {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		list-style: none;
		margin: 0;
		padding: 0;
		font-size: var(--font-size-l);
	}

	.links a {
		display: inline-flex;
		align-items: center;
		min-height: var(--hit);
	}

	/* Pinned to the bottom, clear of the phone's navigation bar (#483). */
	.dock {
		position: sticky;
		inset-block-end: var(--bottom-bar-space, 0px);
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		padding-block: var(--space-3) calc(var(--space-3) + var(--bottom-safe-pad));
		background: var(--panel);
		border-block-start: 1px solid var(--hair);
	}

	.visually-hidden {
		position: absolute;
		inline-size: 1px;
		block-size: 1px;
		overflow: hidden;
		clip-path: inset(50%);
		white-space: nowrap;
	}

	.error {
		color: var(--readable-bad);
		font-weight: var(--weight-medium);
	}
</style>
