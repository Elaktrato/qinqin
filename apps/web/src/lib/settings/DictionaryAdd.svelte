<script lang="ts">
	// Settings → Add a dictionary (#366, the DictionaryAdd board), for oneself (#318): choose a Yomitan file, the
	// language (the current workspace's by default, or the file's own), and Install. The formats a person may add
	// today are listed; the server's other formats are the administrator's packs (plan Ruling 7). Only you see it;
	// it counts towards your storage. Nothing is installed until Install is pressed; the file is checked on intake.
	import { goto } from '$app/navigation';
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { addScopedDictionary, dictionariesBase } from '#lib/api/dictionaries.ts';
	import { listLanguages } from '#lib/api/languages.ts';
	import { t } from '#lib/i18n/index.ts';
	import { languageLabel } from '#lib/languages/index.ts';
	import { useSession } from '#lib/context/context.ts';
	import { Button, Row, Section, Select, StateNote } from '#lib/ui/index.ts';
	import { settingsHref } from './tabs';

	const session = useSession();
	const allowed = $derived(session.permissions.can('importDictionaries'));

	let languages = $state<string[]>([]);
	// svelte-ignore state_referenced_locally
	let language = $state(session.workspaces.current?.language ?? '');
	let file = $state<File | null>(null);
	let input = $state<HTMLInputElement | null>(null);
	let busy = $state(false);
	let error = $state('');

	onMount(() => {
		listLanguages().then(
			(all) => (languages = all.map((l) => l.code)),
			() => (languages = [])
		);
	});

	async function install(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (!file || busy) return;
		busy = true;
		error = '';
		try {
			await addScopedDictionary(dictionariesBase(), file, language);
			await goto(settingsHref('data'));
		} catch (err) {
			error = errorText(err, t('packs.scoped.addError'));
		} finally {
			busy = false;
		}
	}
</script>

{#if !allowed}
	<StateNote kind="off" layout="inline" title={t('settings.screens.dictionaryAdd')} text={t('packs.scoped.denied')} />
{:else}
	<form class="add" onsubmit={install}>
		<input
			bind:this={input}
			class="visually-hidden"
			type="file"
			accept=".zip,application/zip"
			tabindex="-1"
			aria-hidden="true"
			onchange={(e) => (file = (e.currentTarget as HTMLInputElement).files?.[0] ?? null)}
		/>
		<Row
			label={file ? file.name : t('settings.dictionaryAdd.choose')}
			sub={file ? undefined : t('settings.dictionaryAdd.chooseSub')}
			onclick={() => input?.click()}
		/>

		<Section title={t('settings.dictionaryAdd.formats')}>
			<Row label={t('settings.dictionaryAdd.yomitan')} value=".zip" />
		</Section>

		<Section title={t('settings.dictionaryAdd.details')}>
			<Select
				label={t('packs.upload.language')}
				bind:value={language}
				options={[{ value: '', label: t('packs.upload.languageFromFile') }, ...languages.map((code) => ({ value: code, label: languageLabel(code) }))]}
			/>
			<Row label={t('settings.dictionaryAdd.installFor')} value={t('settings.dictionary.scopePersonal')} />
		</Section>

		<p class="note">{t('settings.dictionaryAdd.note')}</p>
		{#if error}<p class="error" role="alert">{error}</p>{/if}
		<Button variant="primary" type="submit" wide disabled={!file} {busy}>{busy ? t('packs.scoped.adding') : t('settings.dictionaryAdd.install')}</Button>
	</form>
{/if}

<style>
	.add {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-4);
	}

	.note {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}

	.error {
		margin: 0;
		color: var(--readable-bad);
		font-weight: var(--weight-strong);
	}
</style>
