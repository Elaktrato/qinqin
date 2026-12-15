<script lang="ts">
	// A group's admin page (#313, #315, #320, #329, #333, #187; #364 GroupAdmin board): for its group admins only
	// (the server answers 403 to anyone else) — "Only you and the other group admins see this", what needs them (open
	// reports and waiting dictionary corrections, with counts; nothing while nothing waits) and the group's tools, each
	// a page of its own.
	//
	// API: <GroupAdmin group />
	import type { GroupView } from '#lib/api/groups.ts';
	import { correctionQueue } from '#lib/api/corrections.ts';
	import { listReports } from '#lib/api/safety.ts';
	import { useOptionalSession } from '#lib/context/context.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Row, Section } from '#lib/ui/index.ts';
	import { adminNeeds, adminTools } from './adminTools';

	let { group }: { group: GroupView } = $props();
	const session = useOptionalSession();
	let counts = $state({ reports: 0, corrections: 0 });

	$effect(() => {
		const scope = { kind: 'group' as const, groupId: group.id };
		Promise.all([
			listReports(scope, 'open').catch(() => []),
			correctionQueue(scope, 'pending').catch(() => [])
		]).then(([r, c]) => {
			counts = { reports: r.length, corrections: c.length };
		});
	});

	const needs = $derived(adminNeeds(group.id, counts));
	const tools = $derived(adminTools(group.id, { feed: session?.permissions.can('shareActivity') ?? false }));
</script>

<p class="quiet">{t('groups.admin.intro')}</p>
{#if needs.length > 0}
	<Section title={t('groups.admin.needs')}>
		{#each needs as r (r.id)}
			<Row label={t(r.label)} value={String(r.count ?? '')} tone="accent" href={r.href} />
		{/each}
	</Section>
{/if}
<Section title={t('groups.admin.group')}>
	{#each tools as r (r.id)}
		<Row label={t(r.label)} sub={r.sub ? t(r.sub) : undefined} href={r.href} />
	{/each}
	<Row label={t('groups.admin.reports')} href={`/groups/${group.id}/admin/reports`} />
	<Row label={t('groups.admin.corrections')} href={`/groups/${group.id}/admin/corrections`} />
</Section>

<style>
	.quiet {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
</style>
