<script lang="ts">
	// The entry page's Words that go together section (docs/contracts/collocations/): the entry's typical phrases
	// (eine Entscheidung treffen, 打电话) from the installed collocation pack of its language, the partner of each in
	// bold, with the reading and meaning when the pack has them. COLLOCATIONS_FIRST at first and the rest behind "Show
	// more", with the pack's credit. It draws nothing when there is no phrase, no pack, no session, or the request
	// fails (offline included).
	import { getEntryCollocations } from '#lib/api/collocations.ts';
	import { existingApp } from '#lib/context/context.ts';
	import { t } from '#lib/i18n/index.ts';
	import { glossLang, studyLang } from '#lib/i18n/lang.ts';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import { Button } from '#lib/ui/index.ts';
	import SectionHeading from '#lib/ui/SectionHeading.svelte';
	import { COLLOCATIONS_FIRST, splitAtPartner, type Collocations } from './collocations';

	let { entryId, language }: { entryId: number; language: string } = $props();

	const app = existingApp();
	// The packs' meanings are English.
	const english = glossLang('en');
	// Pinyin follows Settings → Reading aids; kana always shows.
	const romanisation = useRomanisation();
	const uid = $props.id();
	const none: Collocations = { collocations: [], total: 0, source: null };
	let found = $state<Collocations>(none);
	let open = $state(false);

	$effect(() => {
		const id = entryId;
		found = none;
		open = false;
		if (!app?.auth.token) return;
		let live = true;
		void getEntryCollocations(id).then(
			(answer) => {
				if (live) found = answer;
			},
			() => {}
		);
		return () => {
			live = false;
		};
	});

	const shown = $derived(open ? found.collocations : found.collocations.slice(0, COLLOCATIONS_FIRST));
</script>

{#if found.collocations.length > 0}
	<section class="section collocations" aria-labelledby="{uid}-t" data-testid="collocations">
		<SectionHeading id="{uid}-t" text={t('entry.collocations.title')} />
		<ul class="phrases">
			{#each shown as c, i (i)}
				{@const [before, partner, after] = splitAtPartner(c)}
				{@const reading = romanisation.text(c.reading, language)}
				<li>
					<span class="phrase" lang={studyLang(language)}>{before}<strong>{partner}</strong>{after}</span>
					{#if reading}<span class="reading">{reading}</span>{/if}
					{#if c.meaning}<span class="meaning" lang={english}>{c.meaning}</span>{/if}
				</li>
			{/each}
		</ul>
		<p class="meta">
			{#if found.total > found.collocations.length}
				{t('entry.collocations.total', { count: found.total })}
			{/if}
			{#if found.collocations.length > COLLOCATIONS_FIRST}
				<Button variant="plain" onclick={() => (open = !open)}>
					{open
						? t('entry.collocations.fewer')
						: t('entry.collocations.more', { count: found.collocations.length - COLLOCATIONS_FIRST })}
				</Button>
			{/if}
		</p>
		{#if found.source}
			<p class="credit">
				{t('entry.collocations.credit', { name: found.source.name, license: found.source.license })}
			</p>
		{/if}
	</section>
{/if}

<style>
	.phrases {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(14rem, 1fr));
		gap: var(--space-1) var(--space-3);
		margin: 0;
		padding: 0;
		list-style: none;
	}

	.phrases li {
		display: flex;
		flex-wrap: wrap;
		gap: 0 var(--space-2);
		align-items: baseline;
		min-width: 0;
	}

	.phrase {
		overflow-wrap: anywhere;
	}

	.reading,
	.meaning {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
		overflow-wrap: anywhere;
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

	.meta:empty {
		display: none;
	}

	.credit {
		margin: var(--space-2) 0 0;
		color: var(--readable-muted);
		font-size: var(--font-size-xs);
	}
</style>
