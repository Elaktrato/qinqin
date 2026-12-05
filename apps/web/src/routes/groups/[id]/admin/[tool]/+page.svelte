<script lang="ts">
	// One of a group's admin tools (#364 GroupAdmin board): announcements (#320), what members can do (#319), the
	// defaults for new members (#314), the group's dictionaries (#318), its reports (#329) and dictionary corrections
	// (#333). Each tool keeps its own screen (their restyle belongs to the admin and settings areas, #366, #367); this
	// page gives it the group's head and the way back to the admin page.
	import { page } from '$app/state';
	import AnnouncementsManager from '#lib/announcements/AnnouncementsManager.svelte';
	import CorrectionQueue from '#lib/corrections/CorrectionQueue.svelte';
	import DefaultsEditor from '#lib/groups/defaults/DefaultsEditor.svelte';
	import GroupPermissionsNarrow from '#lib/groups/GroupPermissionsNarrow.svelte';
	import GroupSubpage from '#lib/groups/GroupSubpage.svelte';
	import { groupIdOf } from '#lib/groups/routeId.ts';
	import { t, type MessageKey } from '#lib/i18n/index.ts';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import ReportsQueue from '#lib/safety/ReportsQueue.svelte';
	import ScopedDictionaries from '#lib/settings/ScopedDictionaries.svelte';
	import { StateNote } from '#lib/ui/index.ts';

	const TOOLS: Record<string, MessageKey> = {
		announcements: 'groups.admin.announcements',
		permissions: 'groups.admin.permissions',
		defaults: 'groups.admin.defaults',
		dictionaries: 'groups.admin.dictionaries',
		reports: 'groups.admin.reports',
		corrections: 'groups.admin.corrections'
	};
	const id = $derived(groupIdOf(page.params.id));
	const tool = $derived(Object.hasOwn(TOOLS, page.params.tool ?? '') ? (page.params.tool as string) : null);
	let name = $state('');
</script>

<svelte:head>
	<title>{pageTitle(tool ? t(TOOLS[tool]) : t('groups.title'), name || t('groups.title'))}</title>
</svelte:head>

<div class="page-body">
	{#if id === null || tool === null}
		<StateNote kind="not-found" title={t('groups.title')} text={t('groups.page.gone')} />
	{:else}
		{#key `${id}:${tool}`}
			<GroupSubpage onname={(n) => (name = n)} {id} admin title={t(TOOLS[tool])} back={`/groups/${id}/admin`}>
				{#snippet content()}
					{#if tool === 'announcements'}
						<AnnouncementsManager scope={{ kind: 'group', groupId: id }} />
					{:else if tool === 'permissions'}
						<GroupPermissionsNarrow groupId={id} />
					{:else if tool === 'defaults'}
						<DefaultsEditor scope={{ kind: 'group', groupId: id }} />
					{:else if tool === 'dictionaries'}
						<ScopedDictionaries groupId={id} />
					{:else if tool === 'reports'}
						<ReportsQueue scope={{ kind: 'group', groupId: id }} />
					{:else}
						<CorrectionQueue scope={{ kind: 'group', groupId: id }} />
					{/if}
				{/snippet}
			</GroupSubpage>
		{/key}
	{/if}
</div>
