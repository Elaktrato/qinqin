<script lang="ts">
	import { onMount, tick } from 'svelte';
	import {
		deleteAiKey,
		getAiProviders,
		getAiStatus,
		saveAiKey,
		setActiveProvider,
		setAiModel,
		testAiKey,
		type AiStatus,
		type ProvidersResponse
	} from '#lib/api/ai.ts';
	import { aiErrorView } from '#lib/features/journal/aiErrors.ts';
	import { t } from '#lib/i18n/index.ts';
	import { useSession } from '#lib/context/context.ts';
	import { aiOn } from '#lib/features/index.ts';
	import Msg from '#lib/ui/Msg.svelte';
	import AiProviderForm from './AiProviderForm.svelte';
	import AiServerPanel from './AiServerPanel.svelte';
	import { aiSettingsView, modelSuggestions } from './aiSettingsView';
	import { Button, ConfirmSheet, Field, Notice, Row, Section, Tag } from '#lib/ui/index.ts';

	let status = $state<AiStatus | null>(null);
	let registry = $state<ProvidersResponse | null>(null);
	let loadError = $state('');
	let busy = $state(false);
	let message = $state('');
	let error = $state('');
	let confirmingRemove = $state<string | null>(null);
	let editingModel = $state<string | null>(null);
	let modelDraft = $state('');

	const session = useSession();
	const view = $derived(
		status && registry ? aiSettingsView(status, registry, session.permissions.can('aiOwnKey')) : null
	);
	const removingRow = $derived(view?.rows.find((r) => r.id === confirmingRemove) ?? null);

	async function load(): Promise<void> {
		loadError = '';
		try {
			[status, registry] = await Promise.all([getAiStatus(), getAiProviders()]);
		} catch {
			loadError = t('settings.ai.loadError');
		}
	}

	onMount(() => {
		void load();
	});
	// Every fresh status goes to the session: the AI features show or hide at once (aiReady).
	$effect(() => {
		if (status) session.ai.set(status);
	});

	/** Runs one action: a busy flag, the message on success and the error text on failure. */
	async function act(pending: string, done: string, run: () => Promise<AiStatus | void>): Promise<boolean> {
		busy = true;
		error = '';
		message = pending; // stays visible until the call ends
		try {
			const next = await run();
			if (next) status = next;
			message = done;
			return true;
		} catch (err) {
			error = aiErrorView(err, 'review').text;
			return false;
		} finally {
			busy = false;
		}
	}

	async function addKey(provider: string, key: string, model: string): Promise<void> {
		await act(
			key !== '' ? t('settings.ai.act.checkingKey') : t('common.state.saving'),
			t('settings.ai.act.saved'),
			() => saveAiKey(provider, key, model)
		);
	}

	async function makeActive(id: string): Promise<void> {
		await act(t('settings.ai.act.changingActive'), t('settings.ai.act.activeChanged'), () => setActiveProvider(id));
	}

	async function testKey(id: string): Promise<void> {
		await act(t('settings.ai.act.testing'), t('settings.ai.act.keyWorks'), () => testAiKey(id));
	}

	async function remove(id: string): Promise<void> {
		const ok = await act(t('settings.ai.act.removing'), t('settings.ai.act.removed'), async () => {
			await deleteAiKey(id);
			return getAiStatus();
		});
		if (ok) confirmingRemove = null;
	}

	function removeButton(id: string): HTMLElement | null {
		return document.getElementById(`remove-${id}`);
	}

	async function cancelRemove(id: string): Promise<void> {
		confirmingRemove = null;
		await tick();
		removeButton(id)?.focus();
	}

	function startModel(id: string, model: string): void {
		editingModel = id;
		modelDraft = model;
	}

	async function saveModel(event: SubmitEvent, id: string): Promise<void> {
		event.preventDefault();
		const ok = await act(t('settings.ai.act.savingModel'), t('settings.ai.act.modelSaved'), () =>
			setAiModel(id, modelDraft.trim())
		);
		if (ok) editingModel = null;
	}
</script>

<!-- Settings → AI (#366, the SettingsAI board): one heading, the screen's own; the providers as rows (name, model,
     what it reads; Active in the accent), their actions as text, Remove behind a confirmation sheet; a new key; the
     server's custom endpoints for those who may add them. A key is never shown back, only its last characters. -->
{#if !aiOn(session.features.list)}
	<!-- The keys stay editable while the AI switch is off; this says why nothing uses them. -->
	<Notice title={t('features.ai.switchedOff')}>
		<Msg key="features.switchedOff.text">
			{#snippet link(text: string)}<a href="/settings?tab=features">{text}</a>{/snippet}
		</Msg>
	</Notice>
{/if}
{#if loadError}
	<p class="error" role="alert">{loadError}</p>
	<Button onclick={load}>{t('settings.ai.retry')}</Button>
{:else if !status || !registry || !view}
	<p>{t('common.loading')}</p>
{:else}
	{#if view.testProvider}
		<p><Tag>{t('settings.ai.testProvider')}</Tag></p>
	{/if}
	{#if view.banner}
		<p class="banner">{view.banner}</p>
	{/if}
	{#if view.server}
		<AiServerPanel panel={view.server} />
	{/if}

	{#if view.rows.length > 0}
		<Section title={t('settings.ai.yourProviders')}>
			<ul class="rows" aria-label={t('settings.ai.yourProviders')}>
				{#each view.rows as row (row.id)}
					<li>
						<Row
							label={row.name}
							sub={row.state === 'disabled'
								? row.adminLine || undefined
								: [row.modelLabel, t('settings.ai.keyHint', { hint: row.hint })].join(' · ')}
							value={row.active ? t('settings.ai.active') : undefined}
							tone={row.active ? 'accent' : 'muted'}
						>
							{#snippet trail()}
								{#if row.state !== 'disabled' && row.vision}<Tag>
										{t('settings.ai.readsPhotos')}
									</Tag>{/if}
								{#if row.state !== 'disabled' && row.structuredLabel}<Tag>
										{row.structuredLabel}
									</Tag>{/if}
							{/snippet}
						</Row>
						{#if row.adminLine && row.state !== 'disabled'}<p class="muted">{row.adminLine}</p>{/if}
						{#if row.stateText}<p class="warn">{row.stateText}</p>{/if}

						{#if editingModel === row.id}
							{@const prov = registry.providers.find((p) => p.id === row.id)}
							<form class="modelform" onsubmit={(e) => saveModel(e, row.id)}>
								<Field
									label={t('settings.ai.modelFor', { name: row.name })}
									list={`models-${row.id}`}
									bind:value={modelDraft}
									autocomplete="off"
									spellcheck="false"
								/>
								<datalist id={`models-${row.id}`}>
									{#each modelSuggestions(prov) as m (m.id)}<option value={m.id}>
											{m.label}
										</option>{/each}
								</datalist>
								<div class="actions">
									<Button type="submit" disabled={busy || modelDraft.trim() === ''}>
										{t('settings.ai.saveModel')}
									</Button>
									<Button variant="plain" tone="muted" onclick={() => (editingModel = null)}>
										{t('common.action.cancel')}
									</Button>
								</div>
							</form>
						{:else}
							<div class="actions">
								{#if row.state !== 'disabled'}
									{#if !row.active && row.state === 'ok'}
										<Button
											variant="plain"
											aria-label={t('settings.ai.makeActiveNamed', { name: row.name })}
											disabled={busy}
											onclick={() => makeActive(row.id)}
										>
											{t('settings.ai.makeActive')}
										</Button>
									{/if}
									{#if row.state === 'ok'}
										<Button
											variant="plain"
											aria-label={t('settings.ai.testNamed', { name: row.name })}
											disabled={busy}
											onclick={() => testKey(row.id)}
										>
											{t('settings.ai.test')}
										</Button>
									{/if}
									<Button
										variant="plain"
										aria-label={t('settings.ai.changeModelNamed', { name: row.name })}
										disabled={busy}
										onclick={() => startModel(row.id, row.model)}
									>
										{t('settings.ai.changeModel')}
									</Button>
								{/if}
								<Button
									id={`remove-${row.id}`}
									variant="plain"
									tone="danger"
									aria-label={t('settings.ai.removeNamed', { name: row.name })}
									disabled={busy}
									onclick={() => (confirmingRemove = row.id)}
								>
									{t('common.action.remove')}
								</Button>
							</div>
						{/if}
					</li>
				{/each}
			</ul>
		</Section>
	{/if}

	{#if view.canAddKey}
		<AiProviderForm builtin={view.addable.builtin} custom={view.addable.custom} {busy} onsave={addKey} />
	{/if}

	<p class="usage">{view.usageLine}</p>
	<div class="live" role="status" aria-live="polite">{message}</div>
	{#if error}
		<p class="error" role="alert">{error}</p>
	{/if}

	{#if view.canManageCustom}
		<Section>
			<Row label={t('settings.ai.custom.title')} href="/settings?tab=admin&amp;section=ai" />
		</Section>
	{/if}

	<p class="note">{t('settings.ai.note')}</p>
	<Section>
		<Row label={t('settings.ai.journalLink')} href="/journal/settings" />
	</Section>

	{#if removingRow}
		<ConfirmSheet
			open
			title={t('settings.ai.removeConfirm', { name: removingRow.name })}
			confirmLabel={t('settings.ai.removeYes')}
			{busy}
			onconfirm={() => remove(removingRow.id)}
			oncancel={() => void cancelRemove(removingRow.id)}
		/>
	{/if}
{/if}

<style>
	.rows {
		list-style: none;
		margin: 0;
		padding: 0;
	}

	.rows p {
		margin: var(--space-1) 0;
	}

	.modelform {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-2);
		margin-top: var(--space-2);
	}

	.actions {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-1) var(--space-2);
	}

	.banner {
		padding-inline-start: var(--space-3);
		border-inline-start: 3px solid var(--warn);
	}

	/* A warning: the text in --text, the --warn bar as the cue. */
	.warn {
		font-weight: var(--weight-strong);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--warn);
	}

	.muted,
	.usage,
	.note {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}

	.live {
		min-height: 1.4em;
	}

	.error {
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
