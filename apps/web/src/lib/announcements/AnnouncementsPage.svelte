<script lang="ts">
	// Every announcement the reader sees (#320; #364 Announcements board), in two sections — Now (still showing) and
	// Earlier — each with who it is from and when, its title and its text in the reader's interface language when a
	// translation exists. Dismissed banners stay here; nothing on this page changes what the server keeps.
	import { onMount } from 'svelte';
	import { useSession } from '#lib/context/context.ts';
	import { getLanguage, t } from '#lib/i18n/index.ts';
	import { formatRelativeFrom } from '#lib/i18n/format.ts';
	import { PageHead, Section, StateNote } from '#lib/ui/index.ts';
	import AnnouncementBody from './AnnouncementBody.svelte';
	import { isActive, pickText } from './rules';

	const session = useSession();
	const store = session.announcements;
	const lang = getLanguage();
	const now = session.deps.now();
	const items = $derived(
		store.list.map((a) => ({ a, text: pickText(a, lang), current: a.active && isActive(a, now) }))
	);
	const current = $derived(items.filter((x) => x.current));
	const earlier = $derived(items.filter((x) => !x.current));

	onMount(() => void store.load());
</script>

{#snippet list(group: typeof items)}
	<ul class="list">
		{#each group as { a, text } (a.id)}
			<li>
				<p class="from">
					{a.group ? t('announcements.from.group', { name: a.group.name }) : t('announcements.from.server')} · {formatRelativeFrom(
						a.startsAt,
						now
					)}{#if a.severity === 'important'}
						· <strong>{t('announcements.severity.important')}</strong>{/if}
				</p>
				<h3 lang={text.lang}>{text.title}</h3>
				<div lang={text.lang} class="body"><AnnouncementBody text={text.body} /></div>
			</li>
		{/each}
	</ul>
{/snippet}

<div class="announcements">
	<PageHead title={t('announcements.title')} back="/community" />
	{#if store.failed && store.list.length === 0}
		<StateNote
			kind="error"
			text={t('announcements.error.load')}
			action={{ label: t('common.action.retry'), onclick: () => void store.load() }}
		/>
	{:else if store.loaded && items.length === 0}
		<StateNote kind="empty" title={t('announcements.none')} />
	{:else}
		{#if current.length > 0}
			<Section title={t('announcements.now')}>{@render list(current)}</Section>
		{/if}
		{#if earlier.length > 0}
			<Section title={t('announcements.earlier')}>{@render list(earlier)}</Section>
		{/if}
	{/if}
</div>

<style>
	.announcements {
		display: grid;
		gap: var(--space-4);
		min-width: 0;
	}
	.list {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.list li {
		display: grid;
		gap: var(--space-1);
		padding: var(--space-3) 0;
		border-bottom: 1px solid var(--hair);
		min-width: 0;
		overflow-wrap: anywhere;
	}
	.from {
		margin: 0;
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
	}
	h3 {
		margin: 0;
		font-size: var(--font-size-m);
		font-weight: var(--weight-strong);
	}
	.body {
		line-height: var(--line-body);
	}
</style>
