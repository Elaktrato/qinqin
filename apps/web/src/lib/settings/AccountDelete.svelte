<script lang="ts">
	// Settings → Account → Your data → Delete my account (#366, the YourData board): what it removes, and the red
	// text at the bottom that opens the confirmation (the password, a second step when there is one, the typed
	// username; DeleteAccountDialog). Afterwards this device is signed out and its unsent reviews are dropped.
	import { t } from '#lib/i18n/index.ts';
	import { ActionPair, Section } from '#lib/ui/index.ts';
	import { useApp } from '#lib/context/context.ts';
	import DeleteAccountDialog from './DeleteAccountDialog.svelte';

	const app = useApp();
	let deleting = $state(false);
</script>

<Section title={t('settings.account.delete.title')}>
	<p class="hint">{t('settings.account.delete.intro')}</p>
	<ActionPair danger={{ label: t('settings.account.delete.open'), onclick: () => (deleting = true) }} />
</Section>

{#if deleting && app.auth.user}
	<DeleteAccountDialog
		username={app.auth.user.username}
		onclose={() => (deleting = false)}
		ondone={() => {
			deleting = false;
			// The account is gone: its unsent reviews can never be sent.
			if (app.auth.user) app.session?.outbox.clearPending(app.auth.user.id);
			app.auth.logout();
		}}
	/>
{/if}

<style>
	.hint {
		margin: 0;
		color: var(--readable-muted);
	}
</style>
