<script lang="ts">
	// An on-screen keyboard (#712): letter keys in rows, then a row with an optional order toggle, the hyphen, Space,
	// Backspace and an optional Enter key. It types into the field it belongs to (`target`), at that field's caret, and
	// fires the field's `input` event, so a `bind:value` on the field sees the text. A pointer press never takes the
	// focus from the field (a phone's own keyboard stays down when the field has inputmode="none"); from the keyboard
	// the keys are one tab stop, arrow keys move between them and Enter or Space presses one. Open style: soft keys on
	// --raised, no frame; at least 44px high, as wide as the row allows (12 keys fit a 360px phone).
	//
	// API: <ScreenKeyboard label rows target lang? disabled? alternate? enter? compose? onchar? />
	//   label      the keyboard's accessible name (t(…)), e.g. "Russian keyboard"
	//   rows       the letter keys, row by row (lib/languages/screenKeyboard.ts has the layouts)
	//   target     the <input> or <textarea> it types into (a Field's bound `element`)
	//   lang       the letters' language
	//   disabled   every key off (the field is done)
	//   alternate  a toggle key at the start of the last row: { label, pressed, onchange } (the phonetic order)
	//   enter      an Enter key at its end: { label, run } (Search)
	//   compose    how letter keys join (Hangul jamo into blocks): { add(last, key), back(last) }. `add` gives the text
	//              that replaces the block being written (null: the key does not join and is typed as it is), whose last
	//              character is then the block being written; `back` gives that block less its last letter ('' ends it).
	//              A block is being written while the keys follow each other at the caret.
	//   onchar     called after a letter key was typed (a one-press Shift lets go)
	import { t } from '#lib/i18n/index.ts';
	import Icon from './Icon.svelte';

	type Toggle = { label: string; pressed: boolean; onchange: (pressed: boolean) => void };
	type Action = { label: string; run: () => void };
	type Composer = { add: (last: string | null, key: string) => string | null; back: (last: string) => string };
	type Key =
		| { kind: 'char'; text: string; name: string; label: string; wide?: boolean }
		| { kind: 'backspace' }
		| { kind: 'alternate'; toggle: Toggle }
		| { kind: 'enter'; action: Action };

	let {
		label,
		rows,
		target,
		lang,
		disabled = false,
		alternate,
		enter,
		compose,
		onchar
	}: {
		label: string;
		rows: readonly (readonly string[])[];
		target: HTMLInputElement | HTMLTextAreaElement | null | undefined;
		lang?: string;
		disabled?: boolean;
		alternate?: Toggle;
		enter?: Action;
		compose?: Composer;
		onchar?: () => void;
	} = $props();

	// The block being written (compose): the field and the caret right after it. Any other caret ends it.
	let writing: { field: HTMLInputElement | HTMLTextAreaElement; end: number; block: string } | null = null;

	const grid = $derived<Key[][]>([
		...rows.map((row) => row.map((text): Key => ({ kind: 'char', text, name: text, label: text }))),
		[
			...(alternate ? [{ kind: 'alternate', toggle: alternate } as Key] : []),
			{ kind: 'char', text: '-', name: '-', label: '-' },
			{ kind: 'char', text: ' ', name: t('common.keyboard.space'), label: '', wide: true },
			{ kind: 'backspace' },
			...(enter ? [{ kind: 'enter', action: enter } as Key] : [])
		]
	]);

	// The one key in the tab order (roving focus): [row, column], clamped to the grid as it changes.
	let at = $state<[number, number]>([0, 0]);
	const active = $derived.by<[number, number]>(() => {
		const r = Math.min(at[0], grid.length - 1);
		return [r, Math.min(at[1], grid[r].length - 1)];
	});
	let element = $state<HTMLDivElement>();

	/** The block being written in `field` at its caret, or null. */
	function writtenBlock(field: HTMLInputElement | HTMLTextAreaElement, start: number, end: number): string | null {
		if (writing === null || writing.field !== field || start !== end || start !== writing.end || start === 0)
			return null;
		// The field may have changed under the caret (a value set by code, typing on another keyboard): the block is
		// only still being written while the character before the caret is the one the keys wrote.
		const last = [...field.value.slice(0, start)].at(-1) ?? null;
		return last === writing.block ? last : null;
	}

	/** composeEdit types or deletes through the composer; false when the composer does not take the key. */
	function composeEdit(field: HTMLInputElement | HTMLTextAreaElement, insert: string | null): boolean {
		if (compose === undefined) return false;
		const start = field.selectionStart ?? field.value.length;
		const end = field.selectionEnd ?? start;
		const last = writtenBlock(field, start, end);
		if (insert === null) {
			if (last === null) return false;
			const left = compose.back(last);
			field.setRangeText(left, start - last.length, start, 'end');
			writing =
				left === '' ? null : { field, end: start - last.length + left.length, block: [...left].at(-1) ?? '' };
		} else {
			const out = compose.add(last, insert);
			if (out === null) return false;
			const from = last === null ? start : start - last.length;
			field.setRangeText(out, from, last === null ? end : start, 'end');
			writing = { field, end: from + out.length, block: [...out].at(-1) ?? '' };
		}
		field.dispatchEvent(new Event('input', { bubbles: true }));
		return true;
	}

	function edit(insert: string | null): void {
		const field = target;
		if (!field || field.disabled || field.readOnly) return;
		if (composeEdit(field, insert)) return;
		writing = null;
		const start = field.selectionStart ?? field.value.length;
		const end = field.selectionEnd ?? start;
		if (insert !== null) field.setRangeText(insert, start, end, 'end');
		else if (start !== end) field.setRangeText('', start, end, 'end');
		else if (start > 0) {
			// One code point back (a letter outside the BMP is two code units).
			const before = field.value.slice(0, start);
			const last = [...before].at(-1) ?? '';
			field.setRangeText('', start - last.length, start, 'end');
		} else return;
		field.dispatchEvent(new Event('input', { bubbles: true }));
	}

	function press(key: Key): void {
		if (key.kind === 'char') {
			edit(key.text);
			onchar?.();
		} else if (key.kind === 'backspace') edit(null);
		else if (key.kind === 'alternate') key.toggle.onchange(!key.toggle.pressed);
		else {
			// Enter finishes the block being written, as a Hangul input method does: a letter after it starts a new one.
			writing = null;
			key.action.run();
		}
	}

	function onkeydown(event: KeyboardEvent, r: number, c: number): void {
		let next: [number, number] | null = null;
		const rtl = (event.currentTarget as HTMLElement).matches(':dir(rtl)');
		if (event.key === 'ArrowRight') next = [r, Math.min(c + (rtl ? -1 : 1), grid[r].length - 1)];
		else if (event.key === 'ArrowLeft') next = [r, Math.max(c - (rtl ? -1 : 1), 0)];
		else if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
			const to = r + (event.key === 'ArrowDown' ? 1 : -1);
			if (to < 0 || to >= grid.length) return;
			// The key below or above at about the same place along the row.
			const place = (c + 0.5) / grid[r].length;
			next = [to, Math.min(Math.floor(place * grid[to].length), grid[to].length - 1)];
		} else if (event.key === 'Home') next = [r, 0];
		else if (event.key === 'End') next = [r, grid[r].length - 1];
		if (next === null) return;
		event.preventDefault();
		next[1] = Math.max(0, next[1]);
		at = next;
		element?.querySelector<HTMLButtonElement>(`[data-key="${next[0]}-${next[1]}"]`)?.focus();
	}

	/** Whether the key's text says its name (a letter): then it needs no aria-label. */
	function shownName(key: Key): boolean {
		return key.kind === 'char' && key.label === key.name;
	}

	function keyName(key: Key): string {
		if (key.kind === 'char') return key.name;
		if (key.kind === 'backspace') return t('common.keyboard.backspace');
		if (key.kind === 'alternate') return key.toggle.label;
		return key.action.label;
	}
</script>

<div class="screen-keyboard" role="group" aria-label={label} bind:this={element}>
	{#each grid as row, r (r)}
		<div class="row">
			{#each row as key, c (c)}
				{@const name = keyName(key)}
				<button
					type="button"
					class="key {key.kind}"
					class:wide={key.kind === 'char' && key.wide}
					aria-label={shownName(key) ? undefined : name}
					aria-pressed={key.kind === 'alternate' ? key.toggle.pressed : undefined}
					tabindex={active[0] === r && active[1] === c ? 0 : -1}
					lang={key.kind === 'char' ? lang : undefined}
					data-key="{r}-{c}"
					{disabled}
					onmousedown={(event) => event.preventDefault()}
					onclick={() => {
						at = [r, c];
						press(key);
					}}
					onkeydown={(event) => onkeydown(event, r, c)}
				>
					{#if key.kind === 'char'}{key.label}{:else if key.kind === 'backspace'}<Icon
							name="backspace"
							size="s"
						/>{:else if key.kind === 'alternate'}{key.toggle.label}{:else}{key.action.label}{/if}
				</button>
			{/each}
		</div>
	{/each}
</div>

<style>
	.screen-keyboard {
		display: grid;
		gap: var(--space-1);
		width: 100%;
		max-width: 36rem;
		margin-inline: auto;
		user-select: none;
		-webkit-user-select: none;
	}
	.row {
		display: flex;
		justify-content: center;
		gap: calc(var(--space-1) / 2);
	}
	.key {
		flex: 1 1 0;
		min-width: 0;
		max-width: 3rem;
		min-height: var(--hit);
		padding: 0;
		border: 0;
		border-radius: var(--radius);
		background: var(--raised);
		color: var(--text);
		font: inherit;
		font-size: var(--font-size-l);
		line-height: 1;
		cursor: pointer;
		touch-action: manipulation;
	}
	.key.wide {
		flex-grow: 4;
		max-width: none;
	}
	.key.backspace {
		flex-grow: 2;
		max-width: 6rem;
	}
	/* A word key (Phonetic, Search) is as wide as its word on one line: never broken inside the word. */
	.key.alternate,
	.key.enter {
		flex: 0 0 auto;
		max-width: none;
		padding-inline: var(--space-2);
		font-size: var(--font-size-xs);
		font-weight: var(--weight-strong);
		white-space: nowrap;
	}
	.key.alternate[aria-pressed='true'],
	.key.enter {
		background: var(--accent);
		color: var(--on-accent);
	}
	.key:hover:not(:disabled) {
		background: var(--line);
	}
	.key.alternate[aria-pressed='true']:hover,
	.key.enter:hover:not(:disabled) {
		background: var(--accent);
	}
	.key:active:not(:disabled) {
		background: var(--line);
	}
	.key:disabled {
		color: var(--readable-muted);
		cursor: default;
	}
	.key:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	@media (forced-colors: active) {
		.key {
			border: 1px solid ButtonText;
		}
		.key.alternate[aria-pressed='true'] {
			outline: 3px solid Highlight;
		}
	}
</style>
