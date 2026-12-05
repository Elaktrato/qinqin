<script lang="ts">
	import { tick } from 'svelte';
	import { t } from '#lib/i18n/index.ts';
	import type { MessageKey } from '#lib/i18n/index.ts';
	import { languageLabel } from '#lib/languages/index.ts';
	import { Button, Field, Icon, Select } from '#lib/ui/index.ts';
	import { hintOf, type NotSetUpReason } from './popup';
	import type { PopupModel } from './popupModel.svelte';

	// The add-on's toolbar panel (#372): the lookup workspace, the big on/off switch for every page, the trigger key,
	// and Settings, Search and Help. Everything it shows and does is the model's (popupModel.svelte.ts); it never has
	// the token in its markup.
	let { model }: { model: PopupModel } = $props();

	let searching = $state(false);
	let query = $state('');
	let searchField = $state<HTMLInputElement | HTMLTextAreaElement | undefined>();

	const view = $derived(model.view);
	const NOT_SET_UP: Record<NotSetUpReason, MessageKey> = {
		missing: 'reader.addon.popup.notSetUp.missing',
		token: 'reader.addon.popup.notSetUp.token',
		tokenWorkspace: 'reader.addon.popup.notSetUp.tokenWorkspace'
	};
	const HINTS: Record<'shift' | 'alt' | 'ctrl' | 'plain' | 'off', MessageKey> = {
		shift: 'reader.addon.popup.hint.shift',
		alt: 'reader.addon.popup.hint.alt',
		ctrl: 'reader.addon.popup.hint.ctrl',
		plain: 'reader.addon.popup.hint.plain',
		off: 'reader.addon.popup.hint.off'
	};
	const hint = $derived(hintOf(model.trigger, model.enabled));
	const hintText = $derived(t(HINTS[hint.kind === 'hold' ? hint.trigger : hint.kind]));
	const workspaceOptions = $derived(
		view.kind === 'ready'
			? view.workspaces.map((w) => ({ value: String(w.id), label: w.name ? `${w.name} (${languageLabel(w.language)})` : languageLabel(w.language) }))
			: []
	);
	const workspaceValue = $derived(view.kind === 'ready' && view.workspaceId !== null ? String(view.workspaceId) : '');
	const canSearch = $derived(view.kind === 'ready');

	async function toggleSearch(): Promise<void> {
		searching = !searching;
		if (searching) {
			await tick();
			searchField?.focus();
		}
	}

	// The browser closes the panel itself when the new tab takes the focus.
	async function submitSearch(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		await model.search(query);
	}
</script>

<div class="popup">
	<h1>{t('reader.addon.options.title')}</h1>

	{#if view.kind === 'checking'}
		<p class="muted" role="status">{t('reader.addon.popup.checking')}</p>
	{:else if view.kind === 'notSetUp'}
		<section class="not-set-up" aria-labelledby="not-set-up-title">
			<h2 id="not-set-up-title">{t('reader.addon.popup.notSetUp.title')}</h2>
			<p>{t(NOT_SET_UP[view.reason])}</p>
			<Button variant="primary" icon="settings" onclick={() => void model.openSettings()}>{t('reader.addon.popup.openSettings')}</Button>
		</section>
	{:else}
		{#if view.problem}
			<p class="problem" role="alert">
				{t(view.problem === 'unreachable' ? 'reader.addon.popup.unreachable' : 'reader.addon.options.problem.other')}
			</p>
		{/if}
		{#if workspaceOptions.length > 0}
			<Select
				label={t('reader.addon.options.workspace.label')}
				value={workspaceValue}
				options={workspaceOptions}
				onchange={(e) => void model.selectWorkspace(Number(e.currentTarget.value))}
			/>
		{/if}
		<label class="switch" class:on={model.enabled}>
			<input type="checkbox" role="switch" checked={model.enabled} aria-describedby="popup-hint" onchange={() => void model.toggle()} />
			<span class="words">
				<span class="name">{t('reader.addon.popup.switch')}</span>
				<span class="state" aria-hidden="true">{model.enabled ? t('reader.addon.popup.on') : t('reader.addon.popup.off')}</span>
			</span>
			<span class="track" aria-hidden="true"></span>
		</label>
		<p class="hint" id="popup-hint">{hintText}</p>
	{/if}

	{#if searching && canSearch}
		<form class="search" onsubmit={submitSearch}>
			<div class="query">
				<Field
					label={t('reader.addon.popup.search.label')}
					hint={t('reader.addon.popup.search.hint')}
					bind:value={query}
					bind:element={searchField}
					type="search"
					autocomplete="off"
					enterkeyhint="search"
				/>
			</div>
			<Button type="submit" variant="primary" disabled={query.trim() === ''}>{t('reader.addon.popup.search.submit')}</Button>
		</form>
	{/if}

	<nav class="actions" aria-label={t('reader.addon.options.title')}>
		<button type="button" class="action" onclick={() => void model.openSettings()}>
			<Icon name="settings" />
			<span>{t('reader.addon.popup.settings')}</span>
		</button>
		<button type="button" class="action" aria-expanded={searching} disabled={!canSearch} onclick={toggleSearch}>
			<Icon name="search" />
			<span>{t('reader.addon.popup.search')}</span>
		</button>
		<button type="button" class="action" onclick={() => void model.openHelp()}>
			<Icon name="help" />
			<span>{t('reader.addon.popup.help')}</span>
		</button>
	</nav>
</div>

<style>
	.popup {
		box-sizing: border-box;
		width: 20rem;
		max-width: 100%;
		padding: var(--space-4);
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
		color: var(--text);
		background: var(--chrome);
		font-family: var(--font-ui);
	}
	h1 {
		margin: 0;
		font-size: var(--font-size-m);
		font-weight: var(--weight-strong);
	}
	h2 {
		margin: 0 0 var(--space-1);
		font-size: var(--font-size-m);
		font-weight: var(--weight-medium);
	}
	p {
		margin: 0;
	}
	.not-set-up {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: var(--space-2);
		padding: var(--space-3);
		border-radius: var(--radius);
		background: var(--raised);
	}
	.not-set-up p,
	.muted,
	.hint {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.problem {
		color: var(--readable-bad);
		font-size: var(--font-size-s);
	}
	/* The big switch: the whole row is the target; the house switch's track on the end. */
	.switch {
		position: relative;
		display: flex;
		align-items: center;
		gap: var(--space-3);
		padding: var(--space-3) var(--space-4);
		border: 1px solid var(--line);
		border-radius: var(--radius-large);
		background: var(--panel);
		cursor: pointer;
		transition:
			background var(--motion-fast) var(--ease-standard),
			border-color var(--motion-fast) var(--ease-standard);
	}
	.switch.on {
		border-color: var(--accent);
		background: var(--primary-wash);
	}
	.switch input {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		margin: 0;
		opacity: 0;
		cursor: pointer;
	}
	.switch:has(input:focus-visible) {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	.words {
		display: flex;
		flex-direction: column;
		flex: 1;
		min-width: 0;
	}
	.name {
		font-size: var(--font-size-s);
		color: var(--readable-muted);
	}
	.state {
		font-size: var(--font-size-xl);
		font-weight: var(--weight-strong);
		line-height: var(--line-tight);
	}
	.track {
		position: relative;
		flex: none;
		width: 3rem;
		height: 1.7rem;
		border-radius: 999px;
		background: var(--line);
		transition: background var(--motion-fast) var(--ease-standard);
	}
	.track::after {
		content: '';
		position: absolute;
		top: 0.2rem;
		left: 0.2rem;
		width: 1.3rem;
		height: 1.3rem;
		border-radius: 50%;
		background: var(--panel);
		transition: transform var(--motion-fast) var(--ease-standard);
	}
	.switch.on .track {
		background: var(--accent);
	}
	.switch.on .track::after {
		transform: translateX(1.3rem);
	}
	.query {
		align-self: stretch;
	}
	.search {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: var(--space-2);
	}
	.actions {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: var(--space-2);
		padding-top: var(--space-3);
		border-top: 1px solid var(--hair);
	}
	.action {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: var(--space-1);
		min-height: var(--hit);
		padding: var(--space-2) var(--space-1);
		border: 0;
		border-radius: var(--radius);
		background: transparent;
		color: var(--text);
		font: inherit;
		font-size: var(--font-size-xs);
		cursor: pointer;
	}
	.action:hover:not(:disabled),
	.action[aria-expanded='true'] {
		background: var(--raised);
	}
	.action:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	.action:disabled {
		color: var(--readable-muted);
		cursor: default;
	}
	.action span {
		overflow-wrap: anywhere;
		text-align: center;
	}
</style>
