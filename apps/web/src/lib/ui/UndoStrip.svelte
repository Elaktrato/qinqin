<script lang="ts">
	// Undo after an action (v0.11.0 design §5 "States"; States board): a dark strip at the bottom of the screen — the
	// text colour as its fill, the page colour as its text — with what happened and "Undo". It stays while the pointer
	// or the keyboard is on it and leaves after `duration` otherwise (ondismiss). A polite status, so the message is
	// read out; Undo is a real button. Above the phone bottom bar (--bottom-bar-space).
	//
	// API: <UndoStrip message actionLabel? onaction ondismiss? duration? floating? />
	//   actionLabel  default "Undo"
	//   duration     ms before it leaves on its own (default 6000; 0 = stays)
	//   floating     fixed at the bottom of the window (default); false: in the flow (the gallery, a sheet)
	import { onDestroy } from 'svelte';
	import { t } from '#lib/i18n/index.ts';

	let {
		message,
		actionLabel,
		onaction,
		ondismiss,
		duration = 6000,
		floating = true
	}: {
		message: string;
		actionLabel?: string;
		onaction: () => void;
		ondismiss?: () => void;
		duration?: number;
		floating?: boolean;
	} = $props();

	let timer: ReturnType<typeof setTimeout> | undefined;
	let held = false;

	function arm(): void {
		clearTimeout(timer);
		if (duration > 0 && !held) timer = setTimeout(() => ondismiss?.(), duration);
	}
	function hold(on: boolean): void {
		held = on;
		if (on) clearTimeout(timer);
		else arm();
	}

	$effect(() => {
		void message;
		arm();
	});
	onDestroy(() => clearTimeout(timer));
</script>

<div class="region" class:floating role="status" aria-live="polite">
	<div
		class="undo-strip"
		role="presentation"
		onpointerenter={() => hold(true)}
		onpointerleave={() => hold(false)}
		onfocusin={() => hold(true)}
		onfocusout={() => hold(false)}
	>
		<span class="message">{message}</span>
		<button type="button" class="action" onclick={onaction}>{actionLabel ?? t('common.action.undo')}</button>
	</div>
</div>

<style>
	.region {
		display: flex;
		justify-content: center;
	}
	.floating {
		position: fixed;
		inset: auto var(--space-4) calc(var(--space-4) + max(var(--bottom-bar-space, 0px), env(safe-area-inset-bottom, 0px)))
			var(--space-4);
		z-index: var(--layer-float);
		pointer-events: none;
	}
	.undo-strip {
		pointer-events: auto;
		display: flex;
		align-items: center;
		gap: var(--space-3);
		box-sizing: border-box;
		width: 100%;
		max-width: 32rem;
		padding: var(--space-1) 0.25rem var(--space-1) 0.875rem;
		border-radius: 14px;
		background: var(--text);
		color: var(--panel);
		box-shadow: var(--shadow-float);
		animation: rise var(--motion-medium) var(--ease-standard);
	}
	.message {
		flex: 1;
		font-size: var(--font-size-s);
	}
	/* The panel colour on the text-coloured strip, underlined (the accent fails on the inverted strip in Night). */
	.action {
		min-height: var(--hit);
		padding: 0 0.625rem;
		border: 0;
		border-radius: 10px;
		background: transparent;
		color: var(--panel);
		font: inherit;
		font-size: var(--font-size-s);
		font-weight: var(--weight-heavy);
		text-decoration: underline;
		text-underline-offset: 0.2em;
		cursor: pointer;
	}
	.action:focus-visible {
		outline: 2px solid var(--panel);
		outline-offset: -4px;
	}
	@keyframes rise {
		from {
			translate: 0 100%;
		}
	}
	@media (forced-colors: active) {
		.undo-strip {
			border: 1px solid CanvasText;
		}
		.action:focus-visible {
			outline-color: Highlight;
		}
	}
</style>
