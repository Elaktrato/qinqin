<script lang="ts">
	import DashboardAdmin from '#lib/admin/DashboardAdmin.svelte';
	import ServerBackup from '#lib/admin/ServerBackup.svelte';
	import OffsiteBackup from '#lib/admin/OffsiteBackup.svelte';
	import { t } from '#lib/i18n/index.ts';
	import { page } from '$app/state';
	import EmailAdmin from '#lib/admin/EmailAdmin.svelte';
	import GroupsAdmin from '#lib/admin/GroupsAdmin.svelte';
	import AnnouncementsAdmin from '#lib/admin/AnnouncementsAdmin.svelte';
	import ReportsQueue from '#lib/safety/ReportsQueue.svelte';
	import CorrectionQueue from '#lib/corrections/CorrectionQueue.svelte';
	import HealthAdmin from '#lib/admin/HealthAdmin.svelte';
	import InactivityAdmin from '#lib/admin/InactivityAdmin.svelte';
	import InvitesAdmin from '#lib/admin/InvitesAdmin.svelte';
	import MaintenanceAdmin from '#lib/admin/MaintenanceAdmin.svelte';
	import RegistrationsAdmin from '#lib/admin/RegistrationsAdmin.svelte';
	import { listRegistrations } from '#lib/api/registrations.ts';
	import { onMount } from 'svelte';
	import SecurityAdmin from '#lib/admin/SecurityAdmin.svelte';
	import SignInAdmin from '#lib/admin/SignInAdmin.svelte';
	import StorageAdmin from '#lib/admin/StorageAdmin.svelte';
	import UpdatesAdmin from '#lib/admin/UpdatesAdmin.svelte';
	import UserOverview from '#lib/admin/UserOverview.svelte';
	import UsersAdmin from '#lib/admin/UsersAdmin.svelte';
	import { ADMIN_SECTIONS, ADMIN_SECTION_LABELS, adminSectionHref, parseAdminSection, signupsLabel } from './tabs';
	import { Tabs } from '#lib/ui/index.ts';

	// The section lives in the URL (?tab=admin&section=users) so it can be linked to.
	const section = $derived(parseAdminSection(page.url.searchParams.get('section')));

	// Waiting sign-ups (#321) show as a count on their tab, whichever section is open.
	let waiting = $state(0);
	onMount(() => {
		listRegistrations().then(
			(list) => (waiting = list.requests.length),
			() => undefined
		);
	});
</script>

<Tabs
	label={t('settings.admin.sections')}
	tabs={ADMIN_SECTIONS.map((id) => ({
		id,
		label: id === 'signups' ? signupsLabel(waiting) : ADMIN_SECTION_LABELS[id],
		href: adminSectionHref(id)
	}))}
	selected={section}
/>

{#if section === 'dashboard'}
	<DashboardAdmin />
{:else if section === 'users'}
	<UsersAdmin />
{:else if section === 'overview'}
	<UserOverview />
{:else if section === 'groups'}
	<GroupsAdmin />
{:else if section === 'announcements'}
	<AnnouncementsAdmin />
{:else if section === 'reports'}
	<ReportsQueue scope={{ kind: 'server' }} />
{:else if section === 'corrections'}
	<CorrectionQueue scope={{ kind: 'server' }} />
{:else if section === 'invites'}
	<InvitesAdmin />
{:else if section === 'signups'}
	<RegistrationsAdmin oncount={(n) => (waiting = n)} />
{:else if section === 'email'}
	<EmailAdmin />
{:else if section === 'inactivity'}
	<InactivityAdmin />
{:else if section === 'signin'}
	<SignInAdmin />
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
