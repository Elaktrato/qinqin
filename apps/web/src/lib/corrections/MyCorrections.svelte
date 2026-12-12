<script lang="ts">
	// Your corrections (#333; #364 MyCorrections board): every dictionary correction you suggested, newest first, under
	// underline tabs All · n, Waiting and Decided — the word, your version, where it would go and when, the reviewer's
	// note (the reviewer is never named) and its status in words; a waiting one is withdrawn as text. An intro line
	// under the title says what the page holds, above the list or its empty state (as on the notebook). Loading, the load error and the empty list are the States pattern (LoadState, #403).
	//
	// API: <MyCorrections />
	import { errorText, loadErrorText } from '#lib/api/apiErrors.ts';
	import { myCorrections, withdrawCorrection, type Correction } from '#lib/api/corrections.ts';
	import { t } from '#lib/i18n/index.ts';
	import { formatDate } from '#lib/i18n/format.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { Button, LoadState, PageHead, StateNote, Tabs, resource } from '#lib/ui/index.ts';
	import { valueText } from './corrections';
	import { kindLabel, scopeLabel, statusLabel } from './labels';

	const mine = resource<Correction[]>(() => myCorrections());
	let tab = $state('all');
	let error = $state('');
	let notice = $state('');
	let busy = $state(false);

	const waiting = (c: Correction) => c.status === 'pending';

	async function withdraw(c: Correction): Promise<void> {
		if (busy) return;
		busy = true;
		error = '';
		try {
			await withdrawCorrection(c.id);
			mine.update((list) => list.filter((x) => x.id !== c.id));
			notice = t('entry.corrections.withdrawn');
		} catch (err) {
			error = errorText(err, t('entry.corrections.actionFailed'));
		} finally {
			busy = false;
		}
	}
</script>

<div class="mine-page">
	<PageHead title={t('entry.corrections.mine')} back="/community" />
	<p class="intro">{t('entry.corrections.mineIntro')}</p>
	<LoadState resource={mine} errorText={loadErrorText} empty={{ title: t('entry.corrections.mineEmpty') }}>
		{#snippet children(list)}
			<Tabs
				label={t('entry.corrections.mine')}
				bind:selected={tab}
				tabs={[
					{ id: 'all', label: t('entry.corrections.tab.all', { count: list.length }) },
					{ id: 'waiting', label: t('entry.corrections.tab.waiting') },
					{ id: 'decided', label: t('entry.corrections.tab.decided') }
				]}
			>
				{#snippet panel(which)}
					{@const shown = list.filter((c) => which === 'all' || (which === 'waiting') === waiting(c))}
					<ul class="mine" aria-label={t('entry.corrections.mine')}>
						{#each shown as c (c.id)}
							<li>
								<p class="head">
									<a href={`/entry/${c.entry.id}`} lang={studyLang(c.entry.language)}>
										{c.entry.written}
									</a>
									<span class="status {c.status}">{statusLabel(c.status)}</span>
								</p>
								<p class="value">{valueText(c.kind, c.after)}</p>
								<p class="meta">
									{kindLabel(c.kind)} · {scopeLabel(c.group)} · {formatDate(c.createdAt)}
								</p>
								{#if c.note}<p class="note">{t('entry.corrections.note', { note: c.note })}</p>{/if}
								{#if waiting(c)}
									<span>
										<Button
											variant="plain"
											tone="muted"
											disabled={busy}
											onclick={() => void withdraw(c)}
										>
											{t('entry.corrections.withdraw')}
										</Button>
									</span>
								{/if}
							</li>
						{:else}
							<li class="none">
								<StateNote kind="empty" layout="inline" title={t('entry.corrections.tab.none')} />
							</li>
						{/each}
					</ul>
				{/snippet}
			</Tabs>
			{#if error}<p class="error" role="alert">{error}</p>{/if}
		{/snippet}
	</LoadState>
	<p class="notice" role="status">{notice}</p>
</div>

<style>
	.mine-page {
		display: grid;
		gap: var(--space-4);
		max-width: 40rem;
	}
	.mine {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.mine li {
		display: grid;
		gap: var(--space-1);
		padding: var(--space-3) 0;
		border-bottom: 1px solid var(--hair);
	}
	.mine li.none {
		border-bottom: 0;
	}
	.head {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		gap: var(--space-3);
		margin: 0;
	}
	.head a {
		font-weight: var(--weight-strong);
		color: var(--text);
	}
	.status {
		font-size: var(--font-size-s);
		color: var(--readable-muted);
	}
	.status.approved {
		color: var(--readable-grade-good);
	}
	.status.pending {
		color: var(--reading-accent);
	}
	.value,
	.note,
	.meta,
	.intro {
		margin: 0;
		overflow-wrap: anywhere;
	}
	.value,
	.note {
		white-space: pre-line;
	}
	.intro {
		color: var(--readable-muted);
	}
	.meta {
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
	}
	.notice:empty {
		display: none;
	}
	.error {
		color: var(--readable-bad);
	}
</style>
