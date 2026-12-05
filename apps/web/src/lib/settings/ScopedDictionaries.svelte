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
	import { Button, Section } from '#lib/ui/index.ts';

	let { groupId, canAdd = true }: { groupId?: number; canAdd?: boolean } = $props();

	const base = $derived(dictionariesBase(groupId));
	let list = $state<ScopedDictionary[] | null>(null);
	let error = $state('');
	let languages = $state<string[]>([]);
	let language = $state('');
	let file = $state<File | null>(null);
	let fileInput = $state<HTMLInputElement | null>(null);
	let busy = $state(false);
	let confirming = $state<number | null>(null);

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
		error = '';
		try {
			await removeScopedDictionary(base, id);
			confirming = null;
			await load();
		} catch (err) {
			error = errorText(err, t('packs.scoped.removeError'));
		} finally {
			busy = false;
		}
	}
</script>

<Section title={groupId === undefined ? t('packs.scoped.mineTitle') : t('packs.scoped.groupTitle')}>
	<p class="hint">{groupId === undefined ? t('packs.scoped.mineHint') : t('packs.scoped.groupHint')}</p>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	{#if list}
		{#if list.length === 0}
			<p class="hint" data-testid="scoped-dictionaries-empty">{t('packs.scoped.empty')}</p>
		{:else}
			<ul class="rows" data-testid="scoped-dictionaries">
				{#each list as d (d.id)}
					<li>
						<div class="what">
							<strong>{d.name}</strong>
							<span class="hint">{languageLabel(d.language)} · {formatSize(d.bytes)}</span>
							{#if d.attribution}<span class="hint">{t('packs.scoped.credit', { attribution: d.attribution, license: d.license })}</span>{/if}
						</div>
						{#if confirming === d.id}
							<span class="confirm">
								<Button tone="danger" disabled={busy} onclick={() => remove(d.id)}>{t('packs.scoped.removeConfirm')}</Button>
								<Button variant="secondary" disabled={busy} onclick={() => (confirming = null)}>{t('packs.scoped.keep')}</Button>
							</span>
						{:else}
							<Button variant="secondary" disabled={busy} onclick={() => (confirming = d.id)}>{t('packs.scoped.remove')}</Button>
						{/if}
					</li>
				{/each}
			</ul>
		{/if}
	{/if}
	{#if canAdd}
		<form class="add" onsubmit={add}>
			<label>
				<span>{t('packs.scoped.file')}</span>
				<input
					bind:this={fileInput}
					type="file"
					accept=".zip,application/zip"
					disabled={busy}
					onchange={(e) => (file = (e.currentTarget as HTMLInputElement).files?.[0] ?? null)}
				/>
			</label>
			<label>
				<span>{t('packs.upload.language')}</span>
				<select bind:value={language} disabled={busy}>
					<option value="">{t('packs.upload.languageFromFile')}</option>
					{#each languages as code (code)}
						<option value={code}>{languageLabel(code)}</option>
					{/each}
				</select>
			</label>
			<Button type="submit" disabled={!file || busy}>{busy ? t('packs.scoped.adding') : t('packs.scoped.add')}</Button>
		</form>
	{:else if groupId === undefined}
		<p class="hint" data-testid="scoped-dictionaries-denied">{t('packs.scoped.denied')}</p>
	{/if}
</Section>

<style>
	.rows {
		list-style: none;
		margin: 0 0 var(--space-3);
		padding: 0;
	}
	.rows li {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-2);
		padding: var(--space-2) 0;
		border-bottom: 1px solid var(--hair);
	}
	.what {
		display: flex;
		flex-direction: column;
		min-width: 0;
		overflow-wrap: anywhere;
	}
	.confirm {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
	}
	.add {
		display: flex;
		flex-wrap: wrap;
		align-items: end;
		gap: var(--space-3);
	}
	.add label {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
		min-width: 0;
		max-width: 100%;
	}
	.add input {
		max-width: 100%;
	}
	.hint {
		color: var(--readable-muted);
		font-size: var(--font-size-label);
	}
</style>
