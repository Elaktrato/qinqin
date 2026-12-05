<script lang="ts">
	// Settings → Dictionaries and packs (#366 SettingsData, #397): the dictionaries of the current workspace's language
	// that the person can look up in (the server's, their groups', their own) in their order — drag a grip or Move up /
	// Move down; the first answers first on the entry and in the popup. Each row opens the dictionary's page (its name
	// for you, on/off, the lookup switch, position, workspaces). Then "Add a dictionary" (with the permission, #318),
	// and an administrator's packs and languages below.
	import { api } from '#lib/api/client.ts';
	import type { Dictionary } from '#lib/api/types.ts';
	import { t } from '#lib/i18n/index.ts';
	import { languageLabel } from '#lib/languages/index.ts';
	import { useApp, useSession } from '#lib/context/context.ts';
	import { hiddenDictionaries } from '#lib/workspace/dictionaryVisibility.ts';
	import { DICTIONARY_ORDER_KEY, dictionaryLabel, dictionaryPrefs, moveDictionaryTo, rankDictionaries } from '#lib/workspace/dictionaryPrefs.ts';
	import WorkspaceLabel from '#lib/workspace/WorkspaceLabel.svelte';
	import { Icon, LoadState, Row, Section, SortList, StateNote, resource } from '#lib/ui/index.ts';
	import { dictionaryScopeLabel } from './dictionaryView';
	import LanguageManager from './LanguageManager.svelte';
	import PackManager from './PackManager.svelte';
	import { settingsHref } from './tabs';

	const app = useApp();
	const session = useSession();
	const admin = $derived(app.auth.user?.admin === true);
	const workspace = $derived(session.workspaces.current);

	const installed = resource(() => api<Dictionary[]>('/api/dictionaries'));
	let languagesKey = $state(0);

	const prefs = $derived(dictionaryPrefs(workspace));
	const hidden = $derived(hiddenDictionaries(workspace));

	function ofLanguage(list: Dictionary[]): Dictionary[] {
		if (!workspace) return [];
		return rankDictionaries(
			list.filter((d) => d.language === workspace.language),
			prefs.order
		);
	}

	async function move(list: Dictionary[], id: number, index: number): Promise<void> {
		if (!workspace) return;
		await session.workspaces.setSettings(workspace.id, { [DICTIONARY_ORDER_KEY]: moveDictionaryTo(list, prefs.order, id, index) });
	}
</script>

{#if !workspace}
	<StateNote kind="no-workspace" layout="inline" />
{:else}
	<Section title={t('settings.dictionaryList.title', { language: languageLabel(workspace.language) })}>
		{#snippet actions()}<WorkspaceLabel {workspace} list={session.workspaces.list} size={16} />{/snippet}
		<LoadState resource={installed} layout="inline" level={3}>
			{#snippet children(list)}
				{@const mine = ofLanguage(list)}
				{#if mine.length === 0}
					<StateNote kind="empty" layout="inline" level={3} title={t('settings.dictionaryList.none')} />
				{:else}
					<p class="hint">{t('settings.dictionaryList.hint')}</p>
					<SortList
						items={mine}
						key={(d) => d.id}
						name={(d) => dictionaryLabel(prefs, d.id, d.name)}
						label={t('settings.dictionaryList.label')}
						onmove={(id, index) => move(mine, Number(id), index)}
					>
						{#snippet row(d, index)}
							<Row
								label={dictionaryLabel(prefs, d.id, d.name)}
								sub={dictionaryScopeLabel(d)}
								value={hidden.has(d.id) ? t('settings.dictionaryList.off') : t('settings.dictionaryList.position', { position: index + 1 })}
								href={settingsHref('dictionary', { id: String(d.id) })}
							/>
						{/snippet}
					</SortList>
				{/if}
			{/snippet}
		</LoadState>
		{#if session.permissions.can('importDictionaries')}
			<Row label={t('settings.screens.dictionaryAdd')} href={settingsHref('dictionary-add')}>
				{#snippet lead()}<span class="add"><Icon name="add" /></span>{/snippet}
			</Row>
		{/if}
	</Section>
{/if}

{#if admin}
	<PackManager
		onchange={() => {
			languagesKey += 1;
			installed.reload();
		}}
	/>
	<LanguageManager refreshKey={languagesKey} />
{/if}

<style>
	.hint {
		margin: 0 0 var(--space-2);
		color: var(--readable-muted);
	}

	.add {
		display: inline-flex;
		color: var(--accent);
	}
</style>
