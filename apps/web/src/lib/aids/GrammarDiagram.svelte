<script lang="ts">
	// A grammar diagram (#276): an example sentence as a row of blocks, one per part, each with its role's name under
	// it, a background tinted by the role's hue and a border in the role's line pattern, so neither colour nor line is
	// the only cue. The parts are hand-written in the grammar pack; one that does not fit its sentence shows nothing.
	// "Show as text" prints the blocks as a line of text. No motion. Opt out: Settings > Study > Visual aids.
	// Rules: lib/aids/diagrams.ts, docs/contracts/aids/diagrams.json.
	import { t } from '#lib/i18n/index.ts';
	import { Button } from '#lib/ui/index.ts';
	import { ROLE_STYLES, diagramOf, diagramText, roleName, type DiagramPart } from './diagrams';
	import { useVisualAids } from './useAids';

	let {
		text,
		parts,
		lang,
		force = false
	}: {
		/** The example's sentence, as shown (after a script conversion). */
		text: string;
		parts?: DiagramPart[];
		/** The lang attribute of the sentence's text. */
		lang: string;
		/** Draw whatever the switch says (the Settings preview). */
		force?: boolean;
	} = $props();

	const view = useVisualAids();
	const blocks = $derived(force || view.aids.grammarDiagrams ? diagramOf(text, parts) : null);
	let asText = $state(false);
</script>

{#if blocks}
	<div class="diagram" style={view.roleStyle} data-testid="grammar-diagram">
		<ol class="blocks" aria-label={t('study.aids.diagram.title')}>
			{#each blocks as part, i (i)}
				<li
					class="block"
					data-role={part.role}
					data-line={ROLE_STYLES[part.role].line}
					style:--bg="var(--role-{part.role}-bg, transparent)"
					style:--edge="var(--role-{part.role}-edge, var(--hair))"
				>
					<span class="text" {lang}>{part.text}</span>
					<span class="role">{roleName(part.role)}</span>
				</li>
			{/each}
		</ol>
		<Button variant="plain" aria-expanded={asText} onclick={() => (asText = !asText)}
			>{asText ? t('study.aids.diagram.hideText') : t('study.aids.diagram.showText')}</Button
		>
		{#if asText}<p class="text-alt">{diagramText(blocks, roleName)}</p>{/if}
	</div>
{/if}

<style>
	.diagram {
		display: grid;
		justify-items: start;
		gap: var(--space-1);
		margin-block: var(--space-2);
		max-width: 100%;
	}
	.blocks {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-1);
		margin: 0;
		padding: 0;
		list-style: none;
		max-width: 100%;
	}
	.block {
		display: inline-grid;
		justify-items: center;
		min-width: 2.5rem;
		max-width: 100%;
		padding: var(--space-1) var(--space-2);
		background: var(--bg);
		border: 2px solid var(--edge);
		border-radius: var(--radius);
		color: var(--text);
	}
	.block[data-line='double'] {
		border-width: 4px;
		border-style: double;
	}
	.block[data-line='dashed'] {
		border-style: dashed;
	}
	.block[data-line='dotted'] {
		border-style: dotted;
	}
	.block[data-line='none'] {
		border-color: transparent;
	}
	.text {
		font-size: var(--font-size-l);
		line-height: 1.3;
		overflow-wrap: anywhere;
	}
	.role {
		font-size: var(--font-size-label);
		color: var(--readable-muted);
		white-space: nowrap;
	}
	.text-alt {
		margin: 0;
		font-size: var(--font-size-s);
		overflow-wrap: anywhere;
	}
	@media (forced-colors: active) {
		.block {
			border-color: CanvasText;
			background: Canvas;
		}
		.block[data-line='none'] {
			border-color: Canvas;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.diagram * {
			transition: none;
			animation: none;
		}
	}
</style>
