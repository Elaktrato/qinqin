<script lang="ts">
	// The entry page's notes: the person's own note of the entry and, where the workspace may, the shared notes.
	import { useSession } from '#lib/context/context.ts';
	import EntryNote from '#lib/notes/EntryNote.svelte';
	import SharedNotes from '#lib/notes/SharedNotes.svelte';

	let { workspaceId, entryId, language }: { workspaceId: number; entryId: number; language: string } = $props();
	const session = useSession();
	// Bumped when a shared mnemonic was copied into the note (#332): the note reloads.
	let noteVersion = $state(0);
</script>

{#key `${workspaceId}:${entryId}:${noteVersion}`}
	<EntryNote {workspaceId} {entryId} />
{/key}
{#if session.permissions.can('shareNotes')}
	{#key `${workspaceId}:${entryId}`}
		<SharedNotes {entryId} entryLanguage={language} {workspaceId} oncopied={() => noteVersion++} />
	{/key}
{/if}
