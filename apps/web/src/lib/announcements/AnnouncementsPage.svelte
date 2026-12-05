<script lang="ts">
	// Every announcement the reader sees (#320), current and past, newest first: the account menu's Announcements.
	// Dismissed ones stay here; nothing on this page changes what the server keeps.
	import { onMount } from 'svelte';
	import { useSession } from '#lib/context/context.ts';
	import { getLanguage, t } from '#lib/i18n/index.ts';
	import { formatDateTime } from '#lib/i18n/format.ts';
	import { Chip } from '#lib/ui/index.ts';
	import AnnouncementBody from './AnnouncementBody.svelte';
	import { isActive, pickText } from './rules';

	const session = useSession();
	const store = session.announcements;
	const lang = getLanguage();
	const now = session.deps.now();
	const items = $derived(store.list.map((a) => ({ a, text: pickText(a, lang), current: a.active && isActive(a, now) })));

	onMount(() => void store.load());
</script>

<div class="announcements">
	<h1>{t('announcements.title')}</h1>
	{#if store.failed && store.list.length === 0}
		<p class="error" role="alert">{t('announcements.error.load')}</p>
	{:else if store.loaded && items.length === 0}
		<p class="muted">{t('announcements.none')}</p>
	{:else}
		<ul class="list" aria-label={t('announcements.title')}>
			{#each items as { a, text, current } (a.id)}
				<li class:important={a.severity === 'important'}>
					<div class="head">
						<h2 lang={text.lang}>{text.title}</h2>
						<div class="tags">
							{#if a.severity === 'important'}<Chip>{t('announcements.severity.important')}</Chip>{/if}
							{#if !current}<Chip>{t('announcements.ended')}</Chip>{/if}
						</div>
					</div>
					<div lang={text.lang}><AnnouncementBody text={text.body} /></div>
					<p class="muted">
						{a.group ? t('announcements.from.group', { name: a.group.name }) : t('announcements.from.server')} ·
						{formatDateTime(a.startsAt)}
					</p>
				</li>
			{/each}
		</ul>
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
		display: grid;
		gap: var(--space-4);
	}

	.list li {
		display: grid;
		gap: var(--space-2);
		padding-inline-start: var(--space-3);
		border-inline-start: 1px solid var(--hair);
		min-width: 0;
		overflow-wrap: anywhere;
	}

	.list li.important {
		border-inline-start-color: var(--warn);
	}

	.head {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: baseline;
		justify-content: space-between;
	}

	h2 {
		margin: 0;
		font-size: inherit;
		font-weight: var(--weight-strong);
	}

	.tags {
		display: flex;
		gap: var(--space-2);
	}

	.muted {
		margin: 0;
		color: var(--readable-muted);
	}

	.error {
		color: var(--readable-bad);
	}
</style>
