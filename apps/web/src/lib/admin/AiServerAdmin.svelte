<script lang="ts">
	// Settings → Admin → AI, the AI this server provides (#342): its key, then the monthly budgets and the spending,
	// which reload when the key changes.
	import AiBudgetsAdmin from './AiBudgetsAdmin.svelte';
	import AiServerKeyAdmin from './AiServerKeyAdmin.svelte';

	let budgets = $state<AiBudgetsAdmin | null>(null);
</script>

<AiServerKeyAdmin onchange={() => void budgets?.load()} />
<AiBudgetsAdmin bind:this={budgets} />
