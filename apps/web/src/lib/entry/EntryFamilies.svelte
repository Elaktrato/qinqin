<script lang="ts">
	// The entry page's Word family section (docs/contracts/families/): the words made from the same root as the
	// entry (Fahrer: fahren, Fahrt, Abfahrt), from the installed word family pack of its language, each with its
	// first meaning and a link to its page. A family shows its root and its most frequent words, FAMILY_WORDS_FIRST
	// at first and the rest behind "Show more", with its size and the pack's credit. It draws nothing when there is
	// no family, no pack, no session, or the request fails (offline included).
	import { getEntryFamilies } from '#lib/api/families.ts';
	import { existingApp } from '#lib/context/context.ts';
	import { t } from '#lib/i18n/index.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { Button } from '#lib/ui/index.ts';
	import Msg from '#lib/ui/Msg.svelte';
	import SectionHeading from '#lib/ui/SectionHeading.svelte';
	import { FAMILY_WORDS_FIRST, type FamilyWord, type WordFamily } from './families';

	let { entryId, language }: { entryId: number; language: string } = $props();

	const app = existingApp();
	const uid = $props.id();
	let families = $state<WordFamily[]>([]);
	let open = $state<Record<number, boolean>>({});

	$effect(() => {
		const id = entryId;
		families = [];
		open = {};
		if (!app?.auth.token) return;
		let live = true;
		void getEntryFamilies(id).then(
			(list) => {
				if (live) families = list;
			},
			() => {}
		);
		return () => {
			live = false;
		};
	});

	const credits = $derived([
		...new Map(families.filter((f) => f.source !== '').map((f) => [f.source, f.license])).entries()
	]);
</script>

{#snippet wordLink(w: FamilyWord)}
	{#if w.entryId !== null}<a href={`/entry/${w.entryId}`} lang={studyLang(language)}>{w.word}</a>{:else}<span
			lang={studyLang(language)}
		>
			{w.word}
		</span>{/if}
{/snippet}

{#if families.length > 0}
	<section class="section families" aria-labelledby="{uid}-t" data-testid="families">
		<SectionHeading id="{uid}-t" text={t('entry.families.title')} />
		{#each families as family, i (family.root.word)}
			{@const shown = open[i] ? family.words : family.words.slice(0, FAMILY_WORDS_FIRST)}
			<div class="family">
				<p class="root">
					<Msg key="entry.families.from" args={{ root: family.root.word }}>
						{#snippet root()}<strong>{@render wordLink(family.root)}</strong>{/snippet}
					</Msg>
					{#if family.root.gloss}<span class="gloss">{family.root.gloss}</span>{/if}
				</p>
				{#if shown.length > 0}
					<ul class="words">
						{#each shown as w (w.word)}
							<li>
								{@render wordLink(w)}{#if w.gloss}<span class="gloss">{w.gloss}</span>{/if}
							</li>
						{/each}
					</ul>
				{/if}
				<p class="meta">
					{t('entry.families.total', { count: family.total })}
					{#if family.words.length > FAMILY_WORDS_FIRST}
						<Button variant="plain" onclick={() => (open = { ...open, [i]: !open[i] })}>
							{open[i]
								? t('entry.families.fewer')
								: t('entry.families.more', { count: family.words.length - FAMILY_WORDS_FIRST })}
						</Button>
					{/if}
				</p>
			</div>
		{/each}
		{#each credits as [name, license] (name)}
			<p class="credit">{t('entry.families.credit', { name, license })}</p>
		{/each}
	</section>
{/if}

<style>
	.family + .family {
		margin-top: var(--space-3);
	}

	.root {
		margin: 0 0 var(--space-2);
		font-size: var(--font-size-m);
	}

	.words {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(12rem, 1fr));
		gap: var(--space-1) var(--space-3);
		margin: 0;
		padding: 0;
		list-style: none;
	}

	.words li {
		display: flex;
		flex-wrap: wrap;
		gap: 0 var(--space-2);
		align-items: baseline;
		min-width: 0;
	}

	a {
		color: var(--text);
		text-decoration: none;
		box-shadow: inset 0 -1px 0 var(--line);
	}

	.gloss {
		margin-left: var(--space-2);
		color: var(--readable-muted);
		font-size: var(--font-size-s);
		overflow-wrap: anywhere;
	}

	.words .gloss {
		margin-left: 0;
	}

	.meta {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: center;
		margin: var(--space-2) 0 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}

	.credit {
		margin: var(--space-2) 0 0;
		color: var(--readable-muted);
		font-size: var(--font-size-xs);
	}
</style>
