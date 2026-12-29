<script lang="ts">
	// Setup step 5, the look (looks.ts): Light, Dark or the device's choice, then a look (a theme family) as tiles
	// with both schemes' colours. Each choice paints the app at once (the theme store's preview); the caller saves it
	// on Continue and drops the preview when the step goes. The state is the caller's (bindable). Without the
	// changeTheme permission (#319) the step only says so: Continue writes nothing.
	import { t, type MessageKey } from '#lib/i18n/index.ts';
	import { MODES, type Mode } from '#lib/theme/appearance.ts';
	import { Icon, InlineChoice } from '#lib/ui/index.ts';
	import type { Look } from './looks';
	import { looksFor } from './looks';

	let {
		looks,
		mode = $bindable(),
		look = $bindable(),
		allowed = true,
		loaded = true,
		modeOnly = false
	}: {
		looks: readonly Look[];
		mode: Mode;
		/** The chosen look's family, or null for none of them (what is painted now stays). */
		look: string | null;
		allowed?: boolean;
		/** The theme list loaded (offline: only the built-in fallback). */
		loaded?: boolean;
		/** Only Light, Dark or the device's choice (Setup's last screen); the looks are in Settings. */
		modeOnly?: boolean;
	} = $props();

	const MODE_LABELS: Record<Mode, MessageKey> = {
		system: 'settings.appearance.mode.system',
		light: 'settings.appearance.mode.light',
		dark: 'settings.appearance.mode.dark'
	};
	const shown = $derived(looksFor(looks, mode, look));
</script>

{#if !allowed}
	<p class="hint">{t('groups.permissions.off.changeTheme')}</p>
{:else}
	<InlineChoice
		label={t('settings.appearance.mode.legend')}
		bind:value={mode}
		options={MODES.map((m) => ({ value: m, label: t(MODE_LABELS[m]) }))}
	/>
	{#if modeOnly}
		<p class="hint">{t('app.setup.look.note')}</p>
	{:else}
		{#if !loaded}<p class="hint">{t('settings.appearance.themesOffline')}</p>{/if}
		<fieldset class="looks">
			<legend class="legend">{t('app.setup.look.themes')}</legend>
			{#each shown as l (l.family)}
				<label class="look" class:selected={look === l.family}>
					<input
						type="radio"
						name="setup-look"
						value={l.family}
						checked={look === l.family}
						onchange={() => (look = l.family)}
					/>
					<span class="swatches" aria-hidden="true">
						{#each [l.light, l.dark] as theme, i (i)}
							{#if theme}
								<span
									class="swatch"
									style:background={theme.colors.panel}
									style:color={theme.colors.text}
								>
									<i style:background={theme.accents[theme.defaultAccent]}></i>
								</span>
							{/if}
						{/each}
					</span>
					<span class="name">{l.family}</span>
					<span class="tick" aria-hidden="true">
						{#if look === l.family}<Icon name="check" size="s" />{/if}
					</span>
				</label>
			{/each}
		</fieldset>
		<p class="hint">{t('app.setup.look.note')}</p>
	{/if}
{/if}

<style>
	.looks {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: var(--space-2);
		margin: var(--space-3) 0 0;
		padding: 0;
		border: 0;
	}
	.legend {
		margin-bottom: var(--space-2);
		font-weight: var(--weight-heavy);
	}
	.look {
		position: relative;
		display: flex;
		align-items: center;
		gap: var(--space-2);
		min-height: var(--hit);
		padding: var(--space-2);
		border: var(--outline-width) solid var(--line);
		border-radius: var(--radius-button);
		cursor: pointer;
	}
	.look.selected {
		border-color: var(--accent);
		background: var(--raised);
	}
	.look:focus-within {
		outline: var(--focus-ring);
		outline-offset: 2px;
	}
	.look input {
		position: absolute;
		opacity: 0;
		pointer-events: none;
	}
	.swatches {
		display: inline-flex;
		flex-shrink: 0;
	}
	.swatch {
		display: inline-grid;
		place-items: center;
		width: 1.5rem;
		height: 1.5rem;
		border-radius: 50%;
		box-shadow: inset 0 0 0 1px var(--hair);
		forced-color-adjust: none;
	}
	.swatch + .swatch {
		margin-inline-start: calc(-1 * var(--space-2));
	}
	.swatch i {
		width: 0.55rem;
		height: 0.55rem;
		border-radius: 50%;
	}
	.name {
		overflow-wrap: anywhere;
		font-weight: var(--weight-medium);
	}
	.tick {
		margin-inline-start: auto;
		color: var(--text);
	}
	.hint {
		margin: var(--space-2) 0 0;
		font-size: var(--font-size-xs);
		line-height: var(--line-body);
		color: var(--readable-muted);
	}
</style>
