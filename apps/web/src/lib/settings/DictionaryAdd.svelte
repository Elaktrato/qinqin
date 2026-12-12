<script lang="ts">
	// Settings → Add a dictionary (#366, the DictionaryAdd board; #318): choose a Yomitan file → the server reads it
	// back without installing anything (the import's dry run, POST …/dictionaries/check) → Install for Me or a group
	// the person is a group admin of → Install uploads it again and opens the new dictionary's page. The formats the
	// server reads are listed; the qinqin dictionary pack is a server admin's, for everyone (plan Rulings 1–3).
	import { goto } from '$app/navigation';
	import { onMount } from 'svelte';
	import { apiErrorBody } from '#lib/api/client.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { addScopedDictionary, checkScopedDictionary, type DictionaryCheck } from '#lib/api/dictionaries.ts';
	import { myGroups, type GroupView } from '#lib/api/groups.ts';
	import { listLanguages } from '#lib/api/languages.ts';
	import { formatBytes } from '#lib/account/backupView.ts';
	import { t } from '#lib/i18n/index.ts';
	import { languageLabel } from '#lib/languages/index.ts';
	import { useApp, useSession } from '#lib/context/context.ts';
	import { Button, InlineChoice, Row, Section, Select, StateNote } from '#lib/ui/index.ts';
	import { installScopes, readBackRows } from './dictionaryAddView.ts';
	import { settingsHref } from './tabs.ts';

	const app = useApp();
	const session = useSession();
	const admin = $derived(app.auth.user?.admin === true);

	let groups = $state<GroupView[]>([]);
	let groupsLoaded = $state(false);
	const scopes = $derived(installScopes(session.permissions.can('importDictionaries'), groups));
	let scope = $state('');
	const chosen = $derived(scopes.find((s) => s.value === scope) ?? scopes[0]);

	let languages = $state<string[]>([]);
	let input = $state<HTMLInputElement | null>(null);
	let file = $state<File | null>(null);
	// The study language the person picked ('' = the file's own); needed when the file names none.
	let language = $state('');
	let needLanguage = $state(false);
	let back = $state<DictionaryCheck | null>(null);
	let reading = $state(false);
	let installing = $state(false);
	let error = $state('');

	onMount(() => {
		myGroups().then(
			(list) => ((groups = list), (groupsLoaded = true)),
			() => (groupsLoaded = true)
		);
		listLanguages().then(
			(all) => (languages = all.map((l) => l.code)),
			() => (languages = [])
		);
	});

	async function read(): Promise<void> {
		if (!file || !chosen) return;
		reading = true;
		error = '';
		back = null;
		try {
			back = await checkScopedDictionary(chosen.base, file, language);
			needLanguage = back.fileLanguage === '';
		} catch (err) {
			if (apiErrorBody(err)?.error === 'pack_language_required') needLanguage = true;
			else error = errorText(err, t('settings.dictionaryAdd.readFailed'));
		} finally {
			reading = false;
		}
	}

	function choose(e: Event): void {
		file = (e.currentTarget as HTMLInputElement).files?.[0] ?? null;
		language = '';
		needLanguage = false;
		void read();
	}

	async function install(): Promise<void> {
		if (!file || !chosen || !back || installing) return;
		installing = true;
		error = '';
		try {
			const added = await addScopedDictionary(chosen.base, file, language);
			await goto(settingsHref('dictionary', { id: String(added.id) }));
		} catch (err) {
			error = errorText(err, t('packs.scoped.addError'));
		} finally {
			installing = false;
		}
	}

	const shownLanguage = $derived(back ? language || back.language : '');
	const rows = $derived(back ? readBackRows({ ...back, language: shownLanguage }) : []);
	const languageOptions = $derived([
		...(back?.fileLanguage
			? [
					{
						value: '',
						label: t('settings.dictionaryAdd.fromFile', { language: languageLabel(back.fileLanguage) })
					}
				]
			: [{ value: '', label: t('settings.dictionaryAdd.chooseLanguage') }]),
		...languages.map((code) => ({ value: code, label: languageLabel(code) }))
	]);
</script>

{#if groupsLoaded && scopes.length === 0}
	<StateNote kind="off" layout="inline" title={t('settings.screens.dictionaryAdd')} text={t('packs.scoped.denied')} />
{:else}
	<div class="add">
		<input
			bind:this={input}
			class="visually-hidden"
			type="file"
			accept=".zip,application/zip"
			tabindex="-1"
			aria-hidden="true"
			onchange={choose}
		/>
		<Section>
			<Row
				label={file ? file.name : t('settings.dictionaryAdd.choose')}
				sub={reading
					? t('settings.dictionaryAdd.reading')
					: file
						? undefined
						: t('settings.dictionaryAdd.chooseSub')}
				onclick={() => input?.click()}
				disabled={reading || installing}
			/>
		</Section>

		{#if !file}
			<Section title={t('settings.dictionaryAdd.formats')}>
				<Row
					label={t('settings.dictionaryAdd.yomitan')}
					sub={t('settings.dictionaryAdd.yomitanSub')}
					value=".zip"
				/>
				<Row label={t('settings.dictionaryAdd.pack')} sub={t('settings.dictionaryAdd.packSub')} value=".zip" />
				{#if admin}<Row
						label={t('settings.dictionaryAdd.forEveryone')}
						sub={t('settings.dictionaryAdd.forEveryoneSub')}
						href="/settings?tab=admin&amp;section=packs"
					/>{/if}
			</Section>
		{/if}

		{#if needLanguage}
			<Section>
				<p class="note">{t('settings.dictionaryAdd.languageNeeded')}</p>
				<Select
					label={t('packs.upload.language')}
					bind:value={language}
					options={languageOptions}
					onchange={() => language && void read()}
				/>
			</Section>
		{/if}

		{#if back}
			<Section title={t('settings.dictionaryAdd.readBack')}>
				{#each rows as row (row.label)}
					<Row label={row.label} value={row.value} />
				{/each}
				{#if !needLanguage}
					<Select label={t('packs.upload.language')} bind:value={language} options={languageOptions} />
				{/if}
				{#if scopes.length > 1}
					<InlineChoice
						label={t('settings.dictionaryAdd.installFor')}
						bind:value={scope}
						options={scopes.map((s) => ({ value: s.value, label: s.label }))}
					/>
				{:else if chosen}
					<Row label={t('settings.dictionaryAdd.installFor')} value={chosen.label} />
				{/if}
			</Section>
			{#if !back.fits}
				<p class="error" role="alert">
					{t('settings.dictionaryAdd.noRoom', { size: formatBytes(back.bytes) })}
				</p>
			{/if}
		{/if}

		<p class="note">{t('settings.dictionaryAdd.note')}</p>
		{#if error}<p class="error" role="alert">{error}</p>{/if}
		<Button variant="primary" wide disabled={!back || !back.fits || reading} busy={installing} onclick={install}>
			{installing ? t('packs.scoped.adding') : t('settings.dictionaryAdd.install')}
		</Button>
	</div>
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
