<script lang="ts">
	// The defaults of the server or of one group (#314, docs/contracts/defaults/): what a new account or a new member
	// starts with, and applying them to existing members (only what nobody chose, with a count first). Used in
	// Settings → Admin → Groups (the server's), the admin's group view and a group admin's group page.
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { applyDefaults, getDefaults, putDefaults, type DefaultsScope } from '#lib/api/defaults.ts';
	import { listLanguages } from '#lib/api/languages.ts';
	import { getSchemes } from '#lib/api/schemes.ts';
	import type { Language, Scheme } from '#lib/api/types.ts';
	import { useSession } from '#lib/context/context.ts';
	import { coreFeatures, switchOnlyFeatures } from '#lib/features/index.ts';
	import { levelDecks, type LevelDeck } from '#lib/features/flashcards/decks/systemDecks.ts';
	import { t, type MessageKey } from '#lib/i18n/index.ts';
	import { autonym, languageName } from '#lib/i18n/format.ts';
	import { SUPPORTED_LANGUAGES } from '#lib/i18n/negotiate.ts';
	import { keyedData } from '#lib/sync/keyed.ts';
	import { Button, CheckRow, Field, Section, SectionHeading, Select, Tag } from '#lib/ui/index.ts';
	import {
		captureAppearance,
		captureStudy,
		fieldsSet,
		withDeck,
		withFeature,
		withWorkspace,
		withWorkspaceChange,
		withoutWorkspace
	} from './editor';
	import { deckKey, FIELDS, parseProfile, type Deck, type Field as ApplyField, type Profile } from './profile';
	const DECK_STARTER = 'starter';

	let { scope }: { scope: DefaultsScope } = $props();
	const session = useSession();
	const server = $derived(scope.kind === 'server');
	const uid = $props.id();

	let profile = $state<Profile>({ version: 1 });
	let loaded = $state(false);
	let error = $state('');
	let notice = $state('');
	let busy = $state(false);
	let languages = $state<Language[]>([]);
	let schemes = $state<Scheme[]>([]);
	let newLanguage = $state('');
	let newName = $state('');
	let levelPick = $state<Record<number, string>>({});
	let studyPick = $state<Record<number, string>>({});
	let applyFields = $state<ApplyField[]>([]);
	let preview = $state<number | null>(null);

	const featureRows = $derived(
		[...coreFeatures, ...switchOnlyFeatures].map((f) => ({
			id: f.id,
			title: f.title,
			value: profile.features?.[f.id]
		}))
	);
	const offered = $derived(languages.filter((l) => l.installed || l.kind === 'code'));
	const setFields = $derived(fieldsSet(profile));

	onMount(() => {
		getDefaults(scope).then(
			(d) => {
				profile = d.profile;
				applyFields = fieldsSet(d.profile);
				loaded = true;
			},
			(err) => (error = errorText(err, t('groups.defaults.loadFailed')))
		);
		listLanguages().then(
			(l) => {
				languages = l;
				newLanguage = l.find((x) => x.installed || x.kind === 'code')?.code ?? '';
			},
			() => undefined
		);
		getSchemes(session.caches.schemeList).then(
			(s) => (schemes = s),
			() => undefined
		);
	});

	function change(next: Profile): void {
		profile = next;
		notice = '';
		preview = null;
	}

	function languageLabel(code: string): string {
		return languages.find((l) => l.code === code)?.name || languageName(code);
	}

	function deckLabel(deck: Deck): string {
		return deck.type === DECK_STARTER ? t('groups.defaults.decks.starter') : `${deck.packId} · ${deck.level}`;
	}

	function decksOf(language: string): LevelDeck[] {
		return levelDecks(schemes, language);
	}

	function myWorkspaces(language: string) {
		return session.workspaces.list.filter((w) => w.language === language);
	}

	async function useMyAppearance(): Promise<void> {
		error = '';
		try {
			const got = captureAppearance(await keyedData(null).get('appearance'));
			if (got === null) {
				notice = t('groups.defaults.theme.noneOfMine');
				return;
			}
			change({ ...profile, appearance: got.appearance });
			if (got.droppedOwn) notice = t('groups.defaults.theme.ownDropped');
		} catch (err) {
			error = errorText(err, t('groups.defaults.loadFailed'));
		}
	}

	function clearAppearance(): void {
		const next = { ...profile };
		delete next.appearance;
		change(next);
	}

	function setLanguage(value: string): void {
		const next = { ...profile };
		if (value === '') delete next.interfaceLanguage;
		else next.interfaceLanguage = value;
		change(next);
	}

	function addWorkspace(event: SubmitEvent): void {
		event.preventDefault();
		if (newLanguage === '') return;
		change(withWorkspace(profile, newLanguage, newName));
		newName = '';
	}

	function addLevel(index: number, language: string): void {
		const deck = decksOf(language).find((d) => `${d.packId}\u0000${d.level}` === levelPick[index]);
		if (deck === undefined) return;
		change(withDeck(profile, index, { type: 'level', packId: deck.packId, level: deck.level }, true));
		levelPick = { ...levelPick, [index]: '' };
	}

	async function useMyStudy(index: number): Promise<void> {
		const wsId = Number(studyPick[index]);
		const ws = session.workspaces.list.find((w) => w.id === wsId);
		if (ws === undefined) return;
		error = '';
		try {
			const rows = keyedData(ws.id);
			const [setup, goals] = await Promise.all([rows.find('study-setup'), rows.find('goals:workspace')]);
			const got = captureStudy(ws.settings, setup, goals);
			change(
				withWorkspaceChange(profile, index, {
					settings: got.settings,
					studySetup: got.studySetup,
					goal: got.goal
				})
			);
		} catch (err) {
			error = errorText(err, t('groups.defaults.loadFailed'));
		}
	}

	function clearStudy(index: number): void {
		change(withWorkspaceChange(profile, index, { settings: undefined, studySetup: undefined, goal: undefined }));
	}

	async function save(): Promise<void> {
		if (busy) return;
		const checked = parseProfile(profile);
		if (!checked.ok) {
			error = t('groups.defaults.invalid');
			return;
		}
		busy = true;
		error = '';
		notice = '';
		try {
			profile = (await putDefaults(scope, checked.profile)).profile;
			applyFields = fieldsSet(profile);
			preview = null;
			notice = t('groups.defaults.saved');
		} catch (err) {
			error = errorText(err, t('groups.defaults.saveFailed'));
		} finally {
			busy = false;
		}
	}

	function toggleField(field: ApplyField, on: boolean): void {
		applyFields = on
			? FIELDS.filter((f) => f === field || applyFields.includes(f))
			: applyFields.filter((f) => f !== field);
		preview = null;
	}

	async function runApply(dry: boolean): Promise<void> {
		if (busy || applyFields.length === 0) return;
		busy = true;
		error = '';
		notice = '';
		try {
			const res = await applyDefaults(scope, applyFields, dry);
			if (dry) preview = res.users;
			else {
				preview = null;
				notice = t('groups.defaults.apply.done', { count: res.users });
			}
		} catch (err) {
			error = errorText(err, t('groups.defaults.apply.failed'));
		} finally {
			busy = false;
		}
	}

	const FIELD_LABEL: Record<ApplyField, MessageKey> = {
		interfaceLanguage: 'groups.defaults.language.label',
		appearance: 'groups.defaults.theme.label',
		features: 'groups.defaults.features.label',
		workspaces: 'groups.defaults.workspaces.label',
		settings: 'groups.defaults.study.settings',
		studySetup: 'groups.defaults.study.setup',
		goal: 'groups.defaults.study.goal',
		decks: 'groups.defaults.decks.label'
	};
</script>

<Section title={server ? t('groups.defaults.heading.server') : t('groups.defaults.heading.group')}>
	<p class="muted">{server ? t('groups.defaults.intro.server') : t('groups.defaults.intro.group')}</p>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	<p class="notice" role="status">{notice}</p>

	{#if loaded}
		<div class="stack">
			<Select
				label={t('groups.defaults.language.label')}
				value={profile.interfaceLanguage ?? ''}
				onchange={(e) => setLanguage(e.currentTarget.value)}
				options={[
					{ value: '', label: t('groups.defaults.none') },
					...SUPPORTED_LANGUAGES.map((code) => ({ value: code, label: autonym(code) }))
				]}
			/>

			<fieldset>
				<legend>{t('groups.defaults.theme.label')}</legend>
				<p class="muted">{profile.appearance ? t('groups.defaults.theme.set') : t('groups.defaults.none')}</p>
				<div class="actions">
					<Button disabled={busy} onclick={useMyAppearance}>{t('groups.defaults.theme.useMine')}</Button>
					{#if profile.appearance}<Button disabled={busy} onclick={clearAppearance}>
							{t('groups.defaults.remove')}
						</Button>{/if}
				</div>
			</fieldset>

			<fieldset>
				<legend>{t('groups.defaults.features.label')}</legend>
				<ul class="rows">
					{#each featureRows as row (row.id)}
						<li>
							<Select
								label={row.title}
								value={row.value === undefined ? '' : row.value ? 'on' : 'off'}
								onchange={(e) => {
									const v = e.currentTarget.value;
									change(withFeature(profile, row.id, v === '' ? null : v === 'on'));
								}}
								options={[
									{ value: '', label: t('groups.defaults.none') },
									{ value: 'on', label: t('groups.defaults.features.on') },
									{ value: 'off', label: t('groups.defaults.features.off') }
								]}
							/>
						</li>
					{/each}
				</ul>
			</fieldset>

			<fieldset>
				<legend>{t('groups.defaults.workspaces.label')}</legend>
				<p class="muted">{t('groups.defaults.workspaces.hint')}</p>
				{#each profile.workspaces ?? [] as ws, i (`${ws.language}\u0000${ws.name}`)}
					{@const title = ws.name
						? t('groups.defaults.workspaces.named', { language: languageLabel(ws.language), name: ws.name })
						: languageLabel(ws.language)}
					<section class="workspace" aria-label={title}>
						<SectionHeading text={title} level={4} />
						<div class="chips">
							{#each ws.decks ?? [] as deck (deckKey(deck))}
								<Tag>{deckLabel(deck)}</Tag>
								<Button
									disabled={busy}
									aria-label={t('groups.defaults.decks.removeNamed', {
										name: deckLabel(deck)
									})}
									onclick={() => change(withDeck(profile, i, deck, false))}
								>
									{t('groups.defaults.remove')}
								</Button>
							{/each}
						</div>
						<div class="actions">
							{#if !(ws.decks ?? []).some((d) => d.type === DECK_STARTER)}
								<Button
									disabled={busy}
									onclick={() => change(withDeck(profile, i, { type: DECK_STARTER }, true))}
								>
									{t('groups.defaults.decks.addStarter')}
								</Button>
							{/if}
						</div>
						{#if decksOf(ws.language).length > 0}
							<div class="pick">
								<Select
									label={t('groups.defaults.decks.level')}
									value={levelPick[i] ?? ''}
									onchange={(e) => (levelPick = { ...levelPick, [i]: e.currentTarget.value })}
									options={[
										{ value: '', label: t('groups.defaults.decks.choose') },
										...decksOf(ws.language).map((d) => ({
											value: `${d.packId}\u0000${d.level}`,
											label: `${d.schemeName} · ${d.level}`
										}))
									]}
								/>
								<Button disabled={busy || !levelPick[i]} onclick={() => addLevel(i, ws.language)}>
									{t('groups.defaults.decks.add')}
								</Button>
							</div>
						{/if}

						<p class="muted">{t('groups.defaults.study.label')}</p>
						<div class="chips">
							{#if ws.settings}<Tag>{t('groups.defaults.study.settings')}</Tag>{/if}
							{#if ws.studySetup}<Tag>{t('groups.defaults.study.setup')}</Tag>{/if}
							{#if ws.goal}<Tag>{t('groups.defaults.study.goal')}</Tag>{/if}
							{#if !ws.settings && !ws.studySetup && !ws.goal}<span class="muted">
									{t('groups.defaults.none')}
								</span>{/if}
						</div>
						{#if myWorkspaces(ws.language).length > 0}
							<div class="pick">
								<Select
									label={t('groups.defaults.study.from')}
									value={studyPick[i] ?? ''}
									onchange={(e) => (studyPick = { ...studyPick, [i]: e.currentTarget.value })}
									options={[
										{ value: '', label: t('groups.defaults.study.choose') },
										...myWorkspaces(ws.language).map((w) => ({
											value: String(w.id),
											label: w.name || languageLabel(w.language)
										}))
									]}
								/>
								<Button disabled={busy || !studyPick[i]} onclick={() => useMyStudy(i)}>
									{t('groups.defaults.study.useMine')}
								</Button>
							</div>
						{:else}
							<p class="muted">{t('groups.defaults.study.noneOfMine')}</p>
						{/if}
						<div class="actions">
							{#if ws.settings || ws.studySetup || ws.goal}
								<Button disabled={busy} onclick={() => clearStudy(i)}>
									{t('groups.defaults.study.clear')}
								</Button>
							{/if}
							<Button
								tone="danger"
								disabled={busy}
								aria-label={t('groups.defaults.workspaces.removeNamed', { name: title })}
								onclick={() => change(withoutWorkspace(profile, i))}
							>
								{t('groups.defaults.workspaces.remove')}
							</Button>
						</div>
					</section>
				{/each}
				<form class="pick" onsubmit={addWorkspace}>
					<Select
						label={t('groups.defaults.workspaces.language')}
						bind:value={newLanguage}
						options={offered.map((l) => ({ value: l.code, label: l.name || languageName(l.code) }))}
					/>
					<Field
						label={t('groups.defaults.workspaces.name')}
						bind:value={newName}
						maxlength={40}
						autocomplete="off"
					/>
					<Button type="submit" disabled={busy || newLanguage === ''}>
						{t('groups.defaults.workspaces.add')}
					</Button>
				</form>
			</fieldset>

			<Button variant="primary" disabled={busy} onclick={save}>{t('groups.defaults.save')}</Button>
		</div>
	{/if}
</Section>

{#if loaded}
	<Section title={server ? t('groups.defaults.apply.headingServer') : t('groups.defaults.apply.heading')}>
		<p class="muted" id={`${uid}-apply`}>{t('groups.defaults.apply.hint')}</p>
		{#if setFields.length === 0}
			<p class="muted">{t('groups.defaults.apply.nothing')}</p>
		{:else}
			<div role="group" aria-describedby={`${uid}-apply`}>
				{#each setFields as field (field)}
					<CheckRow
						label={t(FIELD_LABEL[field])}
						checked={applyFields.includes(field)}
						disabled={busy}
						onchange={(on) => toggleField(field, on)}
					/>
				{/each}
			</div>
			{#if preview !== null}<p role="status">{t('groups.defaults.apply.count', { count: preview })}</p>{/if}
			<div class="actions">
				<Button disabled={busy || applyFields.length === 0} onclick={() => runApply(true)}>
					{t('groups.defaults.apply.preview')}
				</Button>
				<Button
					variant="primary"
					disabled={busy || preview === null || preview === 0}
					onclick={() => runApply(false)}
				>
					{t('groups.defaults.apply.submit')}
				</Button>
			</div>
		{/if}
	</Section>
{/if}

<style>
	.stack {
		display: grid;
		gap: var(--space-4);
		min-width: 0;
	}

	fieldset {
		border: 0;
		margin: 0;
		padding: 0;
		display: grid;
		gap: var(--space-2);
		min-width: 0;
	}

	legend {
		font-weight: var(--weight-strong);
		padding: 0;
		margin-block-end: var(--space-2);
	}

	.rows {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		gap: var(--space-2);
	}

	.workspace {
		display: grid;
		gap: var(--space-2);
		padding-block: var(--space-2);
		border-block-start: 1px solid var(--line);
		min-width: 0;
	}
	/* The gap and the heading's margin make its 1rem step to the content. */
	.workspace > :global(.section-heading) {
		margin-bottom: var(--space-2);
	}

	.chips,
	.actions,
	.pick {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: end;
		min-width: 0;
	}

	.muted {
		color: var(--readable-muted);
		margin: 0;
	}

	.notice:empty {
		display: none;
	}

	.error {
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
