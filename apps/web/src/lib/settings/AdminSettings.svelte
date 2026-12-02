<script lang="ts">
	import ServerBackup from '$lib/admin/ServerBackup.svelte';
	import OffsiteBackup from '$lib/admin/OffsiteBackup.svelte';
	import { t } from '$lib/i18n';
	import { page } from '$app/state';
	import EmailAdmin from '$lib/admin/EmailAdmin.svelte';
	import GroupsAdmin from '$lib/admin/GroupsAdmin.svelte';
	import AnnouncementsAdmin from '$lib/admin/AnnouncementsAdmin.svelte';
	import ReportsQueue from '$lib/safety/ReportsQueue.svelte';
	import HealthAdmin from '$lib/admin/HealthAdmin.svelte';
	import InvitesAdmin from '$lib/admin/InvitesAdmin.svelte';
	import MaintenanceAdmin from '$lib/admin/MaintenanceAdmin.svelte';
	import SecurityAdmin from '$lib/admin/SecurityAdmin.svelte';
	import StorageAdmin from '$lib/admin/StorageAdmin.svelte';
	import UpdatesAdmin from '$lib/admin/UpdatesAdmin.svelte';
	import UsersAdmin from '$lib/admin/UsersAdmin.svelte';
	import { ADMIN_SECTIONS, ADMIN_SECTION_LABELS, adminSectionHref, parseAdminSection } from './tabs';
	import { Tabs } from '$lib/ui';

	// The section lives in the URL (?tab=admin&section=users) so it can be linked to.
	const section = $derived(parseAdminSection(page.url.searchParams.get('section')));
</script>

<Tabs
	label={t('settings.admin.sections')}
	tabs={ADMIN_SECTIONS.map((id) => ({ id, label: ADMIN_SECTION_LABELS[id], href: adminSectionHref(id) }))}
	selected={section}
/>

{#if section === 'users'}
	<UsersAdmin />
{:else if section === 'groups'}
	<GroupsAdmin />
{:else if section === 'announcements'}
	<AnnouncementsAdmin />
{:else if section === 'reports'}
	<ReportsQueue scope={{ kind: 'server' }} />
{:else if section === 'invites'}
	<InvitesAdmin />
{:else if section === 'email'}
	<EmailAdmin />
{:else if section === 'backup'}
	<ServerBackup />
	<OffsiteBackup />
{:else if section === 'storage'}
	<StorageAdmin />
{:else if section === 'health'}
	<HealthAdmin />
{:else if section === 'updates'}
	<UpdatesAdmin />
{:else if section === 'maintenance'}
	<MaintenanceAdmin />
{:else}
	<SecurityAdmin />
{/if}

<style>
	/* The section nav is the base Tabs route form (aria-current on the open
	   section); the page brings no second container (#106). */
</style>
