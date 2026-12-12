<script lang="ts">
	// The sign-in page's announcements (#320): active, important announcements to everyone (a group's never shows
	// here). Not dismissible: nobody is signed in to remember it for. A failed load shows nothing.
	import { onMount } from 'svelte';
	import { publicAnnouncements, type PublicAnnouncement } from '#lib/api/announcements.ts';
	import { getLanguage, t } from '#lib/i18n/index.ts';
	import { Banner } from '#lib/ui/index.ts';
	import AnnouncementBody from './AnnouncementBody.svelte';
	import { pickText } from './rules';

	let list = $state<PublicAnnouncement[]>([]);
	const lang = getLanguage();
	const items = $derived(list.map((a) => ({ a, text: pickText(a, lang) })));

	onMount(() => {
		publicAnnouncements().then(
			(out) => (list = out),
			() => (list = [])
		);
	});
</script>

{#if items.length > 0}
	<div class="public-announcements">
		{#each items as { a, text } (a.id)}
			<Banner
				tone="important"
				heading={text.title}
				label={t('announcements.banner.label', { title: text.title })}
			>
				<span lang={text.lang}><AnnouncementBody text={text.body} /></span>
			</Banner>
		{/each}
	</div>
{/if}

<style>
	.public-announcements {
		display: grid;
		gap: var(--space-2);
		margin-block-end: var(--space-4);
	}
</style>
