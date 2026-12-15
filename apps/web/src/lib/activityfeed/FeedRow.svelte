<script lang="ts">
	// One shared milestone (#335; #364 GroupFeed board and Community's "Lately"): the person's face, the sentence, the
	// day and the language, and at the end the clap — a toggle named with the count ("Applaud Mei (3 so far)"); your
	// own items show the count only. With `onmenu`, the person's ⋯ menu (Profile, Report, Block) follows.
	//
	// API: <FeedRow item text busy? me? groupId? onclap />
	import type { FeedItem } from '#lib/api/activityFeed.ts';
	import Avatar from '#lib/frame/Avatar.svelte';
	import { t } from '#lib/i18n/index.ts';
	import { formatDay, languageName } from '#lib/i18n/format.ts';
	import PersonMenu from '#lib/safety/PersonMenu.svelte';
	import { Button, Row } from '#lib/ui/index.ts';

	let {
		item,
		text,
		busy = false,
		me = null,
		groupId,
		menu = true,
		onclap
	}: {
		item: FeedItem;
		text: string;
		busy?: boolean;
		me?: number | null;
		groupId?: number;
		menu?: boolean;
		onclap: () => void;
	} = $props();
	const own = $derived(item.userId === me);
</script>

<Row label={text} sub={`${formatDay(item.day)} · ${languageName(item.language)}`}>
	{#snippet lead()}<Avatar name={item.username} />{/snippet}
	{#snippet trail()}
		{#if own}
			<span class="count">{t('groups.feed.clap', { count: item.reactions })}</span>
		{:else}
			<Button
				variant="plain"
				tone={item.reacted ? 'default' : 'muted'}
				aria-pressed={item.reacted}
				disabled={busy}
				aria-label={t('groups.feed.clapNamed', { name: item.username, count: item.reactions })}
				onclick={onclap}
			>
				{t('groups.feed.clap', { count: item.reactions })}
			</Button>
			{#if menu}<PersonMenu userId={item.userId} name={item.username} {groupId} />{/if}
		{/if}
	{/snippet}
</Row>

<style>
	.count {
		font-size: var(--font-size-s);
		color: var(--readable-muted);
	}
</style>
