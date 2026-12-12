<script lang="ts">
	// The chosen photo with the box around its text (#467): a drag over the photo draws the box (a mouse, a finger or
	// a pen); the arrow keys move it and, with Shift, resize it; Escape removes it. The box is fractions of the photo
	// (lib/recognize/box), so it holds at any size the photo is shown at. Without a box the whole photo is read.
	import { boxFromDrag, nudgeBox, type Box, type Point } from '#lib/recognize/box.ts';

	let {
		src,
		alt,
		label,
		hintId,
		box = $bindable(null)
	}: { src: string; alt: string; label: string; hintId: string; box?: Box | null } = $props();

	let img = $state<HTMLImageElement | null>(null);
	let start: Point | null = null;
	let pointerId: number | null = null;
	/** The box while a drag draws it. */
	let drawing = $state<Box | null>(null);
	const shown = $derived(drawing ?? box);

	function frame(): DOMRect | null {
		return img?.getBoundingClientRect() ?? null;
	}

	function down(e: PointerEvent): void {
		if (e.button !== 0 || !e.isPrimary) return;
		start = { x: e.clientX, y: e.clientY };
		pointerId = e.pointerId;
		(e.currentTarget as HTMLElement).setPointerCapture?.(e.pointerId);
		e.preventDefault();
	}

	function move(e: PointerEvent): void {
		const f = frame();
		if (start === null || e.pointerId !== pointerId || !f) return;
		drawing = boxFromDrag(start, { x: e.clientX, y: e.clientY }, f);
	}

	function up(e: PointerEvent): void {
		const f = frame();
		if (start === null || e.pointerId !== pointerId) return;
		const drawn = f ? boxFromDrag(start, { x: e.clientX, y: e.clientY }, f) : null;
		start = null;
		pointerId = null;
		drawing = null;
		// A tap (a drag too small for text) leaves the box as it was.
		if (drawn) box = drawn;
	}

	function cancel(): void {
		start = null;
		pointerId = null;
		drawing = null;
	}

	function key(e: KeyboardEvent): void {
		if (e.key === 'Escape' && box) {
			box = null;
			e.preventDefault();
			e.stopPropagation();
			return;
		}
		// The first arrow key puts a box in the middle of the photo to move from there.
		const next = box === null ? nudgeBox(MIDDLE, e.key, false) && MIDDLE : nudgeBox(box, e.key, e.shiftKey);
		if (!next) return;
		box = next;
		e.preventDefault();
	}

	const MIDDLE: Box = { x: 0.25, y: 0.25, w: 0.5, h: 0.5 };
	const pct = (v: number): string => `${Math.round(v * 10000) / 100}%`;
</script>

<!-- An application region: the drag and the keys draw the box, which no native control does (as the profile
     picture's crop area). -->
<!-- svelte-ignore a11y_no_noninteractive_element_interactions, a11y_no_noninteractive_tabindex -->
<div
	class="photo-box"
	role="application"
	tabindex="0"
	aria-label={label}
	aria-describedby={hintId}
	onpointerdown={down}
	onpointermove={move}
	onpointerup={up}
	onpointercancel={cancel}
	onkeydown={key}
>
	<img bind:this={img} {src} {alt} draggable="false" />
	{#if shown}
		<span
			class="box"
			data-testid="photo-box"
			style:left={pct(shown.x)}
			style:top={pct(shown.y)}
			style:width={pct(shown.w)}
			style:height={pct(shown.h)}
		></span>
	{/if}
</div>

<style>
	/* The photo sizes the area; the box is placed over it in percentages of the photo. Touches draw, never scroll. */
	.photo-box {
		position: relative;
		display: inline-block;
		max-width: 100%;
		touch-action: none;
		user-select: none;
		cursor: crosshair;
		border-radius: var(--radius);
	}

	.photo-box:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}

	img {
		display: block;
		max-width: 100%;
		max-height: 55vh;
		border-radius: var(--radius);
		pointer-events: none;
	}

	.box {
		position: absolute;
		box-sizing: border-box;
		border: var(--outline-width) solid var(--accent);
		border-radius: var(--radius);
		pointer-events: none;
	}
</style>
