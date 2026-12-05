<script lang="ts">
	// Home (v0.11.0 Main board, #358): the start offer for a fresh workspace, the head (streak and 28-day strip, Study
	// all with the koi, the level, what you're studying), then the user's widgets.
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import { onMount } from 'svelte';
	import { t } from '#lib/i18n/index.ts';
	import Msg from '#lib/ui/Msg.svelte';
	import EmailBanner from '#lib/account/EmailBanner.svelte';
	import StartOffer from '#lib/starter/StartOffer.svelte';
	import LevelCheckOffer from '#lib/placement/LevelCheckOffer.svelte';
	import HomeMilestones from '#lib/milestones/HomeMilestones.svelte';
	import HomeHead from '#lib/home/HomeHead.svelte';
	import { homeEmptyReason, placeWidgets, resolveLayout } from '#lib/widgets/layout.ts';
	import { heldLayout, refreshLayout } from '#lib/widgets/homeData.ts';
	import { allWidgets } from '#lib/widgets/registry.ts';
	import { useSession } from '#lib/context/context.ts';
	import { goto } from '$app/navigation';
	import { tabStorage, takeSetupNext } from '#lib/starter/setupNext.ts';

	const session = useSession();

	// The user's home layout (null = none stored, so the default). Nothing
	// renders until it is known, so a custom order never flashes as the
	// default first; a failed load falls back to the default quietly. A layout
	// this session (or this user's device copy) holds shows at once and is
	// refreshed behind it (#290).
	const held = heldLayout(session);
	let stored = $state<string[] | null>(held?.ids ?? null);
	let layoutReady = $state(held !== null);

	// Feature widgets join once the shared feature switches are loaded; until
	// then, or when they failed, only the core widgets can be shown.
	const states = $derived(session.features.status === 'ready' ? session.features.list : []);
	const placed = $derived(
		placeWidgets(resolveLayout(stored, allWidgets(states, session.workspaces.language), 'home'))
	);
	const emptyReason = $derived(homeEmptyReason(stored, placed.length));
	const switchesSettled = $derived(session.features.status === 'ready' || session.features.status === 'error');
	// A refresh behind the held study rows or log failed (#290): the widgets keep
	// what they show, and one quiet line says it may be out of date.
	const notRefreshed = $derived(session.workspaces.current !== null && session.study.refresh.failed(session.workspaces.current.id));

	onMount(async () => {
		// A new account goes on to Setup once (#368).
		if (takeSetupNext(tabStorage())) {
			void goto('/setup', { replace: true });
			return;
		}
		try {
			stored = await refreshLayout(session);
		} catch {
			// The held layout stays; with none, the default.
			if (!layoutReady) stored = null;
		} finally {
			layoutReady = true;
		}
	});
</script>

<svelte:head>
	<title>{pageTitle()}</title>
</svelte:head>

<div class="page-body home">
	<h1 class="visually-hidden">{t('nav.home')}</h1>

	<EmailBanner />
	<StartOffer />
	<HomeHead />
	<LevelCheckOffer />

	<!-- Not a widget: a stored layout must never hide it (milestones contract). -->
	<HomeMilestones />

	{#if notRefreshed}
		<p class="not-refreshed" role="status">{t('app.home.notRefreshed')}</p>
	{/if}

	{#if layoutReady}
		{#if placed.length > 0}
			<div class="widgets" data-widget-slot="home">
				{#each placed as { widget, span } (widget.id)}
					{@const Widget = widget.homeComponent ?? widget.component}
					<div class="widget" class:span data-widget={widget.id}>
						<Widget />
					</div>
				{/each}
			</div>
		{:else if switchesSettled}
			<p class="empty">
				{emptyReason === 'none-chosen'
					? t('app.home.noWidgets')
					: t('app.home.noWidgetsHere')}
				<Msg key="app.home.chooseWidgets">{#snippet link(text: string)}<a href="/settings?tab=layout">{text}</a>{/snippet}</Msg>
			</p>
		{/if}
	{/if}
</div>

<style>
	/* One column on phones, two from ~900 px; wide widgets and a normal
	   one without a partner span the row (placeWidgets). */
	.widgets {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-6) var(--space-5);
		margin-top: var(--space-6);
	}

	@media (min-width: 900px) {
		.widgets {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}

		.widget.span {
			grid-column: 1 / -1;
		}
	}

	.widget {
		min-width: 0;
	}

	/* A widget with nothing to show renders nothing (Continue course without a course, #225): no empty grid cell. */
	.widget:empty {
		display: none;
	}

	.not-refreshed {
		margin: var(--space-4) 0 0;
		font-size: var(--font-size-s);
		color: var(--readable-muted);
	}

	.empty {
		margin-top: var(--space-6);
		color: var(--readable-muted);
	}
</style>
