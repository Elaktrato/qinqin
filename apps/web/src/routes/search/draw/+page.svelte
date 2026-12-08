<script lang="ts">
	// Find a character by drawing it (#70; the DictionaryDraw board, #361): the handwriting pad over the study
	// language's stroke data; a result is a stage mark (your stage of it, the shared mastery) that opens the
	// character's entry (its id from the character universe), else a search for it.
	import { fetchCharacters } from '#lib/api/characters.ts';
	import HandwritingInput from '#lib/components/HandwritingInput.svelte';
	import { useSession } from '#lib/context/context.ts';
	import { t } from '#lib/i18n/index.ts';
	import { usesHan } from '#lib/languages/index.ts';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import { charStager, type StagesOf } from '#lib/search/charStages.ts';
	import { PageHead, StateNote } from '#lib/ui/index.ts';
	import { useApp } from '#lib/context/context.ts';

	const session = useSession();
	const app = useApp();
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

	// Your stage of each match, from the workspace's study history (loaded once; no stages while it loads or fails).
	let stagesOf = $state.raw<StagesOf | null>(null);
	$effect(() => {
		const ws = session.workspaces.current?.id;
		stagesOf = null;
		if (ws === undefined || !supported || !app.auth.token) return;
		let live = true;
		void charStager(session, ws).then(
			(of) => {
				if (live) stagesOf = of;
			},
			() => {}
		);
		return () => {
			live = false;
		};
	});
	const stages = $derived(stagesOf ?? undefined);

	function href(char: string): string {
		const id = entries.get(char);
		return id !== undefined ? `/entry/${id}` : `/search?q=${encodeURIComponent(char)}`;
	}
</script>

<svelte:head>
	<title>{pageTitle(t('search.draw.title'))}</title>
</svelte:head>

<div class="page-body draw-page">
	<PageHead title={t('search.draw.title')} back="/search" backLabel={t('search.backToDictionary')} />

	{#if lang === null}
		{#if session.workspaces.loaded}
			<StateNote kind="no-workspace" text={t('search.parts.noWorkspace')} />
		{/if}
	{:else if !supported}
		<StateNote kind="empty" icon="draw" title={t('search.draw.title')} text={t('search.draw.unsupported')} />
	{:else}
		<p class="intro">{t('search.draw.intro')}</p>
		<HandwritingInput language={lang} {href} {stages} />
	{/if}
</div>

<style>
	.intro {
		margin: 0 0 var(--space-3);
		font-size: var(--font-size-s);
		color: var(--readable-muted);
	}
</style>
