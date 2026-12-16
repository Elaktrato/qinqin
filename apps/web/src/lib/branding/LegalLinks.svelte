<script lang="ts">
	// Links to the server's legal pages (#339): the terms of use, the privacy policy and the imprint that have a text,
	// in that order. Nothing when there are none.
	import { LEGAL_KINDS } from '#lib/api/branding.ts';
	import { existingApp } from '#lib/context/context.ts';
	import { t } from '#lib/i18n/index.ts';
	import { legalLabel } from './legal';

	const app = existingApp();
	const kinds = $derived(LEGAL_KINDS.filter((k) => app?.branding.hasPage(k) ?? false));
</script>

{#if kinds.length > 0}
	<nav class="legal-links" aria-label={t('auth.legal.nav')}>
		{#each kinds as kind (kind)}
			<a href="/legal/{kind}">{legalLabel(kind)}</a>
		{/each}
	</nav>
{/if}

<style>
	.legal-links {
		display: flex;
		flex-wrap: wrap;
		justify-content: center;
		gap: var(--space-1) var(--space-4);
		font-size: var(--font-size-s);
	}
	.legal-links a {
		color: var(--readable-muted);
	}
</style>
