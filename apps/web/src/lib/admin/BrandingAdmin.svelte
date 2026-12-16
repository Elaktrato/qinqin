<script lang="ts">
	// Settings -> Admin -> Branding (#339, docs/contracts/branding/): the server's own name, accent colour and logo
	// (the sign-in page, the mails and the browser tab show them next to qinqin), and whether every account must
	// accept the terms of use. The legal pages themselves are edited below (LegalPagesAdmin).
	//
	// API: <BrandingAdmin />
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import {
		getAdminBranding,
		patchAdminBranding,
		removeLogo,
		uploadLogo,
		type AdminBranding,
		type BrandingPatch
	} from '#lib/api/branding.ts';
	import BrandLogo from '#lib/branding/BrandLogo.svelte';
	import { useApp } from '#lib/context/context.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Field, Section, SwitchRow } from '#lib/ui/index.ts';
	import { ACCENT_EXAMPLE, MAX_NAME, accentProblem, length, nameProblem } from './brandingView';
	import LegalPagesAdmin from './LegalPagesAdmin.svelte';

	const app = useApp();
	let current = $state<AdminBranding | null>(null);
	let name = $state('');
	let accent = $state('');
	let required = $state(false);
	let error = $state('');
	let notice = $state('');
	let busy = $state(false);

	const problem = $derived(nameProblem(name) || accentProblem(accent));
	const termsReady = $derived(current !== null && current.pages.includes('terms') && current.termsVersion > 0);

	function adopt(b: AdminBranding, form = true): void {
		current = b;
		required = b.termsRequired;
		if (form) {
			name = b.name;
			accent = b.accentColor;
		}
		// The sign-in page, the menu and the tab follow at once.
		app.branding.adopt(b);
	}

	async function run(action: () => Promise<AdminBranding>, done: string, form = true): Promise<void> {
		busy = true;
		notice = '';
		try {
			adopt(await action(), form);
			error = '';
			notice = done;
		} catch (err) {
			error = errorText(err, t('admin.branding.saveError'));
			if (current) required = current.termsRequired;
		} finally {
			busy = false;
		}
	}

	onMount(async () => {
		try {
			adopt(await getAdminBranding());
		} catch (err) {
			error = errorText(err, t('admin.branding.loadError'));
		}
	});

	function saveLook(e: SubmitEvent): void {
		e.preventDefault();
		if (problem !== '') return;
		const patch: BrandingPatch = { name: name.trim(), accentColor: accent.trim().toLowerCase() };
		void run(() => patchAdminBranding(patch), t('admin.branding.saved'));
	}

	function pickLogo(e: Event): void {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		input.value = '';
		if (file) void run(() => uploadLogo(file), t('admin.branding.logoSaved'), false);
	}
</script>

<Section title={t('admin.branding.lookTitle')}>
	<p class="hint">{t('admin.branding.lookIntro')}</p>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	{#if current}
		<form onsubmit={saveLook}>
			<Field
				label={t('admin.branding.name')}
				bind:value={name}
				hint={t('admin.branding.nameHint', { count: length(name.trim()), max: MAX_NAME })}
				error={nameProblem(name) || undefined}
			/>
			<div class="accent">
				<Field
					label={t('admin.branding.accent')}
					bind:value={accent}
					placeholder={ACCENT_EXAMPLE}
					hint={t('admin.branding.accentHint', { example: ACCENT_EXAMPLE })}
					error={accentProblem(accent) || undefined}
				/>
				{#if accentProblem(accent) === '' && accent.trim() !== ''}
					<span class="swatch" style:background={accent.trim()} aria-hidden="true"></span>
				{/if}
			</div>
			<div class="actions">
				<Button type="submit" variant="filled" disabled={busy || problem !== ''}>
					{t('admin.branding.save')}
				</Button>
			</div>
		</form>

		<div class="logo">
			<h3>{t('admin.branding.logo')}</h3>
			{#if current.logoUrl}
				<BrandLogo path={current.logoUrl} alt={t('admin.branding.logoAlt')} size={96} />
			{:else}
				<p class="hint">{t('admin.branding.noLogo')}</p>
			{/if}
			<p class="hint">{t('admin.branding.logoHint')}</p>
			<div class="actions">
				<label class="file">
					<span>{current.logoUrl ? t('admin.branding.logoReplace') : t('admin.branding.logoChoose')}</span>
					<input type="file" accept="image/jpeg,image/png,image/webp" disabled={busy} onchange={pickLogo} />
				</label>
				{#if current.logoUrl}
					<Button
						variant="plain"
						tone="danger"
						disabled={busy}
						onclick={() => void run(removeLogo, t('admin.branding.logoRemoved'), false)}
					>
						{t('admin.branding.logoRemove')}
					</Button>
				{/if}
			</div>
		</div>
		{#if notice}<p role="status" class="hint">{notice}</p>{/if}
	{/if}
</Section>

{#if current}
	<Section title={t('admin.branding.termsTitle')}>
		<SwitchRow
			label={t('admin.branding.termsRequired')}
			sub={termsReady ? t('admin.branding.termsRequiredHint') : t('admin.branding.termsNeedText')}
			bind:checked={required}
			disabled={busy || (!termsReady && !current.termsRequired)}
			onchange={(on) =>
				void run(
					() => patchAdminBranding({ termsRequired: on }),
					on ? t('admin.branding.termsOn') : t('admin.branding.termsOff'),
					false
				)}
		/>
	</Section>

	<LegalPagesAdmin pages={current.legalPages} onsaved={(b) => adopt(b, false)} />
{/if}

<style>
	form {
		display: grid;
		gap: var(--space-3);
		max-width: 40rem;
	}
	.accent {
		display: flex;
		align-items: center;
		gap: var(--space-3);
	}
	.accent > :global(:first-child) {
		flex: 1;
	}
	.swatch {
		flex: none;
		width: 2rem;
		height: 2rem;
		border-radius: var(--radius);
		border: 1px solid var(--line);
	}
	.logo {
		display: grid;
		gap: var(--space-2);
		margin-top: var(--space-5);
	}
	.logo h3 {
		margin: 0;
		font-size: var(--font-size-m);
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2);
	}
	.file {
		display: inline-flex;
		align-items: center;
		min-height: var(--hit);
		padding: 0 var(--space-4);
		border: 1px solid var(--line);
		border-radius: var(--radius);
		font-weight: var(--weight-heavy);
		cursor: pointer;
	}
	.file input {
		position: absolute;
		width: 1px;
		height: 1px;
		opacity: 0;
	}
	.file:focus-within {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	.hint {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.error {
		color: var(--readable-bad);
	}
</style>
