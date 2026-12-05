<script lang="ts">
	// Unseen journal sharing notices (#59) as one banner at the top of the page: how many, a link to the shared
	// journal, and closing marks them seen. Loads once when the session may share journals (#319 shareJournal); a
	// failed load shows nothing. Not on the shared journal pages, which list the notices themselves.
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { seeShareNotices, shareNotices, type ShareNotice } from '#lib/api/journalShare.ts';
	import type { Session } from '#lib/context/session.svelte.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Banner } from '#lib/ui/index.ts';

	let { session }: { session: Session } = $props();
	let list = $state<ShareNotice[]>([]);
	const here = $derived(page.url?.pathname?.startsWith('/shared-journal') ?? false);

	onMount(() => {
		if (!session.permissions.can('shareJournal')) return;
		shareNotices()
			.then((n) => (list = n))
			.catch(() => undefined);
	});

	function close(): void {
		const before = list;
		list = [];
		seeShareNotices(before.map((n) => n.id)).catch(() => (list = before));
	}
</script>

{#if list.length > 0 && !here}
	<div class="share-notices">
		<Banner heading={t('journalShare.notices.heading')} dismissLabel={t('journalShare.notices.close')} ondismiss={close}>
			<p class="line">{t('journalShare.notices.count', { count: list.length })}</p>
			<p class="line"><a href="/shared-journal">{t('journalShare.notices.open')}</a></p>
		</Banner>
	</div>
{/if}

<style>
	.line {
		margin: 0;
		overflow-wrap: anywhere;
	}
</style>
