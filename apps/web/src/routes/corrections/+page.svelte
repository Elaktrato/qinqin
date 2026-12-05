<script lang="ts">
	// Your dictionary correction suggestions (#333): status, the reviewer's note, withdraw a waiting one.
	import { t } from '#lib/i18n/index.ts';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import MyCorrections from '#lib/corrections/MyCorrections.svelte';
</script>

<svelte:head>
	<title>{pageTitle(t('entry.corrections.mine'))}</title>
</svelte:head>

<div class="corrections">
	<h1>{t('entry.corrections.mine')}</h1>
	<p class="muted">{t('entry.corrections.mineIntro')}</p>
	<MyCorrections />
</div>

<style>
	.corrections {
		display: grid;
		gap: var(--space-4);
	}

	.muted {
		margin: 0;
		color: var(--readable-muted);
	}
</style>
