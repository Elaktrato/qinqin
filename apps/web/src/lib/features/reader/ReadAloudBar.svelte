<script lang="ts">
	import { t } from '#lib/i18n/index.ts';
	import { formatNumber } from '#lib/i18n/format.ts';
	import { Button, IconButton, ProgressLine } from '#lib/ui/index.ts';
	import { RATES } from './readAloud';
	import type { ReadAloudPlayer } from './readAloudPlayer.svelte';
	import { problemText } from './readAloudText';

	// The read-aloud controls (#232), stuck to the bottom of the reading column while read aloud is not idle:
	// previous, pause/resume, next and stop as icon buttons, then speed, the shadowing switch and the switch that hides
	// the text (listen first). A problem (no voice,
	// no speech, a failed voice, nothing to read) replaces the controls with what happened and what to do. What
	// changes is announced by the reader's own live region, never here: this bar only shows (a screen reader must
	// not talk over the voice or over the learner's turn).
	let {
		player,
		language,
		onrate,
		onshadowing,
		hideText = false,
		onhidetext,
		pauseButton = $bindable(undefined),
		element = $bindable(undefined)
	}: {
		player: ReadAloudPlayer;
		/** The book's language name, for the no-voice message. */
		language: string;
		onrate: (rate: number) => void;
		onshadowing: (on: boolean) => void;
		/** Listen first: whether the chapter's text is hidden, and the switch that hides or shows it. */
		hideText?: boolean;
		onhidetext?: (on: boolean) => void;
		/** The pause/resume button: focus goes there when reading starts. */
		pauseButton?: HTMLElement;
		/** The bar itself (focus moves into it when a problem replaces the controls). */
		element?: HTMLElement;
	} = $props();

	// While the voice is being checked the button already reads Pause: focus lands on it and stays the same control.
	const playing = $derived(['checking', 'speaking', 'turn', 'turning'].includes(player.state));
	const canMove = $derived(player.state === 'speaking' || player.state === 'turn' || player.state === 'paused');
	const rateLabel = (r: number): string =>
		t('reader.aloud.rate', { rate: formatNumber(r, { maximumFractionDigits: 2 }) });
	const problem = $derived(problemText(player.problem, language));
	const stateText = $derived(
		player.state === 'checking'
			? t('reader.aloud.checking')
			: player.state === 'turn'
				? t('reader.aloud.yourTurn')
				: player.state === 'turning'
					? t('reader.aloud.turning')
					: player.state === 'paused'
						? t('reader.aloud.paused')
						: ''
	);
</script>

<section class="aloud-bar" aria-label={t('reader.aloud.bar')} data-state={player.state} bind:this={element}>
	{#if player.state === 'problem'}
		<p class="problem">{problem}</p>
		<div class="actions">
			{#if player.problem === 'missing' && player.canOpenSettings}
				<Button onclick={() => void player.openSettings()}>{t('settings.audio.voiceSettings')}</Button>
			{/if}
			{#if player.problem === 'missing' || player.problem === 'failed'}
				<Button onclick={() => player.resume()}>{t('reader.aloud.tryAgain')}</Button>
			{/if}
			<Button variant="plain" onclick={() => player.close()}>{t('reader.aloud.close')}</Button>
		</div>
	{:else}
		<!-- #362 part 2 (ReaderAloud board): where the voice is, as words and a line, then the four controls with Pause
		     as the large filled one. -->
		{#if player.plan.length > 0}
			<div class="where">
				<ProgressLine
					label={t('reader.aloud.bar')}
					value={Math.min(player.index + 1, player.plan.length)}
					max={player.plan.length}
					text={t('reader.aloud.position', {
						n: Math.min(player.index + 1, player.plan.length),
						total: player.plan.length
					})}
					showText
				/>
			</div>
		{/if}
		<div class="controls">
			<IconButton
				label={t('reader.aloud.previous')}
				icon="back"
				placement="above"
				disabled={!canMove}
				onclick={() => player.previous()}
			/>
			<IconButton
				label={playing ? t('reader.aloud.pause') : t('reader.aloud.resume')}
				icon={playing ? 'pause' : 'play'}
				tone="filled"
				placement="above"
				bind:element={pauseButton}
				onclick={() => player.toggle()}
			/>
			<IconButton
				label={t('reader.aloud.next')}
				icon="forward"
				placement="above"
				disabled={!canMove}
				onclick={() => player.next()}
			/>
			<IconButton label={t('reader.aloud.stop')} icon="close" placement="above" onclick={() => player.stop()} />
		</div>
		<div class="options">
			<label class="speed">
				<span>{t('reader.aloud.speed')}</span>
				<select value={String(player.rate)} onchange={(e) => onrate(Number(e.currentTarget.value))}>
					{#each RATES as r (r)}<option value={String(r)}>{rateLabel(r)}</option>{/each}
				</select>
			</label>
			<label class="shadowing">
				<input
					type="checkbox"
					checked={player.shadowing}
					aria-describedby="aloud-shadowing-hint"
					onchange={(e) => onshadowing(e.currentTarget.checked)}
				/>
				<span>{t('reader.aloud.shadowing')}</span>
			</label>
			<!-- Visible under the switch: on a phone there is no tooltip to explain the term. -->
			<p class="hint" id="aloud-shadowing-hint">{t('reader.aloud.shadowingHint')}</p>
			{#if onhidetext}
				<label class="hide-text">
					<input type="checkbox" checked={hideText} onchange={(e) => onhidetext(e.currentTarget.checked)} />
					<span>{t('reader.listen.hideText')}</span>
				</label>
			{/if}
		</div>
		{#if stateText}
			<p class="state">{stateText}</p>
		{/if}
		{#if player.state === 'turn'}
			{#key `${player.index}:${player.turnMs}`}
				<div class="turn" aria-hidden="true">
					<div class="turn-fill" style:animation-duration="{player.turnMs}ms"></div>
				</div>
			{/key}
		{/if}
	{/if}
</section>

<style>
	/* Stuck to the bottom of the reading column (phone first: one row of four 44px buttons at 360px, the options
	   wrapping under them). */
	.aloud-bar {
		position: sticky;
		/* Clear of the phone bottom bar (app.css --bottom-bar-space, the safe area included). */
		bottom: var(--bottom-bar-space, 0px);
		z-index: 2;
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-1) var(--space-3);
		margin: var(--space-4) 0 0;
		padding: var(--space-2) var(--space-3) calc(var(--space-2) + var(--bottom-safe-pad));
		background: var(--panel);
		border-top: 1px solid var(--hair);
		border-radius: var(--radius) var(--radius) 0 0;
		font-size: var(--font-size-s);
	}

	.where {
		flex-basis: 100%;
	}

	.controls,
	.actions {
		display: flex;
		align-items: center;
		gap: var(--space-1);
	}

	.actions {
		flex-wrap: wrap;
		gap: var(--space-2);
	}

	.options {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2) var(--space-3);
	}

	.speed,
	.shadowing,
	.hide-text {
		display: inline-flex;
		align-items: center;
		gap: var(--space-1);
		min-height: 44px;
	}

	.speed select {
		font: inherit;
		color: var(--text);
		background: transparent;
		border: none;
		border-bottom: 1px solid var(--line);
		padding: var(--space-1) 0;
	}

	.shadowing input,
	.hide-text input {
		width: 1.1rem;
		height: 1.1rem;
		accent-color: var(--accent);
	}

	.hint {
		flex-basis: 100%;
		margin: 0;
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
	}

	.state,
	.problem {
		flex-basis: 100%;
		margin: 0;
		color: var(--readable-muted);
	}

	.problem {
		color: var(--text);
	}

	/* The learner's turn: a line filling up over the turn. Decoration only. */
	.turn {
		flex-basis: 100%;
		height: 3px;
		border-radius: 2px;
		background: var(--hair);
		overflow: hidden;
	}

	.turn-fill {
		height: 100%;
		width: 100%;
		background: var(--accent);
		transform-origin: left;
		animation-name: fill;
		animation-timing-function: linear;
		animation-fill-mode: both;
	}

	:global([dir='rtl']) .turn-fill {
		transform-origin: right;
	}

	@keyframes fill {
		from {
			transform: scaleX(0);
		}
		to {
			transform: scaleX(1);
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.turn-fill {
			animation: none;
			transform: none;
		}
	}

	@media (forced-colors: active) {
		.aloud-bar {
			border: 1px solid CanvasText;
		}
		.turn-fill {
			background: Highlight;
		}
	}
</style>
