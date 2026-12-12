<script lang="ts">
	// A ChatThread with a rich body (a message whose words are buttons) and a note (#362).
	import ChatThread from '../ChatThread.svelte';
	let { block = false }: { block?: boolean } = $props();
</script>

<ChatThread
	{block}
	label="Talk"
	messages={[
		{ id: 1, who: 'Partner', mine: false, text: '你好！', lang: 'zh-Hans' },
		{
			id: 2,
			who: 'You',
			mine: true,
			text: '我想买三斤苹果。',
			lang: 'zh-Hans',
			note: 'Good. 斤 is just right here.',
			noteTone: 'good'
		}
	]}
>
	{#snippet body(m)}
		{#if m.id === 1}<button type="button" class="word">你好</button>！{:else}{m.text}{/if}
	{/snippet}
</ChatThread>
