<script lang="ts">
	// Search opened from the Android widget or an app shortcut (#468, searchStart.ts): once the field can be used, it
	// gets the focus and the shell raises the keyboard (a page cannot without a tap); Add a word says how a word is
	// added. Each opening (a new URL) focuses once, so a second tap on the widget focuses again.
	import { t } from '#lib/i18n/index.ts';
	import { showKeyboard } from '#lib/native/widget.ts';
	import { startModeOf } from './searchStart';

	/** The page's URL (a new object on every navigation) and whether the search field can be used yet. */
	type PageUrl = { readonly searchParams: Pick<URLSearchParams, 'get'> };
	let { url, ready }: { url: PageUrl; ready: boolean } = $props();

	const mode = $derived(startModeOf(url.searchParams));
	let handled: PageUrl | null = null;

	$effect(() => {
		const opened = url;
		if (!ready || mode === null || handled === opened) return;
		handled = opened;
		document.querySelector<HTMLInputElement>('form[role="search"] input[name="q"]')?.focus();
		void showKeyboard();
	});
</script>

{#if mode === 'add'}
	<p class="start-note">{t('search.start.add')}</p>
{/if}

<style>
	.start-note {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-label);
	}
</style>
