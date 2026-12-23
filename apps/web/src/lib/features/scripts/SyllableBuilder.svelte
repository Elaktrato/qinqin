<script lang="ts">
	// How a Hangul syllable block is built: first consonant + vowel (+ final consonant, the batchim). Its own page
	// (/scripts/hangul/build; v0.11.0 HangulBuild board, #360): the three parts in slots, the block they make in the
	// accent with its romanisation and voice, then the jamo to choose from as grids of keys.
	import { t } from '#lib/i18n/index.ts';
	import PlayButton from '#lib/components/PlayButton.svelte';
	import { KeyGrid, SectionHeading } from '#lib/ui/index.ts';
	import { blockSound, composeSyllable, FINALS, INITIALS, MEDIALS, romanSyllable } from './hangul';
	import type { ScriptSystem } from './types';

	let { system, deviceVoice }: { system: ScriptSystem; deviceVoice: boolean } = $props();

	let initial = $state('ㄱ');
	let medial = $state('ㅏ');
	let final = $state('');

	const jamo = (list: readonly string[]) => list.map((j) => ({ value: j, label: j }));
	const finals = $derived([{ value: '', label: '∅', name: t('scripts.build.finalNone') }, ...jamo(FINALS)]);
	const block = $derived(composeSyllable(initial, medial, final === '' ? null : final));
	const roman = $derived(romanSyllable(block) ?? '');
	// A final said as another consonant (값 → [갑], 꽃 → [꼳]): the block's sound in brackets, in Hangul.
	const said = $derived(blockSound(block));
</script>

<p class="intro">{t('scripts.build.intro')}</p>

<div class="result" aria-live="polite">
	<ol class="slots" aria-label={t('scripts.build.parts')} lang={system.language}>
		<li><span class="visually-hidden">{t('scripts.build.initial')}: </span>{initial}</li>
		<li><span class="visually-hidden">{t('scripts.build.vowel')}: </span>{medial}</li>
		<li class:empty={final === ''}>
			<span class="visually-hidden">{t('scripts.build.final')}: </span>{final === ''
				? ''
				: final}{#if final === ''}<span class="visually-hidden">{t('scripts.build.finalNone')}</span>{/if}
		</li>
	</ol>
	<span class="equals" aria-hidden="true">=</span>
	<span class="block" lang={system.language}>{block}</span>
</div>
{#if said !== null}
	<p class="said">{t('scripts.build.said', { sound: `[${said}]` })}</p>
{/if}
<p class="roman">
	<span>{t('scripts.build.result', { roman })}</span>
	<PlayButton clips={[]} speakText={block} lang={system.voice} {deviceVoice} label={block} />
</p>

<SectionHeading text={t('scripts.build.initial')} />
<KeyGrid label={t('scripts.build.initial')} bind:value={initial} options={jamo(INITIALS)} lang={system.language} />
<SectionHeading text={t('scripts.build.vowel')} />
<KeyGrid label={t('scripts.build.vowel')} bind:value={medial} options={jamo(MEDIALS)} lang={system.language} />
<SectionHeading text={t('scripts.build.final')} />
<KeyGrid label={t('scripts.build.final')} bind:value={final} options={finals} lang={system.language} />

<style>
	.said {
		margin: var(--space-2) 0 0;
		text-align: center;
		color: var(--readable-muted);
		font-size: var(--font-size-l);
	}
	.intro {
		margin: 0;
		color: var(--readable-muted);
	}

	.result {
		display: flex;
		align-items: center;
		justify-content: center;
		gap: var(--space-3);
		margin-top: var(--space-4);
	}

	.slots {
		display: flex;
		gap: var(--space-2);
		list-style: none;
		margin: 0;
		padding: 0;
	}

	.slots li {
		display: flex;
		align-items: center;
		justify-content: center;
		width: 3.5rem;
		height: 3.5rem;
		border: 1px solid var(--line);
		border-radius: var(--radius);
		font-size: var(--font-size-xl);
	}

	.slots li.empty {
		border-style: dashed;
	}

	.equals {
		color: var(--readable-muted);
		font-size: var(--font-size-l);
	}

	.block {
		color: var(--reading-accent);
		font-size: calc(2 * var(--font-size-xl));
		font-weight: var(--weight-strong);
		line-height: 1;
	}

	.roman {
		display: flex;
		align-items: center;
		justify-content: center;
		gap: var(--space-2);
		margin: var(--space-1) 0 var(--space-3);
		font-weight: var(--weight-bold);
	}

	.visually-hidden {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip-path: inset(50%);
		white-space: nowrap;
	}
</style>
