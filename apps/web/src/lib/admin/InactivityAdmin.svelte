<script lang="ts">
	// Settings → Admin → Inactive accounts (#341, docs/contracts/inactivity/): off by default. The administrator
	// sets the steps, sees a dry run of exactly these rules, and only then switches the policy on with the strong
	// re-authentication (password plus second step, or a passkey). Accounts can be exempted one by one.
	import { onMount, tick } from 'svelte';
	import { t } from '#lib/i18n/index.ts';
	import { formatDate } from '#lib/i18n/format.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { apiErrorBody } from '#lib/api/client.ts';
	import { adminGroups } from '#lib/api/groups.ts';
	import {
		getInactivity,
		inactivityRule,
		previewInactivity,
		saveInactivity,
		setInactivityExempt,
		type InactivityPreview,
		type InactivityProof,
		type InactivityView
	} from '#lib/api/inactivity.ts';
	import PasskeyConfirm from '#lib/account/PasskeyConfirm.svelte';
	import { Button, Field, Section } from '#lib/ui/index.ts';
	import { useApp } from '#lib/context/context.ts';
	import ReauthFields from './ReauthFields.svelte';
	import { bulkNeedsCode } from './bulkView';
	import { reauthError, reauthFocus, reauthReady } from './reauth';
	import {
		accountFacts,
		canSave,
		draftKey,
		draftOf,
		formOf,
		policyRule,
		previewLines,
		reasonText,
		ruleText,
		saveNeedsReauth,
		stepLine,
		type InactivityForm
	} from './inactivityView';

	const app = useApp();
	const uid = $props.id();

	let view = $state<InactivityView | null>(null);
	let groups = $state<{ id: number; name: string }[]>([]);
	let form = $state<InactivityForm | null>(null);
	let preview = $state<InactivityPreview | null>(null);
	let previewed = $state<string | null>(null);
	let password = $state('');
	let code = $state('');
	let sawCodeInvalid = $state(false);
	let busy = $state(false);
	let error = $state('');
	let notice = $state('');
	let fields = $state<ReturnType<typeof ReauthFields> | null>(null);

	const draft = $derived(form ? draftOf(form) : null);
	const rule = $derived(draft ? policyRule(draft) : null);
	const needsReauth = $derived(draft ? saveNeedsReauth(draft) : false);
	const needsCode = $derived(bulkNeedsCode(app.auth.user?.mfa, sawCodeInvalid));
	const stale = $derived(draft !== null && preview !== null && previewed !== draftKey(draft));
	const ready = $derived(
		!busy && draft !== null && canSave(draft, previewed) && (!needsReauth || reauthReady(password, needsCode, code))
	);

	async function load(): Promise<void> {
		try {
			const [v, g] = await Promise.all([getInactivity(), adminGroups().catch(() => [])]);
			view = v;
			groups = g.map((x) => ({ id: x.id, name: x.name }));
			form = formOf(v.policy, v.suggested);
			error = '';
		} catch (err) {
			error = errorText(err, t('admin.inactivity.error.load'));
		}
	}

	onMount(() => void load());

	function toggleGroup(id: number, on: boolean): void {
		if (!form) return;
		form.exemptGroups = on ? [...form.exemptGroups, id] : form.exemptGroups.filter((g) => g !== id);
	}

	function useSuggested(): void {
		if (!view || !form) return;
		const s = formOf(view.suggested, view.suggested);
		form = { ...s, enabled: form.enabled, exemptGroups: form.exemptGroups, exemptTokenHolders: form.exemptTokenHolders };
	}

	async function runPreview(): Promise<void> {
		if (!draft || rule) return;
		busy = true;
		error = notice = '';
		const key = draftKey(draft);
		try {
			preview = await previewInactivity({ ...draft, enabled: true });
			previewed = key;
		} catch (err) {
			const r = inactivityRule(err);
			error = r ? ruleText(r) : errorText(err, t('admin.inactivity.error.preview'));
		} finally {
			busy = false;
		}
	}

	async function save(proof: InactivityProof): Promise<void> {
		if (!draft || !canSave(draft, previewed)) return;
		busy = true;
		error = notice = '';
		try {
			view = await saveInactivity(draft, needsReauth ? proof : {});
			form = formOf(view.policy, view.suggested);
			password = code = '';
			notice = view.policy.enabled ? t('admin.inactivity.saved.on') : t('admin.inactivity.saved.off');
		} catch (err) {
			const kind = apiErrorBody(err)?.error;
			const r = inactivityRule(err);
			error = r ? ruleText(r) : reauthError(kind, errorText(err, t('admin.inactivity.error.save')));
			if (kind === 'code_invalid') sawCodeInvalid = true;
			const f = reauthFocus(kind);
			if (f.clear === 'code') code = '';
			if (f.clear === 'password') password = '';
			busy = false;
			await tick();
			if (needsReauth) fields?.focusField(f.focus);
			return;
		}
		busy = false;
	}

	function submit(event: SubmitEvent): void {
		event.preventDefault();
		if (!ready) return;
		const c = code.trim();
		void save(needsCode && c ? { currentPassword: password, code: c } : { currentPassword: password });
	}

	async function exempt(userId: number, on: boolean): Promise<void> {
		busy = true;
		error = notice = '';
		try {
			await setInactivityExempt(userId, on);
			view = await getInactivity();
			if (preview && draft) {
				preview = await previewInactivity({ ...draft, enabled: true });
				previewed = draftKey(draft);
			}
		} catch (err) {
			error = errorText(err, t('admin.inactivity.error.exempt'));
		} finally {
			busy = false;
		}
	}
</script>

<Section title={t('admin.inactivity.title')}>
	<p class="hint">{t('admin.inactivity.intro')}</p>
	{#if view && !view.mail}<p class="hint" data-testid="inactivity-no-mail">{t('admin.inactivity.noMail')}</p>{/if}
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	{#if notice}<p class="notice" role="status">{notice}</p>{/if}

	{#if view && form}
		<p class="state" data-testid="inactivity-state">
			{view.policy.enabled && view.policy.enabledAt
				? t('admin.inactivity.state.onSince', { date: formatDate(view.policy.enabledAt, { dateStyle: 'medium' }) })
				: t('admin.inactivity.state.off')}
		</p>
		<form id="{uid}-form" class="policy" onsubmit={submit}>
			<fieldset disabled={busy}>
				<legend>{t('admin.inactivity.steps')}</legend>
				<Field label={t('admin.inactivity.warnMonths')} hint={t('admin.inactivity.warnHint')} type="number" inputmode="numeric" min="1" max="120" bind:value={form.warnMonths} />
				<label class="choice">
					<input type="checkbox" bind:checked={form.disableOn} />
					<span>{t('admin.inactivity.disableStep')}</span>
				</label>
				{#if form.disableOn}
					<Field label={t('admin.inactivity.disableMonths')} type="number" inputmode="numeric" min="1" max="120" bind:value={form.disableMonths} />
				{/if}
				<label class="choice">
					<input type="checkbox" bind:checked={form.deleteOn} />
					<span>{t('admin.inactivity.deleteStep')}</span>
				</label>
				{#if form.deleteOn}
					<Field label={t('admin.inactivity.deleteMonths')} hint={t('admin.inactivity.deleteHint')} type="number" inputmode="numeric" min="1" max="120" bind:value={form.deleteMonths} />
				{/if}
				<p class="hint">{t('admin.inactivity.unwarnable')}</p>
				<Button variant="plain" onclick={useSuggested}>{t('admin.inactivity.useSuggested')}</Button>
			</fieldset>

			<fieldset disabled={busy}>
				<legend>{t('admin.inactivity.exemptions')}</legend>
				<p class="hint">{t('admin.inactivity.alwaysExempt')}</p>
				<label class="choice">
					<input type="checkbox" bind:checked={form.exemptTokenHolders} />
					<span>{t('admin.inactivity.exemptTokenHolders')}</span>
				</label>
				{#each groups as g (g.id)}
					<label class="choice">
						<input type="checkbox" checked={form.exemptGroups.includes(g.id)} onchange={(e) => toggleGroup(g.id, e.currentTarget.checked)} />
						<span>{t('admin.inactivity.exemptGroup', { name: g.name })}</span>
					</label>
				{/each}
			</fieldset>

			{#if rule}<p class="error" role="alert">{ruleText(rule)}</p>{/if}

			<div class="actions">
				<Button disabled={busy || rule !== null} onclick={runPreview}>{t('admin.inactivity.preview.run')}</Button>
			</div>

			{#if preview}
				<div class="preview" data-testid="inactivity-preview" aria-live="polite">
					<h3>{t('admin.inactivity.preview.title')}</h3>
					{#if stale}<p class="hint">{t('admin.inactivity.preview.stale')}</p>{/if}
					{#each previewLines(preview) as line (line)}<p>{line}</p>{/each}
					{#if preview.accounts.length > 0}
						<ul class="accounts">
							{#each preview.accounts as a (a.userId)}
								<li>
									<div class="who"><strong>{a.username}</strong> <span>{stepLine(a)}</span></div>
									<p class="facts">{accountFacts(a)}</p>
									<Button variant="plain" disabled={busy} onclick={() => exempt(a.userId, true)} aria-label={t('admin.inactivity.exemptNamed', { name: a.username })}
										>{t('admin.inactivity.exempt')}</Button
									>
								</li>
							{/each}
						</ul>
					{/if}
					{#if preview.exempt.length > 0}
						<details>
							<summary>{t('admin.inactivity.preview.exemptList', { count: preview.exempt.length })}</summary>
							<ul class="plain">
								{#each preview.exempt as a (a.userId)}<li><strong>{a.username}</strong> · {reasonText(a.reason)}</li>{/each}
							</ul>
						</details>
					{/if}
				</div>
			{/if}

			<fieldset disabled={busy} class="switch">
				<legend>{t('admin.inactivity.apply')}</legend>
				<label class="choice">
					<input type="checkbox" bind:checked={form.enabled} />
					<span>{t('admin.inactivity.enabled')}</span>
				</label>
				{#if draft && draft.enabled && previewed !== draftKey(draft)}
					<p class="hint" data-testid="inactivity-preview-first">{t('admin.inactivity.previewFirst')}</p>
				{/if}
				{#if needsReauth && draft && previewed === draftKey(draft)}
					<ReauthFields bind:this={fields} bind:password bind:code {needsCode} offerPasskey={false} />
					<PasskeyConfirm disabled={busy || !canSave(draft, previewed)} onconfirmed={(c) => save({ passkeyConfirmation: c })} />
				{/if}
			</fieldset>
			<div class="actions">
				<Button type="submit" variant="primary" tone={draft?.enabled ? 'danger' : undefined} disabled={!ready} {busy}>{t('admin.inactivity.save')}</Button>
			</div>
		</form>

		<h3>{t('admin.inactivity.marked')}</h3>
		{#if view.exemptAccounts.length === 0}
			<p class="hint">{t('admin.inactivity.markedNone')}</p>
		{:else}
			<ul class="plain" data-testid="inactivity-exempt">
				{#each view.exemptAccounts as a (a.userId)}
					<li>
						<strong>{a.username}</strong>
						<Button variant="plain" disabled={busy} onclick={() => exempt(a.userId, false)} aria-label={t('admin.inactivity.unexemptNamed', { name: a.username })}
							>{t('admin.inactivity.unexempt')}</Button
						>
					</li>
				{/each}
			</ul>
		{/if}
	{/if}
</Section>

<style>
	.policy {
		display: grid;
		gap: var(--space-3);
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
		font-weight: 600;
		padding: 0;
		margin-bottom: var(--space-2);
	}

	.choice {
		display: flex;
		gap: var(--space-2);
		align-items: flex-start;
		min-height: var(--hit);
	}

	p {
		margin: 0;
		overflow-wrap: anywhere;
	}

	.hint,
	.facts {
		color: var(--readable-muted);
	}

	.error {
		color: var(--readable-bad);
		font-weight: 600;
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}

	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
	}

	.preview {
		display: grid;
		gap: var(--space-2);
	}

	h3 {
		margin: var(--space-3) 0 var(--space-1);
		font-size: var(--text-md, 1rem);
	}

	ul {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		gap: var(--space-2);
	}

	.accounts li {
		display: grid;
		gap: var(--space-1);
		padding-block: var(--space-2);
		border-top: 1px solid var(--hair);
	}

	.who {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		overflow-wrap: anywhere;
	}

	.plain li {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2);
		overflow-wrap: anywhere;
	}
</style>
