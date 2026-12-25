<script lang="ts">
	// /study, the Study place (v0.11.0 design §8, Study board; #356, #358): Study all with the koi in its fill and
	// what Start plans under it, then the Study members (as they are switched on) and the mistake notebook as icon
	// tiles with their counts (studyHub.ts), and the koi pond as a band below the grid, never behind a tile.
	//
	// A direct visit (a bookmark, a reminder, a push or email link) or a programmatic open (the session's
	// missing-setup redirect, `goto('/study')`) still opens the study modal, now over this page; following the
	// Study place from the bar or Back does not.
	import { onMount } from 'svelte';
	import { afterNavigate } from '$app/navigation';
	import { useApp, useSession } from '#lib/context/context.ts';
	import { createSetupPlanner } from '#lib/features/flashcards/setup/setupPlanner.svelte.ts';
	import { availableDrillIds, deviceStorage } from '#lib/features/practice/applies.ts';
	import { aiReady } from '#lib/features/aiReady.svelte.ts';
	import { aiOn } from '#lib/features/index.ts';
	import { hiddenDrills } from '#lib/features/practice/drillSwitches.ts';
	import { frameSections, membersOf, STUDY_ID } from '#lib/frame/sections.ts';
	import { drillsDue, studyAllSub, studyTiles } from '#lib/home/studyHub.ts';
	import { t } from '#lib/i18n/index.ts';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import { contextForData } from '#lib/studycore/currentContext.ts';
	import { loadStudyHistory, onStudyChange, touches } from '#lib/studycore/data.ts';
	import { drillStates } from '#lib/studycore/drills.ts';
	import { notebookItems } from '#lib/studycore/notebook.ts';
	import { withoutAiDrills } from '#lib/notebook/view.ts';
	import { IconTile, KoiField, StudyAllButton } from '#lib/ui/index.ts';
	import logoSource from '#lib/assets/qinqin-logo.svg?raw';

	const app = useApp();
	const session = useSession();
	const look = $derived(app.theme.preview ?? app.theme.appearance);
	const logo = /<path d="([^"]+)"/.exec(logoSource)?.[1] ?? '';

	const sections = $derived(frameSections(session.features, session.workspaces.current?.language ?? null));
	const members = $derived(membersOf(STUDY_ID, sections));
	const canStudy = $derived(members.some((m) => m.id === 'flashcards'));

	// The counts: the cards and grammar Start plans (the study sheet's own rule), the drill items due and the
	// notebook's items, from the workspace's history. Unknown (no badge) until loaded or when a load fails.
	const planner = createSetupPlanner(session, app, { active: () => session.workspaces.current !== null });
	let drills = $state<number | null>(null);
	let mistakes = $state<number | null>(null);
	let seq = 0;
	let changes = $state(0);

	$effect(() => {
		const ws = session.workspaces.current;
		void changes;
		// Read here, not in the answer below, so the effect runs again when the switches or the AI status change.
		const ai = aiReady(session);
		const mine = ++seq;
		// With the AI switch on, the counts wait for the AI status, so a cold load reads the history once.
		if (ws === null || (aiOn(session.features.list) && !session.ai.settled)) {
			drills = null;
			mistakes = null;
			return;
		}
		void loadStudyHistory(session.study, ws.id).then(
			(history) => {
				if (mine !== seq) return;
				const now = Date.now();
				const ctx = contextForData(session.zone, history, ws.id, now);
				// The drills the workspace hides (Setup's goals, Settings → Features) and the AI drills without AI (the
				// switch off or no AI key) are not counted: Practice never asks them.
				const hidden = hiddenDrills(ws.settings, ai);
				const ids = availableDrillIds(ws.language, deviceStorage()).filter((id) => !hidden.has(id));
				drills = drillsDue(drillStates(history.drillAnswers ?? [], ctx.clock), now, ids);
				mistakes = withoutAiDrills(notebookItems(history), ai).length;
			},
			() => {
				if (mine !== seq) return;
				drills = null;
				mistakes = null;
			}
		);
	});
	$effect(() => {
		const id = session.workspaces.current?.id ?? null;
		return onStudyChange(session.study, (touched) => {
			if (touches(touched, id)) changes++;
		});
	});

	const grammar = $derived(planner.grammarOn && planner.setup?.grammar ? planner.grammarDue : null);
	const tiles = $derived(
		studyTiles(members, { cards: planner.cardsToday, drills, grammar: planner.grammarDue, mistakes })
	);
	const sub = $derived(studyAllSub({ cards: planner.cardsToday, grammar }));

	// A later navigation here: afterNavigate runs after the layout's, which closes the modal on every navigation.
	afterNavigate(({ type }) => {
		if ((type === 'enter' || type === 'goto') && session.alive) session.studyModal.show();
	});
	// The visit's first page: it mounts after the app boots, when the 'enter' has already gone by.
	onMount(() => {
		if (!app.navigated && session.alive) session.studyModal.show();
	});
</script>

<svelte:head>
	<title>{pageTitle(t('nav.study'))}</title>
</svelte:head>

<div class="page-body study-place">
	<h1 class="visually-hidden">{t('nav.study')}</h1>
	{#if canStudy}
		<StudyAllButton
			size="hub"
			{logo}
			label={t('study.place.all')}
			sub={sub === '' ? undefined : sub}
			koi={look.koi}
			still={!look.waterMotion}
			onclick={() => session.studyModal.show()}
		/>
	{/if}
	<ul class="tiles" aria-label={t('study.place.tools')}>
		{#each tiles as tile (tile.id)}
			<li>
				<IconTile
					label={tile.label}
					href={tile.href}
					icon={tile.icon}
					badge={tile.badge}
					badgeLabel={tile.badgeLabel}
				/>
			</li>
		{/each}
	</ul>
	{#if look.koi}
		<div class="pond" aria-hidden="true">
			<KoiField seed={5} count={5} height={180} place="top" still={!look.waterMotion} />
		</div>
	{/if}
</div>

<style>
	.study-place {
		display: grid;
		gap: var(--space-4);
	}
	.tiles {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: var(--space-2);
		margin: 0;
		padding: 0;
		list-style: none;
	}
	/* The pond: a band of water below the tiles (Study board), never behind a control. */
	.pond {
		position: relative;
		isolation: isolate;
		height: 180px;
		overflow: hidden;
	}
	@media (min-width: 720px) {
		.tiles {
			grid-template-columns: repeat(auto-fill, minmax(8rem, 1fr));
		}
	}
</style>
