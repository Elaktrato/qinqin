<script lang="ts">
	// Settings → About and licences (#366, the SettingsAbout board): the version of this server's qinqin, the source
	// code, where the dictionary data comes from (the dictionaries you can look up in, with their licences), all the
	// sources and licences (/sources), and the app on this device (install, offline; pwa/AppSection). "What's new" and
	// "Report a problem" were dropped (owner, 2026-12-04).
	import { api } from '#lib/api/client.ts';
	import type { Dictionary } from '#lib/api/types.ts';
	import { getVersion } from '#lib/api/version.ts';
	import { t } from '#lib/i18n/index.ts';
	import { appOutdated } from '#lib/native/index.ts';
	import AppSection from '#lib/pwa/AppSection.svelte';
	import { Row, Section, resource } from '#lib/ui/index.ts';

	const SOURCE_URL = 'https://github.com/Elaktrato/qinqin';

	const version = resource(() => getVersion());
	// The Android app's built-in web app (#456) against a newer server: it still works, but misses what is new.
	const outdated = resource(() => appOutdated());
	const dictionaries = resource(() => api<Dictionary[], 'GET /api/dictionaries'>('/api/dictionaries'));
</script>

<Section>
	<Row label={t('app.name')} value={version.value?.version} />
	<Row label={t('settings.about.source')} sub={t('settings.about.sourceSub')} href={SOURCE_URL} />
	{#if outdated.value === true}
		<p class="hint">{t('settings.about.updateApp')}</p>
	{/if}
</Section>

{#if (dictionaries.value ?? []).length > 0}
	<Section title={t('settings.about.data')}>
		{#each dictionaries.value ?? [] as d (d.id)}
			<Row label={d.name} value={d.license || undefined} />
		{/each}
	</Section>
{/if}

<Section>
	<Row label={t('settings.about.all')} href="/sources" />
</Section>

<AppSection />
