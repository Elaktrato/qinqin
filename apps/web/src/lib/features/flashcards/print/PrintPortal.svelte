<script lang="ts">
	// Puts the print view (PrintView) at the end of <body>, outside the app's own tree, so that on paper the rest of
	// the page can be display:none and the sheet flows over its pages. While it is open <html> carries PRINT_CLASS,
	// which the print rules wait for (a component's stylesheet stays loaded after it closes, and must not blank other
	// pages' printing). The view gets the app's context (record 0009); focus returns to `returnFocus` (the opener)
	// when the view closes.
	import { mount, unmount, untrack } from 'svelte';
	import { contextOf, useApp } from '#lib/context/context.ts';
	import type { BrowseRow } from '../browse/browseRows';
	import PrintView from './PrintView.svelte';

	let {
		rows,
		language,
		returnFocus,
		onclose
	}: {
		rows: readonly BrowseRow[];
		language: string;
		/** Where focus goes when the view closes (else where it was when it opened). */
		returnFocus?: HTMLElement | null;
		onclose: () => void;
	} = $props();

	const PRINT_CLASS = 'qq-print-sheet';

	const app = useApp();

	$effect(() => {
		const active = document.activeElement instanceof HTMLElement ? document.activeElement : null;
		const before = untrack(() => returnFocus) ?? active;
		document.documentElement.classList.add(PRINT_CLASS);
		const target = document.createElement('div');
		target.className = 'print-root';
		document.body.appendChild(target);
		// Live props: the rows fill in while the words' readings and meanings arrive (the caller's entry bases).
		const props = {
			get rows() {
				return rows;
			},
			get language() {
				return language;
			},
			onclose: () => onclose()
		};
		// Untracked: the view's own reads of the rows must not re-run this effect (and mount it again).
		const view = untrack(() => mount(PrintView, { target, props, context: contextOf(app) }));
		return () => {
			void unmount(view);
			target.remove();
			document.documentElement.classList.remove(PRINT_CLASS);
			if (before?.isConnected) before.focus();
		};
	});
</script>
