<script lang="ts">
	// The Practice area (docs/contracts/drills/): the drills that apply to the workspace language, a drill's round and
	// the round across drills. The page loads the answers and the items; the views only show and ask.
	import { t } from '#lib/i18n/index.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import { useSession } from '#lib/context/context.ts';
	import { PageHead, Skeleton, StateNote } from '#lib/ui/index.ts';
	import { answerEvent } from './answer';
	import { deviceStorage } from './applies';
	import { availableDrills } from './drills';
	import { AI_DRILLS, shownDrills } from './drillSwitches';
	import { aiReady } from '#lib/features/aiReady.svelte.ts';
	import { aiOn } from '#lib/features/index.ts';
	import { listExercises } from './translation/api';
	import { TRANSLATION_DRILL } from './translation/exercise';
	import { loadPractice, type PracticeData } from './load';
	import { drillSummary, roundOf, weakestRound } from './overview';
	import PracticeList from './PracticeList.svelte';
	import RoundView from './RoundView.svelte';
	import TranslationArea from './translation/TranslationArea.svelte';
	import { parsePracticeRoute, practiceHref } from './route';
	import ExamArea from './exam/ExamArea.svelte';
	import { listExamPacks } from './exam/api';
	import { levelLabel } from './exam/labels';
	import type { DrillAnswerInput, RoundEntry } from './types';

	let { rest }: { rest: string } = $props();

	const session = useSession();
	const workspace = $derived(session.workspaces.current);
	// The drills of the language, and the ones the workspace does not hide (`practiceDrills`, drillSwitches.ts): a
	// hidden one is neither listed nor asked in the weakest round, but its own address (the mistake notebook's link)
	// still opens its round. Without AI (the switch off or no AI key) the AI drills are not there at all, address included.
	const ai = $derived(aiReady(session));
	const applying = $derived(workspace === null ? [] : availableDrills(workspace.language, deviceStorage()));
	const every = $derived(applying.filter((d) => ai || !AI_DRILLS.includes(d.id)));
	// With the AI switch on but no AI key the translation exercises made before stay readable: the translation pages
	// open (with no start controls, TranslatePage), the drill's round does not.
	const pastTranslation = $derived(
		!ai && aiOn(session.features.list) && applying.some((d) => d.id === TRANSLATION_DRILL)
	);
	const shown = $derived(workspace === null ? [] : shownDrills(every, workspace.settings));
	// Every drill of the language hidden: the list says so, not that there are none.
	const allHidden = $derived(shown.length === 0 && every.length > 0);
	const route = $derived.by(() => {
		const parsed = parsePracticeRoute(
			rest,
			every.map((d) => d.id)
		);
		if (parsed.view !== 'list' || !pastTranslation) return parsed;
		const past = parsePracticeRoute(rest, [TRANSLATION_DRILL]);
		return past.view === 'translate' || past.view === 'exercise' ? past : parsed;
	});
	const drill = $derived(
		route.view === 'drill' || route.view === 'drillWeakest' ? every.find((d) => d.id === route.drill) : undefined
	);
	// What is loaded: the shown drills, and the one the address names when it is hidden.
	const drills = $derived(drill !== undefined && !shown.includes(drill) ? [...shown, drill] : shown);
	const listed = $derived(drills.filter((d) => shown.includes(d)));

	let data = $state.raw<PracticeData | null>(null);
	let error = $state('');
	// A new round of the same route ("Practise again") loads again: its picks see the answers just given.
	let generation = $state(0);
	let seq = 0;

	// The translation pages (#307) and the practice exams (#659) load their own data.
	const translationView = $derived(route.view === 'translate' || route.view === 'exercise');
	const examView = $derived(route.view.startsWith('exam'));

	// The list offers the language's practice exams when it has any (the public pack list; none when it fails).
	let examLevels = $state.raw<string[]>([]);
	$effect(() => {
		const language = workspace?.language ?? '';
		examLevels = [];
		if (language === '' || route.view !== 'list') return;
		listExamPacks(language).then(
			(packs) => {
				if (workspace?.language === language) examLevels = packs.map((p) => levelLabel(p.level));
			},
			() => {}
		);
	});

	// Without an AI key the list offers the translation exercises made before when there are any (asked only once the
	// status says no key; none when it fails).
	let pastExercises = $state(0);
	$effect(() => {
		const id = workspace?.id;
		pastExercises = 0;
		if (id === undefined || route.view !== 'list' || !pastTranslation || !session.ai.unavailable) return;
		let live = true;
		listExercises(id).then(
			(list) => {
				if (live) pastExercises = list.length;
			},
			() => {}
		);
		return () => {
			live = false;
		};
	});

	$effect(() => {
		const ws = workspace;
		const list = drills;
		void rest;
		void generation;
		if (ws === null || translationView || examView) return;
		// With the AI switch on, the drills hang on the AI status: wait for it, so a cold load does not load twice (once
		// without the AI drills, again when the status says there is a key) and reset a round opened in between.
		if (aiOn(session.features.list) && !session.ai.settled) return;
		const mine = ++seq;
		data = null;
		error = '';
		loadPractice(session, ws, list).then(
			(loaded) => {
				if (mine === seq) data = loaded;
			},
			(err) => {
				if (mine === seq) error = errorText(err, t('practice.loadFailed'));
			}
		);
	});

	const now = $derived(data === null ? 0 : Date.now());
	const summaries = $derived(
		data === null
			? []
			: listed.map((d) => {
					const items = data!.items.get(d.id) ?? [];
					return {
						drill: d,
						items,
						answers: data!.answers.filter((a) => a.drill === d.id),
						summary: drillSummary(
							d.id,
							items.map((i) => i.key),
							data!.states,
							now
						)
					};
				})
	);
	const weakest = $derived(
		data === null
			? []
			: weakestRound(
					listed.map((d) => ({ drill: d.id, items: data!.items.get(d.id) ?? [] })),
					data.states,
					now,
					data.clock
				)
	);
	const entries = $derived.by((): RoundEntry[] => {
		if (data === null) return [];
		if (route.view === 'weakest') return weakest;
		if (route.view === 'drillWeakest' && drill !== undefined)
			return weakestRound(
				[{ drill: drill.id, items: data.items.get(drill.id) ?? [] }],
				data.states,
				now,
				data.clock
			);
		if (drill !== undefined) return roundOf(drill.id, data.items.get(drill.id) ?? [], data.states, now, data.clock);
		return [];
	});
	const roundTitle = $derived(
		route.view === 'weakest'
			? t('practice.round.weakestTitle')
			: route.view === 'drillWeakest' && drill !== undefined
				? t('practice.round.drillWeakestTitle', { drill: drill.title })
				: (drill?.title ?? '')
	);

	// The head of the list and of a round while it loads or failed.
	const headTitle = $derived(route.view === 'list' ? t('practice.title') : roundTitle);
	const headBack = $derived(route.view === 'list' ? '/study' : practiceHref({ view: 'list' }));

	async function record(entry: RoundEntry, answer: DrillAnswerInput): Promise<boolean> {
		const ws = workspace;
		if (ws === null) return false;
		// Write-ahead in the outbox: an answer that cannot be sent now is sent later.
		const kept = await session.outbox.recordEvent(
			answerEvent(ws.id, entry.drill, entry.item.key, answer.mode, answer.grade, Date.now(), answer.extra)
		);
		return kept !== null;
	}

	// The part of the document title before "Practice": the translation exercises, else the round's title.
	const viewTitle = $derived(
		translationView
			? t('practice.translation.pageTitle')
			: examView
				? t('practice.exam.title')
				: route.view === 'list'
					? ''
					: roundTitle
	);
</script>

<svelte:head>
	<title>{pageTitle(viewTitle, t('practice.title'))}</title>
</svelte:head>

<div class="page-body practice">
	{#if workspace === null}
		<PageHead title={t('practice.title')} back="/study" />
		<StateNote kind="no-workspace" text={t('practice.chooseWorkspace')} />
	{:else if route.view === 'translate' || route.view === 'exercise'}
		<TranslationArea {workspace} exerciseId={route.view === 'exercise' ? route.id : null} />
	{:else if examView}
		<ExamArea {workspace} {route} />
	{:else if error}
		<PageHead title={headTitle} back={headBack} />
		<StateNote
			kind="error"
			text={error}
			action={{ label: t('common.action.retry'), onclick: () => (generation += 1) }}
		/>
	{:else if data === null}
		<PageHead title={headTitle} back={headBack} />
		<Skeleton count={5} />
	{:else if route.view === 'list'}
		<PracticeList
			{summaries}
			language={workspace.language}
			{allHidden}
			weakestCount={weakest.length}
			states={data.states}
			{now}
			exams={examLevels}
			{pastExercises}
		/>
	{:else}
		{#key `${rest}:${generation}`}
			<RoundView
				title={roundTitle}
				{entries}
				{drills}
				{record}
				backHref={practiceHref({ view: 'list' })}
				onAgain={() => (generation += 1)}
			/>
		{/key}
	{/if}
</div>
