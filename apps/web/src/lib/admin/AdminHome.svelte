<script lang="ts">
	// The server admin home (#367; AdminHome board): the server's totals (people, active this week, storage, open
	// reports; the dashboard's answer, docs/contracts/dashboard/ — counts only, never a person), then the admin area as
	// an icon grid in three groups with the same totals as badges (lib/admin/sections.ts). The activity log is in the
	// head; every server total behind "All totals".
	//
	// API: <AdminHome />
	import { dashboardHealth, getDashboard, type DashboardAnswer, type DashboardHealth } from '#lib/api/dashboard.ts';
	import { t } from '#lib/i18n/index.ts';
	import { formatBytes, formatNumber } from '#lib/i18n/format.ts';
	import { Button, IconTile, PageHead, SectionHeading, Stat, resource } from '#lib/ui/index.ts';
	import { adminSectionHref, adminTiles, type AdminTotals } from './sections';

	const dashboard = resource<DashboardAnswer>(() => getDashboard(30));
	// The health badge: the dashboard's counts, else those of a run of the checks started after it (no badge while it
	// runs or when it fails).
	let health = $state<DashboardHealth | null>(null);
	$effect(() => {
		const d = dashboard.value;
		if (!d) return;
		// Leaving the page cancels the run, which frees the server for the next page's own run.
		const stop = new AbortController();
		health = d.healthRecent ? d.health : null;
		if (!d.healthRecent) {
			dashboardHealth(d, stop.signal).then(
				(h) => {
					if (!stop.signal.aborted) health = h;
				},
				() => {}
			);
		}
		return () => stop.abort();
	});
	const STAT_LABELS = [
		'admin.home.stat.people',
		'admin.home.stat.active7',
		'admin.home.stat.storage',
		'admin.home.stat.reports'
	] as const;

	const totals = $derived<AdminTotals | null>(
		dashboard.value
			? {
					people: dashboard.value.users.total,
					waitingSignUps: dashboard.value.queues.waitingSignUps,
					openReports: dashboard.value.queues.openReports,
					newProblems: dashboard.value.queues.newProblemReports,
					healthToCheck: health ? health.warning + health.problem : 0,
					storageBytes: dashboard.value.storage?.totalBytes ?? null
				}
			: null
	);
	const groups = $derived(adminTiles(totals));
</script>

<PageHead title={t('admin.section.home')} back="/settings" backLabel={t('settings.title')}>
	{#snippet actions()}
		<Button variant="plain" href={adminSectionHref('audit')}>{t('admin.home.log')}</Button>
	{/snippet}
</PageHead>

<div class="admin-home">
	<section class="totals" aria-label={t('admin.home.totals')}>
		{#if dashboard.value}
			{@const d = dashboard.value}
			<div class="stats">
				<Stat value={formatNumber(d.users.total)} label={t('admin.home.stat.people')} />
				<Stat value={formatNumber(d.users.active7)} label={t('admin.home.stat.active7')} />
				<Stat
					value={d.storage ? formatBytes(d.storage.totalBytes) : '–'}
					label={t('admin.home.stat.storage')}
				/>
				<Stat value={formatNumber(d.queues.openReports)} label={t('admin.home.stat.reports')} />
			</div>
			<p class="more">
				<Button variant="plain" href={adminSectionHref('dashboard')}>{t('admin.home.allTotals')}</Button>
			</p>
		{:else if dashboard.phase === 'loading'}
			<!-- The totals' own shape while they load (labels, a blank number, the link), so the tiles below stay where
			     they are when the numbers come: a one-line placeholder moved them down under the pointer. -->
			<div class="stats" role="status" aria-busy="true" aria-label={t('admin.dashboard.loading')}>
				{#each STAT_LABELS as label (label)}
					<Stat value={'\u00a0'} label={t(label)} />
				{/each}
			</div>
			<p class="more">
				<Button variant="plain" href={adminSectionHref('dashboard')}>{t('admin.home.allTotals')}</Button>
			</p>
		{:else}
			<p class="muted">{t('admin.home.totalsUnavailable')}</p>
		{/if}
	</section>

	{#each groups as group (group.id)}
		<section class="group" aria-labelledby="admin-group-{group.id}">
			<SectionHeading text={group.label} id="admin-group-{group.id}" />
			<ul class="tiles">
				{#each group.tiles as tile (tile.id)}
					<li>
						<IconTile
							label={tile.label}
							href={tile.href}
							icon={tile.icon}
							badge={tile.badge}
							badgeLabel={tile.badgeLabel}
						/>
					</li>
				{/each}
			</ul>
		</section>
	{/each}
</div>

<style>
	.admin-home {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-5);
	}
	.stats {
		display: grid;
		grid-template-columns: repeat(4, minmax(0, 1fr));
		gap: var(--space-2);
	}
	.more,
	.muted {
		margin: var(--space-2) 0 0;
		font-size: var(--font-size-s);
	}
	.more :global(.button) {
		padding-inline: 0;
	}
	.muted {
		color: var(--readable-muted);
	}
	.group {
		display: grid;
		gap: var(--space-3);
	}
	/* The gap and the heading's margin make its 1rem step to the tiles. */
	.group > :global(.section-heading) {
		margin-bottom: var(--space-1);
	}
	.tiles {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: var(--space-2);
		margin: 0;
		padding: 0;
		list-style: none;
	}
	@media (min-width: 720px) {
		.tiles {
			grid-template-columns: repeat(auto-fill, minmax(8rem, 1fr));
		}
	}
</style>
