<script lang="ts">
	// Settings → Privacy → Blocked people (#329): who the person blocked, with Unblock. Blocking happens where a
	// person is shown (a group's page, later friends and comments); it works both ways and the other person is never
	// told. Loading, the load error and the empty list are the States pattern (LoadState, #403).
	import { errorText, loadErrorText } from '#lib/api/apiErrors.ts';
	import { listBlocks, unblockPerson, type BlockedPerson } from '#lib/api/safety.ts';
	import { t } from '#lib/i18n/index.ts';
	import { formatDate } from '#lib/i18n/format.ts';
	import { Button, LoadState, resource, Section } from '#lib/ui/index.ts';

	const blocked = resource<BlockedPerson[]>(() => listBlocks());
	let error = $state('');
	let notice = $state('');
	let busy = $state(false);

	async function unblock(p: BlockedPerson): Promise<void> {
		if (busy) return;
		busy = true;
		error = '';
		notice = '';
		try {
			await unblockPerson(p.userId);
			blocked.update((list) => list.filter((x) => x.userId !== p.userId));
			notice = t('safety.blocked.unblocked', { name: p.username });
		} catch (err) {
			error = errorText(err, t('safety.blocked.unblockError'));
		} finally {
			busy = false;
		}
	}
</script>

<Section title={t('safety.blocked.title')} level={3}>
	<p class="muted">{t('safety.blocked.intro')}</p>
	<LoadState
		resource={blocked}
		layout="inline"
		level={4}
		errorText={loadErrorText}
		empty={{ title: t('safety.blocked.none') }}
	>
		{#snippet children(list)}
			<ul class="rows" aria-label={t('safety.blocked.title')}>
				{#each list as p (p.userId)}
					<li>
						<span class="name">{p.username}</span>
						<span class="muted">{t('safety.blocked.since', { date: formatDate(p.blockedAt) })}</span>
						<Button
							disabled={busy}
							aria-label={t('safety.blocked.unblockNamed', { name: p.username })}
							onclick={() => void unblock(p)}
						>
							{t('safety.blocked.unblock')}
						</Button>
					</li>
				{/each}
			</ul>
			{#if error}<p class="error" role="alert">{error}</p>{/if}
		{/snippet}
	</LoadState>
	<p class="notice" role="status">{notice}</p>
</Section>

<style>
	.rows {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		gap: var(--space-2);
	}

	.rows li {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: center;
	}

	.name {
		font-weight: var(--weight-strong);
		overflow-wrap: anywhere;
	}

	.muted {
		color: var(--readable-muted);
	}

	.notice:empty {
		display: none;
	}

	.error {
		color: var(--readable-bad);
	}
</style>
