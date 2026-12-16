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
	import { useSession } from '#lib/context/context.ts';
	import { Button, ConfirmSheet, Row, Section, Select } from '#lib/ui/index.ts';
	import KeepOffline from '#lib/pwa/KeepOffline.svelte';

	let { groupId, canAdd = true }: { groupId?: number; canAdd?: boolean } = $props();

	const session = useSession();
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
			list = await listScopedDictionaries(groupId);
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
			// A dictionary added or removed changes entries' senses: course lessons read their glosses again.
			session.caches.courses.forgetGlosses();
			void session.dictionaries.load();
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
			await removeScopedDictionary(groupId, id);
			session.caches.courses.forgetGlosses();
			void session.dictionaries.load();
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
						sub={[
							`${languageLabel(d.language)} · ${formatSize(d.bytes)}`,
							d.attribution
								? t('packs.scoped.credit', { attribution: d.attribution, license: d.license })
								: ''
						]
							.filter(Boolean)
							.join(' · ')}
					>
						{#snippet trail()}
							<Button
								variant="plain"
								tone="danger"
								disabled={busy}
								onclick={() => ((confirming = d), (removeError = ''))}
							>
								{t('packs.scoped.remove')}
							</Button>
						{/snippet}
					</Row>
				{/each}
			</div>
			<!-- #455: a group or personal dictionary can be kept on this device too; sign-out deletes it again. -->
			<Section title={t('pwa.dictionaries.keep')} level={3}>
				{#each list as d (d.id)}
					<KeepOffline id={d.id} label={d.name} />
				{/each}
			</Section>
		{/if}
	{/if}
	{#if canAdd}
		<form class="add" onsubmit={add}>
			<label class="file">
				<span class="file-label">{t('packs.scoped.file')}</span>
				{#if file}<span class="file-name">{file.name}</span>{/if}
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
				options={[
					{ value: '', label: t('packs.upload.languageFromFile') },
					...languages.map((code) => ({ value: code, label: languageLabel(code) }))
				]}
			/>
			<div>
				<Button type="submit" variant="filled" {busy} disabled={!file}>
					{busy ? t('packs.scoped.adding') : t('packs.scoped.add')}
				</Button>
			</div>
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
	{busy}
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
	/* A file picker as a row (#369): the native input stays, visually hidden inside its label, so the row is the
	   target and the input keeps its name; focus shows on the row. */
	.file {
		position: relative;
		display: grid;
		gap: calc(var(--space-1) / 2);
		min-height: var(--row-min);
		align-content: center;
		padding-block: var(--space-2);
		border-bottom: 1px solid var(--hair);
		cursor: pointer;
	}
	.file:focus-within {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	.file input {
		position: absolute;
		inset: 0;
		opacity: 0;
		width: 100%;
		cursor: pointer;
	}
	.file-label {
		font-weight: var(--weight-strong);
		color: var(--reading-accent);
	}
	.file-name {
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
		overflow-wrap: anywhere;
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
