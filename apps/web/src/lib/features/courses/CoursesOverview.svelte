<script lang="ts">
	// The courses overview (/courses): the base course of the workspace's language and its specialised courses as
	// cards (overview.ts), each with where the learner is. What the session or the device holds shows at once; the
	// list and each course are refreshed behind (courseData). The roadmap a card opens makes that course the workspace's on
	// this device, so Home's "Continue course" follows the course opened last.
	import { onMount } from 'svelte';
	import type { CourseInfo } from '#lib/api/courses.ts';
	import { useSession } from '#lib/context/context.ts';
	import { getLanguage, t } from '#lib/i18n/index.ts';
	import { readRomanisation } from '#lib/languages/romanisation.ts';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import { loadStudyHistory } from '#lib/studycore/data.ts';
	import { PageHead, SectionHeading, Skeleton, StateNote } from '#lib/ui/index.ts';
	import CourseCard from './CourseCard.svelte';
	import { heldCourse, heldCourseList, refreshCourse, refreshCourseList } from './courseData';
	import { courseHome, type CourseHomeModel } from './home';
	import { courseOverview, languageName, type CourseCardModel } from './overview';
	import { listPhrasebooks } from './phrasebook/data';
	import { courseHref } from './route';
	import { courseState } from './progress';
	import { courseVoice, shownCourse } from './shown';

	const session = useSession();
	const workspace = session.workspaces.current;
	const language = getLanguage();
	let status = $state<'loading' | 'ready' | 'error'>('loading');
	let list = $state.raw<CourseInfo[]>([]);
	let progress = $state.raw<ReadonlyMap<string, CourseHomeModel>>(new Map());
	const overview = $derived(courseOverview(list, progress, language));
	// The phrasebook's card (phrasebook/PhrasebookPage.svelte) when the language has one installed.
	let phrasebook = $state.raw<CourseCardModel | null>(null);
	// The held list and then the fresh one each start a progress load; only the latest may answer.
	let loads = 0;

	async function loadProgress(ws: { id: number; language: string; settings: unknown }, courses: CourseInfo[]) {
		const load = ++loads;
		const [history, voice] = await Promise.all([
			loadStudyHistory(session.study, ws.id),
			courseVoice(session, ws.language).catch(() => false)
		]);
		const prefs = readRomanisation(ws.settings as Parameters<typeof readRomanisation>[0]);
		const out = new Map<string, CourseHomeModel>();
		await Promise.all(
			courses.map(async (c) => {
				const filled = heldCourse(session, c.id) ?? (await refreshCourse(session, c.id).catch(() => null));
				if (filled === null) return;
				const shown = shownCourse(filled, voice, prefs);
				out.set(c.id, courseHome(shown, courseState(shown, history)));
			})
		);
		if (session.alive && load === loads) progress = out;
	}

	onMount(() => {
		if (workspace === null) return;
		const ws = { id: workspace.id, language: workspace.language, settings: workspace.settings };
		listPhrasebooks(ws.language).then(
			(books) => {
				const book = books.find((b) => b.packId === `${ws.language}-phrasebook`) ?? books[0];
				if (book === undefined || !session.alive) return;
				phrasebook = {
					id: book.packId,
					kind: 'special',
					title: t('courses.phrasebook.title'),
					about: t('courses.phrasebook.about'),
					picture: null,
					mark: book.mark || languageName(ws.language),
					markLang: ws.language,
					href: courseHref({ view: 'phrasebook', situation: null }),
					status: null,
					units: null
				};
			},
			() => undefined
		);
		const held = heldCourseList(session, ws.language);
		if (held !== null) {
			list = held;
			status = 'ready';
			void loadProgress(ws, held).catch(() => undefined);
		}
		refreshCourseList(session, ws.language).then(
			(fresh) => {
				if (!session.alive) return;
				list = fresh;
				status = 'ready';
				void loadProgress(ws, fresh).catch(() => undefined);
			},
			() => {
				if (held === null && session.alive) status = 'error';
			}
		);
	});
</script>

<svelte:head>
	<title>{pageTitle(t('features.courses.title'))}</title>
</svelte:head>

<div class="page-body overview">
	<PageHead title={t('features.courses.title')} back="/study" />
	{#if workspace === null}
		<StateNote kind="no-workspace" text={t('courses.roadmap.noWorkspace')} />
	{:else if status === 'loading'}
		<Skeleton count={3} />
	{:else if status === 'error'}
		<StateNote kind="error" text={t('courses.roadmap.loadFailed')} />
	{:else if list.length === 0}
		<StateNote kind="empty" title={t('courses.roadmap.noneTitle')} text={t('courses.roadmap.none')} />
	{:else}
		{#if overview.special.length > 0}<p class="lead">{t('courses.overview.lead')}</p>{/if}
		{#if overview.base.length > 0}
			<section aria-labelledby="courses-base">
				<SectionHeading id="courses-base" text={t('courses.overview.base')} />
				<ul class="cards base">
					{#each overview.base as card (card.id)}
						<li><CourseCard {card} /></li>
					{/each}
				</ul>
			</section>
		{/if}
		{#if overview.special.length > 0}
			<section aria-labelledby="courses-special">
				<SectionHeading id="courses-special" text={t('courses.overview.special')} />
				<ul class="cards">
					{#each overview.special as card (card.id)}
						<li><CourseCard {card} /></li>
					{/each}
				</ul>
			</section>
		{/if}
		{#if phrasebook !== null}
			<section aria-labelledby="courses-phrasebook">
				<SectionHeading id="courses-phrasebook" text={t('courses.phrasebook.section')} />
				<ul class="cards">
					<li><CourseCard card={phrasebook} /></li>
				</ul>
			</section>
		{/if}
	{/if}
</div>

<style>
	.lead {
		color: var(--readable-muted);
		margin: 0 0 var(--space-3);
	}
	.cards {
		list-style: none;
		margin: 0 0 var(--space-4);
		padding: 0;
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(min(100%, 14rem), 1fr));
		gap: var(--space-3);
	}
	.cards.base {
		grid-template-columns: minmax(0, 28rem);
	}
</style>
