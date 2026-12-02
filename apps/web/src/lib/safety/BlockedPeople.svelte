<script lang="ts">
	// Settings → Privacy → Blocked people (#329): who the person blocked, with Unblock. Blocking happens where a
	// person is shown (a group's page, later friends and comments); it works both ways and the other person is never
	// told.
	import { errorText } from '$lib/api/apiErrors';
	import { listBlocks, unblockPerson, type BlockedPerson } from '$lib/api/safety';
	import { t } from '$lib/i18n';
	import { formatDate } from '$lib/i18n/format';
	import { Button, Section } from '$lib/ui';

	let list = $state<BlockedPerson[]>([]);
	let phase = $state<'loading' | 'ready' | 'error'>('loading');
	let error = $state('');
	let notice = $state('');
	let busy = $state(false);

	async function load(): Promise<void> {
		try {
			list = await listBlocks();
			phase = 'ready';
		} catch (err) {
			error = errorText(err, t('safety.blocked.loadError'));
			phase = 'error';
		}
	}
	$effect(() => {
		void load();
	});

	async function unblock(p: BlockedPerson): Promise<void> {
		if (busy) return;
		busy = true;
		error = '';
		notice = '';
		try {
			await unblockPerson(p.userId);
			list = list.filter((x) => x.userId !== p.userId);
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
	{#if phase === 'loading'}
		<p role="status">{t('safety.blocked.loading')}</p>
	{:else if phase === 'error'}
		<p class="error" role="alert">{error}</p>
		<Button onclick={() => ((phase = 'loading'), void load())}>{t('common.action.retry')}</Button>
	{:else}
		{#if list.length === 0}
			<p>{t('safety.blocked.none')}</p>
		{:else}
			<ul class="rows" aria-label={t('safety.blocked.title')}>
				{#each list as p (p.userId)}
					<li>
						<span class="name">{p.username}</span>
						<span class="muted">{t('safety.blocked.since', { date: formatDate(p.blockedAt) })}</span>
						<Button disabled={busy} aria-label={t('safety.blocked.unblockNamed', { name: p.username })} onclick={() => void unblock(p)}
							>{t('safety.blocked.unblock')}</Button
						>
					</li>
				{/each}
			</ul>
		{/if}
		{#if error}<p class="error" role="alert">{error}</p>{/if}
		<p class="notice" role="status">{notice}</p>
	{/if}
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
