<script lang="ts">
	// The Study all button (v0.11.0 design §7, Main and Study boards; #358): the filled accent action that opens the
	// study sheet, with a faint koi pond swimming inside its own fill (KoiField tone="on-accent": very low contrast,
	// never behind another control). The view's one primary.
	//   home  52px, radius 18: the play icon, the label and the count at the end (Home, beside the quick icons)
	//   hub   76px, radius 22: a 19px label over a sub line ("48 cards · 6 drills"), the logo faint in the corner
	//         (the Study place)
	// The koi follow the person's water switches: `koi` false leaves them out, `still` keeps them still.
	//
	// API: <StudyAllButton label onclick size? count? sub? name? koi? still? disabled? logo? />
	//   count  the short count at the end (home), e.g. "64"
	//   sub    the line under the label (hub)
	//   name   the accessible name when the visible text needs words ("Study all, 64 cards")
	//   logo   hub: the app logo's outline (an SVG path in a 1080 box; lib/ui does not import the app's assets)
	import Icon from './Icon.svelte';
	import KoiField from './KoiField.svelte';

	let {
		label,
		onclick,
		size = 'home',
		count,
		sub,
		name,
		koi = true,
		still = false,
		disabled = false,
		logo
	}: {
		label: string;
		onclick: (e: MouseEvent) => void;
		size?: 'home' | 'hub';
		count?: string;
		sub?: string;
		name?: string;
		koi?: boolean;
		still?: boolean;
		disabled?: boolean;
		logo?: string;
	} = $props();
</script>

<button type="button" class="study-all {size}" aria-label={name} {disabled} {onclick}>
	{#if koi}<KoiField
			seed={3}
			count={size === 'hub' ? 3 : 2}
			height={size === 'hub' ? 76 : 52}
			tone="on-accent"
			{still}
		/>{/if}
	{#if size === 'hub' && logo}
		<svg class="logo" viewBox="0 0 1080 1080" aria-hidden="true" focusable="false"><path d={logo} /></svg>
	{/if}
	<span class="play"><Icon name="play" size={size === 'hub' ? 26 : 24} /></span>
	{#if size === 'hub'}
		<span class="text">
			<span class="label">{label}</span>
			{#if sub}<span class="sub">{sub}</span>{/if}
		</span>
	{:else}
		<span class="label">{label}</span>
		{#if count}<span class="count">{count}</span>{/if}
	{/if}
</button>

<style>
	.study-all {
		position: relative;
		isolation: isolate;
		overflow: hidden;
		box-sizing: border-box;
		display: flex;
		align-items: center;
		gap: var(--space-3);
		width: 100%;
		min-height: var(--control-primary);
		padding: 0 var(--space-4);
		border: 0;
		border-radius: var(--radius-button);
		background: var(--accent);
		color: var(--on-accent);
		font: inherit;
		text-align: start;
		cursor: pointer;
	}
	.study-all:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	.study-all:disabled {
		cursor: not-allowed;
		background: var(--raised);
		color: var(--readable-muted);
	}
	.study-all:disabled :global(.koi-field),
	.study-all:disabled .logo {
		display: none;
	}
	.hub {
		min-height: calc(var(--control-primary) + var(--space-5));
		padding: 0 var(--space-4);
		border-radius: var(--radius-sheet);
	}
	.play {
		display: flex;
		flex: none;
	}
	.label {
		flex: 1;
		min-width: 0;
		font-size: var(--font-size-m);
		font-weight: var(--weight-bold);
	}
	.home .label {
		white-space: nowrap;
	}
	.count {
		flex: none;
		font-size: var(--font-size-s);
		font-weight: var(--weight-strong);
		font-variant-numeric: tabular-nums;
	}
	.text {
		display: flex;
		flex-direction: column;
		gap: calc(var(--space-1) / 4);
		min-width: 0;
	}
	.hub .label {
		font-size: var(--font-size-l);
		font-weight: var(--weight-heavy);
	}
	.sub {
		font-size: var(--font-size-s);
	}
	.logo {
		position: absolute;
		z-index: -1;
		inset-block-start: -2.375rem;
		inset-inline-end: -1.875rem;
		width: 9.375rem;
		height: 9.375rem;
		fill: currentColor;
		opacity: 0.16;
		pointer-events: none;
	}
	@media (forced-colors: active) {
		.study-all {
			border: 1px solid ButtonText;
		}
		.logo {
			display: none;
		}
	}
</style>
