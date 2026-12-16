<script lang="ts">
	// The signed-out and first-run screens (v0.11.0 Getting started boards, #368): one narrow column, no box. Two heads:
	//   logo   the 64px logo over a centred 24px title (Login, SignUp, SignUpWaiting, FirstWorkspace), with an
	//          optional line under it (`under`: the server in the Android shell);
	//   back   a 56px bar with the back chevron, then a 26px title and a muted sub line (ForgotPassword, TwoStepSignIn,
	//          SignInCode, ResetPassword, ForcedPassword, TwoStepSetup, RecoveryCodes, LevelCheck).
	// The content follows; `footer` sits at the bottom of the screen on a phone ("New here? Create an account").
	// The title is the page's h1; focusTitle() moves focus to it after a view change, so a screen reader starts there.
	// A server with its own branding (#339) shows its logo instead of qinqin's and its name over the title, with a band
	// in its accent colour; the logo screens end with the links to its legal pages.
	//
	// API: <AuthScreen title sub? logo? back? kicker? bar? under? footer?>content</AuthScreen>
	//   back    { href } or { onclick } (a view of the same page), with an optional label (default "Back")
	//   kicker  a short line in the back bar where a title would be ("Level check")
	//   bar     a snippet in the middle of the back bar (Setup's step dots)
	import type { Snippet } from 'svelte';
	import { tick } from 'svelte';
	import { t } from '#lib/i18n/index.ts';
	import Logo from '#lib/frame/Logo.svelte';
	import { IconButton } from '#lib/ui/index.ts';
	import { existingApp } from '#lib/context/context.ts';
	import BrandLogo from '#lib/branding/BrandLogo.svelte';
	import LegalLinks from '#lib/branding/LegalLinks.svelte';

	// Tests may render a screen without the app; it then shows qinqin's own look.
	const brand = existingApp()?.branding ?? null;

	let {
		title,
		sub,
		logo = false,
		back,
		kicker,
		bar,
		under,
		footer,
		children
	}: {
		title: string;
		sub?: string;
		logo?: boolean;
		back?: { href?: string; onclick?: () => void; label?: string };
		kicker?: string;
		bar?: Snippet;
		under?: Snippet;
		footer?: Snippet;
		children?: Snippet;
	} = $props();

	let heading: HTMLHeadingElement | undefined = $state();

	/** Focus the title (after the screen changed its view). */
	export async function focusTitle(): Promise<void> {
		await tick();
		heading?.focus();
	}
</script>

<div class="auth auth-screen" class:with-logo={logo}>
	{#if logo}
		<div class="logo-head">
			{#if brand?.accentColor}<span class="band" style:background={brand.accentColor} aria-hidden="true"
				></span>{/if}
			{#if brand?.logoUrl}
				<span class="logo"><BrandLogo path={brand.logoUrl} alt={brand.name || t('app.name')} /></span>
			{:else}
				<span class="logo"><Logo size={64} /></span>
			{/if}
			{#if brand?.name}<p class="brand-name">{brand.name}</p>{/if}
			<h1 tabindex="-1" bind:this={heading}>{title}</h1>
			{#if under}{@render under()}{/if}
			{#if sub}<p class="sub">{sub}</p>{/if}
		</div>
	{:else}
		<div class="bar">
			{#if back}
				<IconButton
					icon="back"
					label={back.label ?? t('common.action.back')}
					href={back.href}
					onclick={back.onclick}
					tooltip={false}
				/>
			{/if}
			{#if kicker}<span class="kicker">{kicker}</span>{/if}
			{#if bar}<div class="bar-middle">{@render bar()}</div>
				<span class="bar-end" aria-hidden="true"></span>{/if}
		</div>
		<h1 class="big" tabindex="-1" bind:this={heading}>{title}</h1>
		{#if sub}<p class="sub">{sub}</p>{/if}
	{/if}
	<div class="body">
		{@render children?.()}
	</div>
	{#if footer || logo}
		<div class="footer">
			{@render footer?.()}
			{#if logo}<LegalLinks />{/if}
		</div>
	{/if}
</div>

<style>
	/* The column fills the screen so the footer sits at the bottom; on a wide screen it stays a phone's width. */
	.auth-screen {
		box-sizing: border-box;
		display: flex;
		flex-direction: column;
		width: 100%;
		max-width: 26rem;
		min-height: calc(100dvh - var(--safe-top));
		margin-inline: auto;
		padding: 0 var(--space-5) var(--space-5);
	}
	.with-logo {
		padding-top: var(--space-6);
	}
	.logo-head {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: var(--space-1);
		text-align: center;
	}
	.logo {
		display: flex;
		margin-bottom: var(--space-2);
		color: var(--accent);
	}
	/* The server's accent colour, as a band only: no text sits on it, so any colour reads. */
	.band {
		width: 3rem;
		height: 0.25rem;
		margin-bottom: var(--space-3);
		border-radius: var(--radius);
	}
	.brand-name {
		margin: 0;
		font-size: var(--font-size-m);
		font-weight: var(--weight-heavy);
		color: var(--readable-muted);
		overflow-wrap: anywhere;
	}
	h1 {
		margin: 0;
		font-size: var(--font-size-xl);
		font-weight: var(--weight-heavy);
		line-height: var(--line-tight);
		overflow-wrap: anywhere;
	}
	h1:focus {
		outline: none;
	}
	.bar {
		display: flex;
		align-items: center;
		gap: var(--space-1);
		min-height: 3.5rem;
		margin-inline-start: calc(-1 * var(--space-3));
	}
	.bar-middle {
		flex: 1;
		display: flex;
		justify-content: center;
	}
	.bar-end {
		flex: none;
		width: var(--hit);
	}
	.kicker {
		flex: 1;
		min-width: 0;
		font-size: var(--font-size-m);
		font-weight: var(--weight-heavy);
	}
	.big {
		font-size: var(--font-size-xl);
	}
	.sub {
		margin: var(--space-2) 0 0;
		font-size: var(--font-size-m);
		line-height: var(--line-body);
		color: var(--readable-muted);
	}
	.body {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
		margin-top: var(--space-5);
	}
	.footer {
		display: grid;
		gap: var(--space-3);
		margin-top: auto;
		padding-top: var(--space-5);
		text-align: center;
		color: var(--readable-muted);
	}
	/* The content's own paragraphs: no browser margins, the column's gap spaces them. */
	.body :global(p) {
		margin: 0;
	}
</style>
