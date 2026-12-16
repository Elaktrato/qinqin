<script lang="ts">
	// One legal page (#339): the server's terms of use, privacy policy or imprint, in the interface language when the
	// administrator wrote it in that one (else the server's choice, GET /api/legal/{kind}); the other languages it
	// exists in are a tap away. Open to everyone, signed in or not.
	import { errorText } from '#lib/api/apiErrors.ts';
	import { apiErrorBody } from '#lib/api/client.ts';
	import { getLegalPage, type LegalKind, type LegalPage } from '#lib/api/branding.ts';
	import { formatDate } from '#lib/i18n/format.ts';
	import { getLanguage, t } from '#lib/i18n/index.ts';
	import { Button, PageHead } from '#lib/ui/index.ts';
	import Markdown from './Markdown.svelte';
	import { legalLabel, languageName } from './legal';

	let { kind }: { kind: LegalKind } = $props();

	let page = $state<LegalPage | null>(null);
	let missing = $state(false);
	let error = $state('');

	async function load(lang: string): Promise<void> {
		error = '';
		try {
			page = await getLegalPage(kind, lang);
			missing = false;
		} catch (err) {
			if (apiErrorBody(err)?.error === 'not_found') missing = true;
			else error = errorText(err, t('auth.legal.loadError'));
		}
	}

	$effect(() => {
		void load(getLanguage());
	});
</script>

<article class="legal" lang={page?.lang}>
	<PageHead
		title={legalLabel(kind)}
		big
		sub={page ? t('auth.legal.updated', { date: formatDate(page.updatedAt) }) : undefined}
	/>
	{#if error}
		<p class="error" role="alert">{error}</p>
	{:else if missing}
		<p role="status">{t('auth.legal.missing')}</p>
	{:else if page}
		{#if page.langs.length > 1}
			<div class="langs" role="group" aria-label={t('auth.legal.languages')}>
				{#each page.langs as lang (lang)}
					<Button variant="plain" disabled={lang === page.lang} onclick={() => void load(lang)}>
						{languageName(lang)}
					</Button>
				{/each}
			</div>
		{/if}
		<Markdown source={page.body} />
	{:else}
		<p role="status">{t('app.loading')}</p>
	{/if}
</article>

<style>
	.legal {
		display: grid;
		gap: var(--space-4);
		max-width: 46rem;
	}
	.langs {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
	}
	.error {
		color: var(--readable-bad);
	}
</style>
