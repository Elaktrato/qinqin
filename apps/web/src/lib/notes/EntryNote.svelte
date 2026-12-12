<script lang="ts">
	import { isImeKey } from '#lib/ui/ime.ts';
	// "Your note" on the entry page: one plain-text note per entry in the
	// current workspace. Rendered with text interpolation only, never as HTML.
	import { tick } from 'svelte';
	import { t } from '#lib/i18n/index.ts';
	import type { Note } from './notes';
	import { canSave, counterText, isOverCap, type NoteView } from './noteEditor';
	import { deleteNote, loadNote, saveNote } from './store';
	import { isUnreachable } from '#lib/offline/fallback.ts';
	import { Button, ConfirmSheet, Field, IconButton, Section, Skeleton, StateNote } from '#lib/ui/index.ts';

	let { workspaceId, entryId }: { workspaceId: number | null; entryId: number } = $props();

	let view = $state<NoteView>('loading');
	let note = $state<Note | null>(null);
	let draft = $state('');
	let busy = $state(false);
	let actionError = $state('');
	let textarea = $state<HTMLInputElement | HTMLTextAreaElement | undefined>(undefined);
	let seq = 0;

	// The shared mnemonic the text was copied from (#332, notes/README.md copiedFrom), or null.
	function copiedFrom(n: Note): number | null {
		const id = n.extra.copiedFrom;
		return typeof id === 'number' && Number.isSafeInteger(id) && id > 0 ? id : null;
	}

	async function load(ws: number, id: number): Promise<void> {
		const mine = ++seq;
		view = 'loading';
		actionError = '';
		try {
			const n = await loadNote(ws, id);
			if (mine !== seq) return;
			note = n;
			view = n ? 'show' : 'empty';
		} catch (err) {
			// The server cannot be reached (#455): a calm "needs a connection", not an error with Retry.
			if (mine === seq) view = isUnreachable(err) ? 'offline' : 'error';
		}
	}

	/** Back online: a note that waited for the connection loads again. */
	function online(): void {
		if (view === 'offline' && workspaceId !== null) void load(workspaceId, entryId);
	}

	$effect(() => {
		if (workspaceId !== null) void load(workspaceId, entryId);
	});

	async function startEdit(): Promise<void> {
		draft = note?.text ?? '';
		actionError = '';
		view = 'edit';
		await tick();
		textarea?.focus();
	}

	function cancel(): void {
		actionError = '';
		view = note ? 'show' : 'empty';
	}

	async function save(): Promise<void> {
		if (workspaceId === null || busy || !canSave(draft, note?.text ?? null)) return;
		busy = true;
		actionError = '';
		try {
			note = await saveNote(workspaceId, entryId, draft, note);
			view = note ? 'show' : 'empty';
		} catch {
			actionError = t('notes.saveFailed');
		} finally {
			busy = false;
		}
	}

	async function remove(): Promise<void> {
		if (workspaceId === null || busy) return;
		busy = true;
		actionError = '';
		try {
			await deleteNote(workspaceId, entryId);
			note = null;
			view = 'empty';
		} catch {
			actionError = t('notes.deleteFailed');
		} finally {
			busy = false;
		}
	}

	function onKey(e: KeyboardEvent): void {
		if (e.key === 'Escape' && !isImeKey(e)) {
			e.preventDefault();
			cancel();
		}
	}
</script>

<svelte:window ononline={online} />

<!-- Your note (#369: open style from the library): the section heading, the note as text with an edit icon and
     Delete as red text confirmed in the sheet; editing is an underline text area with its counter. -->
{#if workspaceId !== null}
	<div class="entry-note">
		<Section title={t('notes.title')} headingId="entry-note-heading">
			{#if view === 'loading'}
				<Skeleton shape="text" count={2} label={t('notes.loading')} />
			{:else if view === 'error'}
				<StateNote
					kind="error"
					layout="inline"
					text={t('notes.loadFailed')}
					action={{
						label: t('common.action.retry'),
						onclick: () => workspaceId !== null && load(workspaceId, entryId)
					}}
				/>
			{:else if view === 'offline'}
				<p class="hint" role="status" data-offline>{t('notes.offline')}</p>
			{:else if view === 'empty'}
				<Button variant="plain" icon="add" onclick={startEdit}>{t('notes.add')}</Button>
			{:else if view === 'edit'}
				<Field
					multiline
					bind:element={textarea}
					bind:value={draft}
					label={t('notes.title')}
					hideLabel
					hint={isOverCap(draft) ? undefined : counterText(draft)}
					error={isOverCap(draft) ? counterText(draft) : undefined}
					onkeydown={onKey}
				/>
				<div class="buttons">
					<Button variant="filled" onclick={save} disabled={busy || !canSave(draft, note?.text ?? null)}>
						{t('common.action.save')}
					</Button>
					<Button variant="plain" tone="muted" onclick={cancel} disabled={busy}>
						{t('common.action.cancel')}
					</Button>
				</div>
			{:else if note}
				<div class="shown">
					<p class="note-text" data-testid="note-text">{note.text}</p>
					<IconButton icon="edit" label={t('notes.edit')} onclick={startEdit} />
				</div>
				{#if copiedFrom(note) !== null}
					<p class="hint"><a href="#shared-note-{copiedFrom(note)}">{t('notes.copiedFrom')}</a></p>
				{/if}
				<div class="buttons">
					<Button
						variant="plain"
						tone="danger"
						aria-label={t('notes.delete')}
						onclick={() => (view = 'confirmDelete')}
					>
						{t('common.action.delete')}
					</Button>
				</div>
			{/if}
			{#if actionError}
				<p class="error" role="alert">{actionError}</p>
			{/if}
		</Section>
	</div>
	<ConfirmSheet
		open={view === 'confirmDelete'}
		title={t('notes.confirmDelete')}
		confirmLabel={t('common.action.delete')}
		{busy}
		oncancel={() => (view = 'show')}
		onconfirm={() => void remove()}
	/>
{/if}

<style>
	.shown {
		display: flex;
		align-items: start;
		gap: var(--space-2);
	}
	.note-text {
		flex: 1 1 auto;
		min-width: 0;
		white-space: pre-wrap;
		overflow-wrap: anywhere;
		margin: var(--space-2) 0 0;
	}
	.buttons {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2) var(--space-3);
		margin-top: var(--space-2);
	}
	.hint {
		margin: var(--space-1) 0 0;
		color: var(--readable-muted);
	}
	.error {
		color: var(--readable-bad);
		font-weight: var(--weight-strong);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
