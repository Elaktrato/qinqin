<script lang="ts">
	// A face stack (v0.11.0 design §9; Community, groups, challenges): up to `max` small faces overlapping, each ringed
	// in the page colour, then "+n" for the rest. One image whose name the caller gives in words ("Mei, Jonas and 3
	// others"); the faces themselves are decoration.
	//
	// API: <FaceStack people label max? />
	//   people  { name, picture? }[] (picture: a URL ready to show, as for Face)
	//   label   the accessible name
	//   max     faces drawn (default 4)
	import Face from './Face.svelte';

	let {
		people,
		label,
		max = 4
	}: { people: { name: string; picture?: string | null }[]; label: string; max?: number } = $props();

	const shown = $derived(people.slice(0, max));
	const more = $derived(Math.max(0, people.length - shown.length));
</script>

<span class="face-stack" role="img" aria-label={label}>
	{#each shown as person, i (i)}<span class="slot">
			<Face name={person.name} picture={person.picture ?? null} size="xs" />
		</span>{/each}
	{#if more > 0}<span class="slot more" aria-hidden="true">+{more}</span>{/if}
</span>

<style>
	.face-stack {
		display: inline-flex;
		align-items: center;
		padding-inline-start: 0.375rem;
	}
	.slot {
		display: inline-flex;
		margin-inline-start: -0.375rem;
		border-radius: 50%;
		box-shadow: 0 0 0 2px var(--panel);
	}
	.more {
		box-sizing: border-box;
		align-items: center;
		justify-content: center;
		min-width: 1.625rem;
		height: 1.625rem;
		padding: 0 0.25rem;
		border-radius: 0.8125rem;
		background: var(--raised);
		color: var(--readable-muted);
		font-size: 0.6875rem;
		font-weight: var(--weight-heavy);
	}
</style>
