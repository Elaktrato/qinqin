<script lang="ts">
	import { t } from '#lib/i18n/index.ts';
	import Button from '#lib/ui/Button.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import { signOutAndDelete, staySignedIn } from './signOut';
	import { logoutTitle, unsentText } from './logoutFlow';
	import { useApp } from '#lib/context/context.ts';

	const app = useApp();

	// Shown by the root layout while app.logoutPrompt holds a count: sign-out
	// found reviews that could not be sent. Stay signed in is the default
	// (focused first, the one primary); Escape stays too. Signing out anyway
	// is red text (#366, the SignOutUnsent board; design §5).
</script>

<Dialog
	open
	title={logoutTitle(app.logoutKinds)}
	description={unsentText(app.logoutPrompt ?? 0, app.logoutKinds)}
	initialFocus=".stay"
	onclose={() => staySignedIn(app)}
>
	{#snippet actions()}
		<Button variant="plain" tone="danger" onclick={() => signOutAndDelete(app)}>
			{t('account.logout.delete')}
		</Button>
		<Button variant="primary" class="stay" onclick={() => staySignedIn(app)}>{t('account.logout.stay')}</Button>
	{/snippet}
</Dialog>
