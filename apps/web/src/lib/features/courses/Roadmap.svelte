<script lang="ts">
	// The course roadmap (#222; the Course board, #360): the shown unit's lessons as steps on the stream (design §7) —
	// the current unit unless the learner picks another from the sections below —, the sections and their units as
	// rows, and Continue as the one primary at the bottom. The course roadmap (#222): the path of sections and units, the next step one tap away, the unit tests and
	// section exams to skip ahead, placement for a learner who knows some already (#224), the words of skipped units to add as cards, and the word marks along the way. The
	// model is roadmap.ts; loading is CourseView.
	import { goto } from '$app/navigation';
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { useApp, useSession } from '#lib/context/context.ts';
	import { getLanguage, t } from '#lib/i18n/index.ts';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import {
		Button,
		ResultHead,
		CourseStream,
		KoiField,
		PageHead,
		Row,
		SectionHeading,
		Select,
		Skeleton,
		StateNote,
		StreamStep
	} from '#lib/ui/index.ts';
	import { formatNumber } from '#lib/i18n/format.ts';
	import { STREAM_WIDTH, streamLayout, streamSteps } from './stream';
	import { addCourseCards, markCourseKnown, uncardedMetWords } from './cards';
	import type { CourseWord } from '#lib/api/courses.ts';
	import { pickCourse } from './courseData';
	import { CourseView } from './courseView.svelte';
	import { courseGlosses, loadWordInfo } from './lessonData';
	import { roadmap as buildRoadmap, titleText, type RoadmapUnit } from './roadmap';
	import { freeStudyGuide, graduated } from './graduation';
	import { featureKnownOff } from '#lib/features/index.ts';
	import { courseHref } from './route';
	import { settingsHref } from '#lib/settings/tabs.ts';

	let { courseId }: { courseId: string | null } = $props();

	const session = useSession();
	const app = useApp();
	// The water (#357, design §7; Course board): the koi pond behind the course, off with "Koi in the background".
	const look = $derived(app.theme.preview ?? app.theme.appearance);
	const workspace = session.workspaces.current;
	// The page is keyed on its route (CoursesPage): a new course id is a new view.
	// svelte-ignore state_referenced_locally
	const view = workspace === null ? null : new CourseView(session, workspace, courseId);
	const language = getLanguage();
	const map = $derived(view?.course && view.state ? buildRoadmap(view.course, view.state, language) : null);
	// Leaving the course (#225): with every unit done, a short guide to studying freely.
	const guide = $derived(
		view?.state && graduated(view.state) ? freeStudyGuide((id) => !featureKnownOff(id, session.features)) : null
	);
	let adding = $state<string | null>(null);
	let message = $state('');
	let marking = false;

	// The unit drawn on the stream: the one the learner picked, else the current one, else the first.
	let picked = $state<string | null>(null);
	const units = $derived(map?.sections.flatMap((s) => s.units.map((u) => ({ unit: u, section: s }))) ?? []);
	const shown = $derived(
		units.find((x) => x.unit.id === picked) ?? units.find((x) => x.unit.current) ?? units[0] ?? null
	);
	const steps = $derived(shown ? streamSteps(shown.unit) : []);
	const layout = $derived(streamLayout(steps.length));
	const doneCount = $derived(shown ? shown.unit.lessons.filter((l) => l.status === 'done').length : 0);
	let streamTop = $state<HTMLElement | null>(null);

	function show(unit: string): void {
		picked = unit;
		streamTop?.focus();
		streamTop?.scrollIntoView?.({ block: 'start' });
	}

	const STATUS = {
		done: 'courses.status.done',
		current: 'courses.status.current',
		unlocked: 'courses.status.unlocked',
		locked: 'courses.status.locked'
	} as const;

	const STEP_STATUS = {
		done: 'courses.lessonStatus.done',
		current: 'courses.lessonStatus.next',
		open: 'courses.lessonStatus.unlocked',
		locked: 'courses.lessonStatus.locked',
		test: 'courses.stream.toTake'
	} as const;

	onMount(() => {
		void view?.load();
	});

	// The state's `known` words are marked known once (Ruling 12), then the path is replayed with them.
	$effect(() => {
		const state = view?.state;
		const course = view?.course;
		if (!view || !state || !course || state.known.length === 0 || marking) return;
		marking = true;
		void markCourseKnown(session.study, view.workspaceId, course, state.known)
			.then(() => view.reread())
			.catch(() => undefined)
			.finally(() => (marking = false));
	});

	// While online, the entries of the current unit and the next one are fetched, so the worker keeps them (Ruling 9),
	// into the workspace's session glosses too, so the first lesson opened from here starts without waiting on them.
	$effect(() => {
		const course = view?.course;
		const current = view?.state?.current;
		if (!view || !course || !current) return;
		const units = course.sections.flatMap((s) => s.units);
		const at = units.findIndex((u) => u.id === current.unit);
		if (at < 0) return;
		const ws = session.workspaces.current?.id === view.workspaceId ? session.workspaces.current : null;
		// The effective dictionary order (read here, so the prefetch runs again once the installed dictionaries
		// arrive and change it).
		const order = session.dictionaries.prefs(ws).order;
		const glosses = courseGlosses(session.caches.courses, ws ?? { id: view.workspaceId }, order);
		void loadWordInfo(
			units.slice(at, at + 2).flatMap((u) => u.words),
			undefined,
			undefined,
			glosses,
			order
		);
	});

	const uncarded = $derived(
		view?.course && view.state && view.history
			? uncardedMetWords(view.course, view.state.met, view.history.cards)
			: []
	);

	function addUnitCards(unit: RoadmapUnit): Promise<void> {
		const words = view?.course?.sections.flatMap((s) => s.units).find((u) => u.id === unit.id)?.words ?? [];
		return addCards(unit.id, words);
	}

	async function addCards(id: string, words: readonly CourseWord[]): Promise<void> {
		const course = view?.course;
		if (!view || !course) return;
		adding = id;
		message = '';
		try {
			const created = await addCourseCards(session.study, view.workspaceId, course, words);
			message =
				created.length === 0
					? t('courses.roadmap.noneAdded')
					: t('courses.roadmap.cardsAdded', { count: created.length });
			await view.reread();
		} catch (err) {
			message = errorText(err, t('courses.roadmap.addFailed'));
		} finally {
			adding = null;
		}
	}

	function choose(id: string): void {
		if (!view || id === view.course?.id) return;
		pickCourse(session, view.workspaceId, id);
		void goto(courseHref({ view: 'roadmap', course: id }));
	}
</script>

<svelte:head>
	<title>{pageTitle(view?.course ? titleText(view.course.title, language) : t('features.courses.title'))}</title>
</svelte:head>

<div class="page-body roadmap">
	<PageHead title={view?.course ? titleText(view.course.title, language) : t('features.courses.title')} back="/study">
		{#snippet actions()}
			{#if map}<span class="met">
					{t('courses.roadmap.words', { met: formatNumber(map.met), total: formatNumber(map.total) })}
				</span>{/if}
		{/snippet}
	</PageHead>
	{#if view === null}
		<StateNote kind="no-workspace" text={t('courses.roadmap.noWorkspace')} />
	{:else if view.status === 'loading'}
		<Skeleton count={4} />
	{:else if view.status === 'error'}
		<StateNote kind="error" text={t('courses.roadmap.loadFailed')} />
	{:else if view.status === 'none'}
		<StateNote kind="empty" title={t('courses.roadmap.noneTitle')} text={t('courses.roadmap.none')} />
	{:else if view.status === 'missing' || !map || !view.course}
		<StateNote
			kind="not-found"
			text={t('courses.roadmap.missing')}
			action={{ label: t('courses.roadmap.backToCourse'), href: courseHref({ view: 'roadmap', course: null }) }}
		/>
	{:else}
		{@const course = view.course}
		{#if view.stale}<p class="quiet" role="status">{t('courses.roadmap.stale')}</p>{/if}
		{#if message}<p role="status">{message}</p>{/if}

		{#if guide !== null}
			<section class="graduation" aria-labelledby="graduation-title" data-testid="course-graduation">
				<ResultHead
					level={2}
					title={t('courses.graduation.done')}
					line={t('courses.graduation.line', {
						count: map.sections.reduce((n, sec) => n + sec.units.length, 0)
					})}
				/>
				<SectionHeading id="graduation-title" text={t('courses.graduation.title')} />
				{#each guide as item (item.href)}
					<Row href={item.href} label={item.title} sub={item.text} />
				{/each}
			</section>
		{/if}

		{#if shown}
			<section class="unit-stream" aria-labelledby="unit-{shown.unit.id}">
				<p class="where">
					{shown.section.title}{#if shown.section.levelName}
						· {shown.section.levelName}{/if}
				</p>
				<div class="unit-head">
					<h2 id="unit-{shown.unit.id}" tabindex="-1" bind:this={streamTop}>{shown.unit.title}</h2>
					<span class="count">
						{t('courses.stream.done', { done: doneCount, total: shown.unit.lessons.length })}
					</span>
				</div>
				<ol class="stream" style:height="{layout.height}px" style:width="{STREAM_WIDTH}px">
					<li class="water" aria-hidden="true">
						<CourseStream points={layout.points} width={STREAM_WIDTH} height={layout.height} />
					</li>
					{#each steps as item, i (item.key)}
						<li
							class="step"
							class:big={item.state === 'current'}
							style:left="{(layout.points[i].x / STREAM_WIDTH) * 100}%"
							style:top="{layout.points[i].y}px"
						>
							<StreamStep
								label={item.label}
								state={item.state}
								stateLabel={t(STEP_STATUS[item.state])}
								href={item.href}
								icon={item.icon}
							/>
						</li>
					{/each}
				</ol>
				{#if shown.unit.skippedWords.length > 0}
					<Button busy={adding === shown.unit.id} onclick={() => void addUnitCards(shown.unit)}>
						{t('courses.roadmap.addCards')}
					</Button>
				{/if}
				{#each shown.unit.milestones as mark (mark.words)}
					<p class="milestone" class:reached={mark.reached}>
						{t('courses.roadmap.milestone', { count: mark.words })}
					</p>
				{/each}
			</section>
		{/if}

		{#if map.placement}
			<p class="link-line">
				<Button variant="plain" href={map.placement}>{t('courses.roadmap.findPlace')}</Button>
			</p>
		{/if}
		{#if view.listeningHidden}
			<!-- #488: listening lessons are left out with no voice; said once, quietly, with where to get one. -->
			<p class="quiet" data-testid="course-listening-hidden">
				{t('courses.roadmap.listeningHidden')}
				<Button variant="plain" href={settingsHref('sound')}>{t('settings.screens.sound')}</Button>
			</p>
		{/if}
		{#if uncarded.length > 0}
			<p class="quiet">
				{t('courses.roadmap.uncarded', { count: uncarded.length })}
				<Button variant="plain" busy={adding === 'met'} onclick={() => void addCards('met', uncarded)}>
					{t('courses.roadmap.addCards')}
				</Button>
			</p>
		{/if}

		{#each map.sections as section (section.id)}
			<section class="section" aria-labelledby="section-{section.id}">
				<SectionHeading
					id="section-{section.id}"
					text={section.levelName ? `${section.title} · ${section.levelName}` : section.title}
				>
					{#snippet actions()}<span class="status">{t(STATUS[section.status])}</span>{/snippet}
				</SectionHeading>
				<ul class="units">
					{#each section.units as unit (unit.id)}
						<li>
							<Row
								label={unit.title}
								sub={`${t('courses.roadmap.lessonCount', { count: unit.lessons.length })} · ${t('courses.roadmap.wordCount', { count: unit.words })}`}
								value={unit.skipped ? t('courses.status.skipped') : t(STATUS[unit.status])}
								tone={unit.current ? 'accent' : 'muted'}
								onclick={() => show(unit.id)}
							/>
						</li>
					{/each}
				</ul>
				{#if section.exam}
					<Row href={section.exam} label={t('courses.roadmap.takeExam')} />
				{/if}
			</section>
		{/each}

		{#if view.list.length > 1}
			<div class="pick">
				<Select
					label={t('courses.roadmap.pick')}
					value={course.id}
					options={view.list.map((c) => ({ value: c.id, label: titleText(c.title, language) }))}
					onchange={(e: Event) => choose((e.currentTarget as HTMLSelectElement).value)}
				/>
			</div>
		{/if}

		<footer class="credits">
			<p>{course.name} · {course.license}{course.attribution ? ` · ${course.attribution}` : ''}</p>
		</footer>
		<!-- The pond: a band of water at the end of the course, never behind its text (as on Study). -->
		{#if look.koi}
			<div class="pond" aria-hidden="true">
				<KoiField seed={11} count={5} height={180} still={!look.waterMotion} />
			</div>
		{/if}

		<div class="dock">
			{#if map.next}
				<Button variant="primary" wide href={map.next.href}>
					{t('courses.roadmap.continue', { lesson: map.next.label })}
				</Button>
			{:else}
				<p class="quiet" role="status">{t('courses.roadmap.finished')}</p>
			{/if}
		</div>
	{/if}
</div>

<style>
	/* The koi pond (#357): its own band, so no koi swims behind a line of text. */
	.pond {
		position: relative;
		isolation: isolate;
		height: 180px;
		margin-top: var(--space-4);
		overflow: hidden;
	}
	.met,
	.quiet,
	.where,
	.count,
	.status,
	.credits,
	.milestone {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.met,
	.status {
		font-size: var(--font-size-xs);
		font-weight: var(--weight-bold);
	}
	p {
		margin: 0;
		overflow-wrap: anywhere;
	}
	/* A text link alone on its line: its words line up with the text above and below, not its 8px padding. */
	.link-line {
		margin-inline-start: calc(-1 * var(--space-2));
	}
	.unit-head {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		gap: var(--space-2);
		padding-bottom: var(--space-2);
		border-bottom: 1px solid var(--hair);
	}
	.unit-head h2 {
		margin: 0;
		font-size: var(--font-size-l);
		font-weight: var(--weight-heavy);
		overflow-wrap: anywhere;
	}
	.unit-head h2:focus {
		outline: none;
	}
	.count {
		color: var(--reading-accent);
		font-weight: var(--weight-bold);
	}
	/* The stream: the steps sit on its path, each centred on its point (stream.ts). */
	.stream {
		position: relative;
		list-style: none;
		margin: var(--space-4) auto;
		padding: 0;
		max-width: 100%;
	}
	.water {
		position: absolute;
		inset: 0;
	}
	.step {
		position: absolute;
		transform: translate(-50%, -1.625rem);
	}
	.step.big {
		transform: translate(-50%, -2.125rem);
	}
	.milestone.reached {
		color: var(--text);
		font-weight: var(--weight-medium);
	}
	.units {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.pick {
		max-width: 20rem;
		margin-top: var(--space-4);
	}
	.credits {
		margin-top: var(--space-5);
		font-size: var(--font-size-xs);
		overflow-wrap: anywhere;
	}
	.dock {
		position: sticky;
		bottom: var(--bottom-bar-space, 0px);
		margin-top: var(--space-4);
		padding-block: var(--space-3) calc(var(--space-3) + var(--bottom-safe-pad));
		background: var(--panel);
	}
</style>
