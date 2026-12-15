<script lang="ts">
	// Server admin → Security (#316; AdminSecurity board, #367): Sign-in (two-step for everyone, sign-in codes by email,
	// the sign-in providers, email addresses), Passwords (shortest, longest age, the fixed rules, the common-password
	// list) and Everyone at once (new passwords, signing everyone out: the bulk sheet). A change that lowers a
	// protection or signs people out goes through the confirm sheet with the administrator's re-authentication
	// (admin-reauth.json); who can make an account is in Sign-up.
	//
	// API: <SecurityAdmin />
	import { onMount, tick } from 'svelte';
	import { t } from '#lib/i18n/index.ts';
	import type { BulkResult } from '#lib/api/adminUsers.ts';
	import { useApp } from '#lib/context/context.ts';
	import { InlineChoice, Row, SectionHeading, Select, SwitchRow } from '#lib/ui/index.ts';
	import AdminConfirmSheet from './AdminConfirmSheet.svelte';
	import BulkActionsDialog from './BulkActionsDialog.svelte';
	import { AuthSettingsEditor } from './authSettingsEditor.svelte.ts';
	import { doneText } from './bulkView';
	import { adminSectionHref } from './sections';
	import { EMAIL_CHOICES, maxAgeChoices, minLengthChoices, switchStates } from './securityView';

	const app = useApp();
	const editor = new AuthSettingsEditor({ here: () => adminSectionHref('security'), mfa: () => app.auth.user?.mfa });
	const settings = $derived(editor.settings);
	const switches = $derived(settings ? switchStates(settings) : null);
	let signOutOthers = $state(false);
	let bulkOpen = $state(false);
	let bulkStatus = $state('');
	let everyone = $state<HTMLElement>();

	onMount(() => void editor.load());

	async function closeBulk(result: BulkResult | null): Promise<void> {
		bulkOpen = false;
		if (result) bulkStatus = doneText(result);
		await tick();
		everyone?.querySelector('button')?.focus();
	}
</script>

{#if editor.error}<p class="error" role="alert">{editor.error}</p>{/if}
<p class="ok" role="status">{bulkStatus || editor.status}</p>

{#key editor.shown}
	{#if settings && switches}
		<section aria-labelledby="security-signin">
			<SectionHeading text={t('admin.security.signIn')} id="security-signin" />
			{#if switches.mfa.available}
				<SwitchRow
					label={t('admin.security.requireMfa')}
					sub={settings.mfaEnforced && settings.mfaEnforcedEffective === false
						? t('admin.security.mfaInactive')
						: t('admin.security.requireMfaSub')}
					checked={settings.mfaEnforced}
					disabled={editor.busy}
					onchange={(on) =>
						void editor.change({
							mfaEnforced: on,
							...(on && signOutOthers ? { signOutOthers: true } : {})
						})}
				/>
				{#if !settings.mfaEnforced}
					<SwitchRow label={t('admin.security.signOutOthers')} bind:checked={signOutOthers} />
				{/if}
				<SwitchRow
					label={t('admin.security.allowEmailCode')}
					checked={settings.emailCodeLogin}
					disabled={editor.busy}
					onchange={(on) => void editor.change({ emailCodeLogin: on })}
				/>
			{:else}
				<Row
					label={t('admin.security.requireMfa')}
					sub={switches.mfa.reason}
					href={adminSectionHref('email')}
				/>
			{/if}
			<Row
				label={t('admin.section.signin')}
				sub={t('admin.security.providersSub')}
				href={adminSectionHref('signin')}
			/>
			<InlineChoice
				label={t('admin.security.emailAddresses')}
				value={settings.emailPolicy}
				options={EMAIL_CHOICES.map((c) => ({ value: c.value, label: c.label }))}
				onchange={(v) => void editor.change({ emailPolicy: v as typeof settings.emailPolicy })}
			/>
			<p class="hint">{EMAIL_CHOICES.find((c) => c.value === settings.emailPolicy)?.hint}</p>
		</section>

		<section aria-labelledby="security-passwords">
			<SectionHeading text={t('admin.security.passwords')} id="security-passwords" />
			<Select
				label={t('admin.security.passwords.minLength')}
				value={String(settings.passwordMinLength)}
				options={minLengthChoices(settings.passwordMinLength).map((n) => ({
					value: String(n),
					label: t('admin.security.passwords.characters', { count: n })
				}))}
				disabled={editor.busy}
				onchange={(e) => void editor.change({ passwordMinLength: Number(e.currentTarget.value) })}
			/>
			<Select
				label={t('admin.security.passwords.maxAge')}
				value={String(settings.passwordMaxAgeDays)}
				options={maxAgeChoices(settings.passwordMaxAgeDays).map((d) => ({
					value: String(d),
					label:
						d === 0
							? t('admin.security.passwords.maxAgeOff')
							: t('admin.security.passwords.days', { count: d })
				}))}
				disabled={editor.busy}
				onchange={(e) => void editor.change({ passwordMaxAgeDays: Number(e.currentTarget.value) })}
			/>
			<Row label={t('admin.security.passwords.mustHave')} sub={t('admin.security.passwords.fixed')} />
			<Row
				label={t('admin.security.passwords.common')}
				sub={settings.commonPasswords?.installed
					? t('admin.security.passwords.commonOn', { count: settings.commonPasswords.entries })
					: t('admin.security.passwords.commonOff')}
			/>
		</section>
	{/if}
{/key}

<section aria-labelledby="security-everyone" bind:this={everyone}>
	<SectionHeading text={t('admin.bulk.everyone.heading')} id="security-everyone" />
	<Row label={t('admin.bulk.everyone.open')} sub={t('admin.bulk.everyone.text')} onclick={() => (bulkOpen = true)} />
</section>
{#if bulkOpen}<BulkActionsDialog scope={{ all: true }} here={adminSectionHref('security')} onclose={closeBulk} />{/if}

<Row label={t('admin.security.openLog')} href={adminSectionHref('audit')} />

<AdminConfirmSheet confirm={editor.confirm} />

<style>
	section {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-2);
		margin-bottom: var(--space-5);
	}
	.hint {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.error {
		margin: 0;
		color: var(--readable-bad);
	}
	.ok {
		margin: 0;
	}
	.ok:empty {
		display: none;
	}
</style>
