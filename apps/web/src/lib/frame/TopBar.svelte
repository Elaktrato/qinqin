<script lang="ts">
	// The desktop top bar (v0.11.0 design §8, frame A; #356): the logo (the Home link) on the left, the five places
	// (and any other top-level section) centred as icon-only links with tooltips — the current one in the accent on
	// the soft pill, aria-current="page" — and on the right the same items as the phone: the bell, the workspace
	// flag (a menu of the workspaces in the person's order, #398) and the avatar. No pills at rest, no borders (§5).
	import { t } from '#lib/i18n/index.ts';
	import IconButton from '#lib/ui/IconButton.svelte';
	import AccountMenu from './AccountMenu.svelte';
	import Bell from './Bell.svelte';
	import BrandLink from './BrandLink.svelte';
	import { placeOf, topSections, type FrameSection } from './sections';
	import WorkspaceMenu from './WorkspaceMenu.svelte';

	let { sections, current }: { sections: readonly FrameSection[]; current: string | null } = $props();

	const places = $derived(topSections(sections));
	// A member's page marks its place (Grammar → Study).
	const mark = $derived(placeOf(current, sections));
</script>

<div class="top-bar">
	<BrandLink current={current === 'home'} />

	<nav class="sections" aria-label={t('nav.main')}>
		{#each places as section (section.id)}
			<span class="section" class:current={mark === section.id}>
				<IconButton
					href={section.href}
					label={section.label}
					icon={section.icon}
					size="l"
					aria-current={mark === section.id ? 'page' : undefined}
				/>
			</span>
		{/each}
	</nav>

	<div class="end">
		<Bell placement="below-end" />
		<WorkspaceMenu />
		<AccountMenu />
	</div>
</div>

<style>
	.top-bar {
		display: grid;
		grid-template-columns: 1fr auto 1fr;
		align-items: center;
		gap: var(--space-4);
		min-height: 4rem;
		padding: 0 var(--space-3) 0 var(--space-4);
	}
	.sections {
		display: flex;
		align-items: center;
		gap: var(--space-2);
	}
	.section {
		display: inline-flex;
		border-radius: 50%;
		color: var(--readable-muted);
	}
	.section:hover {
		color: var(--text);
	}
	/* The current place: the accent icon on the soft pill (a shape cue as well as the colour). */
	.section.current {
		background: var(--raised);
		color: var(--reading-accent);
	}
	.end {
		justify-self: end;
		display: flex;
		align-items: center;
		gap: var(--space-1);
	}
	@media (forced-colors: active) {
		.section.current {
			color: Highlight;
			outline: 2px solid Highlight;
		}
	}
</style>
