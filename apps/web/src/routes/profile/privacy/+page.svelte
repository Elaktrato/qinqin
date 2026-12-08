<script lang="ts">
	// What others see (#364, ProfilePrivacy board): who sees each part of your profile.
	import { loadErrorText } from '#lib/api/apiErrors.ts';
	import { loadMyProfile } from '#lib/api/profiles.ts';
	import { t } from '#lib/i18n/index.ts';
	import PrivacyTable from '#lib/profiles/PrivacyTable.svelte';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import { LoadState, resource } from '#lib/ui/index.ts';

	const mine = resource(() => loadMyProfile(), { empty: () => false });
</script>

<svelte:head>
	<title>{pageTitle(t('profile.action.privacy'))}</title>
</svelte:head>

<div class="page-body">
	<LoadState resource={mine} shape="rows" errorText={loadErrorText}>
		{#snippet children(m)}
			<PrivacyTable privacy={m.privacy} />
		{/snippet}
	</LoadState>
</div>
