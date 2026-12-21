<script lang="ts">
	// One letter of a chart (v0.11.0 ScriptsLetter board, #360): a sheet from its chart cell with the letter large, its
	// sound, "system · stage" (scriptStage, never computed here), the voice, what to tell it apart by (the system's
	// note, a Latin look-alike), its italic form when that differs (Cyrillic, #711), the keys that type it (the phonetic
	// layout's too), and Write it when the system has a write mode.
	//
	// API: <LetterSheet bind:open item system stage writeHref? deviceVoice noteLanguage? />
	import { t } from '#lib/i18n/index.ts';
	import PlayButton from '#lib/components/PlayButton.svelte';
	import { stageLabel, type Stage } from '#lib/stages/stages.ts';
	import { Button, Row, SectionHeading, Sheet } from '#lib/ui/index.ts';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import { useApp } from '#lib/context/context.ts';
	import { cyrillicStack } from '#lib/fonts/hanzi.ts';
	import { stripStress } from '#lib/languages/stress.ts';
	import { systemLabel } from './labels';
	import { pick } from './localised';
	import { hidesRomaji } from './romaji';
	import type { ScriptItem, ScriptSystem } from './types';

	let {
		open = $bindable(false),
		item,
		system,
		stage,
		writeHref = null,
		deviceVoice,
		noteLanguage = 'en'
	}: {
		open?: boolean;
		item: ScriptItem;
		system: ScriptSystem;
		stage: Stage;
		writeHref?: string | null;
		deviceVoice: boolean;
		/** The language the notes are shown in (the interface language). */
		noteLanguage?: string;
	} = $props();

	const app = useApp();
	// The forms in the Cyrillic faces of #713 (the handwriting face has no stress mark: its text carries none).
	const italicFont = $derived(cyrillicStack('serif', app.fonts.installed));
	const handFont = $derived(cyrillicStack('hand', app.fonts.installed));
	const forms = $derived(item.lower === undefined ? item.glyph : `${item.glyph} ${item.lower}`);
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
			<PlayButton clips={[]} speakText={item.sound} lang={system.voice} {deviceVoice} label={item.glyph} />
		</div>
	</div>
	{#if item.lookalike || item.note}
		<SectionHeading text={item.lookalike ? t('scripts.letter.apart') : t('scripts.letter.about')} />
		{#if item.note}<p class="note">{pick(item.note, noteLanguage)}</p>{/if}
		{#if item.lookalike}<p class="note">{t('scripts.detail.lookalike')}</p>{/if}
	{/if}
	{#if item.italic}
		<SectionHeading text={t('scripts.letter.italic')} />
		<div class="form">
			<div class="glyphs">
				<span class="italic" lang={system.language} style:font-family={italicFont}>{forms}</span>
				<span class="hand" lang={system.language} style:font-family={handFont}>{stripStress(forms)}</span>
			</div>
			<p class="note">{pick(item.italic, noteLanguage)}</p>
		</div>
	{/if}
	{#if item.key}
		<Row label={t('scripts.letter.keyboard')} value={item.key} />
	{/if}
	{#if item.phonetic}
		<Row label={t('scripts.letter.phonetic')} value={item.phonetic} />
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
	/* The two forms side by side, the note under them (room for both on a phone). */
	.form {
		display: grid;
		gap: var(--space-2);
		margin-top: var(--space-2);
	}
	.glyphs {
		display: flex;
		align-items: baseline;
		gap: var(--space-4);
	}
	/* The italic and handwritten forms (#711): the Cyrillic serif's true italic and the handwriting face (#713), set
	   inline from cyrillicStack. */
	.italic,
	.hand {
		flex: none;
		font-size: calc(1.5 * var(--font-size-xxl));
		line-height: 1;
	}
	.italic {
		font-style: italic;
	}
	.form .note {
		margin: 0;
	}
</style>
