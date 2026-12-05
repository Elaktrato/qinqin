<script lang="ts">
	// Report and Block for one person shown on a page (#329): a group's admins on its page, a member in a group
	// admin's list, and later a friend, a commenter or a deck's author. Opens the report or block dialog and says
	// what happened.
	//
	// API: <PersonSafety userId name groupId? />
	import { t } from '#lib/i18n/index.ts';
	import { Button } from '#lib/ui/index.ts';
	import BlockDialog from './BlockDialog.svelte';
	import ReportDialog from './ReportDialog.svelte';

	let { userId, name, groupId }: { userId: number; name: string; groupId?: number } = $props();
	let open = $state<'report' | 'block' | null>(null);
	let notice = $state('');
</script>

<span class="person-safety">
	<Button aria-label={t('safety.person.reportNamed', { name })} onclick={() => (open = 'report')}>{t('safety.person.report')}</Button>
	<Button aria-label={t('safety.person.blockNamed', { name })} onclick={() => (open = 'block')}>{t('safety.person.block')}</Button>
	<span class="notice" role="status">{notice}</span>
</span>

{#if open === 'report'}
	<ReportDialog
		target={{ kind: 'user', id: userId }}
		{name}
		{groupId}
		onclose={(done) => {
			open = null;
			if (done.sent) notice = done.blocked ? t('safety.report.sentBlocked', { name }) : t('safety.report.sent');
		}}
	/>
{:else if open === 'block'}
	<BlockDialog
		{userId}
		{name}
		onclose={(blocked) => {
			open = null;
			if (blocked) notice = t('safety.block.done', { name });
		}}
	/>
{/if}

<style>
	.person-safety {
		display: inline-flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: center;
	}

	.notice {
		color: var(--readable-muted);
	}

	.notice:empty {
		display: none;
	}
</style>
