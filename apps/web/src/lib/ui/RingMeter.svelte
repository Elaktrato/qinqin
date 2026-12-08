<script lang="ts">
	// The ring meter (v0.11.0 design §9; ProgressGoals board): a ring filled to a share in the accent over a --hair
	// track. Large (96px, a 9px ring) with a short text inside (the share "68%"); small (28px, a 3.5px ring) for a
	// row of days. An image named in words by the caller ("Main goal: 34 of 50 reviews"; "Tuesday: 60% of the main
	// goal"); the ring only repeats them. A share of 1 or more fills the ring; `off` draws only the track (a vacation
	// day, a day without a goal).
	//
	// API: <RingMeter value label size? text? off? />
	//   value  the share, 0–1 (more is drawn as full)
	//   label  the accessible name: what the ring says, in words
	//   size   'l' (default) | 's'
	//   text   with size 'l', the text inside (default: the share as a percent)
	import { formatPercent } from '#lib/i18n/format.ts';

	let {
		value,
		label,
		size = 'l',
		text,
		off = false
	}: { value: number; label: string; size?: 'l' | 's'; text?: string; off?: boolean } = $props();

	const share = $derived(off || !Number.isFinite(value) ? 0 : Math.max(0, Math.min(1, value)));
	// The boards' geometry: 104 box r 44 stroke 9 drawn at 96px; 30 box r 11.5 stroke 3.5 drawn at 28px.
	const g = $derived(size === 'l' ? { box: 104, r: 44, w: 9, px: 96 } : { box: 30, r: 11.5, w: 3.5, px: 28 });
	const c = $derived(2 * Math.PI * g.r);
	const dash = $derived(`${(share * c).toFixed(1)} ${c.toFixed(1)}`);
	const inner = $derived(text ?? formatPercent(share));
</script>

<span class="ring-meter {size}" role="img" aria-label={label}>
	<svg width={g.px} height={g.px} viewBox="0 0 {g.box} {g.box}" aria-hidden="true">
		<circle class="track" cx={g.box / 2} cy={g.box / 2} r={g.r} stroke-width={g.w} />
		{#if share > 0}
			<circle
				class="fill"
				cx={g.box / 2}
				cy={g.box / 2}
				r={g.r}
				stroke-width={g.w}
				stroke-dasharray={dash}
				transform="rotate(-90 {g.box / 2} {g.box / 2})"
			/>
		{/if}
		{#if size === 'l'}<text x={g.box / 2} y={g.box / 2 + 6} text-anchor="middle">{inner}</text>{/if}
	</svg>
</span>

<style>
	.ring-meter {
		display: inline-flex;
		flex: none;
		line-height: 0;
	}
	circle {
		fill: none;
	}
	.track {
		stroke: var(--hair);
	}
	.fill {
		stroke: var(--accent);
		stroke-linecap: round;
	}
	text {
		fill: var(--text);
		font-family: var(--font-ui);
		font-size: var(--font-size-l);
		font-weight: var(--weight-heavy);
	}
	@media (forced-colors: active) {
		.track {
			stroke: GrayText;
		}
		.fill {
			stroke: CanvasText;
		}
		text {
			fill: CanvasText;
		}
	}
</style>
