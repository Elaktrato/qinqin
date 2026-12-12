<script lang="ts">
	// The pitch-accent lines of a word's readings (#281, docs/contracts/aids/README.md "Pitch-accent lines"): a line
	// over the high morae, a short hook down after the mora where the pitch falls, and a slot for a particle after the
	// word, so odaka (the particle low) and heiban (the line runs on) differ. Each accent is one image with a text name
	// (the reading in kana, the kind, the drop); the kana inside is not read a second time. Only the served kana is
	// drawn: the answer carries no romanisation. Static (no motion); the line is currentColor, so forced colours keep it.
	import { t } from '#lib/i18n/index.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import type { ReadingPitch } from '#lib/pitch/answer.ts';
	import { pitchLine, pitchName } from '#lib/pitch/lines.ts';

	let {
		readings,
		credit = true
	}: { readings: readonly ReadingPitch[]; /** The source credit line(s). */ credit?: boolean } = $props();

	const drawn = $derived(
		readings.flatMap((r) =>
			r.accents.flatMap((a, i) => {
				const line = pitchLine(r.morae, a.pattern);
				return line ? [{ key: `${r.reading}#${i}`, name: pitchName(r.reading, a), tag: a.tag, line }] : [];
			})
		)
	);
	// Each source pack once (contract 128: credit it with its licence wherever the line is drawn).
	// The kana and the source's tags are Japanese text.
	const ja = studyLang('ja');
	const credits = $derived([...new Map(readings.map((r) => [r.source.packId, r.source])).values()]);
</script>

{#if drawn.length > 0}
	<div class="pitch" role="group" aria-label={t('study.aids.pitch.title')} data-testid="pitch-lines">
		<ul class="accents">
			{#each drawn as accent (accent.key)}
				<li>
					<span class="line" role="img" aria-label={accent.name} lang={ja}>
						{#each accent.line.morae as mora, i (i)}<span
								class="mora"
								class:high={mora.high}
								class:drop={mora.drop}
								aria-hidden="true"
							>
								{mora.text}
							</span>{/each}<span
							class="particle"
							class:high={accent.line.particleHigh}
							aria-hidden="true"
						></span>
					</span>
					{#if accent.tag}<span class="tag" lang={ja} aria-hidden="true">{accent.tag}</span>{/if}
				</li>
			{/each}
		</ul>
		{#if credit}
			{#each credits as source (source.packId)}
				<p class="pitch-credit">
					{t('study.aids.pitch.credit', { name: source.name, license: source.license })}
				</p>
			{/each}
		{/if}
	</div>
{/if}

<style>
	.pitch {
		display: grid;
		justify-items: inherit;
		gap: var(--space-1);
		margin-top: var(--space-1);
	}
	.accents {
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		justify-content: inherit;
		gap: var(--space-1) var(--space-3);
		margin: 0;
		padding: 0;
		list-style: none;
	}
	li {
		display: inline-flex;
		align-items: baseline;
		gap: var(--space-1);
	}
	.line {
		display: inline-flex;
		align-items: flex-end;
		color: var(--reading-accent);
		font-family: var(--font-hanzi);
		font-size: var(--font-size-l);
		/* A tight line box keeps the line close over the kana. */
		line-height: 1;
	}
	/* The kana and its line are the reading colour (as the readings of a card); the line is currentColor. */
	.mora {
		position: relative;
		padding-top: calc(var(--space-1) / 2);
		border-top: 2px solid transparent;
	}
	.mora.high {
		border-top-color: currentColor;
	}
	/* The drop: a short hook down at the end of the last high mora. */
	.mora.drop::after {
		content: '';
		position: absolute;
		top: -2px;
		inset-inline-end: -1px;
		height: 0.5em;
		border-inline-end: 2px solid currentColor;
	}
	/* The particle after the word: a short dashed slot, lined only when it is high. */
	.particle {
		align-self: stretch;
		width: 0.6em;
		border-top: 2px dashed transparent;
	}
	.particle.high {
		border-top-color: currentColor;
	}
	.tag {
		color: var(--readable-muted);
		font-size: var(--font-size-label);
	}
	/* A quiet source credit (issue 504), sized as the character origin's credit, so it does not read as part of the accent. */
	.pitch-credit {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-xs);
		font-weight: var(--weight-regular);
	}
</style>
