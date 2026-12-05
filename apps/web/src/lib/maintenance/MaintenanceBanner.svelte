<script lang="ts">
	// The maintenance banner (#340): on every page, signed in or not, while the server is in maintenance. The
	// shared base Banner (#320) in its important tone; the administrator's message is plain text, line breaks
	// kept. A polite live region that is always mounted, so its arrival and its end are announced.
	import { useApp } from '#lib/context/context.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Banner } from '#lib/ui/index.ts';
	import { maintenanceEndText } from './state.svelte';

	const app = useApp();
	const m = $derived(app.maintenance);
	const end = $derived(maintenanceEndText(m.until));
</script>

<div class="maintenance" role="status">
	{#if m.active}
		<Banner tone="important" heading={t('app.maintenance.title')}>
			{#if m.message !== ''}<p class="message">{m.message}</p>{/if}
			<p class="detail">{end === null ? t('app.maintenance.reading') : t('app.maintenance.readingUntil', { time: end })}</p>
		</Banner>
	{/if}
</div>

<style>
	.message {
		white-space: pre-line;
	}
	.detail {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
</style>
