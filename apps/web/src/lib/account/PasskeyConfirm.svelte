<script lang="ts">
	import { errorText } from '#lib/api/apiErrors.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button } from '#lib/ui/index.ts';
	import { existingApp } from '#lib/context/context.ts';
	import { browserPasskeys, PasskeyCancelled, passkeyConfirm } from './passkeyFlow';
	import { passkeysSupported } from './webauthn';
	// Outside an app context (a dialog rendered alone in a test) it shows nothing.
	const app = existingApp();

	// "Confirm with a passkey instead" (#156): one of the account's passkeys
	// replaces the password (and code) of a sensitive change. Shown only when
	// the account has a passkey and this browser can use it.
	let {
		onconfirmed,
		disabled = false
	}: { onconfirmed: (confirmation: string) => void | Promise<void>; disabled?: boolean } = $props();

	let busy = $state(false);
	let error = $state('');
	const shown = $derived(
		(app?.auth.user?.mfa?.passkeys ?? 0) > 0 &&
			passkeysSupported(typeof window === 'undefined' ? undefined : window)
	);

	async function confirm() {
		const deps = browserPasskeys(window);
		if (busy || !deps) return;
		busy = true;
		error = '';
		try {
			await onconfirmed(await passkeyConfirm(deps));
		} catch (err) {
			error =
				err instanceof PasskeyCancelled
					? t('account.passkeys.cancelled')
					: errorText(err, t('account.passkeys.confirmFailed'));
		} finally {
			busy = false;
		}
	}
</script>

{#if shown}
	<p class="hint">
		<Button variant="plain" disabled={disabled || busy} onclick={confirm}>
			{t('account.passkeys.confirmInstead')}
		</Button>
	</p>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
{/if}
