<script lang="ts">
	// A sentence to build (the start section's first sentences): the translation, the shuffled tiles, and the
	// sentence as the learner puts it together. A tile tapped goes to the end of the sentence; a tile tapped in the
	// sentence goes back. Once every tile is placed the order is the answer (run.svelte.ts judges it); then the
	// right sentence shows with its reading.
	import { tick } from 'svelte';
	import { t } from '#lib/i18n/index.ts';
	import { readingLang, studyLang } from '#lib/i18n/lang.ts';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import { Button } from '#lib/ui/index.ts';
	import { scriptVariant, type Convert } from './courseScript';
	import { BUILD_JOIN, type Question } from './flow';
	import { pinyinOf, taiwanFirst } from './taiwan';
	import { readingTag } from './uiText';

	let {
		question,
		language,
		convert,
		chosen,
		retry,
		onchoose
	}: {
		question: Question;
		language: string;
		convert: Convert;
		chosen: string | null;
		retry: boolean;
		onchoose: (choice: string) => void;
	} = $props();

	const roman = useRomanisation();
	const lang = $derived(studyLang(language, { variant: scriptVariant(convert) }) ?? language);
	const tiles = $derived(question.tiles ?? []);
	// The positions (in `tiles`) of the tiles placed, in the order placed.
	let placed = $state<number[]>([]);
	const answered = $derived(chosen !== null);
	const right = $derived(chosen === question.answer);
	// A Taiwan learner sees the sentence's Taiwan reading (#567).
	const taiwan = $derived(taiwanFirst(language, scriptVariant(convert), roman.prefs));
	const reading = $derived(
		answered && question.readings ? roman.text(pinyinOf(question.readings, taiwan), language) : ''
	);
	const bopomofo = $derived(answered ? roman.text(question.readings?.bopomofo ?? '', language) : '');

	let pool = $state<HTMLElement | null>(null);
	let sentence = $state<HTMLElement | null>(null);

	// The tile used goes away or is disabled, so focus moves on rather than falling to the page (keyboard users).
	async function focusAfter(): Promise<void> {
		await tick();
		const next =
			pool?.querySelector<HTMLButtonElement>('button:not(:disabled)') ??
			sentence?.querySelector<HTMLButtonElement>('button:last-of-type');
		next?.focus();
	}

	function place(i: number): void {
		if (answered || placed.includes(i)) return;
		placed = [...placed, i];
		if (placed.length === tiles.length) onchoose(placed.map((p) => tiles[p]).join(BUILD_JOIN));
		else void focusAfter();
	}

	function unplace(i: number): void {
		if (answered) return;
		placed = placed.filter((p) => p !== i);
		void focusAfter();
	}
</script>

<section class="build" aria-labelledby="build-{question.id}">
	<p class="ask" id="build-{question.id}">
		{t('courses.question.build')}{#if retry}<span class="again">{t('courses.question.again')}</span>{/if}
	</p>
	<p class="prompt">{question.prompt}</p>
	<div
		class="sentence"
		class:right={answered && right}
		class:wrong={answered && !right}
		role="group"
		aria-label={t('courses.build.sentence')}
		bind:this={sentence}
	>
		{#each placed as i (i)}
			<button type="button" class="tile" {lang} disabled={answered} onclick={() => unplace(i)}>
				{convert(tiles[i])}
			</button>
		{:else}
			<span class="empty">{t('courses.build.empty')}</span>
		{/each}
	</div>
	<div class="pool" role="group" aria-label={t('courses.build.tiles')} bind:this={pool}>
		{#each tiles as tile, i (i)}
			<button
				type="button"
				class="tile"
				{lang}
				disabled={answered || placed.includes(i)}
				aria-hidden={placed.includes(i) ? 'true' : undefined}
				onclick={() => place(i)}
			>
				{convert(tile)}
			</button>
		{/each}
	</div>
	{#if !answered && placed.length > 0}
		<Button onclick={() => (placed = [])}>{t('courses.build.clear')}</Button>
	{/if}
	{#if answered}
		<p class="result" role="status">
			{right ? t('courses.build.right') : t('courses.build.wrong')}
		</p>
		{#if !right}<p class="answer" {lang}>{question.answer.split(BUILD_JOIN).map(convert).join('')}</p>{/if}
		{#if reading}<p class="reading" lang={readingTag(reading, language)}>{reading}</p>{/if}
		{#if bopomofo}<p class="reading" lang={readingLang('bopomofo', language)}>{bopomofo}</p>{/if}
	{/if}
</section>

<style>
	.build {
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
		align-items: stretch;
	}

	p {
		margin: 0;
		overflow-wrap: anywhere;
	}

	.ask {
		font-weight: var(--weight-bold);
	}

	.again {
		color: var(--readable-muted);
		font-weight: var(--weight-regular);
		margin-inline-start: var(--space-2);
		font-size: var(--font-size-label);
	}

	.prompt {
		font-size: var(--font-size-l);
	}

	.sentence,
	.pool {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		min-block-size: calc(var(--hit) + var(--space-2));
		align-items: center;
	}

	.sentence {
		padding: var(--space-2);
		border-block-end: 1px solid var(--hair);
	}

	.sentence.right {
		border-color: var(--good);
	}

	.sentence.wrong {
		border-color: var(--bad);
	}

	.empty,
	.reading {
		color: var(--readable-muted);
	}

	.tile {
		min-block-size: var(--hit);
		min-inline-size: var(--hit);
		padding-inline: var(--space-3);
		font-size: var(--font-size-l);
		border: 1px solid var(--hair);
		border-radius: var(--radius);
		background: var(--panel);
		color: inherit;
		cursor: pointer;
	}

	.tile:disabled {
		cursor: default;
	}

	/* A tile already placed stays in the pool as an empty outline, so the pool does not jump. */
	.pool .tile:disabled {
		color: transparent;
		border-style: dashed;
	}

	.result {
		font-weight: var(--weight-bold);
	}

	.answer {
		font-size: var(--font-size-l);
	}
</style>
