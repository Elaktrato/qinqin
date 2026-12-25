<script lang="ts">
	// The entry page's Sayings section (docs/contracts/sayings/): the sayings and idioms of the entry's language that
	// use its word (蛇: 画蛇添足; Kind: das Kind mit dem Bade ausschütten), from the installed saying packs, each in its
	// short form (SayingCard compact): ENTRY_SAYINGS_FIRST at first and the rest behind "Show more", then a link to
	// the Sayings page and the packs' credit. It draws nothing when there is no saying, no pack, no session, or the
	// request fails (offline included).
	import { getEntrySayings } from '#lib/api/sayings.ts';
	import { existingApp, useOptionalSession } from '#lib/context/context.ts';
	import { t } from '#lib/i18n/index.ts';
	import SayingCard from '#lib/sayings/SayingCard.svelte';
	import { ENTRY_SAYINGS_FIRST, sayingsHref, type Saying } from '#lib/sayings/sayings.ts';
	import { Button } from '#lib/ui/index.ts';
	import SectionHeading from '#lib/ui/SectionHeading.svelte';

	let { entryId, language }: { entryId: number; language: string } = $props();

	const app = existingApp();
	const session = useOptionalSession();
	// The Sayings page lists the workspace language: the link shows only for an entry of that language.
	const primary = (l: string | null | undefined) => (l ?? '').split('-')[0].toLowerCase();
	const sameLanguage = $derived(primary(session?.workspaces.current?.language) === primary(language));
	const uid = $props.id();
	let sayings = $state<Saying[]>([]);
	let open = $state(false);

	$effect(() => {
		const id = entryId;
		sayings = [];
		open = false;
		if (!app?.auth.token) return;
		let live = true;
		void getEntrySayings(id).then(
			(list) => {
				if (live) sayings = list;
			},
			() => {}
		);
		return () => {
			live = false;
		};
	});

	const shown = $derived(open ? sayings : sayings.slice(0, ENTRY_SAYINGS_FIRST));
	const credits = $derived([
		...new Map(sayings.filter((s) => s.source !== '').map((s) => [s.source, s.license])).entries()
	]);
</script>

{#if sayings.length > 0}
	<section class="section sayings" aria-labelledby="{uid}-t" data-testid="entry-sayings">
		<SectionHeading id="{uid}-t" text={t('entry.sayings.title')} />
		{#each shown as saying (saying.id)}
			<SayingCard {saying} {language} compact />
		{/each}
		<p class="meta">
			{#if sayings.length > ENTRY_SAYINGS_FIRST}
				<Button variant="plain" onclick={() => (open = !open)}>
					{open
						? t('entry.sayings.fewer')
						: t('entry.sayings.more', { count: sayings.length - ENTRY_SAYINGS_FIRST })}
				</Button>
			{/if}
			{#if sameLanguage}
				<a href={sayingsHref()}>{t('entry.sayings.all')}</a>
			{/if}
		</p>
		{#each credits as [name, license] (name)}
			<p class="credit">{t('entry.sayings.credit', { name, license })}</p>
		{/each}
	</section>
{/if}

<style>
	.meta {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-3);
		align-items: center;
		margin: var(--space-2) 0 0;
		font-size: var(--font-size-s);
	}

	.meta a {
		color: var(--readable-muted);
	}

	.credit {
		margin: var(--space-2) 0 0;
		color: var(--readable-muted);
		font-size: var(--font-size-xs);
	}
</style>
