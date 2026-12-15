<script lang="ts">
	// Server admin → Inactive accounts (#341, docs/contracts/inactivity/; AdminInactivity board, #367): off by default.
	// The administrator sets the steps, sees a dry run of exactly these rules, and only then switches the policy on,
	// confirmed in the confirm sheet with the administrator's re-authentication (admin-reauth.json; the dry run stays
	// on the page, so the linked-account way is not offered). Accounts can be exempted one by one.
	import { onMount } from 'svelte';
	import { t } from '#lib/i18n/index.ts';
	import { formatDate } from '#lib/i18n/format.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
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
	import { Button, Field, Row, SectionHeading, SwitchRow } from '#lib/ui/index.ts';
	import { useApp } from '#lib/context/context.ts';
	import AdminConfirmSheet from './AdminConfirmSheet.svelte';
	import { ActionFailed, AdminConfirm } from './adminConfirm.svelte.ts';
	import { adminSectionHref } from './sections';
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
	const confirm = new AdminConfirm({ here: () => adminSectionHref('inactivity'), mfa: () => app.auth.user?.mfa });

	let view = $state<InactivityView | null>(null);
	let groups = $state<{ id: number; name: string }[]>([]);
	let form = $state<InactivityForm | null>(null);
	let preview = $state<InactivityPreview | null>(null);
	let previewed = $state<string | null>(null);
	let busy = $state(false);
	let error = $state('');
	let notice = $state('');

	const draft = $derived(form ? draftOf(form) : null);
	const rule = $derived(draft ? policyRule(draft) : null);
	const needsReauth = $derived(draft ? saveNeedsReauth(draft) : false);
	const stale = $derived(draft !== null && preview !== null && previewed !== draftKey(draft));
	const ready = $derived(!busy && draft !== null && canSave(draft, previewed));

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
		form = {
			...s,
			enabled: form.enabled,
			exemptGroups: form.exemptGroups,
			exemptTokenHolders: form.exemptTokenHolders
		};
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

	async function store(proof: InactivityProof): Promise<void> {
		if (!draft) return;
		view = await saveInactivity(draft, proof);
		form = formOf(view.policy, view.suggested);
		notice = view.policy.enabled ? t('admin.inactivity.saved.on') : t('admin.inactivity.saved.off');
	}

	async function submit(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (!ready || !draft) return;
		error = notice = '';
		if (needsReauth) {
			confirm.ask({
				id: 'inactivity',
				title: t('admin.inactivity.confirmTitle'),
				text: t('admin.inactivity.confirmText'),
				confirmLabel: t('admin.inactivity.save'),
				reauth: true,
				staysOnPage: true,
				failed: t('admin.inactivity.error.save'),
				run: async (proof) => {
					try {
						await store(proof ?? { currentPassword: '' });
					} catch (err) {
						const r = inactivityRule(err);
						if (r) throw new ActionFailed(ruleText(r));
						throw err;
					}
				}
			});
			return;
		}
		busy = true;
		try {
			await store({});
		} catch (err) {
			const r = inactivityRule(err);
			error = r ? ruleText(r) : errorText(err, t('admin.inactivity.error.save'));
		} finally {
			busy = false;
		}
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

<div class="page">
	<p class="hint">{t('admin.inactivity.intro')}</p>
	{#if view && !view.mail}<p class="hint" data-testid="inactivity-no-mail">{t('admin.inactivity.noMail')}</p>{/if}
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	{#if notice}<p class="notice" role="status">{notice}</p>{/if}

	{#if view && form}
		<div data-testid="inactivity-state">
			<Row
				label={t('admin.inactivity.title')}
				value={view.policy.enabled && view.policy.enabledAt
					? t('admin.inactivity.state.onSince', {
							date: formatDate(view.policy.enabledAt, { dateStyle: 'medium' })
						})
					: t('admin.inactivity.state.off')}
			/>
		</div>
		<form id="{uid}-form" class="policy" onsubmit={submit}>
			<fieldset disabled={busy}>
				<legend><SectionHeading text={t('admin.inactivity.steps')} level={3} /></legend>
				<Field
					label={t('admin.inactivity.warnMonths')}
					hint={t('admin.inactivity.warnHint')}
					type="number"
					inputmode="numeric"
					min="1"
					max="120"
					bind:value={form.warnMonths}
				/>
				<SwitchRow label={t('admin.inactivity.disableStep')} bind:checked={form.disableOn} />
				{#if form.disableOn}
					<Field
						label={t('admin.inactivity.disableMonths')}
						type="number"
						inputmode="numeric"
						min="1"
						max="120"
						bind:value={form.disableMonths}
					/>
				{/if}
				<SwitchRow label={t('admin.inactivity.deleteStep')} bind:checked={form.deleteOn} />
				{#if form.deleteOn}
					<Field
						label={t('admin.inactivity.deleteMonths')}
						hint={t('admin.inactivity.deleteHint')}
						type="number"
						inputmode="numeric"
						min="1"
						max="120"
						bind:value={form.deleteMonths}
					/>
				{/if}
				<p class="hint">{t('admin.inactivity.unwarnable')}</p>
				<Button variant="plain" onclick={useSuggested}>{t('admin.inactivity.useSuggested')}</Button>
			</fieldset>

			<fieldset disabled={busy}>
				<legend><SectionHeading text={t('admin.inactivity.exemptions')} level={3} /></legend>
				<p class="hint">{t('admin.inactivity.alwaysExempt')}</p>
				<SwitchRow label={t('admin.inactivity.exemptTokenHolders')} bind:checked={form.exemptTokenHolders} />
				{#each groups as g (g.id)}
					<SwitchRow
						label={t('admin.inactivity.exemptGroup', { name: g.name })}
						checked={form.exemptGroups.includes(g.id)}
						onchange={(on) => toggleGroup(g.id, on)}
					/>
				{/each}
			</fieldset>

			{#if rule}<p class="error" role="alert">{ruleText(rule)}</p>{/if}

			<div class="actions">
				<Button disabled={busy || rule !== null} onclick={runPreview}>
					{t('admin.inactivity.preview.run')}
				</Button>
			</div>

			{#if preview}
				<div class="preview" data-testid="inactivity-preview" aria-live="polite">
					<SectionHeading text={t('admin.inactivity.preview.title')} level={3} />
					{#if stale}<p class="hint">{t('admin.inactivity.preview.stale')}</p>{/if}
					{#each previewLines(preview) as line (line)}<p>{line}</p>{/each}
					{#if preview.accounts.length > 0}
						<ul class="accounts">
							{#each preview.accounts as a (a.userId)}
								<li>
									<div class="who"><strong>{a.username}</strong> <span>{stepLine(a)}</span></div>
									<p class="facts">{accountFacts(a)}</p>
									<Button
										variant="plain"
										disabled={busy}
										onclick={() => exempt(a.userId, true)}
										aria-label={t('admin.inactivity.exemptNamed', { name: a.username })}
									>
										{t('admin.inactivity.exempt')}
									</Button>
								</li>
							{/each}
						</ul>
					{/if}
					{#if preview.exempt.length > 0}
						<details>
							<summary>
								{t('admin.inactivity.preview.exemptList', { count: preview.exempt.length })}
							</summary>
							<ul class="plain">
								{#each preview.exempt as a (a.userId)}<li>
										<strong>{a.username}</strong> · {reasonText(a.reason)}
									</li>{/each}
							</ul>
						</details>
					{/if}
				</div>
			{/if}

			<fieldset disabled={busy} class="switch">
				<legend><SectionHeading text={t('admin.inactivity.apply')} level={3} /></legend>
				<SwitchRow label={t('admin.inactivity.enabled')} bind:checked={form.enabled} />
				{#if draft && draft.enabled && previewed !== draftKey(draft)}
					<p class="hint" data-testid="inactivity-preview-first">{t('admin.inactivity.previewFirst')}</p>
				{/if}
			</fieldset>
			<div class="actions">
				<Button type="submit" variant="primary" wide disabled={!ready} {busy}>
					{t('admin.inactivity.save')}
				</Button>
			</div>
		</form>

		<SectionHeading text={t('admin.inactivity.marked')} />
		{#if view.exemptAccounts.length === 0}
			<p class="hint">{t('admin.inactivity.markedNone')}</p>
		{:else}
			<ul class="plain" data-testid="inactivity-exempt">
				{#each view.exemptAccounts as a (a.userId)}
					<li>
						<strong>{a.username}</strong>
						<Button
							variant="plain"
							disabled={busy}
							onclick={() => exempt(a.userId, false)}
							aria-label={t('admin.inactivity.unexemptNamed', { name: a.username })}
						>
							{t('admin.inactivity.unexempt')}
						</Button>
					</li>
				{/each}
			</ul>
		{/if}
	{/if}
</div>

<AdminConfirmSheet {confirm} />

<style>
	.page {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-3);
	}
	/* The gap and the heading's margin make its 1rem step to the content. */
	.page > :global(.section-heading) {
		margin-bottom: var(--space-1);
	}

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

	/* The legend holds a section heading, whose own margin is the 1rem step to the fields. */
	legend {
		font-weight: 600;
		padding: 0;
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
	/* The gap and the heading's margin make its 1rem step to the content. */
	.preview > :global(.section-heading) {
		margin-bottom: var(--space-2);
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
