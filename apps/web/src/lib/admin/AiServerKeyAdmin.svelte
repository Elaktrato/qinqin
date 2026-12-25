<script lang="ts">
	// Settings → Admin → AI, the server's own key (#342, docs/contracts/ai-server/README.md): one provider, its key
	// and model, for everyone the aiServerKey permission allows. A key is never shown back, only its last
	// characters. Saving and removing re-authenticate the administrator (admin-reauth.json); a typed key stays on the
	// page, so the linked-account way (which leaves it) is not offered.
	import { onMount } from 'svelte';
	import { getAiProviders, type ProviderInfo } from '#lib/api/ai.ts';
	import { deleteServerAI, getServerAI, putServerAI, type ServerAIAdmin } from '#lib/api/aiServer.ts';
	import { useApp } from '#lib/context/context.ts';
	import { aiErrorView } from '#lib/features/journal/aiErrors.ts';
	import { t, type MessageKey } from '#lib/i18n/index.ts';
	import { formatDateTime } from '#lib/i18n/format.ts';
	import { Button, Field, Row, SectionHeading, Select } from '#lib/ui/index.ts';
	import AdminConfirmSheet from './AdminConfirmSheet.svelte';
	import { ActionFailed, AdminConfirm, confirmRefusal, type AdminAction } from './adminConfirm.svelte';
	import { adminSectionHref } from './sections';

	let { onchange }: { onchange?: () => void } = $props();

	const app = useApp();
	const confirm = new AdminConfirm({ here: () => adminSectionHref('ai'), mfa: () => app.auth.user?.mfa });

	const REASONS: Record<string, MessageKey> = {
		no_secret: 'admin.aiServer.reason.noSecret',
		invalid_secret: 'admin.aiServer.reason.invalidSecret',
		no_provider: 'admin.aiServer.reason.noProvider',
		key_undecryptable: 'admin.aiServer.reason.keyUndecryptable',
		unknown_provider: 'admin.aiServer.reason.unknownProvider',
		provider_disabled: 'admin.aiServer.reason.providerDisabled'
	};

	let view = $state<ServerAIAdmin | null>(null);
	let providers = $state.raw<ProviderInfo[]>([]);
	let loadError = $state('');
	let message = $state('');
	let provider = $state('');
	let key = $state('');
	let model = $state('');

	const chosen = $derived(providers.find((p) => p.id === provider));
	const stored = $derived(view?.key ?? null);
	const sameProvider = $derived(stored !== null && stored.provider === provider);
	// A new provider that needs a key needs it typed; the stored one may change only its model.
	// An unreadable stored key (the secret changed) must be entered again.
	const keepable = $derived(sameProvider && stored?.state === 'ok');
	const canSave = $derived(
		!confirm.busy && chosen !== undefined && (key.trim() !== '' || keepable || !chosen.keyRequired)
	);
	// AI is off on the whole server: nothing can be stored.
	const off = $derived(view !== null && ['no_secret', 'invalid_secret', 'no_provider'].includes(view.reason));
	const reason = $derived(view && Object.hasOwn(REASONS, view.reason) ? t(REASONS[view.reason]) : '');

	// The administrator may be among the people the server's key serves: their own AI status is asked again, so the
	// AI features appear or go without a reload.
	function refreshOwnAi(): void {
		void app.session?.ai.refresh();
	}

	async function load(): Promise<void> {
		try {
			const [v, list] = await Promise.all([getServerAI(), getAiProviders()]);
			view = v;
			providers = list.providers;
			provider = v.key?.provider ?? '';
			model = v.key?.model ?? '';
			loadError = '';
		} catch (err) {
			loadError = aiErrorView(err, 'review').text;
		}
	}

	onMount(() => {
		void load().then(() => confirm.resume(actionFor));
	});

	function pick(id: string): void {
		// A key typed for one provider is never sent to another.
		if (id !== provider) key = '';
		provider = id;
		const p = providers.find((x) => x.id === id);
		model = stored?.provider === id ? stored.model : (p?.defaultModel ?? '');
	}

	/** Saving ("save") or removing ("remove") the key. */
	function actionFor(id: string): AdminAction | null {
		if (id === 'remove') {
			return {
				id,
				title: t('admin.aiServer.removeConfirm'),
				text: t('admin.aiServer.removeText'),
				confirmLabel: t('common.action.remove'),
				reauth: true,
				failed: t('admin.aiServer.removeFailed'),
				run: async (proof) => {
					await deleteServerAI(proof ?? { currentPassword: '' });
					message = t('admin.aiServer.removed');
					key = '';
					refreshOwnAi();
					await load();
					onchange?.();
				}
			};
		}
		if (id !== 'save' || !chosen) return null;
		const input = { provider, key: key.trim(), model: model.trim() };
		return {
			id,
			title: t('admin.aiServer.saveConfirm', { name: chosen.name }),
			text: input.key !== '' ? t('admin.aiServer.saveText') : undefined,
			confirmLabel: t('admin.aiServer.save'),
			reauth: true,
			staysOnPage: true,
			failed: t('admin.aiServer.saveFailed'),
			run: async (proof) => {
				try {
					view = await putServerAI(input, proof ?? { currentPassword: '' });
				} catch (err) {
					// The proof's own refusals stay the sheet's (its sentence and the field to fix).
					if (confirmRefusal(err).reauth) throw err;
					const own = aiErrorView(err, 'review');
					if (own.text !== t('journal.ai.generic')) throw new ActionFailed(own.text);
					throw err;
				}
				key = '';
				model = view.key?.model ?? model;
				message = t('admin.aiServer.saved');
				refreshOwnAi();
				onchange?.();
			}
		};
	}

	function ask(id: string): void {
		message = '';
		const a = actionFor(id);
		if (a) confirm.ask(a);
	}
</script>

<section aria-labelledby="ai-server-head">
	<SectionHeading text={t('admin.aiServer.title')} id="ai-server-head" />
	<p class="hint">{t('admin.aiServer.intro')}</p>
	{#if loadError}
		<p class="error" role="alert">{loadError}</p>
	{:else if view}
		{#if stored}
			<Row
				label={view.providerName || stored.provider}
				sub={t('admin.aiServer.stored', { hint: stored.hint, model: stored.model })}
				value={stored.lastUsedAt
					? t('admin.aiServer.lastUsed', { date: formatDateTime(stored.lastUsedAt) })
					: ''}
			/>
		{:else if view.reason === 'no_key'}
			<p class="hint" data-testid="ai-server-none">{t('admin.aiServer.none')}</p>
		{/if}
		{#if reason}<p class="warn" role="status">{reason}</p>{/if}
		{#if !off}
			<form
				class="form"
				onsubmit={(e) => {
					e.preventDefault();
					if (canSave) ask('save');
				}}
			>
				<Select
					label={t('admin.aiServer.provider')}
					value={provider}
					onchange={(e) => pick((e.currentTarget as HTMLSelectElement).value)}
					options={[
						{ value: '', label: t('admin.aiServer.choose') },
						...providers.map((p) => ({ value: p.id, label: p.name }))
					]}
				/>
				{#if chosen}
					<Field
						label={t('admin.aiServer.key')}
						type="password"
						autocomplete="off"
						bind:value={key}
						hint={keepable ? t('admin.aiServer.keyKeep') : undefined}
					/>
					<Field label={t('admin.aiServer.model')} bind:value={model} placeholder={chosen.defaultModel} />
				{/if}
				<div class="actions">
					<Button type="submit" disabled={!canSave}>{t('admin.aiServer.save')}</Button>
					{#if stored}
						<Button variant="plain" tone="danger" disabled={confirm.busy} onclick={() => ask('remove')}>
							{t('admin.aiServer.remove')}
						</Button>
					{/if}
				</div>
			</form>
			<p class="hint">{t('admin.aiServer.permissionHint')}</p>
		{:else if stored}
			<div class="actions">
				<Button variant="plain" tone="danger" disabled={confirm.busy} onclick={() => ask('remove')}>
					{t('admin.aiServer.remove')}
				</Button>
			</div>
		{/if}
		<div class="live" role="status" aria-live="polite">{message}</div>
	{/if}
</section>

<AdminConfirmSheet {confirm} />

<style>
	section {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-2);
	}
	.form {
		display: grid;
		gap: var(--space-2);
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
	}
	.hint {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
		margin: 0;
	}
	.warn {
		margin: 0;
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--warn);
	}
	.error {
		color: var(--readable-bad);
		margin: 0;
	}
	.live {
		min-height: 1.4em;
	}
</style>
