<script lang="ts">
	// Your dictionary corrections (#333; #364 MyCorrections board).
	import { t } from '#lib/i18n/index.ts';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import MyCorrections from '#lib/corrections/MyCorrections.svelte';
</script>

<svelte:head>
	<title>{pageTitle(t('entry.corrections.mine'))}</title>
</svelte:head>

<div class="page-body"><MyCorrections /></div>
