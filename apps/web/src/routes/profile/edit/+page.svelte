<script lang="ts">
	// Edit profile (#364, ProfileEdit board).
	import { loadErrorText } from '#lib/api/apiErrors.ts';
	import { loadMyProfile } from '#lib/api/profiles.ts';
	import { t } from '#lib/i18n/index.ts';
	import ProfileEditor from '#lib/profiles/ProfileEditor.svelte';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import { LoadState, resource } from '#lib/ui/index.ts';

	const mine = resource(() => loadMyProfile(), { empty: () => false });
</script>

<svelte:head>
	<title>{pageTitle(t('profile.edit.title'))}</title>
</svelte:head>

<div class="page-body">
	<LoadState resource={mine} shape="rows" errorText={loadErrorText}>
		{#snippet children(m)}
			<ProfileEditor mine={m} />
		{/snippet}
	</LoadState>
</div>
