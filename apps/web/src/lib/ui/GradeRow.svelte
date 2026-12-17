<script lang="ts">
	// The grade row (v0.11.0 design §9; Session, CardTranslate): four grades side by side under a --hair rule, each a
	// 60px button with a small dot in its grade colour, the name (15px, 700) and the next interval (12px, muted). The
	// suggested grade's name is underlined and heavier (800): a shape, not only a colour. With `chosen` the buttons
	// are toggles (aria-pressed) and the chosen one shows a note ("your grade"). Names always in words.
	//
	// The accessible name is the visible text (name, interval, note), so a voice-control user can say what they see
	// (WCAG 2.5.3 Label in Name); the long form ("next review in 3 days, key 3") is the button's description.
	//
	// API: <GradeRow items suggested? chosen? busy? onpick label bind:buttons? />
	//   items      { id, tone, label, detail?, name?, note? }[] — tone 'again' | 'hard' | 'good' | 'easy';
	//              detail the interval ("10m"); description what a screen reader adds after the visible text
	//              ("suggested, next review in 3 days, key 3")
	//   suggested  the id of the suggested grade
	//   chosen     the id of the grade given (a card's back side), or null; undefined = not toggles
	//   onpick     (id, source) — source 'activation' when from the keyboard, 'click' from a pointer
	//   label      the group's accessible name
	type Id = string | number;
	type Item = {
		id: Id;
		tone: 'again' | 'hard' | 'good' | 'easy';
		label: string;
		detail?: string;
		description?: string;
		note?: string;
	};
	const uid = $props.id();
	let {
		items,
		suggested = null,
		chosen,
		busy = false,
		onpick,
		label,
		buttons = $bindable([])
	}: {
		items: Item[];
		suggested?: Id | null;
		chosen?: Id | null;
		busy?: boolean;
		onpick: (id: Id, source: 'click' | 'activation') => void;
		label: string;
		buttons?: (HTMLButtonElement | null)[];
	} = $props();
</script>

<div class="grade-row" role="group" aria-label={label} aria-busy={busy ? 'true' : undefined}>
	{#each items as item, i (item.id)}
		<button
			type="button"
			class="grade {item.tone}"
			class:sugg={suggested === item.id}
			class:mine={chosen === item.id}
			aria-pressed={chosen === undefined ? undefined : chosen === item.id ? 'true' : 'false'}
			aria-describedby={item.description ? `${uid}-d${i}` : undefined}
			data-suggested={suggested === item.id ? '' : undefined}
			disabled={busy}
			bind:this={buttons[i]}
			onclick={(e) => onpick(item.id, e.detail === 0 ? 'activation' : 'click')}
		>
			<span class="name"><span class="dot" aria-hidden="true"></span>{item.label}</span>
			{#if item.detail}<span class="detail">{item.detail}</span>{/if}
			{#if item.note && chosen === item.id}<span class="note">{item.note}</span>{/if}
		</button>
		{#if item.description}<span id="{uid}-d{i}" hidden>{item.description}</span>{/if}
	{/each}
</div>

<style>
	.grade-row {
		display: grid;
		grid-template-columns: repeat(4, minmax(0, 1fr));
		border-top: 1px solid var(--hair);
	}
	.grade {
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: 3px;
		min-width: 0;
		min-height: 3.75rem;
		padding: var(--space-1);
		border: 0;
		border-inline-start: 1px solid var(--hair);
		border-radius: 0;
		background: transparent;
		color: var(--text);
		font: inherit;
		cursor: pointer;
	}
	.grade:first-child {
		border-inline-start: 0;
	}
	.again {
		--grade: var(--grade-again);
	}
	.hard {
		--grade: var(--grade-hard);
	}
	.good {
		--grade: var(--grade-good);
	}
	.easy {
		--grade: var(--grade-easy);
	}
	.name {
		display: inline-flex;
		align-items: center;
		gap: 0.375rem;
		max-width: 100%;
		font-size: 0.9375rem;
		font-weight: var(--weight-bold);
		overflow-wrap: anywhere;
	}
	.dot {
		flex: none;
		width: 7px;
		height: 7px;
		border-radius: 50%;
		background: var(--grade);
	}
	.sugg .name {
		font-weight: var(--weight-heavy);
		text-decoration: underline;
		text-decoration-color: var(--grade);
		text-decoration-thickness: 2px;
		text-underline-offset: 0.3em;
	}
	.mine {
		background: var(--selected-wash);
	}
	.detail,
	.note {
		font-size: var(--font-size-xs);
		font-weight: var(--weight-strong);
		color: var(--readable-muted);
		font-variant-numeric: tabular-nums;
		white-space: nowrap;
	}
	.grade:hover:not(:disabled) .name {
		text-decoration: underline;
		text-underline-offset: 0.3em;
	}
	.grade:focus-visible {
		outline: var(--focus-ring);
		outline-offset: calc(-1 * var(--focus-ring-offset));
	}
	.grade:disabled {
		cursor: progress;
	}
	@media (forced-colors: active) {
		.dot {
			background: CanvasText;
		}
		.mine {
			outline: 2px solid Highlight;
		}
	}
</style>
