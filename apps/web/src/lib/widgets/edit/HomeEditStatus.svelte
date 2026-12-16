<script lang="ts">
	// What Home's edit mode (HomeWidgets, #493) says above the grid: its head while editing (the title, Done, the hint,
	// whether the layout is loading or saving, a failed read with Retry) and a failed save's alert, in and out of edit
	// mode.
	import { t } from '#lib/i18n/index.ts';
	import { Button } from '#lib/ui/index.ts';
	import type { HomeLayout } from './homeLayout.svelte.ts';

	let {
		layout,
		editing,
		closing,
		ondone,
		onsync,
		onretry,
		ondiscard
	}: {
		layout: HomeLayout;
		editing: boolean;
		/** Done waits for a save under way: "Saving…" meanwhile. */
		closing: boolean;
		ondone: () => void;
		/** Retry of a failed read. */
		onsync: () => void;
		/** Retry of a failed save. */
		onretry: () => void;
		ondiscard: () => void;
	} = $props();
</script>

{#if editing}
	<div class="edit-head">
		<h2 id="home-edit-heading" class="edit-title" tabindex="-1">{t('app.home.edit.title')}</h2>
		<Button variant="primary" onclick={ondone}>{t('common.action.done')}</Button>
		<p class="hint">{t('app.home.edit.hint')}</p>
		<p class="save-status" class:failed={layout.saveStatus === 'error'}>
			{#if layout.syncing}{t('app.home.edit.loading')}{:else if layout.saveStatus === 'saving' || closing}{t(
					'common.state.saving'
				)}{:else if layout.saveStatus === 'saved'}{t('settings.home.saved')}{/if}
		</p>
		{#if layout.syncError !== ''}
			<div class="save-error" role="alert">
				<p>{t('app.home.edit.loadFailed', { reason: layout.syncError })}</p>
				<Button onclick={onsync}>{t('settings.home.retry')}</Button>
			</div>
		{/if}
	</div>
{/if}

<!-- In and out of edit mode (a save can fail after Done, an Undo after it too): Home never shows a layout that is
     not saved without saying so. -->
{#if layout.saveStatus === 'error'}
	<div class="save-error" class:outside={!editing} role="alert" data-home-save-error>
		<p>{t('settings.home.saveFailed', { reason: layout.saveError })}</p>
		<Button onclick={onretry}>{t('settings.home.retry')}</Button>
		<Button variant="plain" onclick={ondiscard}>{t('settings.home.discard')}</Button>
	</div>
{/if}

<style>
	.hint {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}

	.edit-head {
		display: grid;
		grid-template-columns: minmax(0, 1fr) auto;
		align-items: center;
		gap: var(--space-1) var(--space-3);
	}

	.edit-head .hint,
	.edit-head .save-status,
	.edit-head .save-error {
		grid-column: 1 / -1;
	}

	.edit-title {
		margin: 0;
		font-size: var(--font-size-l);
		font-weight: var(--weight-heavy);
	}

	.edit-title:focus {
		outline: none;
	}

	.save-status {
		margin: 0;
		min-height: 1.2em;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}

	.save-status.failed {
		color: var(--readable-bad);
	}

	.save-error {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2);
	}

	.save-error.outside {
		margin-top: var(--space-6);
	}

	.save-error p {
		flex-basis: 100%;
		margin: 0;
		color: var(--readable-bad);
	}
</style>
