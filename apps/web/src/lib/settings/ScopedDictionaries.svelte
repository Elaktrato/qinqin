<script lang="ts">
	// Group and personal dictionaries (#318): the list of one's own (Settings → Data) or a group's (the group page,
	// its group admins), adding a plain Yomitan zip and removing one. A personal dictionary is seen by nobody else,
	// administrators included; a group's by its members. Nothing here is ever shared further.
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import {
		addScopedDictionary,
		dictionariesBase,
		listScopedDictionaries,
		removeScopedDictionary,
		type ScopedDictionary
	} from '#lib/api/dictionaries.ts';
	import { listLanguages } from '#lib/api/languages.ts';
	import { formatSize } from '#lib/admin/storageView.ts';
	import { languageLabel } from '#lib/languages/index.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, ConfirmSheet, Row, Section, Select } from '#lib/ui/index.ts';

	let { groupId, canAdd = true }: { groupId?: number; canAdd?: boolean } = $props();

	const base = $derived(dictionariesBase(groupId));
	let list = $state<ScopedDictionary[] | null>(null);
	let error = $state('');
	let languages = $state<string[]>([]);
	let language = $state('');
	let file = $state<File | null>(null);
	let fileInput = $state<HTMLInputElement | null>(null);
	let busy = $state(false);
	let confirming = $state<ScopedDictionary | null>(null);
	let removeError = $state('');

	async function load(): Promise<void> {
		try {
			list = await listScopedDictionaries(base);
		} catch (err) {
			error = errorText(err, t('packs.scoped.loadError'));
		}
	}

	onMount(() => {
		void load();
		listLanguages()
			.then((all) => (languages = all.map((l) => l.code)))
			.catch(() => (languages = []));
	});

	async function add(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (!file || busy) return;
		busy = true;
		error = '';
		try {
			await addScopedDictionary(base, file, language);
			file = null;
			if (fileInput) fileInput.value = '';
			await load();
		} catch (err) {
			error = errorText(err, t('packs.scoped.addError'));
		} finally {
			busy = false;
		}
	}

	async function remove(id: number): Promise<void> {
		if (busy) return;
		busy = true;
		removeError = '';
		try {
			await removeScopedDictionary(base, id);
			confirming = null;
			await load();
		} catch (err) {
			removeError = errorText(err, t('packs.scoped.removeError'));
		} finally {
			busy = false;
		}
	}
</script>

<!-- A group's dictionaries (#318) in open style (#369): the dictionaries as rows, removing one as red text confirmed in
     the sheet, adding as a file, its language and one filled action. -->
<Section title={groupId === undefined ? t('packs.scoped.mineTitle') : t('packs.scoped.groupTitle')}>
	<p class="hint">{groupId === undefined ? t('packs.scoped.mineHint') : t('packs.scoped.groupHint')}</p>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	{#if list}
		{#if list.length === 0}
			<p class="hint" data-testid="scoped-dictionaries-empty">{t('packs.scoped.empty')}</p>
		{:else}
			<div class="rows" data-testid="scoped-dictionaries">
				{#each list as d (d.id)}
					<Row
						label={d.name}
						sub={[`${languageLabel(d.language)} · ${formatSize(d.bytes)}`, d.attribution ? t('packs.scoped.credit', { attribution: d.attribution, license: d.license }) : '']
							.filter(Boolean)
							.join(' · ')}
					>
						{#snippet trail()}
							<Button variant="plain" tone="danger" disabled={busy} onclick={() => ((confirming = d), (removeError = ''))}
								>{t('packs.scoped.remove')}</Button
							>
						{/snippet}
					</Row>
				{/each}
			</div>
		{/if}
	{/if}
	{#if canAdd}
		<form class="add" onsubmit={add}>
			<label class="file">
				<span>{t('packs.scoped.file')}</span>
				<input
					bind:this={fileInput}
					type="file"
					accept=".zip,application/zip"
					disabled={busy}
					onchange={(e) => (file = (e.currentTarget as HTMLInputElement).files?.[0] ?? null)}
				/>
			</label>
			<Select
				label={t('packs.upload.language')}
				bind:value={language}
				disabled={busy}
				options={[{ value: '', label: t('packs.upload.languageFromFile') }, ...languages.map((code) => ({ value: code, label: languageLabel(code) }))]}
			/>
			<div><Button type="submit" variant="filled" busy={busy} disabled={!file}>{busy ? t('packs.scoped.adding') : t('packs.scoped.add')}</Button></div>
		</form>
	{:else if groupId === undefined}
		<p class="hint" data-testid="scoped-dictionaries-denied">{t('packs.scoped.denied')}</p>
	{/if}
</Section>

<ConfirmSheet
	open={confirming !== null}
	title={t('settings.dictionary.removeTitle', { name: confirming?.name ?? '' })}
	text={t('settings.dictionary.removeText')}
	confirmLabel={t('packs.scoped.removeConfirm')}
	busy={busy}
	error={removeError}
	oncancel={() => (confirming = null)}
	onconfirm={() => confirming && void remove(confirming.id)}
/>

<style>
	.rows {
		margin: 0 0 var(--space-3);
	}
	.add {
		display: grid;
		gap: var(--space-3);
		max-width: 30rem;
	}
	.file {
		display: grid;
		gap: var(--space-1);
		min-width: 0;
	}
	.file span {
		font-size: var(--font-size-label);
		font-weight: var(--weight-strong);
		color: var(--readable-muted);
	}
	.file input {
		max-width: 100%;
		min-height: 44px;
	}
	.hint {
		margin: 0;
		color: var(--readable-muted);
	}
	.error {
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
