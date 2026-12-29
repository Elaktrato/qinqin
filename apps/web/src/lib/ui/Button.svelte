<script lang="ts">
	// A text button (v0.11.0 design §5, #355): one primary action per view, 52px high, filled accent with
	// --on-accent text; secondary 48px with a 1.5px --line outline; quiet actions are accent text links (`plain`);
	// destructive actions are text (`tone="danger"`, usually `plain`, at the bottom of a view: ActionPair), never a
	// big red button. Corners follow the person's corner setting (--radius-button, 18px by default).
	//
	// API: <Button variant? tone? type? href? disabled? busy? icon? wide? onclick? …rest>text</Button>
	//   variant  'secondary' (default) | 'primary' | 'plain' | 'filled'
	//            filled: the same fill as primary at the secondary height, for a second filled action that is not
	//            the view's primary (rare)
	//   tone     'default' | 'danger' (destructive: --readable-bad text; secondary keeps a --bad outline) | 'muted'
	//            (a quiet text action beside a destructive one: --readable-muted, e.g. "Leave")
	//   type     'button' (default) | 'submit' | 'reset'
	//   form     the id of the form a submit button belongs to (a Dialog action outside its form)
	//   href     renders a link styled as the button
	//   busy     aria-busy + disabled while an action runs
	//   icon     a decorative IconName before the text
	//   wide     fills the width of its container (the primary at the bottom of a phone view or a sheet)
	import type { Snippet } from 'svelte';
	import type { HTMLAttributes } from 'svelte/elements';
	import Icon from './Icon.svelte';
	import type { IconName } from './icons/lucide';

	type Props = {
		variant?: 'primary' | 'secondary' | 'plain' | 'filled';
		tone?: 'default' | 'danger' | 'muted';
		type?: 'button' | 'submit' | 'reset';
		form?: string;
		href?: string;
		disabled?: boolean;
		busy?: boolean;
		icon?: IconName;
		wide?: boolean;
		onclick?: (e: MouseEvent) => void;
		element?: HTMLElement;
		children: Snippet;
	} & Omit<HTMLAttributes<HTMLElement>, 'onclick' | 'children'>;

	let {
		variant = 'secondary',
		tone = 'default',
		type = 'button',
		form,
		href,
		disabled = false,
		busy = false,
		icon,
		wide = false,
		onclick,
		element = $bindable(),
		children,
		class: className = '',
		...rest
	}: Props = $props();

	const classes = $derived(
		`button ${variant}${tone === 'default' ? '' : ` ${tone}`}${wide ? ' wide' : ''}${className ? ` ${className}` : ''}`
	);
</script>

{#if href}
	<a bind:this={element} class={classes} {href} {onclick} {...rest}>
		{#if icon}<Icon name={icon} size="s" />{/if}{@render children()}
	</a>
{:else}
	<button
		bind:this={element}
		class={classes}
		{type}
		{form}
		disabled={disabled || busy}
		aria-busy={busy ? 'true' : undefined}
		{onclick}
		{...rest}
	>
		{#if icon}<Icon name={icon} size="s" />{/if}{@render children()}
	</button>
{/if}

<style>
	.button {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		gap: var(--space-2);
		box-sizing: border-box;
		min-height: var(--control-secondary);
		padding: var(--space-2) var(--space-5);
		border: var(--outline-width) solid transparent;
		border-radius: var(--radius-button);
		background: transparent;
		color: var(--text);
		font: inherit;
		font-size: 0.9375rem;
		font-weight: var(--weight-bold);
		line-height: var(--line-tight);
		text-align: center;
		text-decoration: none;
		cursor: pointer;
		transition:
			background-color var(--motion-fast) var(--ease-standard),
			border-color var(--motion-fast) var(--ease-standard);
	}
	.button:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	/* Hover never changes the text colour or the fill (a tint or --raised
	   under coloured text drops below 4.5:1 in some themes): an underline,
	   and a stronger outline for secondary. Button.contrast.test.ts. */
	.button:hover:not(:disabled) {
		text-decoration: underline;
		text-underline-offset: 0.2em;
	}
	.primary {
		min-height: var(--control-primary);
		background: var(--accent);
		color: var(--on-accent);
		font-size: var(--font-size-m);
	}
	.secondary {
		border-color: var(--line);
	}
	.secondary:hover:not(:disabled) {
		border-color: var(--text);
	}
	/* A quiet action: accent text, no box, still a 44px target. */
	.plain {
		min-height: var(--hit);
		padding-inline: var(--space-2);
		color: var(--reading-accent);
	}
	.filled {
		background: var(--accent);
		color: var(--on-accent);
	}
	.danger {
		color: var(--readable-bad);
	}
	.muted {
		color: var(--readable-muted);
	}
	.secondary.danger {
		border-color: var(--bad);
	}
	.wide {
		display: flex;
		width: 100%;
	}
	.button:disabled {
		background: transparent;
		border-color: var(--hair);
		color: var(--readable-muted);
		cursor: not-allowed;
	}
	.plain:disabled {
		border-color: transparent;
	}
	/* A primary that cannot be pressed yet (a lesson's Continue before an answer) stays the main action, faded, so it
	   is not mistaken for a secondary button. */
	.primary:disabled {
		background: color-mix(in srgb, var(--accent) 38%, var(--panel));
		border-color: transparent;
		color: var(--on-accent);
	}
	.button[aria-busy='true'] {
		cursor: progress;
	}
	@media (forced-colors: active) {
		.button {
			border-color: ButtonText;
		}
		.plain {
			border-color: transparent;
			text-decoration: underline;
		}
		.button:disabled {
			border-color: GrayText;
			color: GrayText;
		}
		.button:focus-visible {
			outline-color: Highlight;
		}
	}
</style>
