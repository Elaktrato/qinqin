<script lang="ts" generics="T">
	// A list the person puts in their own order (v0.11.0 design §5, §9; WorkspaceManage #398, SettingsData #397): each
	// row is the caller's content (a library Row loses its own hairline: the list draws one under the whole row), then Move up and Move down (named, 44px; the keyboard and screen-reader way) and a
	// grip at the end to drag with a finger or the mouse. While dragging the list shows where the row will land; on
	// release `onmove(key, index)` runs once. A move by button keeps focus on that button (or on the other one when the
	// row reached an end) and the new place is announced. The grip is pointer-only and hidden from assistive tech: the
	// buttons do the same. No animation, so reduced motion needs nothing.
	//
	// API: <SortList items key name label onmove>{#snippet row(item, index)}…{/snippet}</SortList>
	//   items   the rows in their current order
	//   key     a row's stable key (an id)
	//   name    a row's name for the buttons and the announcement ("Chinese")
	//   label   the list's accessible name
	//   onmove  (key, index) => void | Promise<void>: put the row at index (0-based); a rejected promise is announced
	//   row     the row's content (a link, a label and a sub line, …)
	//   keepSlot  true: a lone row (no moves) keeps the controls' space empty, so its content lines up with rows the
	//           caller lists next to it with the same space (`--sort-controls`; NavLayoutEditor's switches)
	import type { Snippet } from 'svelte';
	import { tick } from 'svelte';
	import { t } from '#lib/i18n/index.ts';
	import Icon from './Icon.svelte';
	import IconButton from './IconButton.svelte';
	import { dropIndex, previewOrder } from './sortList';

	let {
		items,
		key,
		name,
		label,
		onmove,
		row,
		keepSlot = false
	}: {
		items: readonly T[];
		key: (item: T) => number | string;
		name: (item: T) => string;
		label: string;
		onmove: (key: number | string, index: number) => void | Promise<void>;
		row: Snippet<[T, number]>;
		keepSlot?: boolean;
	} = $props();

	let status = $state('');
	let list = $state<HTMLOListElement | null>(null);
	const buttons: Record<string, HTMLElement | undefined> = $state({});

	// The drag in progress: the row's index at the start, where it would land now, and the pointer.
	let drag = $state<{ from: number; to: number; pointer: number } | null>(null);
	const shown = $derived(drag ? previewOrder(items, drag.from, drag.to) : [...items]);

	async function move(item: T, index: number, viaButton?: -1 | 1): Promise<void> {
		const k = key(item);
		const count = items.length;
		const at = Math.max(0, Math.min(count - 1, index));
		const moving = onmove(k, at);
		status = t('common.sort.moved', { item: name(item), position: at + 1, count });
		if (viaButton !== undefined) {
			await tick();
			const atEnd = viaButton === -1 ? at === 0 : at === count - 1;
			buttons[`${k}:${atEnd ? -viaButton : viaButton}`]?.focus();
		}
		try {
			await moving;
		} catch {
			status = t('common.sort.moveFailed');
		}
	}

	function middles(): number[] {
		const rows = list ? [...list.querySelectorAll<HTMLElement>(':scope > li')] : [];
		return rows.map((li) => {
			const r = li.getBoundingClientRect();
			return r.top + r.height / 2;
		});
	}

	// The middles are measured once at the start, in the order before the drag: the preview moves rows around, and
	// measuring them again would make the row jump back and forth.
	let startMids: number[] = [];

	function down(event: PointerEvent, index: number): void {
		if (event.button !== 0 || items.length < 2) return;
		event.preventDefault();
		(event.currentTarget as HTMLElement).setPointerCapture?.(event.pointerId);
		startMids = middles();
		drag = { from: index, to: index, pointer: event.pointerId };
	}

	function over(event: PointerEvent): void {
		if (!drag || event.pointerId !== drag.pointer) return;
		drag = { ...drag, to: dropIndex(event.clientY, startMids, drag.from) };
	}

	function up(event: PointerEvent): void {
		if (!drag || event.pointerId !== drag.pointer) return;
		const { from, to } = drag;
		drag = null;
		if (to !== from) void move(items[from], to);
	}

	function cancel(): void {
		drag = null;
	}
</script>

<ol class="sort-list" aria-label={label} bind:this={list}>
	{#each shown as item, index (key(item))}
		{@const k = key(item)}
		<li class:dragging={drag !== null && items[drag.from] === item}>
			<div class="content">{@render row(item, index)}</div>
			{#if items.length > 1}
				<span class="controls">
					<span class="moves">
						<IconButton
							icon="arrow-up"
							size="s"
							label={t('common.sort.moveUp', { item: name(item) })}
							disabled={index === 0}
							bind:element={buttons[`${k}:-1`]}
							onclick={() => void move(item, index - 1, -1)}
						/>
						<IconButton
							icon="arrow-down"
							size="s"
							label={t('common.sort.moveDown', { item: name(item) })}
							disabled={index === shown.length - 1}
							bind:element={buttons[`${k}:1`]}
							onclick={() => void move(item, index + 1, 1)}
						/>
					</span>
					<span
						class="grip"
						aria-hidden="true"
						onpointerdown={(event) => down(event, index)}
						onpointermove={over}
						onpointerup={up}
						onpointercancel={cancel}
						onlostpointercapture={cancel}
					>
						<Icon name="grip" />
					</span>
				</span>
			{:else if keepSlot}
				<span class="controls" aria-hidden="true"></span>
			{/if}
		</li>
	{/each}
</ol>
<p class="visually-hidden" role="status">{status}</p>

<style>
	.sort-list {
		list-style: none;
		margin: 0;
		padding: 0;
	}

	li {
		display: flex;
		align-items: center;
		gap: var(--space-1);
		min-height: var(--row-min);
		border-bottom: 1px solid var(--hair);
	}

	li.dragging {
		background: var(--selected-wash);
	}

	.content {
		flex: 1 1 auto;
		min-width: 0;
	}

	/* The list draws the hairline under the whole row; a library Row (or SwitchRow) inside does not draw its own. */
	.content :global(.row),
	.content :global(.switch-row) {
		border-bottom: 0;
	}

	/* A fixed width (--sort-controls), so rows outside the list can keep the same space. */
	.controls {
		display: inline-flex;
		flex: none;
		align-items: center;
		gap: var(--space-1);
		inline-size: var(--sort-controls);
	}

	.moves {
		display: inline-flex;
		flex: none;
	}

	.grip {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		flex: none;
		inline-size: var(--hit);
		block-size: var(--hit);
		color: var(--readable-muted);
		cursor: grab;
		touch-action: none;
	}

	li.dragging .grip {
		cursor: grabbing;
	}
</style>
