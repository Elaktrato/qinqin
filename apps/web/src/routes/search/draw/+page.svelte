<script lang="ts">
	// Find a character by drawing it (#70): the handwriting pad over the study language's stroke data; a result
	// opens the character's entry (its id from the character universe), else a search for it.
	import { fetchCharacters } from '#lib/api/characters.ts';
	import HandwritingInput from '#lib/components/HandwritingInput.svelte';
	import { useSession } from '#lib/context/context.ts';
	import { t } from '#lib/i18n/index.ts';
	import { usesHan } from '#lib/languages/index.ts';
	import { pageTitle } from '#lib/routing/pageTitle.ts';

	const session = useSession();
	const lang = $derived(session.workspaces.language);
	const supported = $derived(lang !== null && usesHan(lang));

	// Character → entry id, from the character universe the radical lookup also uses (cached for the session). A
	// character it lacks, or a failed load, falls back to a search for the character.
	let entries = $state.raw<Map<string, number>>(new Map());
	let seq = 0;
	$effect(() => {
		const code = lang;
		const mine = ++seq;
		entries = new Map();
		if (code === null || !supported) return;
		fetchCharacters(session.caches.characters, code).then(
			(list) => {
				if (mine !== seq) return;
				const map = new Map<string, number>();
				for (const row of list.chars) {
					for (const c of [row.c, ...(row.v ?? [])]) if (!map.has(c)) map.set(c, row.i);
				}
				entries = map;
			},
			() => {}
		);
	});

	function href(char: string): string {
		const id = entries.get(char);
		return id !== undefined ? `/entry/${id}` : `/search?q=${encodeURIComponent(char)}`;
	}
</script>

<svelte:head>
	<title>{pageTitle(t('search.draw.title'))}</title>
</svelte:head>

<div class="page-body draw-page">
	<h1>{t('search.draw.heading')}</h1>
	<p><a href="/search">{t('search.parts.back')}</a></p>

	{#if lang === null}
		{#if session.workspaces.loaded}
			<p class="hint">{t('search.parts.noWorkspace')}</p>
		{/if}
	{:else if !supported}
		<p class="hint">{t('search.draw.unsupported')}</p>
	{:else}
		<p class="hint">{t('search.draw.intro')}</p>
		<HandwritingInput language={lang} {href} />
	{/if}
</div>

<style>
	.hint {
		color: var(--readable-muted);
	}

	p a {
		color: var(--reading-accent);
		text-decoration: underline;
		text-underline-offset: 0.15em;
	}
</style>
