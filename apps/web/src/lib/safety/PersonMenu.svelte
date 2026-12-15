<script lang="ts">
	// A person's ⋯ menu in a list (#364: a group's members and admins, a feed's author, a commenter): their profile
	// (it opens only for people linked to them, which a group's admins and members are), Report and Block, each opening
	// its sheet with the group it happened in (the group's admins read the report too). Says what happened.
	//
	// API: <PersonMenu userId name groupId? profile? />
	//   profile  offer "Profile" (default true)
	import { t } from '#lib/i18n/index.ts';
	import { Menu, MenuItem } from '#lib/ui/index.ts';
	import BlockDialog from './BlockDialog.svelte';
	import ReportDialog from './ReportDialog.svelte';

	let {
		userId,
		name,
		groupId,
		profile = true
	}: { userId: number; name: string; groupId?: number; profile?: boolean } = $props();
	let open = $state<'report' | 'block' | null>(null);
	let notice = $state('');
</script>

<span class="person-menu">
	<Menu icon="more" label={t('safety.person.more', { name })}>
		{#if profile}<MenuItem href={`/people/${userId}`} icon="user">{t('safety.person.profile')}</MenuItem>{/if}
		<MenuItem tone="bad" onselect={() => (open = 'report')}>{t('safety.person.report')}</MenuItem>
		<MenuItem tone="bad" onselect={() => (open = 'block')}>{t('safety.person.block')}</MenuItem>
	</Menu>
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
		{groupId}
		onclose={(blocked) => {
			open = null;
			if (blocked) notice = t('safety.block.done', { name });
		}}
	/>
{/if}

<style>
	.person-menu {
		display: inline-flex;
		align-items: center;
		gap: var(--space-2);
	}
	.notice {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.notice:empty {
		display: none;
	}
</style>
