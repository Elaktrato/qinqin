<script lang="ts">
	// Server admin → AI (#367; AdminAI board): the OpenAI-compatible endpoints this server offers everyone (people pick
	// one in Settings → AI). Each endpoint is a row that opens its edit form (default model, reads photos, how it
	// answers in a structure) with Remove as red text; removing goes through the confirm sheet with the
	// administrator's re-authentication (every person's key for it goes too; admin-reauth.json, contract 149). Then
	// "New endpoint" with Add as the one primary. A key is only ever sent, never shown.
	//
	// API: <AiCustomEndpoints />
	import { onMount } from 'svelte';
	import {
		createCustomProvider,
		deleteCustomProvider,
		getAiProviders,
		updateCustomProvider,
		type ProviderInfo,
		type ProvidersResponse,
		type Structured
	} from '#lib/api/ai.ts';
	import { apiErrorBody } from '#lib/api/client.ts';
	import { useApp } from '#lib/context/context.ts';
	import { aiErrorView } from '#lib/features/journal/aiErrors.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Field, Row, SectionHeading, Select, StateNote, SwitchRow } from '#lib/ui/index.ts';
	import AdminConfirmSheet from '#lib/admin/AdminConfirmSheet.svelte';
	import { AdminConfirm, type AdminAction } from '#lib/admin/adminConfirm.svelte.ts';
	import { adminSectionHref } from '#lib/admin/sections.ts';

	const app = useApp();
	const confirm = new AdminConfirm({ here: () => adminSectionHref('ai'), mfa: () => app.auth.user?.mfa });

	let registry = $state<ProvidersResponse | null>(null);
	let loadError = $state('');
	const endpoints = $derived(registry ? registry.providers.filter((p) => p.custom) : []);

	let name = $state('');
	let baseUrl = $state('');
	let defaultModel = $state('');
	let vision = $state(false);
	let hearingModel = $state('');
	let keyRequired = $state(true);
	let structured = $state<Structured>('json_object');
	let busy = $state(false);
	let urlError = $state('');
	let error = $state('');
	let message = $state('');

	let editing = $state<string | null>(null);
	let editModel = $state('');
	let editVision = $state(false);
	let editHearing = $state('');
	let editStructured = $state<Structured>('json_object');

	const canAdd = $derived(!busy && name.trim() !== '' && baseUrl.trim() !== '' && defaultModel.trim() !== '');

	async function load(): Promise<void> {
		try {
			registry = await getAiProviders();
			loadError = '';
		} catch (err) {
			loadError = aiErrorView(err, 'review').text;
		}
	}

	onMount(() => {
		void load().then(() => confirm.resume(actionFor));
	});

	async function add(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (!canAdd) return;
		busy = true;
		urlError = error = message = '';
		try {
			await createCustomProvider({
				name: name.trim(),
				baseUrl: baseUrl.trim(),
				defaultModel: defaultModel.trim(),
				vision,
				...(hearingModel.trim() !== '' ? { hearingModel: hearingModel.trim() } : {}),
				keyRequired,
				structured
			});
			name = baseUrl = defaultModel = hearingModel = '';
			vision = false;
			keyRequired = true;
			message = t('settings.ai.custom.added');
		} catch (err) {
			const text = aiErrorView(err, 'review').text;
			if (apiErrorBody(err)?.error === 'endpoint_blocked') urlError = text;
			else error = text;
			return;
		} finally {
			busy = false;
		}
		await refresh();
	}

	// The change itself succeeded; a failed reload is only a stale list.
	async function refresh(): Promise<void> {
		try {
			registry = await getAiProviders();
		} catch {
			message += t('settings.ai.custom.refreshFailed');
		}
	}

	function edit(p: ProviderInfo): void {
		if (editing === p.id) {
			editing = null;
			return;
		}
		editing = p.id;
		editModel = p.defaultModel;
		editVision = p.vision;
		editHearing = p.hearing?.defaultModel ?? '';
		editStructured = p.structured;
	}

	async function saveEdit(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (!editing) return;
		busy = true;
		error = message = '';
		try {
			await updateCustomProvider(editing, {
				defaultModel: editModel.trim(),
				vision: editVision,
				hearingModel: editHearing.trim(),
				structured: editStructured
			});
			editing = null;
			message = t('settings.ai.custom.saved');
		} catch (err) {
			error = aiErrorView(err, 'review').text;
			return;
		} finally {
			busy = false;
		}
		await refresh();
	}

	/** Removing `id` ("remove:<endpoint>"), also for the way back from a linked-account sign-in. */
	function actionFor(id: string): AdminAction | null {
		const p = endpoints.find((e) => `remove:${e.id}` === id);
		if (!p) return null;
		return {
			id,
			title: t('settings.ai.custom.removeConfirmName', { name: p.name }),
			text: t('settings.ai.custom.removeText'),
			confirmLabel: t('common.action.remove'),
			reauth: true,
			failed: t('settings.ai.custom.removeFailed'),
			run: async (proof) => {
				await deleteCustomProvider(p.id, proof ?? { currentPassword: '' });
				editing = null;
				message = t('settings.ai.custom.removed');
				await refresh();
			}
		};
	}

	function remove(p: ProviderInfo): void {
		message = error = '';
		const a = actionFor(`remove:${p.id}`);
		if (a) confirm.ask(a);
	}

	const structuredOptions = () => [
		{ value: 'json_schema', label: t('settings.ai.custom.modeSchema') },
		{ value: 'json_object', label: t('settings.ai.structured.jsonObject') },
		{ value: 'prompt', label: t('settings.ai.custom.modePrompt') }
	];
</script>

{#if loadError}
	<StateNote kind="error" text={loadError} action={{ label: t('common.action.retry'), onclick: () => void load() }} />
{:else if registry && !registry.canManageCustom}
	<StateNote kind="off" title={t('settings.ai.custom.offTitle')} text={t('settings.ai.custom.offText')} />
{:else if registry}
	<p class="hint">
		{t('settings.ai.custom.intro')}
		{#if !registry.privateAllowed}{t('settings.ai.custom.privateOff')}{/if}
	</p>
	<p class="notice" role="status">{message}</p>
	{#if error}<p class="error" role="alert">{error}</p>{/if}

	{#if endpoints.length > 0}
		<section aria-labelledby="custom-heading">
			<SectionHeading text={t('settings.ai.custom.title')} id="custom-heading" />
			<ul class="endpoints">
				{#each endpoints as p (p.id)}
					<li>
						<Row label={p.name} sub={p.baseUrl ?? p.host} value={p.defaultModel} onclick={() => edit(p)} />
						{#if editing === p.id}
							<form
								class="form"
								onsubmit={saveEdit}
								aria-label={t('settings.ai.custom.editNamed', { name: p.name })}
							>
								<Field
									label={t('settings.ai.custom.defaultModelFor', { name: p.name })}
									bind:value={editModel}
									autocomplete="off"
									spellcheck="false"
								/>
								<SwitchRow label={t('settings.ai.readsPhotos')} bind:checked={editVision} />
								<Field
									label={t('settings.ai.custom.hearingModelFor', { name: p.name })}
									hint={t('settings.ai.custom.hearingModelHint')}
									bind:value={editHearing}
									autocomplete="off"
									spellcheck="false"
								/>
								<Select
									label={t('settings.ai.custom.structuredFor', { name: p.name })}
									bind:value={editStructured}
									options={structuredOptions()}
								/>
								<div class="actions">
									<Button type="submit" disabled={busy || editModel.trim() === ''}>
										{t('settings.ai.custom.save')}
									</Button>
									<Button variant="plain" tone="muted" onclick={() => (editing = null)}>
										{t('common.action.cancel')}
									</Button>
									<Button
										variant="plain"
										tone="danger"
										aria-label={t('settings.ai.custom.removeNamed', { name: p.name })}
										disabled={busy}
										onclick={() => remove(p)}
									>
										{t('common.action.remove')}
									</Button>
								</div>
							</form>
						{/if}
					</li>
				{/each}
			</ul>
		</section>
	{/if}

	<section aria-labelledby="custom-new">
		<SectionHeading text={t('settings.ai.custom.new')} id="custom-new" />
		<form class="form" onsubmit={add}>
			<Field label={t('settings.ai.custom.name')} bind:value={name} maxlength={40} autocomplete="off" />
			<Field
				label={t('settings.ai.custom.baseUrl')}
				type="url"
				bind:value={baseUrl}
				placeholder="https://llm.example.com/v1"
				autocomplete="off"
				spellcheck="false"
				error={urlError}
			/>
			<Field
				label={t('settings.ai.custom.defaultModel')}
				bind:value={defaultModel}
				autocomplete="off"
				spellcheck="false"
			/>
			<SwitchRow label={t('settings.ai.readsPhotos')} bind:checked={vision} />
			<Field
				label={t('settings.ai.custom.hearingModel')}
				hint={t('settings.ai.custom.hearingModelHint')}
				bind:value={hearingModel}
				autocomplete="off"
				spellcheck="false"
			/>
			<SwitchRow label={t('settings.ai.custom.needsKey')} bind:checked={keyRequired} />
			<Select
				label={t('settings.ai.custom.structured')}
				bind:value={structured}
				options={[
					{ value: 'json_object', label: t('settings.ai.custom.modeObjectHint') },
					{ value: 'json_schema', label: t('settings.ai.custom.modeSchemaHint') },
					{ value: 'prompt', label: t('settings.ai.custom.modePrompt') }
				]}
			/>
			<Button type="submit" variant="primary" wide disabled={!canAdd} busy={busy && editing === null}>
				{t('settings.ai.custom.add')}
			</Button>
		</form>
	</section>
{/if}

<AdminConfirmSheet {confirm} />

<style>
	section {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-2);
		margin-top: var(--space-4);
	}
	.form {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-3);
		max-width: 32rem;
		margin-block: var(--space-2);
	}
	.endpoints {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2);
	}
	.hint {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
		overflow-wrap: anywhere;
	}
	.notice {
		margin: 0;
	}
	.notice:empty {
		display: none;
	}
	.error {
		color: var(--readable-bad);
		margin: 0;
	}
</style>
