<script lang="ts">
	// The empty state of an account without a workspace (#368, FirstWorkspace board; the States pattern of design §5
	// with the logo): what a workspace is in one line and one way on, "Choose a language", which opens Setup.
	import Logo from '#lib/frame/Logo.svelte';
	import { t } from '#lib/i18n/index.ts';
	import { Button } from '#lib/ui/index.ts';
</script>

<section class="first" aria-labelledby="first-workspace-title" data-testid="first-workspace">
	<div class="note">
		<span class="logo"><Logo size={64} /></span>
		<h1 id="first-workspace-title">{t('app.workspaces.emptyTitle')}</h1>
		<p>{t('app.workspaces.emptyText')}</p>
	</div>
	<Button variant="primary" wide href="/setup">{t('app.workspaces.chooseLanguage')}</Button>
</section>

<style>
	.first {
		box-sizing: border-box;
		display: flex;
		flex-direction: column;
		width: 100%;
		max-width: 26rem;
		min-height: 70dvh;
		margin-inline: auto;
		padding: var(--space-5);
	}
	.note {
		flex: 1;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: var(--space-2);
		text-align: center;
	}
	.logo {
		display: flex;
		color: var(--accent);
	}
	h1 {
		margin: 0;
		font-size: var(--font-size-xl);
		font-weight: var(--weight-heavy);
		line-height: var(--line-tight);
	}
	p {
		margin: 0;
		line-height: var(--line-body);
		color: var(--readable-muted);
	}
</style>
