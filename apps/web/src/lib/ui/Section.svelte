<script lang="ts">
	// A titled group without a box (design §5: "no boxes"): the upper-case section heading (SectionHeading, v0.11.0
	// design §5) with its 1px rule, then the content; sections are separated by space and that rule. A region named
	// by its heading; untitled Sections are plain groups with a --hair line above the next one.
	//
	// API: <Section title? level? actions? headingId? focusable? group?>content</Section>
	//   title      the heading (t(…)); sentence case in the catalogue, shown upper case
	//   level      the heading level 2 (default) | 3 | 4 — follow the page outline
	//   actions    a snippet shown at the heading's end (plain or IconButtons)
	//   headingId  the heading's id (else generated); a page may focus it
	//   focusable  the heading takes script focus (tabindex="-1"), for a view change
	//   group      a named group (role="group") instead of a region, for a list of links beside the page's own
	//              sections (Settings' list): its names may repeat a section's without two landmarks sharing a name
	import type { Snippet } from 'svelte';
	import SectionHeading from './SectionHeading.svelte';

	let {
		title,
		level = 2,
		actions,
		headingId,
		focusable = false,
		group = false,
		children
	}: {
		title?: string;
		level?: 2 | 3 | 4;
		actions?: Snippet;
		headingId?: string;
		focusable?: boolean;
		group?: boolean;
		children: Snippet;
	} = $props();

	const uid = $props.id();
</script>

<svelte:element
	this={group ? 'div' : 'section'}
	role={group ? 'group' : undefined}
	class="section qq-section"
	class:untitled={!title}
	aria-labelledby={title ? (headingId ?? `${uid}-h`) : undefined}
>
	{#if title}
		<SectionHeading text={title} {level} id={headingId ?? `${uid}-h`} {focusable} {actions} />
	{:else if actions}
		<div class="head">{@render actions()}</div>
	{/if}
	{@render children()}
</svelte:element>

<style>
	.section {
		padding-block: 0 var(--space-4);
	}
	/* Untitled sections keep the hairline between them (separate instances: global). */
	:global(.qq-section.untitled + .qq-section.untitled) {
		border-top: 1px solid var(--hair);
		padding-top: var(--space-4);
	}
	.head {
		display: flex;
		justify-content: flex-end;
		gap: var(--space-1);
		margin-bottom: var(--space-2);
	}
</style>
