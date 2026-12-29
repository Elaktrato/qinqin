<script lang="ts">
	// Settings -> Server admin (#367; v0.11.0 design §10 "Server admin"): the home's icon grid, or one section under a
	// page head with the back link to the home (`?tab=admin&section=…`, lib/admin/sections.ts). The home, the accounts,
	// one account, a new account, the activity log and one group's page bring their own head; every other section
	// (#367 part 2: all of them in the new look, Packs, Languages and AI among them) sits under the head here.
	import { page } from '$app/state';
	import { t } from '#lib/i18n/index.ts';
	import { PageHead } from '#lib/ui/index.ts';
	import AdminAudit from '#lib/admin/AdminAudit.svelte';
	import AdminHome from '#lib/admin/AdminHome.svelte';
	import AdminUser from '#lib/admin/AdminUser.svelte';
	import AdminUserNew from '#lib/admin/AdminUserNew.svelte';
	import AdminUsers from '#lib/admin/AdminUsers.svelte';
	import AnnouncementsAdmin from '#lib/admin/AnnouncementsAdmin.svelte';
	import BrandingAdmin from '#lib/admin/BrandingAdmin.svelte';
	import DashboardAdmin from '#lib/admin/DashboardAdmin.svelte';
	import EmailAdmin from '#lib/admin/EmailAdmin.svelte';
	import GroupAdminDetail from '#lib/admin/GroupAdminDetail.svelte';
	import GroupsAdmin from '#lib/admin/GroupsAdmin.svelte';
	import HealthAdmin from '#lib/admin/HealthAdmin.svelte';
	import InactivityAdmin from '#lib/admin/InactivityAdmin.svelte';
	import MaintenanceAdmin from '#lib/admin/MaintenanceAdmin.svelte';
	import ModerationAdmin from '#lib/admin/ModerationAdmin.svelte';
	import ProblemInbox from '#lib/problems/ProblemInbox.svelte';
	import OffsiteBackup from '#lib/admin/OffsiteBackup.svelte';
	import PermissionDefaults from '#lib/admin/PermissionDefaults.svelte';
	import SignupAdmin from '#lib/admin/SignupAdmin.svelte';
	import SecurityAdmin from '#lib/admin/SecurityAdmin.svelte';
	import ServerBackup from '#lib/admin/ServerBackup.svelte';
	import SignInAdmin from '#lib/admin/SignInAdmin.svelte';
	import StorageAdmin from '#lib/admin/StorageAdmin.svelte';
	import UpdatesAdmin from '#lib/admin/UpdatesAdmin.svelte';
	import UserOverview from '#lib/admin/UserOverview.svelte';
	import { ADMIN_SECTION_LABELS, adminHomeHref, parseAdminSection } from '#lib/admin/sections.ts';
	import AiCustomEndpoints from '#lib/settings/AiCustomEndpoints.svelte';
	import AiServerAdmin from '#lib/admin/AiServerAdmin.svelte';
	import LanguageManager from '#lib/settings/LanguageManager.svelte';
	import PackManager from '#lib/settings/PackManager.svelte';
	import DictionaryDefaultOrder from '#lib/settings/DictionaryDefaultOrder.svelte';
	import SpeechAdmin from '#lib/admin/SpeechAdmin.svelte';
	import DefaultsEditor from '#lib/groups/defaults/DefaultsEditor.svelte';

	const section = $derived(parseAdminSection(page.url.searchParams.get('section')));
	const userId = $derived(Number(page.url.searchParams.get('id')));
</script>

<div class="admin">
	{#if section === 'home'}
		<AdminHome />
	{:else if section === 'users'}
		<AdminUsers />
	{:else if section === 'user'}
		{#key userId}<AdminUser id={userId} />{/key}
	{:else if section === 'user-new'}
		<AdminUserNew />
	{:else if section === 'audit'}
		<AdminAudit />
	{:else if section === 'groups' && userId > 0}
		{#key userId}<GroupAdminDetail id={userId} />{/key}
	{:else}
		<PageHead title={ADMIN_SECTION_LABELS[section]} back={adminHomeHref()} backLabel={t('admin.section.home')} />
		{#if section === 'dashboard'}
			<DashboardAdmin />
		{:else if section === 'overview'}
			<UserOverview />
		{:else if section === 'roles'}
			<PermissionDefaults />
		{:else if section === 'groups'}
			<GroupsAdmin />
		{:else if section === 'signups'}
			<SignupAdmin />
		{:else if section === 'security'}
			<SecurityAdmin />
		{:else if section === 'signin'}
			<SignInAdmin />
		{:else if section === 'email'}
			<EmailAdmin />
		{:else if section === 'backup'}
			<ServerBackup />
			<OffsiteBackup />
		{:else if section === 'updates'}
			<UpdatesAdmin />
		{:else if section === 'health'}
			<HealthAdmin />
		{:else if section === 'defaults'}
			<DefaultsEditor scope={{ kind: 'server' }} />
		{:else if section === 'storage'}
			<StorageAdmin />
		{:else if section === 'reports'}
			<ModerationAdmin />
		{:else if section === 'problems'}
			<ProblemInbox />
		{:else if section === 'announcements'}
			<AnnouncementsAdmin />
			<MaintenanceAdmin />
		{:else if section === 'inactivity'}
			<InactivityAdmin />
		{:else if section === 'branding'}
			<BrandingAdmin />
		{:else if section === 'packs'}
			<PackManager />
			<DictionaryDefaultOrder />
		{:else if section === 'languages'}
			<LanguageManager />
		{:else if section === 'ai'}
			<AiServerAdmin />
			<AiCustomEndpoints />
		{:else if section === 'speech'}
			<SpeechAdmin />
		{/if}
	{/if}
</div>

<style>
	.admin {
		display: grid;
		/* minmax(0, 1fr): a wide table scrolls inside its own region instead of widening the page */
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-4);
	}
</style>
