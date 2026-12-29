<script lang="ts">
	// The Dictionary's "More" list under the results (design review 2026-12-29): the other pages of the place as
	// chevron rows with icons, the same shape every place ends with, instead of a line of bold text links.
	import { t } from '#lib/i18n/index.ts';
	import { usesHan } from '#lib/languages/index.ts';
	import { Icon, Row, SectionHeading } from '#lib/ui/index.ts';

	let { lang }: { lang: string } = $props();
</script>

<nav class="more-ways" aria-labelledby="more-ways-heading">
	<SectionHeading id="more-ways-heading" text={t('search.moreWays')} />
	{#if usesHan(lang)}
		<Row label={t('search.byParts')} href="/search/parts">
			{#snippet lead()}<Icon name="parts" />{/snippet}
		</Row>
	{/if}
	<Row label={t('search.lookupsLink')} href="/lookups">
		{#snippet lead()}<Icon name="log" />{/snippet}
	</Row>
	<Row label={t('search.sayingsLink')} href="/sayings">
		{#snippet lead()}<Icon name="sentence" />{/snippet}
	</Row>
</nav>

<style>
	.more-ways {
		padding-top: var(--space-2);
	}
</style>
