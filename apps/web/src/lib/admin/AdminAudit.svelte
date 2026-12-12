<script lang="ts">
	// The activity log (#367; AdminAudit board): every audited action, newest first, grouped by day under underline
	// filters (All, Admin actions, Sign-ins, Reports; auditView.ts), each with the actor's face, the sentence and the
	// time. Older entries page in. No export and no retention line: the server has neither (plan §7); no addresses,
	// tokens or IPs: the server's audit vocabulary refuses them.
	//
	// API: <AdminAudit />
	import { loadErrorText } from '#lib/api/apiErrors.ts';
	import { listAudit, type AuditEvent } from '#lib/api/adminSettings.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Face, LoadState, PageHead, SectionHeading, Tabs, resource } from '#lib/ui/index.ts';
	import { AUDIT_FILTERS, AUDIT_FILTER_KEYS, auditDays, type AuditFilter } from './auditView';
	import { adminHomeHref } from './sections';

	interface Log {
		events: AuditEvent[];
		next: number | null;
	}
	const log = resource<Log>(() => listAudit(), { empty: (l) => l.events.length === 0 });
	let filter = $state<AuditFilter>('all');
	let more = $state(false);
	let moreError = $state('');

	async function older(next: number): Promise<void> {
		more = true;
		moreError = '';
		try {
			const page = await listAudit(next);
			log.update((l) => ({ events: [...l.events, ...page.events], next: page.next }));
		} catch (err) {
			moreError = loadErrorText(err);
		} finally {
			more = false;
		}
	}
</script>

<PageHead title={t('admin.section.audit')} back={adminHomeHref()} backLabel={t('admin.section.home')} />

<Tabs
	label={t('admin.audit.filters')}
	tabs={AUDIT_FILTERS.map((id) => ({ id, label: t(AUDIT_FILTER_KEYS[id]) }))}
	bind:selected={filter}
	scroll
/>

<LoadState resource={log} layout="inline" errorText={loadErrorText} empty={{ title: t('admin.audit.empty') }}>
	{#snippet children(value)}
		{@const days = auditDays(value.events, filter, new Date())}
		{#if days.length === 0}
			<p class="muted">{t('admin.audit.emptyFilter')}</p>
		{/if}
		{#each days as day (day.key)}
			<section class="day" aria-labelledby="audit-day-{day.key}">
				<SectionHeading text={day.label} id="audit-day-{day.key}" />
				<ul class="events">
					{#each day.items as item (item.id)}
						<li>
							<Face name={item.who} size="s" />
							<span class="what">{item.text}</span>
							<time datetime={item.at}>{item.time}</time>
						</li>
					{/each}
				</ul>
			</section>
		{/each}
		{#if value.next !== null}
			{@const next = value.next}
			<Button variant="plain" busy={more} onclick={() => void older(next)}>{t('admin.audit.older')}</Button>
		{/if}
		{#if moreError}<p class="error" role="alert">{moreError}</p>{/if}
		<p class="muted">{t('admin.audit.readOnly')}</p>
	{/snippet}
</LoadState>

<style>
	.day {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-1);
		margin-top: var(--space-4);
	}
	/* The gap and the heading's margin make its 1rem step to the list. */
	.day > :global(.section-heading) {
		margin-bottom: var(--space-3);
	}
	.events {
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.events li {
		display: grid;
		grid-template-columns: auto minmax(0, 1fr) auto;
		align-items: center;
		gap: var(--space-3);
		min-height: var(--row-min);
		border-bottom: 1px solid var(--hair);
	}
	.what {
		font-size: var(--font-size-s);
		line-height: var(--line-body);
		overflow-wrap: anywhere;
	}
	time,
	.muted {
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
	}
	.muted {
		margin: var(--space-4) 0 0;
	}
	.error {
		margin: 0;
		color: var(--readable-bad);
		font-size: var(--font-size-s);
	}
</style>
