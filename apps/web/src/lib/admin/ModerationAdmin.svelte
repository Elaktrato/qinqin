<script lang="ts">
	// Server admin → Moderation (#367; AdminReview board): underline tabs Reports · Corrections · Shared decks — the
	// server's report queue (suspending re-authenticates), the dictionary corrections waiting for a decision, and the
	// shared decks waiting for approval (moved here from Flashcards → Shared decks).
	//
	// API: <ModerationAdmin />
	import CorrectionQueue from '#lib/corrections/CorrectionQueue.svelte';
	import { t } from '#lib/i18n/index.ts';
	import ReportsQueue from '#lib/safety/ReportsQueue.svelte';
	import { Tabs } from '#lib/ui/index.ts';
	import SharedDeckReview from './SharedDeckReview.svelte';

	let tab = $state('reports');
</script>

<Tabs
	label={t('admin.section.reports')}
	tabs={[
		{ id: 'reports', label: t('safety.queue.title') },
		{ id: 'corrections', label: t('admin.review.corrections') },
		{ id: 'decks', label: t('admin.review.decks') }
	]}
	bind:selected={tab}
	scroll
>
	{#snippet panel(id)}
		{#if id === 'reports'}
			<ReportsQueue scope={{ kind: 'server' }} heading={false} />
		{:else if id === 'corrections'}
			<CorrectionQueue scope={{ kind: 'server' }} heading={false} />
		{:else}
			<SharedDeckReview />
		{/if}
	{/snippet}
</Tabs>
