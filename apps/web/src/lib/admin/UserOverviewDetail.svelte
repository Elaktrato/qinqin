<script lang="ts">
	// One user in the overview (#315): the same numbers over the last 30 learner days, the live sessions and the
	// unexpired access tokens (never their names). The actions stay in Admin -> Users.
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { getUserOverviewDetail, type OverviewDetail } from '#lib/api/overview.ts';
	import { t } from '#lib/i18n/index.ts';
	import { formatDate, formatDateTime } from '#lib/i18n/format.ts';
	import { adminUserHref } from './sections';
	import { Button, Sheet } from '#lib/ui/index.ts';
	import { formatSize } from './storageView';
	import { chartBars, reviewsLine, sinceLabel, twoStepLabel } from './overviewView';

	let { id, onclose }: { id: number; onclose: () => void } = $props();

	let detail = $state<OverviewDetail | null>(null);
	let error = $state('');

	const bars = $derived(detail ? chartBars(detail.days) : []);

	onMount(async () => {
		try {
			detail = await getUserOverviewDetail(id);
		} catch (err) {
			error = errorText(err, t('admin.overview.loadError'));
		}
	});
</script>

<Sheet open label={detail ? t('admin.overview.detail.title', { name: detail.user.username }) : t('admin.overview.title')} title={detail ? t('admin.overview.detail.title', { name: detail.user.username }) : t('admin.overview.title')} {onclose}>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	{#if detail}
		{@const u = detail.user}
		<p class="muted">{t('admin.overview.privacy')}</p>
		<p>{sinceLabel(u.activity)} · {reviewsLine(u.activity)}</p>

		<h3>{t('admin.overview.detail.chart')}</h3>
		<p class="muted">{t('admin.overview.detail.activeDays', { count: detail.activeDays30 })}</p>
		<ol class="chart" data-testid="overview-chart">
			{#each bars as b (b.day)}
				<li class:active={b.active} title={b.label}>
					<span class="bar" style:height="{Math.max(b.height * 100, b.active ? 4 : 1)}%"></span>
					<span class="visually-hidden">{b.label}</span>
				</li>
			{/each}
		</ol>

		<h3>{t('admin.overview.detail.account')}</h3>
		<ul class="plain">
			<li>{t('admin.overview.detail.created', { date: formatDate(u.createdAt) })}</li>
			<li>
				{u.security.lastSignInAt
					? t('admin.overview.detail.lastSignIn', { date: formatDateTime(u.security.lastSignInAt) })
					: t('admin.overview.detail.noSignIn')}
			</li>
			<li>{twoStepLabel(u.security)}</li>
			<li>{u.storageBytes === null ? t('admin.overview.storageUnknown') : t('admin.overview.storage', { size: formatSize(u.storageBytes) })}</li>
			<li>{u.groups.length > 0 ? t('admin.overview.detail.groups', { names: u.groups.map((g) => g.name).join(', ') }) : t('admin.users.groups.none')}</li>
		</ul>

		<h3>{t('admin.overview.detail.sessions')}</h3>
		{#if detail.sessions.length === 0}
			<p class="muted">{t('admin.overview.detail.noSessions')}</p>
		{:else}
			<ul class="plain">
				{#each detail.sessions as s, i (i)}
					<li>
						{t('admin.overview.detail.sessionLine', { device: s.device, start: formatDate(s.createdAt), used: formatDateTime(s.lastUsedAt) })}
					</li>
				{/each}
			</ul>
		{/if}

		<h3>{t('admin.overview.detail.tokens')}</h3>
		{#if detail.tokens.length === 0}
			<p class="muted">{t('admin.overview.detail.noTokens')}</p>
		{:else}
			<ul class="plain">
				{#each detail.tokens as tk, i (i)}
					<li>
						{t('admin.overview.detail.tokenLine', {
							scope: tk.scope === 'write' ? t('settings.tokens.readWrite') : t('settings.tokens.readOnly'),
							date: formatDate(tk.expiresAt)
						})}
						· {tk.lastUsedAt ? t('admin.overview.detail.lastUsed', { date: formatDate(tk.lastUsedAt) }) : t('admin.overview.detail.neverUsed')}
					</li>
				{/each}
			</ul>
		{/if}

		<p><a href={adminUserHref(u.id)}>{t('admin.overview.detail.manage')}</a></p>
	{:else if !error}
		<p role="status">{t('common.loading')}</p>
	{/if}
	<Button variant="plain" tone="muted" wide onclick={onclose}>{t('common.action.close')}</Button>
</Sheet>

<style>
	h3 {
		margin: var(--space-4) 0 var(--space-2);
		font-size: var(--font-size-l);
		font-weight: var(--weight-strong);
	}
	p {
		overflow-wrap: anywhere;
	}
	.chart {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		grid-template-columns: repeat(30, minmax(0, 1fr));
		gap: 2px;
		align-items: end;
		height: 5rem;
		border-bottom: 1px solid var(--line);
	}
	.chart li {
		height: 100%;
		display: flex;
		align-items: end;
	}
	.bar {
		display: block;
		width: 100%;
		background: var(--line);
		border-radius: 2px 2px 0 0;
	}
	.chart li.active .bar {
		background: var(--accent);
	}
	.plain {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		gap: var(--space-1);
		overflow-wrap: anywhere;
	}
	.muted {
		color: var(--readable-muted);
	}
	.error {
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
