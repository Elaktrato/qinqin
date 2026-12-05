<script lang="ts">
	// Settings → Appearance → Your themes (#311, docs/contracts/themes/README.md "Your themes"): start from any
	// theme, change its colours, see the result on real parts of the app, check contrast as you go, and save it to
	// your account. A failing text check (4.5:1) blocks saving; 3:1 checks warn. Export as a theme file (imports
	// back) or as a theme pack an administrator installs; import a theme file through the server's intake. The
	// rules live in lib/theme/editor.ts; this component only wires them to the controls.
	import { t } from '#lib/i18n/index.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { deleteOwnTheme, exportOwnTheme, importThemeFile, MAX_THEME_FILE, saveOwnTheme } from '#lib/api/ownThemes.ts';
	import type { ListedTheme } from '#lib/api/themes.ts';
	import { review } from '#lib/theme/contrast.ts';
	import { derive } from '#lib/theme/derive.ts';
	import {
		ACCENT_LIMIT,
		TOKEN_GROUPS,
		addAccent,
		blockingChecks,
		exportId,
		freeOwnId,
		removeAccent,
		startFrom,
		validName,
		warningChecks,
		withAccent,
		withColor
	} from '#lib/theme/editor.ts';
	import { fallbackTheme } from '#lib/theme/fallback.ts';
	import type { Theme } from '#lib/theme/types.ts';
	import { saveFile } from '#lib/native/files.ts';
	import { Button, Dialog, Field, Section, Select } from '#lib/ui/index.ts';
	import { useApp } from '#lib/context/context.ts';
	import type { ThemeStore } from '#lib/theme/store.svelte.ts';
	import ColorField from './ColorField.svelte';
	import ContrastList from './ContrastList.svelte';
	import ThemePreview from './ThemePreview.svelte';
	import { GROUP_LABELS, TOKEN_LABELS } from './labels';

	const app = useApp();
	// svelte-ignore state_referenced_locally
	let { store = app.theme }: { store?: ThemeStore } = $props();

	function first(): { draft: Theme; editingId: string | null; startId: string } {
		const current = store.current.theme;
		const theme = store.themeOf(current) ?? fallbackTheme(store.current.slot);
		return { ...startFrom(theme, (name) => t('settings.themeEditor.copyName', { name })), startId: theme.id };
	}

	const initial = first();
	let draft = $state<Theme>(initial.draft);
	let editingId = $state<string | null>(initial.editingId);
	let startId = $state(initial.startId);
	// The saved form of the theme being edited: export offers only what is stored.
	let saved = $state<string | null>(initial.editingId === null ? null : JSON.stringify(initial.draft));
	let busy = $state(false);
	let status = $state('');
	let error = $state('');
	let confirmDelete = $state(false);

	const checks = $derived(review(draft));
	const blocking = $derived(blockingChecks(checks));
	const warnings = $derived(warningChecks(checks));
	const nameOK = $derived(validName(draft.name));
	const derivedTokens = $derived(derive(draft, null));
	const dirty = $derived(saved === null || saved !== JSON.stringify(draft));
	const ownIds = $derived(store.ownThemes.map((x) => x.id));
	const full = $derived(store.ownLimit > 0 && store.ownThemes.length >= store.ownLimit);
	const builtinIds = $derived(store.themes.filter((x) => x.builtin).map((x) => x.id));
	const accentKeys = $derived(Object.keys(draft.accents));

	const startGroups = $derived.by(() => {
		const groups: { label: string; options: { value: string; label: string }[] }[] = [];
		const option = (x: ListedTheme) => ({ value: x.id, label: x.name });
		if (store.ownThemes.length > 0) groups.push({ label: t('settings.appearance.ownThemes'), options: store.ownThemes.map(option) });
		for (const x of store.themes) {
			if (x.own) continue;
			const label = x.family || x.packId || t('settings.appearance.noFamily');
			const group = groups.find((g) => g.label === label);
			if (group) group.options.push(option(x));
			else groups.push({ label, options: [option(x)] });
		}
		return groups;
	});

	function clearMessages(): void {
		status = '';
		error = '';
	}

	function edit(next: Theme): void {
		draft = next;
		clearMessages();
	}

	function pickStart(id: string): void {
		const theme = store.themeOf(id);
		if (!theme) return;
		const next = startFrom(theme, (name) => t('settings.themeEditor.copyName', { name }));
		draft = next.draft;
		editingId = next.editingId;
		saved = next.editingId === null ? null : JSON.stringify(next.draft);
		clearMessages();
		status = t('settings.themeEditor.started', { name: theme.name });
	}

	async function save(asNew: boolean): Promise<void> {
		if (blocking.length > 0 || !nameOK) return;
		busy = true;
		clearMessages();
		const id = !asNew && editingId !== null ? editingId : freeOwnId(draft.name, ownIds);
		const theme = { ...draft, id };
		try {
			await saveOwnTheme(theme);
			draft = theme;
			editingId = id;
			startId = id;
			saved = JSON.stringify(theme);
			await store.refreshOwn();
			status = t('settings.themeEditor.saved', { name: theme.name });
		} catch (err) {
			error = errorText(err, t('settings.themeEditor.saveFailed'));
		} finally {
			busy = false;
		}
	}

	async function use(): Promise<void> {
		if (editingId === null) return;
		busy = true;
		clearMessages();
		try {
			await store.save({ [draft.scheme]: { theme: editingId, accent: null } });
			status = t(draft.scheme === 'dark' ? 'settings.themeEditor.usedDark' : 'settings.themeEditor.usedLight', { name: draft.name });
		} catch (err) {
			error = errorText(err, t('settings.appearance.saveFailed'));
		} finally {
			busy = false;
		}
	}

	async function remove(): Promise<void> {
		if (editingId === null) return;
		busy = true;
		clearMessages();
		const name = draft.name;
		try {
			await deleteOwnTheme(editingId);
			editingId = null;
			saved = null;
			draft = { ...draft, id: 'own-new' };
			await store.refreshOwn();
			confirmDelete = false;
			status = t('settings.themeEditor.deleted', { name });
		} catch (err) {
			error = errorText(err, t('settings.themeEditor.deleteFailed'));
		} finally {
			busy = false;
		}
	}

	async function exportAs(as: 'file' | 'pack'): Promise<void> {
		if (editingId === null) return;
		busy = true;
		clearMessages();
		const id = exportId(editingId, builtinIds);
		try {
			const blob = await exportOwnTheme(editingId, as);
			const result =
				as === 'file' ? await saveFile(`${id}.json`, 'application/json', blob) : await saveFile(`theme-${id}.zip`, 'application/zip', blob);
			if (result === 'failed') error = t('settings.themeEditor.exportFailed');
			else if (result === 'saved') status = t('settings.themeEditor.exported');
		} catch (err) {
			error = errorText(err, t('settings.themeEditor.exportFailed'));
		} finally {
			busy = false;
		}
	}

	async function importFile(e: Event): Promise<void> {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		input.value = '';
		if (!file) return;
		clearMessages();
		if (file.size > MAX_THEME_FILE) {
			error = t('settings.themeEditor.importTooLarge');
			return;
		}
		busy = true;
		try {
			const drafts = await importThemeFile(file, file.name);
			if (drafts.length === 0) {
				error = t('settings.themeEditor.importNone');
				return;
			}
			const next = drafts[0].theme;
			draft = { ...next, id: 'own-new' };
			editingId = null;
			saved = null;
			status =
				drafts.length === 1
					? t('settings.themeEditor.imported', { name: next.name })
					: t('settings.themeEditor.importedMany', { name: next.name, count: drafts.length });
		} catch (err) {
			error = errorText(err, t('settings.themeEditor.importFailed'));
		} finally {
			busy = false;
		}
	}

	const DERIVED: { label: 'onAccent' | 'readingAccent' | 'readableMuted' | 'readableBad' | 'focusRing' | 'hair'; value: () => string }[] = [
		{ label: 'onAccent', value: () => derivedTokens.onAccent },
		{ label: 'readingAccent', value: () => derivedTokens.readingAccent },
		{ label: 'readableMuted', value: () => derivedTokens.readableMuted },
		{ label: 'readableBad', value: () => derivedTokens.readableBad },
		{ label: 'focusRing', value: () => derivedTokens.focusRing },
		{ label: 'hair', value: () => derivedTokens.hair }
	];
	const DERIVED_LABELS = {
		onAccent: 'settings.themeEditor.derived.onAccent',
		readingAccent: 'settings.themeEditor.derived.readingAccent',
		readableMuted: 'settings.themeEditor.derived.readableMuted',
		readableBad: 'settings.themeEditor.derived.readableBad',
		focusRing: 'settings.themeEditor.derived.focusRing',
		hair: 'settings.themeEditor.derived.hair'
	} as const;
</script>

<div class="editor">
	<header class="intro">
		<h1>{t('settings.themeEditor.title')}</h1>
		<p class="hint">{t('settings.themeEditor.hint')}</p>
		<p><a href="/settings?tab=appearance">{t('settings.themeEditor.back')}</a></p>
	</header>

	<div class="preview-column">
		<ThemePreview theme={draft} />
	</div>

	<div class="controls">
		<Select
			label={t('settings.themeEditor.startFrom')}
			hint={t('settings.themeEditor.startHint')}
			bind:value={startId}
			groups={startGroups}
			disabled={busy}
			onchange={() => pickStart(startId)}
		/>

		<Field label={t('settings.themeEditor.name')} bind:value={draft.name} oninput={clearMessages} error={nameOK ? '' : t('settings.themeEditor.badName')} maxlength={64} />

		<fieldset class="scheme">
			<legend>{t('settings.themeEditor.scheme')}</legend>
			<label><input type="radio" name="theme-scheme" value="light" checked={draft.scheme === 'light'} onchange={() => edit({ ...draft, scheme: 'light' })} /><span>{t('settings.appearance.slot.light')}</span></label>
			<label><input type="radio" name="theme-scheme" value="dark" checked={draft.scheme === 'dark'} onchange={() => edit({ ...draft, scheme: 'dark' })} /><span>{t('settings.appearance.slot.dark')}</span></label>
		</fieldset>

		{#each TOKEN_GROUPS as group (group.id)}
			<fieldset class="group">
				<legend>{t(GROUP_LABELS[group.id])}</legend>
				{#each group.keys as key (key)}
					<ColorField label={t(TOKEN_LABELS[key])} value={draft.colors[key]} onchange={(hex) => edit(withColor(draft, key, hex))} />
				{/each}
			</fieldset>
		{/each}

		<fieldset class="group">
			<legend>{t('settings.themeEditor.group.accents')}</legend>
			<p class="hint">{t('settings.themeEditor.accentsHint')}</p>
			{#each accentKeys as key (key)}
				<div class="accent">
					<ColorField label={t('settings.themeEditor.token.accentNamed', { name: key })} value={draft.accents[key]} onchange={(hex) => edit(withAccent(draft, key, hex))} />
					<div class="accent-actions">
						<label class="default"
							><input type="radio" name="theme-default-accent" value={key} checked={draft.defaultAccent === key} onchange={() => edit({ ...draft, defaultAccent: key })} /><span
								>{t('settings.themeEditor.defaultAccent')}</span
							></label
						>
						{#if accentKeys.length > 1}
							<Button variant="plain" onclick={() => edit(removeAccent(draft, key))}>{t('settings.themeEditor.removeAccent', { name: key })}</Button>
						{/if}
					</div>
				</div>
			{/each}
			<Button disabled={accentKeys.length >= ACCENT_LIMIT} onclick={() => edit(addAccent(draft))}>{t('settings.themeEditor.addAccent')}</Button>
		</fieldset>

		<details class="derived">
			<summary>{t('settings.themeEditor.derived.title')}</summary>
			<p class="hint">{t('settings.themeEditor.derived.hint')}</p>
			<ul>
				{#each DERIVED as d (d.label)}
					<li><span class="swatch" aria-hidden="true" style:background={d.value()}></span><span>{t(DERIVED_LABELS[d.label])}</span><code>{d.value()}</code></li>
				{/each}
			</ul>
		</details>

		<Section title={t('settings.themeEditor.contrast')} level={2}>
			{#if blocking.length > 0}
				<p class="blocked" role="note">{t('settings.themeEditor.blocked', { count: blocking.length })}</p>
			{:else if warnings.length > 0}
				<p class="hint">{t('settings.themeEditor.warned', { count: warnings.length })}</p>
			{:else}
				<p class="hint">{t('settings.themeEditor.allPass')}</p>
			{/if}
			<ContrastList {checks} />
		</Section>

		<div class="actions">
			<Button variant="primary" busy={busy} disabled={blocking.length > 0 || !nameOK || (editingId === null && full) || !dirty} onclick={() => save(false)}>
				{editingId === null ? t('settings.themeEditor.save') : t('settings.themeEditor.saveChanges')}
			</Button>
			{#if editingId !== null}
				<Button disabled={busy || blocking.length > 0 || !nameOK || full} onclick={() => save(true)}>{t('settings.themeEditor.saveAsNew')}</Button>
				<Button disabled={busy || dirty} onclick={use}>{t('settings.themeEditor.use')}</Button>
			{/if}
		</div>
		{#if editingId === null && full}
			<p class="hint">{t('settings.themeEditor.full', { count: store.ownLimit })}</p>
		{/if}

		<Section title={t('settings.themeEditor.files')} level={2}>
			<p class="hint">{t('settings.themeEditor.filesHint')}</p>
			<div class="actions">
				<Button disabled={busy || editingId === null || dirty} onclick={() => exportAs('file')}>{t('settings.themeEditor.exportFile')}</Button>
				<Button disabled={busy || editingId === null || dirty} onclick={() => exportAs('pack')}>{t('settings.themeEditor.exportPack')}</Button>
			</div>
			{#if editingId === null || dirty}
				<p class="hint">{t('settings.themeEditor.exportNeedsSave')}</p>
			{/if}
			<label class="import"
				><span>{t('settings.themeEditor.import')}</span><input type="file" accept=".json,application/json" disabled={busy} onchange={importFile} /></label
			>
		</Section>

		{#if editingId !== null}
			<div class="actions">
				<Button tone="danger" disabled={busy} onclick={() => (confirmDelete = true)}>{t('settings.themeEditor.delete')}</Button>
			</div>
		{/if}

		<p class="status" role="status">{status}</p>
		{#if error}<p class="error" role="alert">{error}</p>{/if}
	</div>
</div>

<Dialog bind:open={confirmDelete} title={t('settings.themeEditor.deleteTitle', { name: draft.name })} description={t('settings.themeEditor.deleteHint')}>
	{#snippet actions()}
		<Button disabled={busy} onclick={() => (confirmDelete = false)}>{t('settings.themeEditor.keep')}</Button>
		<Button tone="danger" busy={busy} onclick={remove}>{t('settings.themeEditor.delete')}</Button>
	{/snippet}
</Dialog>

<style>
	/* Phone first: the preview on top, the controls below; wide screens put them side by side with the preview
	   staying in view. */
	.editor {
		display: grid;
		gap: var(--space-5);
		grid-template-columns: minmax(0, 1fr);
		grid-template-areas: 'intro' 'preview' 'controls';
	}
	.intro {
		grid-area: intro;
		display: grid;
		gap: var(--space-2);
	}
	.intro h1,
	.intro p {
		margin: 0;
	}
	.preview-column {
		grid-area: preview;
		min-width: 0;
	}
	.controls {
		grid-area: controls;
		display: grid;
		gap: var(--space-4);
		min-width: 0;
	}
	@media (min-width: 60rem) {
		.editor {
			grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
			grid-template-areas: 'intro intro' 'controls preview';
			align-items: start;
		}
		.preview-column {
			position: sticky;
			top: var(--space-4);
		}
	}
	.hint {
		margin: 0;
		color: var(--readable-muted);
	}
	fieldset {
		margin: 0;
		padding: var(--space-4) 0 0;
		border: 0;
		border-top: 1px solid var(--hair);
		display: grid;
		gap: var(--space-3);
		min-width: 0;
	}
	legend {
		font-weight: var(--weight-strong);
		padding: 0;
		margin-bottom: var(--space-2);
	}
	.scheme {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
	}
	.scheme label,
	.default {
		display: inline-flex;
		align-items: center;
		gap: var(--space-2);
		padding: var(--space-1) var(--space-3);
		border-radius: var(--radius);
		background: var(--raised);
		cursor: pointer;
	}
	.scheme label:has(input:checked),
	.default:has(input:checked) {
		background: var(--selected-wash);
	}
	.scheme label:has(input:focus-visible),
	.default:has(input:focus-visible) {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	.accent {
		display: grid;
		gap: var(--space-2);
	}
	.accent-actions {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2);
	}
	.derived summary {
		cursor: pointer;
		font-weight: var(--weight-strong);
	}
	.derived ul {
		list-style: none;
		margin: var(--space-2) 0 0;
		padding: 0;
		display: grid;
		gap: var(--space-2);
	}
	.derived li {
		display: grid;
		grid-template-columns: 1.5rem minmax(0, 1fr) auto;
		align-items: center;
		gap: var(--space-2);
	}
	.swatch {
		width: 1.5rem;
		height: 1.5rem;
		border-radius: 50%;
		border: 1px solid var(--hair);
		forced-color-adjust: none;
	}
	.blocked {
		margin: 0;
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
		color: var(--readable-bad);
		font-weight: var(--weight-medium);
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
	}
	.import {
		display: grid;
		gap: var(--space-1);
	}
	.import span {
		font-size: var(--font-size-label);
		color: var(--readable-muted);
	}
	.import input {
		max-width: 100%;
	}
	.error {
		margin: 0;
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
		color: var(--readable-bad);
		font-weight: var(--weight-medium);
	}
	.status {
		margin: 0;
	}
</style>
