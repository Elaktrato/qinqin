<script lang="ts">
	import { authErrorMessage } from '#lib/api/authErrors.ts';
	import { startProviderSignIn, type ProviderButton } from '#lib/api/oidc.ts';
	import { t } from '#lib/i18n/index.ts';
	import { isShell } from '#lib/native/shell.ts';
	import { Button } from '#lib/ui/index.ts';
	import { flowStorage, goToProvider, providerButtons } from './oidcFlow';

	// One button per sign-in provider (#337): sign in, or sign up where the
	// registration mode and the provider allow it (an invite goes along). The
	// buttons name the provider as the administrator did; no logos. The Login
	// board's look (#368): an "or" rule, then full-width secondary buttons; the
	// group is named by `heading`.
	let {
		providers,
		invite = '',
		disabled = false,
		heading,
		onstart
	}: {
		providers: ProviderButton[] | undefined;
		invite?: string;
		disabled?: boolean;
		heading: string;
		onstart?: () => void;
	} = $props();

	let busy = $state('');
	let error = $state('');
	const shown = $derived(providerButtons({ providers }, isShell()));

	async function go(slug: string) {
		if (busy) return;
		busy = slug;
		error = '';
		onstart?.();
		try {
			await goToProvider(
				() => startProviderSignIn(slug, invite ? { invite } : {}),
				{ kind: 'signIn' },
				{
					storage: flowStorage(),
					assign: (url) => location.assign(url)
				}
			);
		} catch (err) {
			error = authErrorMessage(err, t('auth.oidc.startFailed'));
			busy = '';
		}
	}
</script>

{#if shown.length > 0}
	<section class="providers" aria-label={heading}>
		<p class="or" aria-hidden="true">{t('auth.oidc.or')}</p>
		<ul>
			{#each shown as p (p.slug)}
				<li>
					<Button wide disabled={disabled || busy !== ''} busy={busy === p.slug} onclick={() => go(p.slug)}>
						{t('auth.oidc.continueWith', { provider: p.name })}
					</Button>
				</li>
			{/each}
		</ul>
		{#if error}<p class="error" role="alert">{error}</p>{/if}
	</section>
{/if}

<style>
	.or {
		display: flex;
		align-items: center;
		gap: var(--space-3);
		margin: var(--space-2) 0 var(--space-3);
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
	}
	.or::before,
	.or::after {
		content: '';
		flex: 1;
		border-top: 1px solid var(--hair);
	}
	.providers ul {
		list-style: none;
		padding: 0;
		margin: 0;
		display: grid;
		gap: var(--space-2);
	}
	.providers :global(button) {
		max-width: 100%;
		overflow-wrap: anywhere;
	}
	.error {
		margin: var(--space-2) 0 0;
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
		color: var(--readable-bad);
	}
</style>
