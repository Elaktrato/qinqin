<script lang="ts">
	// Server admin → Sign-up (#321; AdminSignup board, #367): who can make an account (a radio list; opening sign-up
	// goes through the confirm sheet with the administrator's re-authentication, admin-reauth.json), the sign-ups
	// waiting for approval, the invite links, and the way to the password rules and sign-in providers.
	//
	// API: <SignupAdmin />
	import { onMount } from 'svelte';
	import type { Registration } from '#lib/api/adminSettings.ts';
	import { useApp } from '#lib/context/context.ts';
	import { t } from '#lib/i18n/index.ts';
	import { RadioList, Row, SectionHeading } from '#lib/ui/index.ts';
	import AdminConfirmSheet from './AdminConfirmSheet.svelte';
	import { AuthSettingsEditor } from './authSettingsEditor.svelte.ts';
	import InvitesAdmin from './InvitesAdmin.svelte';
	import RegistrationsAdmin from './RegistrationsAdmin.svelte';
	import { adminSectionHref } from './sections';
	import { REGISTRATION_CHOICES } from './securityView';

	const app = useApp();
	const editor = new AuthSettingsEditor({ here: () => adminSectionHref('signups'), mfa: () => app.auth.user?.mfa });
	// Redrawn after a change: the waiting list and invites say whether they apply.
	let reload = $state(0);
	onMount(() => void editor.load());

	async function change(value: string): Promise<void> {
		await editor.change({ registration: value as Registration });
		reload++;
	}
</script>

<section aria-labelledby="signup-who">
	<SectionHeading text={t('admin.signups.who')} id="signup-who" />
	{#if editor.error}<p class="error" role="alert">{editor.error}</p>{/if}
	<p class="ok" role="status">{editor.status}</p>
	{#key editor.shown}
		{#if editor.settings}
			<RadioList
				label={t('admin.signups.who')}
				value={editor.settings.registration}
				options={REGISTRATION_CHOICES.map((c) => ({ value: c.value, label: c.label, sub: c.hint }))}
				onchange={(v) => void change(v)}
			/>
		{/if}
	{/key}
</section>

{#key reload}
	<RegistrationsAdmin />
	<InvitesAdmin />
{/key}

<section aria-labelledby="signup-signin">
	<SectionHeading text={t('admin.signups.signIn')} id="signup-signin" />
	<Row label={t('admin.security.passwords')} href={adminSectionHref('security')} />
	<Row label={t('admin.section.signin')} href={adminSectionHref('signin')} />
</section>

<AdminConfirmSheet confirm={editor.confirm} />

<style>
	section {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-2);
		margin-bottom: var(--space-5);
	}
	.ok {
		margin: 0;
	}
	.ok:empty {
		display: none;
	}
	.error {
		margin: 0;
		color: var(--readable-bad);
	}
</style>
