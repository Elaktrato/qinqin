<script lang="ts">
	// The app's error page (#490), inside the frame: SvelteKit shows it when a load or a component threw in the browser
	// (any status but 404), or when no route matched (404). An error says what happened in plain words and offers
	// Reload, with Home in its line; never the error itself or a stack (the client hook reported it to the server log,
	// hooks.client.ts). It never reloads on its own: only the person's Reload does, so it cannot loop. The boot retry
	// (static/boot/retry.js, #444) keeps reloading a failed start before the app has started, as before. A 404 is the
	// app's not-found state with Home. Under an error, Report a problem (lib/problems) can carry the error to the
	// administrators: the client hook remembered it (lib/errors/recent.ts).
	import { page } from '$app/state';
	import { t } from '#lib/i18n/index.ts';
	import { reloadPage } from '#lib/i18n/reloadPage.ts';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import Msg from '#lib/ui/Msg.svelte';
	import { StateNote } from '#lib/ui/index.ts';

	const notFound = $derived(page.status === 404);
</script>

<svelte:head>
	<title>{pageTitle(notFound ? t('common.state.notFound.title') : t('common.errorPage.title'))}</title>
</svelte:head>

<div class="page-body error-page">
	{#if notFound}
		<StateNote kind="not-found" level={1} action={{ label: t('nav.home'), href: '/' }} />
	{:else}
		<StateNote
			kind="error"
			level={1}
			title={t('common.errorPage.title')}
			action={{ label: t('common.errorPage.reload'), onclick: () => reloadPage() }}
		>
			<Msg key="common.errorPage.text">{#snippet link(text: string)}<a href="/">{text}</a>{/snippet}</Msg>
		</StateNote>
		<p><a href="/settings?tab=report">{t('common.errorPage.report')}</a></p>
	{/if}
</div>
