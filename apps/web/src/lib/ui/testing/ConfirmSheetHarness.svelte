<script lang="ts">
	// ConfirmSheet with content of its own (#367): a field to type a name into, which keeps the action off until it matches.
	import ConfirmSheet from '../ConfirmSheet.svelte';
	import Field from '../Field.svelte';
	import type { ReauthOffer, ReauthProof } from '../reauth';

	let { offer = null, onconfirm }: { offer?: ReauthOffer | null; onconfirm: (proof: ReauthProof | null) => void } =
		$props();
	let typed = $state('');
</script>

<ConfirmSheet open title="Delete jonas?" confirmLabel="Delete" {offer} canConfirm={typed === 'jonas'} {onconfirm}>
	<p>3 workspaces go.</p>
	<Field label="Type jonas to confirm" bind:value={typed} />
</ConfirmSheet>
