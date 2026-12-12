<script lang="ts">
	import { t } from '#lib/i18n/index.ts';
	import { onMount } from 'svelte';
	import { answeredBy } from './answeredBy';
	import { loadProviderNames } from './providerNames';
	import type { Review } from './types';
	import { useSession } from '#lib/context/context.ts';
	import { SectionHeading } from '#lib/ui/index.ts';
	const session = useSession();

	let {
		review,
		explanationLang
	}: { review: Review; explanationLang?: string } = $props();

	// null while the names load: the line then names the model alone.
	let names = $state<Map<string, string> | null>(null);
	onMount(() => {
		void loadProviderNames(session.caches.providerNames).then((m) => (names = m));
	});
	const providerName = $derived(
		review.provider && names ? (names.get(review.provider) ?? review.provider) : undefined
	);
</script>

<!-- #362 part 2 (JournalReview board): the summary with a good mark, "What went well" and "Focus next" under section
     headings, who answered as a small line. -->
<section class="overall" aria-labelledby="overall-heading">
	<SectionHeading id="overall-heading" text={t('journal.overall.title')} level={3} />
	<p class="summary" lang={explanationLang}><span class="mark" aria-hidden="true"></span>{review.overall.summary}</p>
	{#if review.overall.strengths.length > 0}
		<SectionHeading text={t('journal.overall.strengths')} level={4} />
		<ul>
			{#each review.overall.strengths as s, i (i)}<li lang={explanationLang}>{s}</li>{/each}
		</ul>
	{/if}
	{#if review.overall.focus.length > 0}
		<SectionHeading text={t('journal.overall.focus')} level={4} />
		<ul>
			{#each review.overall.focus as f, i (i)}<li lang={explanationLang}>{f}</li>{/each}
		</ul>
	{/if}
	<p class="meta">
		{answeredBy(review.model, providerName, review.fallbackFrom)}
	</p>
</section>

<style>
	.overall {
		display: grid;
		gap: var(--space-2);
	}
	/* The gap and the heading's margin make its 1rem step to the content. */
	.overall > :global(.section-heading) {
		margin-bottom: var(--space-2);
	}

	.summary {
		margin: 0 0 var(--space-2);
		font-size: var(--font-size-m);
		font-weight: var(--weight-strong);
		white-space: pre-wrap;
		overflow-wrap: anywhere;
	}

	.mark {
		display: inline-block;
		width: 0.625rem;
		height: 0.625rem;
		margin-inline-end: var(--space-2);
		border-radius: 50%;
		background: var(--good);
		vertical-align: 0.1em;
	}

	ul {
		margin: 0 0 var(--space-2);
		padding-inline-start: 1.2rem;
		overflow-wrap: anywhere;
	}

	li + li {
		margin-top: var(--space-1);
	}

	.meta {
		margin: 0;
		font-size: var(--font-size-label);
		color: var(--readable-muted);
	}

	@media (forced-colors: active) {
		.mark {
			forced-color-adjust: none;
			background: CanvasText;
		}
	}
</style>
