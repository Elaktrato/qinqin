<script lang="ts">
	// One dictionary in Settings (#397, the DictionaryDetail board), for the person and the current workspace: a name of
	// their own (empty: the pack's name, which stays on Sources and the licences), "Use this dictionary" (its meanings
	// fold behind a button when off), "In the reader and hover lookup" (off: only on the full entry), its position in
	// lookups, and the workspaces of its language that use it. Then who has it and the licence; one's own dictionary
	// can be removed (red text, confirmed). Nothing here changes the dictionary for anyone else.
	import { goto } from '$app/navigation';
	import { api } from '#lib/api/client.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { removeScopedDictionary } from '#lib/api/dictionaries.ts';
	import type { Dictionary, Workspace } from '#lib/api/types.ts';
	import { t } from '#lib/i18n/index.ts';
	import { languageLabel } from '#lib/languages/index.ts';
	import { useSession } from '#lib/context/context.ts';
	import { HIDDEN_DICTIONARIES_KEY, hiddenDictionaries } from '#lib/workspace/dictionaryVisibility.ts';
	import {
		DICTIONARY_ORDER_KEY,
		LOOKUP_HIDDEN_KEY,
		MAX_DICTIONARY_NAME,
		dictionaryNamePatch,
		dictionaryPrefs,
		moveDictionaryTo,
		rankDictionaries
	} from '#lib/workspace/dictionaryPrefs.ts';
	import {
		ActionPair,
		Button,
		CheckGrid,
		ConfirmSheet,
		Field,
		LoadState,
		Row,
		Section,
		StateNote,
		Stepper,
		SwitchRow,
		resource
	} from '#lib/ui/index.ts';
	import { dictionaryGlossLanguage, dictionaryScopeLabel } from './dictionaryView';
	import KeepOffline from '#lib/pwa/KeepOffline.svelte';
	import { settingsHref } from './tabs';

	let { id }: { id: number } = $props();

	const session = useSession();
	const workspace = $derived(session.workspaces.current);
	const installed = resource(() => api<Dictionary[], 'GET /api/dictionaries'>('/api/dictionaries'), {
		key: () => id,
		notFound: () => false
	});

	let error = $state('');

	async function save(ws: Workspace, patch: Record<string, unknown>): Promise<void> {
		error = '';
		try {
			await session.workspaces.setSettings(ws.id, patch);
		} catch (err) {
			error = errorText(err, t('settings.dictionary.saveFailed'));
		}
	}

	// The name field edits a draft seeded from the stored name of the workspace it is shown in.
	let draft = $derived(dictionaryPrefs(workspace).names.get(id) ?? '');
	let savingName = $state(false);

	async function saveName(event: SubmitEvent, ws: Workspace): Promise<void> {
		event.preventDefault();
		if (savingName) return;
		savingName = true;
		await save(ws, dictionaryNamePatch(id, draft));
		savingName = false;
	}

	function withId(list: number[], on: boolean): number[] {
		return on ? [...new Set([...list, id])] : list.filter((x) => x !== id);
	}

	let removing = $state(false);
	let removeBusy = $state(false);
	let removeError = $state('');
	async function remove(): Promise<void> {
		removeBusy = true;
		removeError = '';
		try {
			await removeScopedDictionary(undefined, id);
			// Its senses are gone from every entry: lessons read their glosses again.
			session.caches.courses.forgetGlosses();
			void session.dictionaries.load();
			removing = false;
			await goto(settingsHref('data'));
		} catch (err) {
			removeError = errorText(err, t('packs.scoped.removeError'));
		} finally {
			removeBusy = false;
		}
	}
</script>

{#if !workspace}
	<StateNote kind="no-workspace" layout="inline" />
{:else}
	{@const ws = workspace}
	<LoadState resource={installed} layout="inline">
		{#snippet children(list)}
			{@const d = list.find((x) => x.id === id)}
			{#if !d}
				<StateNote
					kind="not-found"
					layout="inline"
					action={{ label: t('settings.screens.data'), href: settingsHref('data') }}
				/>
			{:else}
				{@const prefs = dictionaryPrefs(ws)}
				{@const same = rankDictionaries(
					list.filter((x) => x.language === d.language),
					prefs.order,
					session.dictionaries.language
				)}
				{@const position = same.findIndex((x) => x.id === id) + 1}
				{@const used = !hiddenDictionaries(ws).has(id)}
				{@const wsOfLanguage = session.workspaces.list.filter((w) => w.language === d.language)}
				<form class="name" onsubmit={(event) => saveName(event, ws)}>
					<Field
						label={t('settings.dictionary.name')}
						id="dictionary-name"
						bind:value={draft}
						maxlength={MAX_DICTIONARY_NAME}
						autocomplete="off"
						placeholder={d.name}
						hint={t('settings.dictionary.packName', { name: d.name })}
					/>
					<Button type="submit" busy={savingName}>
						{savingName ? t('common.state.saving') : t('common.action.save')}
					</Button>
				</form>

				<Section title={t('settings.dictionary.where')}>
					<SwitchRow
						label={t('settings.dictionary.use')}
						sub={t('settings.dictionary.useSub')}
						checked={used}
						onchange={(on) =>
							void save(ws, { [HIDDEN_DICTIONARIES_KEY]: withId([...hiddenDictionaries(ws)], !on) })}
					/>
					<SwitchRow
						label={t('settings.dictionary.lookup')}
						sub={t('settings.dictionary.lookupSub')}
						checked={!prefs.lookupHidden.has(id)}
						onchange={(on) => void save(ws, { [LOOKUP_HIDDEN_KEY]: withId([...prefs.lookupHidden], !on) })}
					/>
					{#if same.length > 1}
						<Stepper
							label={t('settings.dictionary.position')}
							sub={t('settings.dictionary.positionSub')}
							value={position}
							min={1}
							max={same.length}
							lessLabel={t('settings.dictionary.earlier')}
							moreLabel={t('settings.dictionary.later')}
							onchange={(n) =>
								void save(ws, {
									[DICTIONARY_ORDER_KEY]: moveDictionaryTo(
										same,
										prefs.order,
										id,
										n - 1,
										session.dictionaries.language
									)
								})}
						/>
					{/if}
				</Section>

				{#if wsOfLanguage.length > 1}
					<Section title={t('settings.dictionary.workspaces')}>
						<CheckGrid
							label={t('settings.dictionary.workspaces')}
							columns={1}
							values={wsOfLanguage.filter((w) => !hiddenDictionaries(w).has(id)).map((w) => String(w.id))}
							options={wsOfLanguage.map((w) => ({
								value: String(w.id),
								label: w.name ? `${languageLabel(w.language)} · ${w.name}` : languageLabel(w.language)
							}))}
							onchange={(values) => {
								for (const w of wsOfLanguage) {
									const on = values.includes(String(w.id));
									if (on === hiddenDictionaries(w).has(id))
										void save(w, {
											[HIDDEN_DICTIONARIES_KEY]: withId([...hiddenDictionaries(w)], !on)
										});
								}
							}}
						/>
					</Section>
				{/if}

				{#if error}<p class="error" role="alert">{error}</p>{/if}

				<!-- #455: keep this dictionary on the device for offline lookups. -->
				<Section title={t('pwa.dictionaries.section')}>
					<KeepOffline {id} />
				</Section>

				<Section title={t('settings.dictionary.who')}>
					<Row label={t('settings.dictionary.installedFor')} value={dictionaryScopeLabel(d)} />
					<Row label={t('settings.dictionary.meaningsIn')} value={dictionaryGlossLanguage(d)} />
					{#if d.license}<Row label={t('settings.dictionary.licence')} value={d.license} />{/if}
				</Section>

				{#if d.scope === 'personal'}
					<ActionPair danger={{ label: t('packs.scoped.remove'), onclick: () => (removing = true) }} />
					<ConfirmSheet
						bind:open={removing}
						title={t('settings.dictionary.removeTitle', { name: d.name })}
						text={t('settings.dictionary.removeText')}
						confirmLabel={t('packs.scoped.removeConfirm')}
						busy={removeBusy}
						error={removeError}
						onconfirm={() => void remove()}
					/>
				{/if}
			{/if}
		{/snippet}
	</LoadState>
{/if}

<style>
	.name {
		display: flex;
		flex-wrap: wrap;
		align-items: end;
		gap: var(--space-2) var(--space-3);
		margin-bottom: var(--space-4);
	}

	.name :global(.field) {
		flex: 1 1 14rem;
	}

	.error {
		margin: var(--space-2) 0 0;
		color: var(--readable-bad);
		font-weight: var(--weight-strong);
	}
</style>
