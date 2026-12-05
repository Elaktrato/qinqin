<script lang="ts">
	// The announcements' banners at the top of the page (#320): active ones the reader has not dismissed, important
	// first, each in the reader's interface language when a translation exists. Dismissing is per user.
	import { errorText } from '#lib/api/apiErrors.ts';
	import { getLanguage, t } from '#lib/i18n/index.ts';
	import type { Session } from '#lib/context/session.svelte.ts';
	import { Banner } from '#lib/ui/index.ts';
	import AnnouncementBody from './AnnouncementBody.svelte';
	import { pickText } from './rules';

	let { session }: { session: Session } = $props();
	let error = $state('');
	const lang = getLanguage();
	const items = $derived(session.announcements.banner.map((a) => ({ a, text: pickText(a, lang) })));

	async function dismiss(id: number): Promise<void> {
		error = '';
		try {
			await session.announcements.dismiss(id);
		} catch (err) {
			error = errorText(err, t('announcements.error.dismiss'));
		}
	}
</script>

{#if items.length > 0 || error}
	<div class="announcement-banners">
		{#each items as { a, text } (a.id)}
			<Banner
				tone={a.severity}
				heading={text.title}
				label={t('announcements.banner.label', { title: text.title })}
				dismissLabel={t('announcements.banner.dismiss', { title: text.title })}
				ondismiss={() => void dismiss(a.id)}
			>
				<span lang={text.lang}><AnnouncementBody text={text.body} /></span>
				{#if a.group}<p class="from">{t('announcements.from.group', { name: a.group.name })}</p>{/if}
			</Banner>
		{/each}
		{#if error}<p class="error" role="alert">{error}</p>{/if}
	</div>
{/if}

<style>
	.from {
		color: var(--readable-muted);
		font-size: var(--text-s, 0.875rem);
	}

	.error {
		margin: 0;
		padding: var(--space-2) var(--space-3);
		color: var(--readable-bad);
	}
</style>
