<script lang="ts">
	// Puts the print view (PrintView) at the end of <body>, outside the app's own tree, so that on paper the rest of
	// the page can be display:none and the sheet flows over its pages. The view gets the app's context (record 0009);
	// focus returns to where it was when the view closes.
	import { mount, unmount, untrack } from 'svelte';
	import { contextOf, useApp } from '#lib/context/context.ts';
	import type { BrowseRow } from '../browse/browseRows';
	import PrintView from './PrintView.svelte';

	let { rows, language, onclose }: { rows: readonly BrowseRow[]; language: string; onclose: () => void } = $props();

	const app = useApp();

	$effect(() => {
		const before = document.activeElement instanceof HTMLElement ? document.activeElement : null;
		const target = document.createElement('div');
		target.className = 'print-root';
		document.body.appendChild(target);
		const props = untrack(() => ({ rows, language, onclose: () => onclose() }));
		const view = mount(PrintView, { target, props, context: contextOf(app) });
		return () => {
			void unmount(view);
			target.remove();
			if (before?.isConnected) before.focus();
		};
	});
</script>
