<script lang="ts">
	import { t } from '#lib/i18n/index.ts';
	import { saveFile } from '#lib/native/files.ts';
	import { Button, SwitchRow } from '#lib/ui/index.ts';
	import { recoveryClipboard, recoveryFileName, recoveryText } from './recoveryCodes';

	// The recovery codes, shown once: copy, download, and confirm they are saved (the RecoveryCodes board, #368: the
	// codes in two columns between two rules, Copy and Download side by side, a switch, one primary).
	let {
		codes,
		site,
		oncontinue,
		continueLabel = t('common.action.continue')
	}: { codes: string[]; site: string; oncontinue: () => void; continueLabel?: string } = $props();

	let saved = $state(false);
	let copied = $state(false);
	let error = $state('');

	async function copy() {
		error = '';
		try {
			await navigator.clipboard.writeText(recoveryClipboard(codes));
			copied = true;
		} catch {
			error = t('account.recovery.copyFailed');
		}
	}

	// A browser downloads the file; the Android app opens its save screen (lib/native/files.ts).
	async function download() {
		error = '';
		const now = new Date();
		const blob = new Blob([recoveryText(codes, site, now)], { type: 'text/plain' });
		if ((await saveFile(recoveryFileName(now), 'text/plain', blob)) === 'failed')
			error = t('account.recovery.saveFailed');
	}
</script>

<section class="recovery" aria-labelledby="rc-title">
	<h2 id="rc-title" tabindex="-1">{t('account.recovery.title')}</h2>
	<p class="intro">{t('account.recovery.intro')}</p>
	<ul class="codes">
		{#each codes as code (code)}
			<li><code>{code}</code></li>
		{/each}
	</ul>
	<div class="pair">
		<Button wide onclick={copy}>{copied ? t('common.action.copied') : t('common.action.copy')}</Button>
		<Button wide onclick={download}>{t('account.recovery.download')}</Button>
	</div>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	<SwitchRow label={t('account.recovery.saved')} bind:checked={saved} />
	<Button variant="primary" wide disabled={!saved} onclick={oncontinue}>{continueLabel}</Button>
</section>

<style>
	.recovery {
		display: grid;
		gap: var(--space-4);
	}
	h2 {
		margin: 0;
		font-size: var(--font-size-l);
		font-weight: var(--weight-heavy);
	}
	h2:focus {
		outline: none;
	}
	.intro {
		margin: 0;
		color: var(--readable-muted);
		line-height: var(--line-body);
	}
	.codes {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: var(--space-3) var(--space-4);
		margin: 0;
		padding: var(--space-4) 0;
		list-style: none;
		border-block: 1px solid var(--line);
	}
	.codes code {
		font-family: inherit;
		font-size: var(--font-size-m);
		font-weight: var(--weight-bold);
		letter-spacing: 0.08em;
		font-variant-numeric: tabular-nums;
		overflow-wrap: anywhere;
	}
	.pair {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: var(--space-3);
	}
	.error {
		margin: 0;
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
		color: var(--readable-bad);
		font-weight: var(--weight-medium);
	}
</style>
