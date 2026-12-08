<script lang="ts">
	// The offline note of the frame (v0.11.0 Offline board, #356): when the app is offline, cannot reach the server
	// or has just sent what waited, the library's note (ui Notice: an icon, a bold title, one line of why) sits at
	// the top of the page, open style. There is no offline page: every screen keeps working through what is saved.
	// The live region is always mounted, so a change is announced (the note is a status); the words say it all.
	import { useApp } from '#lib/context/context.ts';
	import { offlineNote } from '#lib/pwa/offlineState.svelte.ts';
	import Notice from '#lib/ui/Notice.svelte';

	const app = useApp();
	const note = $derived(offlineNote(app.offline, Date.now()));
</script>

<div class="offline-note" role="status" data-offline-note>
	{#if note}<Notice title={note.title} text={note.text} icon={note.icon} />{/if}
</div>

<style>
	.offline-note:not(:empty) {
		padding-inline: var(--space-4);
	}
</style>
