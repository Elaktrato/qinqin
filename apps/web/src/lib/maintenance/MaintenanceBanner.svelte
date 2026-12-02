<script lang="ts">
	// The maintenance banner (#340): on every page, signed in or not, while
	// the server is in maintenance. A polite live region that is always
	// mounted, so its arrival and its end are announced.
	import NoticeBanner from '$lib/frame/NoticeBanner.svelte';
	import { useApp } from '$lib/context/context';
	import { t } from '$lib/i18n';
	import { maintenanceEndText } from './state.svelte';

	const app = useApp();
	const m = $derived(app.maintenance);
	const end = $derived(maintenanceEndText(m.until));
</script>

<div class="maintenance" role="status">
	{#if m.active}
		<NoticeBanner
			tone="warning"
			title={t('app.maintenance.title')}
			text={m.message}
			detail={end === null ? t('app.maintenance.reading') : t('app.maintenance.readingUntil', { time: end })}
		/>
	{/if}
</div>
