<script lang="ts">
	// Home (v0.11.0 Main board, #358): the start offer for a fresh workspace, the head (streak and 28-day strip, Study
	// all with the koi, the level, what you're studying), then the user's widgets, edited in place (#493: "Edit Home"
	// at the end; `/?edit` and `/?edit=bar` open the edit mode, where the head steps aside).
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import { onMount } from 'svelte';
	import { t } from '#lib/i18n/index.ts';
	import StartOffer from '#lib/starter/StartOffer.svelte';
	import { StartOfferSection } from '#lib/starter/startOfferSection.svelte.ts';
	import LevelCheckOffer from '#lib/placement/LevelCheckOffer.svelte';
	import HomeMilestones from '#lib/milestones/HomeMilestones.svelte';
	import HomeHead from '#lib/home/HomeHead.svelte';
	import { heldLayout, refreshLayout } from '#lib/widgets/homeData.ts';
	import HomeWidgets from '#lib/widgets/edit/HomeWidgets.svelte';
	import { HomeLayout } from '#lib/widgets/edit/homeLayout.svelte.ts';
	import { parseHomeEdit, type HomeEditPart } from '#lib/widgets/edit/editRequest.svelte.ts';
	import { useApp, useSession } from '#lib/context/context.ts';
	import { goto } from '$app/navigation';
	import {
		deviceStorage,
		looksNew,
		markSetupOffered,
		setupOffered,
		tabStorage,
		takeSetupNext
	} from '#lib/starter/setupNext.ts';
	import { loadStudyHistory } from '#lib/studycore/data.ts';

	const app = useApp();
	const session = useSession();

	// The user's home layout (null = none stored, so the default). Nothing
	// renders until it is known, so a custom order never flashes as the
	// default first; a failed load falls back to the default quietly. A layout
	// this session (or this user's device copy) holds shows at once and is
	// refreshed behind it (#290).
	const held = heldLayout(session);
	const layout = new HomeLayout(session, held?.ids ?? null);
	let layoutReady = $state(held !== null);
	let editing = $state(false);
	let milestoneShown = $state(false);
	// A request to open the edit mode: the address (`?edit`, read when Home mounts) or a link while Home is open (the
	// bottom bar's "Edit the bar", app.homeEdit). A new object each time, so the same part can be asked for again.
	let openEdit = $state<{ part: HomeEditPart } | null>(null);
	// The start offer sits above the head, outside the widget grid, yet edit mode takes it off and brings it back.
	const startSection = new StartOfferSection();

	// A refresh behind the held study rows or log failed (#290): the widgets keep
	// what they show, and one quiet line says it may be out of date.
	const notRefreshed = $derived(
		session.workspaces.current !== null && session.study.refresh.failed(session.workspaces.current.id)
	);

	// Requests while Home is showing; the one Home was opened with is taken in onMount (so it opens once).
	let mounted = $state(false);
	$effect(() => {
		if (!mounted || app.homeEdit.pending === null) return;
		const part = app.homeEdit.take();
		if (part !== null) openEdit = { part };
	});

	// The address goes back to plain Home (a reload shows Home, not the editor): only `edit` goes, any other query
	// and the hash stay; shallow, so nothing reloads and focus and scroll stay.
	function stripEdit(): void {
		const url = new URL(location.href);
		if (!url.searchParams.has('edit')) return;
		url.searchParams.delete('edit');
		void goto(`${url.pathname}${url.search}${url.hash}`, { replace: true, shallow: true });
	}

	/** Whether Home should open Setup for an account that never saw it (setupNext.ts); quiet on any failure. */
	async function opensSetup(): Promise<boolean> {
		const user = session.user;
		const ws = session.workspaces.current;
		if (user === null || ws === null) return false;
		if (setupOffered(deviceStorage(), user) || !looksNew(session.workspaces.list)) return false;
		try {
			// Every workspace, not only the current one: a learner who studied in another language is not new. Stops
			// at the first one with anything in it; once per device, so the loads are paid at most once.
			let fresh = true;
			for (const w of session.workspaces.list) {
				const h = await loadStudyHistory(session.study, w.id);
				fresh =
					h.cards.length === 0 &&
					h.reviews.length === 0 &&
					(h.known?.length ?? 0) === 0 &&
					h.courseEvents.length === 0 &&
					h.grammarRuns.length === 0 &&
					(h.drillAnswers?.length ?? 0) === 0 &&
					(h.practice?.length ?? 0) === 0;
				if (!fresh) break;
			}
			// Asked once per device either way: a learner who already studies here is not checked again.
			markSetupOffered(deviceStorage(), user);
			return fresh;
		} catch {
			return false;
		}
	}

	onMount(async () => {
		// Whatever opened Home: the address or a request left by a link (taken now, so it cannot open edit mode later).
		const asked = parseHomeEdit(location.search) ?? app.homeEdit.take();
		app.homeEdit.take();
		// A new account goes on to Setup once (#368).
		if (takeSetupNext(tabStorage())) {
			// Offered now: Back from Setup's first step lands on Home, which does not send it there again.
			if (session.user !== null) markSetupOffered(deviceStorage(), session.user);
			void goto('/setup', { replace: true });
			return;
		}
		// An account made by an administrator, an invite or single sign-on: Setup once per device while it looks new.
		// Still on Home once the check is done (the learner may have gone on meanwhile).
		if ((await opensSetup()) && location.pathname === '/') {
			void goto('/setup', { replace: true });
			return;
		}
		try {
			layout.loaded(await refreshLayout(session));
		} catch {
			// The held layout stays; with none, the default.
			if (!layoutReady) layout.loaded(null);
		} finally {
			layoutReady = true;
			mounted = true;
		}
		if (asked !== null) {
			openEdit = { part: asked };
			stripEdit();
		}
	});
</script>

<svelte:head>
	<title>{pageTitle()}</title>
</svelte:head>

<div class="page-body home" class:editing>
	<h1 class="visually-hidden">{t('nav.home')}</h1>

	<!-- Out of the way while Home is edited, but kept: Done brings them back as they were. -->
	<div class="head" hidden={editing}>
		<StartOffer section={startSection} />
		<HomeHead />
		<!-- "Next up": one prompt at a time (design review 2026-12-29), the newest milestones first, then the level
		     check. The milestones are not a widget: a stored layout must never hide them (milestones contract). -->
		<HomeMilestones bind:shown={milestoneShown} />
		<LevelCheckOffer held={milestoneShown} />

		{#if notRefreshed}
			<p class="not-refreshed" role="status">{t('app.home.notRefreshed')}</p>
		{/if}
	</div>

	{#if layoutReady}
		<HomeWidgets {layout} bind:editing open={openEdit} sections={[startSection]} />
	{/if}
</div>

<style>
	/* The edit mode's side panel needs room beside the grid on a wide screen (HomeWidgets). */
	@media (min-width: 1100px) {
		.home.editing {
			max-width: 70rem;
		}
	}

	.not-refreshed {
		margin: var(--space-4) 0 0;
		font-size: var(--font-size-s);
		color: var(--readable-muted);
	}
</style>
