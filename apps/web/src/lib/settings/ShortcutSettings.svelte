<script lang="ts">
	// Settings → Keyboard (#306): every shortcut by scope with the learner's keys. Change makes its button
	// listen for the next key (Escape or leaving it cancels); the store refuses a reserved key or a clash
	// (naming the other shortcut) and saves the rest to the user-global row `shortcuts`
	// (docs/contracts/shortcuts/). Reset puts one shortcut back to its defaults, Reset all every one.
	// Fixed shortcuts (widget conventions) are listed but can't be changed.
	import { t } from '#lib/i18n/index.ts';
	import { useApp } from '#lib/context/context.ts';
	import { learnerKeys } from '#lib/shortcuts/bindings.ts';
	import { keyOfEvent, RESERVED_PRESS } from '#lib/shortcuts/keys.ts';
	import { fieldKeyLabel, keyLabel, pressLabel } from '#lib/shortcuts/labels.ts';
	import { SCOPES, SHORTCUTS, shortcutDef, type ShortcutDef } from '#lib/shortcuts/registry.ts';
	import ShortcutKeys from '#lib/shortcuts/ShortcutKeys.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Section from '#lib/ui/Section.svelte';

	const store = useApp().shortcuts;
	const uid = $props.id();
	let listening = $state<string | null>(null);
	let busy = $state(false);
	let status = $state('');
	let error = $state('');

	const changed = $derived(learnerKeys(store.row));
	const anyChanged = $derived(SHORTCUTS.some((s) => isChanged(s)));
	/** The scopes open at the start: a card session's own keys, and any scope with a key of the person's. */
	const OPEN_SCOPES = new Set(['global', 'study', 'study.flip', 'study.grade']);
	function openAtStart(section: { scope: { id: string }; items: { id: string }[] }): boolean {
		return OPEN_SCOPES.has(section.scope.id) || section.items.some((item) => Object.hasOwn(changed, item.id));
	}
	const sections = $derived(SCOPES.map((scope) => ({ scope, items: SHORTCUTS.filter((s) => s.scope === scope.id) })));
	// A fine pointer usually comes with a keyboard; a touch-only device can't press a key to listen for.
	const touchOnly = typeof matchMedia === 'function' && !matchMedia('(any-pointer: fine)').matches;

	function isChanged(def: ShortcutDef): boolean {
		const keys = store.keysOf(def.id);
		return keys.length !== def.keys.length || keys.some((k, i) => k !== def.keys[i]);
	}

	function keysText(keys: readonly string[]): string {
		return keys.map((k) => keyLabel(k).text).join(` ${t('app.shortcuts.or')} `);
	}

	function start(def: ShortcutDef, event: MouseEvent): void {
		if (busy) return;
		// The listening button's own Space/Enter click (detail 0) is not a second press.
		if (listening === def.id) {
			if (event.detail > 0) listening = null;
			return;
		}
		error = '';
		status = '';
		listening = def.id;
	}

	async function capture(def: ShortcutDef, event: KeyboardEvent): Promise<void> {
		if (listening !== def.id || busy) return;
		// Tab leaves the button (and so cancels); every other key is the answer.
		if (event.key === 'Tab' && !event.ctrlKey && !event.metaKey && !event.altKey) return;
		event.preventDefault();
		event.stopPropagation();
		if (event.key === 'Escape' && !event.altKey) {
			listening = null;
			return;
		}
		const key = keyOfEvent(event);
		if (key === null) return;
		busy = true;
		try {
			const result = await store.remap(def.id, key);
			if (result.ok) {
				listening = null;
				status = t('settings.keyboard.saved', { action: def.label(), key: keysText(store.keysOf(def.id)) });
			} else if (result.reason === 'clash') {
				error = t('settings.keyboard.clash', {
					key: keyLabel(key).text,
					other: shortcutDef(result.other ?? '')?.label() ?? ''
				});
			} else if (result.reason === 'reserved') {
				error = t('settings.keyboard.reserved', {
					key: key === RESERVED_PRESS ? pressLabel(event) : keyLabel(key).text
				});
			} else {
				error = t('settings.keyboard.saveFailed');
			}
		} catch {
			error = t('settings.keyboard.saveFailed');
		} finally {
			busy = false;
		}
	}

	async function reset(def: ShortcutDef | null): Promise<void> {
		if (busy) return;
		busy = true;
		error = '';
		status = '';
		listening = null;
		try {
			await store.reset(def?.id ?? null);
			status = def
				? t('settings.keyboard.resetDone', { action: def.label() })
				: t('settings.keyboard.resetAllDone');
		} catch {
			error = t('settings.keyboard.saveFailed');
		} finally {
			busy = false;
		}
	}
</script>

<!-- Settings → Keyboard and lookup (#366, the SettingsShortcuts and KeyRebind boards): the keys by place as rows,
     each changed in place (press the new key; a clash or a key the browser keeps is said), Reset all as quiet text. -->
<Section title={t('app.shortcuts.title')}>
	<p class="note">{t('settings.keyboard.intro')}</p>
	{#if touchOnly && !store.keyboardSeen}<p class="note">{t('settings.keyboard.needsKeyboard')}</p>{/if}
	{#each sections as section (section.scope.id)}
		<!-- The keys of a card session are open; the rest (tone cards, word tiles, choices, Reader, Video) fold, unless
		     one of their keys was changed, so the screen starts short. -->
		<details class="scope" data-scope={section.scope.id} open={openAtStart(section)}>
			<summary><h3 id="{uid}-{section.scope.id}">{section.scope.label()}</h3></summary>
			<ul>
				{#each section.items as item (item.id)}
					{@const fieldKey = item.hold ? null : fieldKeyLabel(item, store.keysOf(item.id))}
					<li data-shortcut={item.id}>
						<div class="what">
							<span class="label">{item.label()}</span>
							<ShortcutKeys def={item} keys={store.keysOf(item.id)} field={false} />
							{#if fieldKey}<span class="field">
									{t('app.shortcuts.inField', { key: fieldKey.text })}
								</span>{/if}
							{#if !item.fixed && isChanged(item)}<span class="default">
									{t('settings.keyboard.default', { keys: keysText(item.keys) })}
								</span>{/if}
						</div>
						<div class="actions">
							{#if item.fixed}
								<span class="note">{t('settings.keyboard.fixed')}</span>
							{:else}
								<Button
									variant={listening === item.id ? 'filled' : 'plain'}
									aria-label={listening === item.id
										? t('settings.keyboard.listeningLabel', { action: item.label() })
										: t('settings.keyboard.changeLabel', { action: item.label() })}
									aria-pressed={listening === item.id ? 'true' : 'false'}
									data-testid="shortcut-change"
									onclick={(e: MouseEvent) => start(item, e)}
									onkeydown={(e: KeyboardEvent) => void capture(item, e)}
									onblur={() => {
										if (listening === item.id && !busy) listening = null;
									}}
								>
									{listening === item.id
										? t('settings.keyboard.listening')
										: t('settings.keyboard.change')}
								</Button>
								{#if Object.hasOwn(changed, item.id)}
									<Button
										variant="plain"
										aria-label={t('settings.keyboard.resetLabel', { action: item.label() })}
										data-testid="shortcut-reset"
										onclick={() => void reset(item)}
									>
										{t('settings.keyboard.reset')}
									</Button>
								{/if}
							{/if}
						</div>
					</li>
				{/each}
			</ul>
		</details>
	{/each}
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	<p class="status" role="status">{status}</p>
	<div>
		<Button
			variant="plain"
			tone="muted"
			disabled={!anyChanged || busy}
			onclick={() => void reset(null)}
			data-testid="shortcut-reset-all"
		>
			{t('settings.keyboard.resetAll')}
		</Button>
	</div>
</Section>

<style>
	.note {
		margin: 0;
		color: var(--readable-muted);
	}
	.scope {
		margin-block-start: var(--space-3);
	}
	/* A scope's name reads like a level-3 section heading, with a rule; the marker says it opens and folds. */
	.scope summary {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		min-height: var(--hit);
		border-bottom: 1px solid var(--line);
		cursor: pointer;
	}
	.scope summary:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	.scope h3 {
		margin: 0;
		font-size: var(--font-size-m);
		font-weight: var(--weight-bold);
	}
	ul {
		display: grid;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	li {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-2);
		min-height: var(--hit);
		padding-block: var(--space-1);
		border-bottom: 1px solid var(--hair);
	}
	.what {
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		gap: var(--space-1) var(--space-3);
		min-width: 0;
		flex: 1 1 12rem;
	}
	.label {
		min-width: 0;
		overflow-wrap: anywhere;
	}
	.field,
	.default {
		flex-basis: 100%;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2);
	}
	.error {
		margin: var(--space-2) 0 0;
		color: var(--readable-bad);
	}
	.status:empty {
		margin: 0;
	}
	.status {
		margin: var(--space-2) 0 0;
	}
</style>
