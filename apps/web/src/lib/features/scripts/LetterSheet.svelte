<script lang="ts">
	// One letter of a chart (v0.11.0 ScriptsLetter board, #360): a sheet from its chart cell with the letter large, its
	// sound, "system · stage" (scriptStage, never computed here), the voice, what to tell it apart by (the system's
	// note, a Latin look-alike), the key that types it, and Write it when the system has a write mode.
	//
	// API: <LetterSheet bind:open item system stage writeHref? deviceVoice />
	import { t } from '#lib/i18n/index.ts';
	import PlayButton from '#lib/components/PlayButton.svelte';
	import { stageLabel, type Stage } from '#lib/stages/stages.ts';
	import { Button, Row, SectionHeading, Sheet } from '#lib/ui/index.ts';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import { systemLabel } from './labels';
	import { hidesRomaji } from './romaji';
	import type { ScriptItem, ScriptSystem } from './types';

	let {
		open = $bindable(false),
		item,
		system,
		stage,
		writeHref = null,
		deviceVoice
	}: {
		open?: boolean;
		item: ScriptItem;
		system: ScriptSystem;
		stage: Stage;
		writeHref?: string | null;
		deviceVoice: boolean;
	} = $props();

	const roman = useRomanisation();
	const hidden = $derived(hidesRomaji(system.id, roman.shows));
</script>

<Sheet bind:open label={item.glyph}>
	<div class="letter">
		<span class="big" lang={system.language}>
			{item.lower === undefined ? item.glyph : `${item.glyph} ${item.lower}`}
		</span>
		<div class="about">
			<span class="sound" title={hidden ? t('scripts.letter.romajiHidden') : undefined}>{item.roman}</span>
			<span class="meta">{systemLabel(system.id)} · {stageLabel(stage)}</span>
			<PlayButton clips={[]} speakText={item.sound} lang={system.language} {deviceVoice} label={item.glyph} />
		</div>
	</div>
	{#if item.lookalike || item.note}
		<SectionHeading text={t('scripts.letter.apart')} />
		{#if item.note}<p class="note">{item.note}</p>{/if}
		{#if item.lookalike}<p class="note">{t('scripts.detail.lookalike')}</p>{/if}
	{/if}
	{#if item.key}
		<Row label={t('scripts.letter.keyboard')} value={item.key} />
	{/if}
	{#if writeHref}
		<div class="write">
			<Button variant="primary" wide href={writeHref} onclick={() => (open = false)}>
				{t('scripts.letter.write')}
			</Button>
		</div>
	{/if}
</Sheet>

<style>
	.letter {
		display: flex;
		align-items: center;
		gap: var(--space-4);
		margin-bottom: var(--space-3);
	}
	.big {
		font-size: calc(2.5 * var(--font-size-xxl));
		line-height: 1;
	}
	.about {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: var(--space-1);
	}
	.sound {
		font-size: var(--font-size-xl);
		font-weight: var(--weight-heavy);
	}
	.meta {
		color: var(--readable-muted);
		font-size: var(--font-size-label);
	}
	.note {
		margin: var(--space-2) 0 0;
		overflow-wrap: anywhere;
	}
	.write {
		margin-top: var(--space-4);
	}
</style>
