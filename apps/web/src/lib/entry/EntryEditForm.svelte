<script lang="ts">
	import { errorText } from '#lib/api/apiErrors.ts';
	import { untrack } from 'svelte';
	import { t } from '#lib/i18n/index.ts';
	import { getSharedEntry } from '#lib/api/entries.ts';
	import { buildPatch, updateEntry, type EntryPatchReading } from '#lib/api/edit.ts';
	import type { EntryDetail } from '#lib/api/types.ts';
	import { useSession } from '#lib/context/context.ts';
	import { Button, Field, IconButton, SectionHeading } from '#lib/ui/index.ts';
	const session = useSession();

	interface ReadingRow extends EntryPatchReading {
		key: number;
	}

	let {
		entry,
		onSaved,
		onCancel
	}: {
		entry: EntryDetail;
		onSaved: (entry: EntryDetail) => void;
		onCancel: () => void;
	} = $props();

	// Stable keys let rows be removed without the inputs of the following
	// rows jumping to a different reading.
	let nextKey = 0;

	function toRows(source: EntryDetail): ReadingRow[] {
		return [...source.readings]
			.sort((a, b) => a.ord - b.ord)
			.map(({ type, value }) => ({ key: nextKey++, type, value }));
	}

	// The draft starts from the entry as loaded and is then owned locally;
	// the page remounts the editor when the entry id changes and save()
	// resyncs it from the PUT response.
	const initial = untrack(() => ({ written: entry.written, rows: toRows(entry) }));
	let written = $state(initial.written);
	let rows = $state<ReadingRow[]>(initial.rows);
	let saving = $state(false);
	let saved = $state('');
	let error = $state('');

	// PUT replaces the whole overlay and treats an omitted field as "no
	// overlay", so the patch is built against the *shared* entry: a field
	// that still carries the caller's overlay is sent even when the user
	// did not touch it in this session, and editing one field never clears
	// another. The shared entry is fetched with ?view=shared, which leaves
	// the caller's overlay out.
	let baseline = $state<EntryDetail | null>(null);
	let baselineError = $state('');
	// Bumped by "Try again" to re-run the baseline fetch below.
	let baselineAttempt = $state(0);

	// What is stored for the caller right now: the entry as loaded, then the
	// last PUT response. Save is for changes against this, not against the
	// shared entry, so a saved draft is clean and a revert is a change.
	let current = $state.raw(untrack(() => entry));

	$effect(() => {
		const id = entry.id;
		void baselineAttempt;
		if (baseline?.id === id) return;
		let cancelled = false;
		baseline = null;
		baselineError = '';
		getSharedEntry(id)
			.then((shared) => {
				if (!cancelled) baseline = shared;
			})
			.catch((err) => {
				if (!cancelled) baselineError = errorText(err, t('entry.editor.prepareFailed'));
			});
		return () => {
			cancelled = true;
		};
	});

	const draft = $derived({
		written: written.trim(),
		readings: rows.map(({ type, value }) => ({ type, value }))
	});
	const patch = $derived(baseline === null ? {} : buildPatch(baseline, draft));
	// The patch that reproduces what is stored now; equal patches mean no change.
	const storedPatch = $derived(baseline === null ? {} : buildPatch(baseline, toDraft(current)));
	const hasChanges = $derived(baseline !== null && JSON.stringify(patch) !== JSON.stringify(storedPatch));
	// buildPatch drops a blank written form, which would silently turn into
	// "remove the overlay": block it instead.
	const blankWritten = $derived(written.trim() === '');
	// Rows the server would refuse (400): both fields are required.
	const blankReading = $derived(rows.some((row) => row.type.trim() === '' || row.value.trim() === ''));
	// Anything the caller has (stored or in the draft) that differs from shared.
	const differsFromShared = $derived(Object.keys(patch).length > 0 || Object.keys(storedPatch).length > 0);

	function toDraft(source: EntryDetail) {
		return {
			written: source.written,
			readings: [...source.readings].sort((a, b) => a.ord - b.ord).map(({ type, value }) => ({ type, value }))
		};
	}

	// Reset every field to the shared entry. Saving then sends an empty patch,
	// which the server stores as "no overlay": the shared values show again.
	function revertToShared(): void {
		if (baseline === null) return;
		clearMessages();
		written = baseline.written;
		rows = toRows(baseline);
	}

	function addRow(): void {
		clearMessages();
		rows = [...rows, { key: nextKey++, type: '', value: '' }];
	}

	function clearMessages(): void {
		saved = '';
		error = '';
	}

	function removeRow(key: number): void {
		clearMessages();
		rows = rows.filter((row) => row.key !== key);
	}

	async function save(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (saving || baseline === null || !hasChanges || blankReading || blankWritten) return;

		saving = true;
		saved = '';
		error = '';
		try {
			const updated = await updateEntry(session.caches.entryBases, entry.id, patch);
			// A lesson reads the entry again rather than a copy from before the edit.
			session.caches.courses.forgetGlosses([entry.id]);
			// The PUT response is the caller's refreshed view; keeping the
			// draft in sync with it also picks up any server-side ordering.
			written = updated.written;
			rows = toRows(updated);
			current = updated;
			saved = t('common.state.saved');
			onSaved(updated);
		} catch (err) {
			error = errorText(err, t('entry.editor.saveFailed'));
		} finally {
			saving = false;
		}
	}
</script>

<form class="editor" aria-label={t('entry.editor.title')} onsubmit={save} oninput={clearMessages}>
	<SectionHeading text={t('entry.editor.title')} />

	{#if baselineError}
		<p class="error" role="alert">{baselineError}</p>
		<Button variant="plain" onclick={() => baselineAttempt++}>{t('common.action.retry')}</Button>
	{:else if baseline === null}
		<p class="hint" aria-live="polite">{t('entry.editor.preparing')}</p>
	{/if}

	<div class="written">
		<Field
			label={t('entry.editor.written')}
			bind:value={written}
			name="written"
			autocomplete="off"
			required
			hint={blankWritten ? t('entry.editor.writtenEmpty') : undefined}
		/>
	</div>

	<fieldset class="readings">
		<legend>{t('entry.editor.readings')}</legend>
		{#if rows.length === 0}
			<p class="hint">{t('entry.editor.noReadings')}</p>
		{/if}
		<ul class="rows">
			{#each rows as row, index (row.key)}
				<li class="row">
					<span class="type">
						<Field
							label={t('entry.editor.readingType', { n: index + 1 })}
							hideLabel
							placeholder={t('entry.editor.typePlaceholder')}
							autocomplete="off"
							bind:value={row.type}
						/>
					</span>
					<span class="value">
						<Field
							label={t('entry.editor.readingValue', { n: index + 1 })}
							hideLabel
							placeholder={t('entry.editor.valuePlaceholder')}
							autocomplete="off"
							bind:value={row.value}
						/>
					</span>
					<IconButton
						icon="close"
						label={t('entry.editor.removeReading', { n: index + 1 })}
						onclick={() => removeRow(row.key)}
					/>
				</li>
			{/each}
		</ul>
		<Button variant="plain" icon="add" onclick={addRow}>{t('entry.editor.addReading')}</Button>
		{#if blankReading}
			<p class="hint" role="status">{t('entry.editor.readingBlank')}</p>
		{/if}
	</fieldset>

	<div class="actions">
		<Button type="submit" variant="primary" busy={saving} disabled={!hasChanges || blankReading || blankWritten}>
			{saving ? t('common.state.saving') : t('common.action.save')}
		</Button>
		{#if differsFromShared}
			<Button variant="plain" onclick={revertToShared} disabled={saving}>{t('entry.editor.revert')}</Button>
		{/if}
		<Button variant="plain" tone="muted" onclick={onCancel} disabled={saving}>{t('common.action.cancel')}</Button>
	</div>
	{#if differsFromShared && !hasChanges}
		<!-- A saved personal edit becomes a suggestion for everyone in one step (#333). -->
		<p class="suggest"><a href={`/entry/${entry.id}?suggest=reading`}>{t('entry.corrections.fromEdit')}</a></p>
	{/if}

	{#if saved}
		<p class="saved" role="status" aria-live="polite">{saved}</p>
	{/if}
	{#if error}
		<p class="error" role="alert">{error}</p>
	{/if}
</form>

<style>
	/* Open style (design §5): a heading with its rule, underline fields, no box around the editor. */
	.editor {
		display: grid;
		gap: var(--space-3);
		margin-top: var(--space-5);
		max-width: 34rem;
	}
	/* The gap and the heading's margin make its 1rem step to the first field. */
	.editor > :global(.section-heading) {
		margin-bottom: var(--space-1);
	}

	.written {
		max-width: 20rem;
	}

	.readings {
		margin: 0;
		padding: 0;
		border: 0;
		display: grid;
		gap: var(--space-2);
	}

	.readings legend {
		padding: 0;
		margin-bottom: var(--space-2);
		font-size: var(--font-size-label);
		font-weight: var(--weight-strong);
		color: var(--readable-muted);
	}

	.hint {
		margin: 0;
		color: var(--readable-muted);
	}

	.rows {
		list-style: none;
		padding: 0;
		margin: 0;
		display: grid;
		gap: var(--space-1);
	}

	.row {
		display: flex;
		align-items: end;
		gap: var(--space-2);
	}

	.row .type {
		flex: 0 1 9rem;
		min-width: 0;
	}

	.row .value {
		flex: 1 1 auto;
		min-width: 0;
	}

	.actions {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2) var(--space-3);
	}

	.suggest {
		margin: 0;
	}

	/* Success: --text with a --good dot as the shape cue. */
	.saved {
		margin: 0;
		color: var(--text);
		font-weight: var(--weight-strong);
	}
	.saved::before {
		content: '';
		display: inline-block;
		width: 0.5em;
		height: 0.5em;
		margin-inline-end: 0.35em;
		border-radius: 50%;
		background: var(--good);
		vertical-align: 0.1em;
	}

	.error {
		margin: 0;
		color: var(--readable-bad);
		font-weight: var(--weight-strong);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
