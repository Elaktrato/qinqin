<script lang="ts">
	// Test harness: two Sections (one with actions) inside a Panel.
	import Panel from '../Panel.svelte';
	import Section from '../Section.svelte';
</script>

<Panel data-testid="panel">
	<Section title="Meanings">
		<p>to study</p>
	</Section>
	<Section title="Characters" level={3}>
		{#snippet actions()}<button type="button">Edit</button>{/snippet}
		<p>学 习</p>
	</Section>
	<Section><p>untitled</p></Section>
</Panel>
