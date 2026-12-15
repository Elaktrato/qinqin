<script lang="ts">
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import { t } from '#lib/i18n/index.ts';
	import { page } from '$app/state';
	import { activeStatsTab, isStatsTab, statsPanelLabel, statsTabs } from '#lib/stats/statsTabs.ts';
	import Tabs from '#lib/ui/Tabs.svelte';
	import PageHead from '#lib/ui/PageHead.svelte';
	import FeatureGate from '#lib/features/FeatureGate.svelte';
	import { FLASHCARDS_ID, STATS_ID, featureEnabled } from '#lib/features/index.ts';
	import { useSession } from '#lib/context/context.ts';
	const session = useSession();
	let { children } = $props();

	// Progress (#363, design §8, §10): a place with its views as underline tabs filling the width (Overview,
	// Characters for Han languages, Forecast with flashcards on). Each view has its own URL, so Back, Forward and deep
	// links pick it; the tabs are links, not ARIA tabs (the Tabs route form). Your week is a page under the place,
	// reached from the overview: it has the back head instead of the tabs. A direct visit to a view that is not
	// offered keeps its region and the view's own note. The place has no visible title (the top bar has the logo);
	// its h1 is for the outline. Stats is a feature (#295): switched off, every page shows the notice (FeatureGate) but
	// Goals: the daily goals moved here from Settings (#363), so with Stats off Goals is a page with a back head to Home.
	const flashcards = $derived(
		session.features.status === 'ready' ? featureEnabled(FLASHCARDS_ID, session.features.list) : true
	);
	const tabs = $derived(statsTabs(session.workspaces.language, flashcards));
	const active = $derived(activeStatsTab(page.url.pathname));
	const tabbed = $derived(isStatsTab(active) || active === null);
	const panelLabel = $derived(statsPanelLabel(active));
	const tabItems = $derived(tabs.map((tab) => ({ id: tab.id, label: tab.label, href: tab.href })));
	const statsOn = $derived(session.features.status !== 'ready' || featureEnabled(STATS_ID, session.features.list));
	const goalsAlone = $derived(active === 'goals' && !statsOn);
</script>

<svelte:head>
	<title>{pageTitle(panelLabel, t('nav.progress'))}</title>
</svelte:head>

{#snippet panel()}
	<div id="stats-panel" class="panel" role="region" aria-label={panelLabel}>
		{@render children()}
	</div>
{/snippet}

{#if goalsAlone}
	<div class="page-body progress">
		<PageHead title={panelLabel} back="/" />
		{@render panel()}
	</div>
{:else}
	<FeatureGate id={STATS_ID}>
		<div class="page-body progress">
			{#if tabbed}
				<h1 class="visually-hidden">{t('nav.progress')}</h1>
				{#if tabs.length > 1}
					<Tabs label={t('stats.tabsLabel')} tabs={tabItems} selected={active ?? ''} fill />
				{/if}
			{:else}
				<PageHead title={panelLabel} back="/stats" backLabel={t('stats.backToProgress')} />
			{/if}

			{@render panel()}
		</div>
	</FeatureGate>
{/if}

<style>
	.progress {
		max-width: 48rem;
	}

	.panel {
		margin-top: var(--space-4);
	}

	.panel:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
		border-radius: var(--radius);
	}
</style>
