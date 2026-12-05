<script lang="ts">
	import { tick } from 'svelte';
	import { t } from '#lib/i18n/index.ts';
	import { Field } from '#lib/ui/index.ts';
	import { existingApp } from '#lib/context/context.ts';
	import PasskeyConfirm from '#lib/account/PasskeyConfirm.svelte';
	import { reauthCodeLabel } from './reauth';

	// The acting administrator's own password and, when asked for, their
	// authenticator or recovery code (a recovery code when the second step is
	// a passkey alone): one set of fields for every destructive admin action.
	// An administrator with a passkey can confirm with it instead (#330 review
	// accounts-1): the confirmation lands in `passkey` and the enclosing form
	// is submitted, so the parent sends reauthBody(…, passkey). The parent owns
	// the values and calls focusField().
	//
	// Both are Field underlines (#106); the code keeps its one-time-code
	// autofill and no autocapitalisation.
	let {
		password = $bindable(''),
		code = $bindable(''),
		passkey = $bindable(''),
		needsCode,
		offerPasskey = true,
		passwordLabel = t('admin.reauth.ownPassword')
	}: { password?: string; code?: string; passkey?: string; needsCode: boolean; offerPasskey?: boolean; passwordLabel?: string } = $props();

	const app = existingApp();
	let root = $state<HTMLDivElement | undefined>(undefined);
	let passwordInput = $state<HTMLInputElement | undefined>(undefined);
	let codeInput = $state<HTMLInputElement | undefined>(undefined);

	export function focusField(which: 'password' | 'code'): void {
		(which === 'code' && codeInput ? codeInput : passwordInput)?.focus();
	}

	async function confirmed(confirmation: string): Promise<void> {
		passkey = confirmation;
		await tick();
		root?.closest('form')?.requestSubmit();
	}
</script>

<div class="reauth" bind:this={root}>
	<Field
		label={passwordLabel}
		type="password"
		autocomplete="current-password"
		bind:value={password}
		bind:element={passwordInput}
	/>
	{#if needsCode}
		<Field
			label={t(reauthCodeLabel(app?.auth.user?.mfa))}
			autocomplete="one-time-code"
			spellcheck="false"
			autocapitalize="off"
			bind:value={code}
			bind:element={codeInput}
		/>
	{/if}
	{#if offerPasskey}<PasskeyConfirm onconfirmed={confirmed} />{/if}
</div>

<style>
	.reauth {
		display: grid;
		gap: var(--space-3);
		margin-top: var(--space-3);
	}
</style>
