<script lang="ts">
	// Your suggestions (#333): every dictionary correction the learner suggested, newest first, with its status and
	// the reviewer's note (the reviewer is never named); a waiting one can be withdrawn.
	//
	// API: <MyCorrections />
	import { onMount } from 'svelte';
	import { errorText } from '$lib/api/apiErrors';
	import { myCorrections, withdrawCorrection, type Correction } from '$lib/api/corrections';
	import { t } from '$lib/i18n';
	import { formatDate } from '$lib/i18n/format';
	import { studyLang } from '$lib/i18n/lang';
	import { Button, Chip } from '$lib/ui';
	import { valueText } from './corrections';
	import { kindLabel, scopeLabel, statusLabel } from './labels';

	let list = $state<Correction[]>([]);
	let phase = $state<'loading' | 'ready' | 'error'>('loading');
	let error = $state('');
	let notice = $state('');
	let busy = $state(false);

	async function load(): Promise<void> {
		try {
			list = await myCorrections();
			phase = 'ready';
		} catch (err) {
			error = errorText(err, t('entry.corrections.loadFailed'));
			phase = 'error';
		}
	}
	onMount(() => void load());

	async function withdraw(c: Correction): Promise<void> {
		if (busy) return;
		busy = true;
		error = '';
		try {
			await withdrawCorrection(c.id);
			list = list.filter((x) => x.id !== c.id);
			notice = t('entry.corrections.withdrawn');
		} catch (err) {
			error = errorText(err, t('entry.corrections.actionFailed'));
		} finally {
			busy = false;
		}
	}
</script>

{#if phase === 'loading'}
	<p role="status">{t('entry.corrections.loading')}</p>
{:else if phase === 'error'}
	<p class="error" role="alert">{error}</p>
{:else if list.length === 0}
	<p>{t('entry.corrections.mineEmpty')}</p>
{:else}
	<ul class="mine" aria-label={t('entry.corrections.mine')}>
		{#each list as c (c.id)}
			<li>
				<p class="head">
					<a href={`/entry/${c.entry.id}`} lang={studyLang(c.entry.language)}>{c.entry.written}</a>
					<Chip>{kindLabel(c.kind)}</Chip>
					<Chip tone={c.status === 'approved' ? 'good' : undefined}>{statusLabel(c.status)}</Chip>
				</p>
				<p class="value">{valueText(c.kind, c.after)}</p>
				<p class="muted">{scopeLabel(c.group)} · {formatDate(c.createdAt)}</p>
				{#if c.note}<p class="note">{t('entry.corrections.note', { note: c.note })}</p>{/if}
				{#if c.status === 'pending'}
					<Button variant="plain" disabled={busy} onclick={() => void withdraw(c)}>{t('entry.corrections.withdraw')}</Button>
				{/if}
			</li>
		{/each}
	</ul>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
{/if}
<p class="notice" role="status">{notice}</p>

<style>
	.mine {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		gap: var(--space-4);
	}

	.mine li {
		display: grid;
		gap: var(--space-1);
		padding-block-end: var(--space-3);
		border-block-end: 1px solid var(--hair);
	}

	.head {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: center;
		margin: 0;
	}

	.value,
	.note {
		margin: 0;
		overflow-wrap: anywhere;
		white-space: pre-line;
	}

	.muted {
		margin: 0;
		color: var(--readable-muted);
	}

	.notice:empty {
		display: none;
	}

	.error {
		color: var(--readable-bad);
	}
</style>
