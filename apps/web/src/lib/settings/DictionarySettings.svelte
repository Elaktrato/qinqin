<script lang="ts">
	// Settings → Dictionaries and packs (#366 SettingsData, #397): the dictionaries of the current workspace's language
	// that the person can look up in (the server's, their groups', their own) in their order — drag a grip or Move up /
	// Move down; the first answers first on the entry and in the popup (without an order of their own, the
	// dictionaries in the server's default order, else those in the interface language first; "Use the default order"
	// removes one's own). Each row names who has it and the language of its meanings, and
	// opens the dictionary's page (its name for you, on/off, the lookup switch, position, workspaces). Then "Add a dictionary" (with the permission, #318),
	// (an administrator's packs and languages are in Server admin, #367).
	import { api } from '#lib/api/client.ts';
	import type { Dictionary } from '#lib/api/types.ts';
	import { t } from '#lib/i18n/index.ts';
	import { languageLabel } from '#lib/languages/index.ts';
	import { useSession } from '#lib/context/context.ts';
	import { hiddenDictionaries } from '#lib/workspace/dictionaryVisibility.ts';
	import {
		DICTIONARY_ORDER_KEY,
		dictionaryLabel,
		dictionaryPrefs,
		moveDictionaryTo,
		rankDictionaries
	} from '#lib/workspace/dictionaryPrefs.ts';
	import WorkspaceLabel from '#lib/workspace/WorkspaceLabel.svelte';
	import { Button, Icon, LoadState, Row, Section, SortList, StateNote, resource } from '#lib/ui/index.ts';
	import { dictionaryRowSub } from './dictionaryView';
	import KeepOffline from '#lib/pwa/KeepOffline.svelte';
	import { settingsHref } from './tabs';

	const session = useSession();
	const workspace = $derived(session.workspaces.current);

	const installed = resource(() => api<Dictionary[], 'GET /api/dictionaries'>('/api/dictionaries'));

	const prefs = $derived(dictionaryPrefs(workspace));
	const hidden = $derived(hiddenDictionaries(workspace));

	function ofLanguage(list: Dictionary[]): Dictionary[] {
		if (!workspace) return [];
		return rankDictionaries(
			list.filter((d) => d.language === workspace.language),
			prefs.order,
			session.dictionaries.language
		);
	}

	// Back to the default order (the server's, else the interface language's first): the stored order is removed.
	async function useDefault(): Promise<void> {
		if (!workspace) return;
		await session.workspaces.setSettings(workspace.id, { [DICTIONARY_ORDER_KEY]: null });
	}

	async function move(list: Dictionary[], id: number, index: number): Promise<void> {
		if (!workspace) return;
		await session.workspaces.setSettings(workspace.id, {
			[DICTIONARY_ORDER_KEY]: moveDictionaryTo(list, prefs.order, id, index, session.dictionaries.language)
		});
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
								sub={dictionaryRowSub(d)}
								value={hidden.has(d.id)
									? t('settings.dictionaryList.off')
									: t('settings.dictionaryList.position', { position: index + 1 })}
								href={settingsHref('dictionary', { id: String(d.id) })}
							/>
						{/snippet}
					</SortList>
					{#if prefs.order.length > 0}
						<div class="end">
							<Button variant="plain" onclick={() => void useDefault()}>
								{t('settings.dictionaryList.useDefault')}
							</Button>
						</div>
					{/if}
				{/if}
			{/snippet}
		</LoadState>
		{#if session.permissions.can('importDictionaries')}
			<Row label={t('settings.screens.dictionaryAdd')} href={settingsHref('dictionary-add')}>
				{#snippet lead()}<span class="add"><Icon name="add" /></span>{/snippet}
			</Row>
		{/if}
	</Section>
	<!-- #455: each dictionary of the language can be kept on this device for offline lookups. -->
	{#if installed.value}
		{@const mine = ofLanguage(installed.value)}
		{#if mine.length > 0}
			<Section title={t('pwa.dictionaries.title')}>
				{#each mine as d (d.id)}
					<KeepOffline id={d.id} label={dictionaryLabel(prefs, d.id, d.name)} />
				{/each}
			</Section>
		{/if}
	{/if}
{/if}

<style>
	.hint {
		margin: 0 0 var(--space-2);
		color: var(--readable-muted);
	}

	.end {
		display: flex;
		justify-content: flex-end;
	}

	.add {
		display: inline-flex;
		color: var(--accent);
	}
</style>
