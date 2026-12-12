<script lang="ts">
	// The `?` overlay (#306): a bottom sheet (ui/Sheet: a modal dialog, focus moves in and returns, Escape,
	// the close button or a drag down closes it) listing the shortcuts of the scopes the current screen
	// entered, then the ones that work everywhere, each with the learner's own keys, and a link to
	// Settings → Keyboard. The root layout opens it on `?` and from the account menu.
	import { t } from '#lib/i18n/index.ts';
	import Sheet from '#lib/ui/Sheet.svelte';
	import ShortcutKeys from './ShortcutKeys.svelte';
	import { SHORTCUTS, scopeDef, type ScopeId } from './registry';
	import type { ShortcutStore } from './store.svelte';

	let { store }: { store: ShortcutStore } = $props();
	const uid = $props.id();

	const sections = $derived(
		([...store.activeScopes, 'global'] as ScopeId[]).map((id) => ({
			id,
			label: scopeDef(id).label(),
			items: SHORTCUTS.filter((s) => s.scope === id)
		}))
	);
</script>

<!-- Focus starts on the heading: on the close button its tooltip would take the first Escape. -->
<Sheet bind:open={store.overlayOpen} label={t('app.shortcuts.title')} initialFocus="[data-overlay-heading]">
	<div class="overlay" data-testid="shortcuts-overlay">
		<h2 tabindex="-1" data-overlay-heading>{t('app.shortcuts.title')}</h2>
		{#each sections as section (section.id)}
			<section aria-labelledby="{uid}-{section.id}" data-scope={section.id}>
				<h3 id="{uid}-{section.id}">{section.label}</h3>
				<ul>
					{#each section.items as item (item.id)}
						<li data-shortcut={item.id}>
							<span class="label">{item.label()}</span>
							<ShortcutKeys def={item} keys={store.keysOf(item.id)} />
						</li>
					{/each}
				</ul>
			</section>
		{/each}
		<p class="change">
			<a href="/settings?tab=keyboard" onclick={() => (store.overlayOpen = false)}>{t('app.shortcuts.change')}</a>
		</p>
	</div>
</Sheet>

<style>
	.overlay {
		display: grid;
		gap: var(--space-4);
		padding: 0 var(--space-4) var(--space-4);
	}
	h2 {
		margin: 0;
		font-size: var(--font-size-l);
	}
	h3 {
		margin: 0 0 var(--space-2);
		font-size: var(--font-size-m);
	}
	ul {
		display: grid;
		gap: var(--space-2);
		margin: 0;
		padding: 0;
		list-style: none;
	}
	li {
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		justify-content: space-between;
		gap: var(--space-1) var(--space-3);
		padding-block: var(--space-1);
		border-bottom: 1px solid var(--hair);
	}
	.label {
		min-width: 0;
		overflow-wrap: anywhere;
	}
	.change {
		margin: 0;
	}
</style>
