<script lang="ts">
	// A step on the course stream (v0.11.0 design §7; Course board): a round mark on the CourseStream with the step's
	// name under it. Five looks: done (a --good fill with a tick), current (a larger accent fill with a play mark and a
	// soft ring; the name in the accent), open (an outline ring with the step's icon), locked (an outline ring with a
	// lock, the name muted) and test (an outline ring with the test mark). A link while it can be opened; its
	// accessible name says the state in words ("Grammar: 了, done"), never the colour alone.
	//
	// API: <StreamStep label state stateLabel href? icon? />
	//   state       'done' | 'current' | 'open' | 'locked' | 'test'
	//   stateLabel  the state in words for the accessible name
	//   icon        an open step's icon (default 'play')
	import Icon from './Icon.svelte';
	import type { IconName } from './icons/lucide';

	type State = 'done' | 'current' | 'open' | 'locked' | 'test';
	let {
		label,
		state,
		stateLabel,
		href,
		icon = 'play'
	}: { label: string; state: State; stateLabel: string; href?: string | null; icon?: IconName } = $props();

	const mark: IconName = $derived(
		state === 'done'
			? 'check'
			: state === 'current'
				? 'play'
				: state === 'locked'
					? 'lock'
					: state === 'test'
						? 'test'
						: icon
	);
	const name = $derived(`${label}, ${stateLabel}`);
</script>

{#snippet body()}
	<span class="dot" aria-hidden="true"><Icon name={mark} size={state === 'current' ? 26 : 22} /></span>
	<span class="label" aria-hidden="true">{label}</span>
{/snippet}

{#if href}
	<a class="stream-step {state}" {href} aria-label={name} aria-current={state === 'current' ? 'step' : undefined}>
		{@render body()}
	</a>
{:else}
	<span class="stream-step {state}" role="img" aria-label={name}>{@render body()}</span>
{/if}

<style>
	/* As wide as its name (up to the label's limit), whatever room the path leaves at its side: a step at the
	   path's right edge would otherwise squeeze its name to the room left of that edge ("Gramma / tik", #489). */
	.stream-step {
		display: inline-flex;
		flex-direction: column;
		align-items: center;
		gap: var(--space-1);
		width: max-content;
		min-width: var(--hit);
		color: var(--text);
		text-decoration: none;
	}
	a.stream-step:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
		border-radius: var(--radius);
	}
	.dot {
		display: grid;
		place-items: center;
		width: 3.25rem;
		height: 3.25rem;
		border-radius: 50%;
		border: var(--outline-width) solid var(--line);
		background: var(--panel);
		color: var(--accent);
	}
	.done .dot {
		border-color: var(--good);
		background: var(--good);
		color: var(--on-accent);
	}
	.current .dot {
		width: 4.25rem;
		height: 4.25rem;
		border-color: var(--accent);
		background: var(--accent);
		color: var(--on-accent);
		outline: 6px solid var(--accent-14);
	}
	.locked .dot {
		color: var(--readable-muted);
	}
	/* The name is centred under the mark and may be wider than it, up to about the room between two steps
	   (stream.ts STREAM_STEP, 104 px), so names never meet. It breaks between words; a word that still does not fit
	   is hyphenated in the interface language (the page's lang), and only a word longer than the whole line breaks
	   anywhere (#489). */
	.label {
		max-width: 6.5rem;
		font-size: var(--font-size-s);
		font-weight: var(--weight-bold);
		text-align: center;
		overflow-wrap: break-word;
		hyphens: auto;
	}
	.current .label {
		color: var(--reading-accent);
	}
	.locked .label {
		color: var(--readable-muted);
	}
	a.stream-step:hover .label {
		text-decoration: underline;
		text-underline-offset: 0.2em;
	}
	@media (forced-colors: active) {
		.dot {
			border-color: CanvasText;
		}
	}
</style>
