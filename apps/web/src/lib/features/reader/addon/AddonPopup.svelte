<script lang="ts">
	import { t } from '#lib/i18n/index.ts';
	import type { MessageKey } from '#lib/i18n/index.ts';
	import { languageLabel } from '#lib/languages/index.ts';
	import Logo from '#lib/frame/Logo.svelte';
	import { Button, InlineChoice, SearchField, SwitchRow } from '#lib/ui/index.ts';
	import AddonUpdateNotice from './AddonUpdateNotice.svelte';
	import { hintOf, serverHost, type NotSetUpReason } from './popup';
	import type { PopupModel } from './popupModel.svelte';

	// The add-on's toolbar panel (#372): the lookup workspace, the on/off switch for every page, the trigger key's
	// hint, the search field, and Settings, Open qinqin and Help. Everything it shows and does is the model's
	// (popupModel.svelte.ts); it never has the token in its markup.
	let { model }: { model: PopupModel } = $props();

	let query = $state('');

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
			? view.workspaces.map((w) => ({
					value: String(w.id),
					label: w.name ? `${w.name} (${languageLabel(w.language)})` : languageLabel(w.language)
				}))
			: []
	);
	const workspaceValue = $derived(view.kind === 'ready' && view.workspaceId !== null ? String(view.workspaceId) : '');
	const canSearch = $derived(view.kind === 'ready');
	const host = $derived(serverHost(model.server));

	// The browser closes the panel itself when the new tab takes the focus.
	async function submitSearch(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		await model.search(query);
	}
</script>

<!-- #362 part 2 (AddonPopup board): the logo with "qinqin" and the server; the lookups switch with its hint; the
     workspace as an underline choice; the search field; Settings, Open qinqin and Help as text actions at the foot. -->
<div class="popup">
	<header class="head">
		<span class="logo"><Logo size={34} /></span>
		<span class="names">
			<h1>{t('reader.addon.options.title')}</h1>
			{#if view.kind === 'ready' && host !== ''}<span class="sub">
					{t('reader.addon.popup.signedIn', { server: host })}
				</span>{/if}
		</span>
	</header>

	<AddonUpdateNotice model={model.update} />

	{#if view.kind === 'checking'}
		<p class="muted" role="status">{t('reader.addon.popup.checking')}</p>
	{:else if view.kind === 'notSetUp'}
		<section class="not-set-up" aria-labelledby="not-set-up-title">
			<h2 id="not-set-up-title">{t('reader.addon.popup.notSetUp.title')}</h2>
			<p>{t(NOT_SET_UP[view.reason])}</p>
			<Button variant="primary" wide onclick={() => void model.openSettings()}>
				{t('reader.addon.popup.openSettings')}
			</Button>
		</section>
	{:else}
		{#if view.problem}
			<p class="problem" role="alert">
				{t(
					view.problem === 'unreachable'
						? 'reader.addon.popup.unreachable'
						: 'reader.addon.options.problem.other'
				)}
			</p>
		{/if}
		<SwitchRow
			label={t('reader.addon.popup.switch')}
			checked={model.enabled}
			onchange={() => void model.toggle()}
		/>
		<p class="hint" id="popup-hint">{hintText}</p>
		{#if workspaceOptions.length > 0}
			<InlineChoice
				label={t('reader.addon.options.workspace.label')}
				value={workspaceValue}
				options={workspaceOptions}
				onchange={(v) => void model.selectWorkspace(Number(v))}
			/>
		{/if}
	{/if}

	{#if canSearch}
		<form class="search" onsubmit={submitSearch}>
			<SearchField
				label={t('reader.addon.popup.search.label')}
				placeholder={t('reader.addon.popup.search.label')}
				bind:value={query}
				autocomplete="off"
				enterkeyhint="search"
			/>
		</form>
	{/if}

	<nav class="actions" aria-label={t('reader.addon.options.title')}>
		<Button variant="plain" onclick={() => void model.openSettings()}>{t('reader.addon.popup.settings')}</Button>
		{#if model.server !== ''}<Button variant="plain" onclick={() => void model.openServer()}>
				{t('reader.addon.popup.open')}
			</Button>{/if}
		{#if model.server !== ''}<Button variant="plain" tone="muted" onclick={() => void model.openReport()}>
				{t('settings.screens.report')}
			</Button>{/if}
		<Button variant="plain" tone="muted" onclick={() => void model.openHelp()}>
			{t('reader.addon.popup.help')}
		</Button>
	</nav>
</div>

<style>
	.popup {
		box-sizing: border-box;
		width: 20rem;
		max-width: 100%;
		padding: 0 var(--space-5) var(--space-4);
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
		color: var(--text);
		background: var(--chrome);
		font-family: var(--font-ui);
	}
	.head {
		display: flex;
		align-items: center;
		gap: var(--space-3);
		padding: var(--space-5) 0 var(--space-3);
		border-bottom: 1px solid var(--line);
	}
	.logo {
		color: var(--accent);
	}
	.names {
		display: flex;
		flex-direction: column;
		min-width: 0;
	}
	h1 {
		margin: 0;
		font-size: var(--font-size-m);
		font-weight: var(--weight-heavy);
	}
	.sub {
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
		overflow-wrap: anywhere;
	}
	h2 {
		margin: 0 0 var(--space-1);
		font-size: var(--font-size-m);
		font-weight: var(--weight-strong);
	}
	p {
		margin: 0;
	}
	.not-set-up {
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
		padding-top: var(--space-2);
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
	.search {
		margin-top: var(--space-1);
	}
	.actions {
		display: flex;
		justify-content: space-between;
		gap: var(--space-1);
		padding-top: var(--space-2);
	}
</style>
