<script lang="ts">
	// Settings → App: the offline dictionaries of this device (#455). The kept dictionaries with their size or
	// progress, the main dictionaries of the workspace language not kept yet (each with its download and about how
	// much it takes on this device, and a calm note when the browser's free quota is smaller), its stroke file, the
	// total (about its size on the device), a waiting update on a metered connection (owner ruling 3) and the
	// browser's refusal to keep the files. Turning a switch off deletes that dictionary from this device; "Clear
	// offline data" below deletes them all.
	import { onMount } from 'svelte';
	import { t } from '#lib/i18n/index.ts';
	import { languageLabel } from '#lib/languages/index.ts';
	import { useApp, useSession } from '#lib/context/context.ts';
	import { offered } from '#lib/offline/catalogue.ts';
	import { strokesKey } from '#lib/offline/offline.svelte.ts';
	import { Section, StateNote, SwitchRow } from '#lib/ui/index.ts';
	import KeepOffline from './KeepOffline.svelte';
	import { formatApproxBytes, formatBytes } from './install';
	import { keepView } from './keepOfflineView';

	const app = useApp();
	const session = useSession();
	const offline = session.offlineDictionaries;
	const language = $derived(session.workspaces.current?.language ?? null);
	const userId = $derived(app.auth.user?.id ?? null);
	const suggested = $derived(
		offline.catalogue !== null && language !== null ? offered(offline.catalogue, language, offline.kept) : []
	);
	const strokesRow = $derived(offline.catalogue?.strokes.find((s) => s.language === language));
	const strokesKept = $derived(language === null ? undefined : offline.strokes.find((s) => s.language === language));
	const strokesView = $derived(
		language === null
			? null
			: keepView(strokesKept, strokesRow, offline.progress[strokesKey(language)], offline.free)
	);
	const total = $derived(offline.keptOnDevice);
	const waiting = $derived([...offline.kept, ...offline.strokes].some((r) => r.updateAvailable !== null));

	onMount(() => {
		void offline.load();
		void offline.refreshCatalogue();
	});

	function toggleStrokes(on: boolean): void {
		if (language === null || userId === null) return;
		if (on) void offline.keepStrokes(language, userId);
		else void offline.removeStrokes(language);
	}
</script>

{#if offline.supported}
	<Section title={t('pwa.dictionaries.title')} level={3}>
		<p class="hint">{t('pwa.dictionaries.hint')}</p>
		{#if offline.failed}
			<StateNote kind="error" layout="inline" level={4} text={t('pwa.dictionaries.loadFailed')} />
		{/if}
		{#if offline.kept.length === 0 && offline.strokes.length === 0}
			<p class="hint" data-testid="offline-none">{t('pwa.dictionaries.none')}</p>
		{/if}
		{#each offline.kept as d (d.id)}
			<KeepOffline id={d.id} label={d.groupName ? `${d.name} · ${d.groupName}` : d.name} />
		{/each}
		{#each offline.strokes.filter((s) => s.language !== language) as s (s.language)}
			<SwitchRow
				label={t('pwa.dictionaries.strokes', { language: languageLabel(s.language) })}
				sub={keepView(s, undefined, offline.progress[strokesKey(s.language)]).sub}
				checked={true}
				onchange={(on) => !on && void offline.removeStrokes(s.language)}
			/>
		{/each}
		{#if language !== null && strokesKept !== undefined && strokesView !== null}
			<SwitchRow
				label={t('pwa.dictionaries.strokes', { language: languageLabel(language) })}
				sub={strokesView.sub}
				checked={true}
				onchange={toggleStrokes}
			/>
		{/if}
		{#if language !== null && strokesView !== null && (suggested.length > 0 || (strokesRow !== undefined && strokesKept === undefined))}
			<Section title={t('pwa.dictionaries.suggested', { language: languageLabel(language) })} level={4}>
				{#each suggested as d (d.id)}
					<KeepOffline id={d.id} label={d.name} />
				{/each}
				{#if strokesRow !== undefined && strokesKept === undefined}
					<SwitchRow
						label={t('pwa.dictionaries.strokes', { language: languageLabel(language) })}
						sub={strokesView.sub}
						checked={false}
						disabled={userId === null}
						onchange={toggleStrokes}
					/>
					{#if strokesView.low && offline.free !== null}
						<p class="hint">{t('pwa.dictionaries.lowSpace', { free: formatApproxBytes(offline.free) })}</p>
					{/if}
				{/if}
			</Section>
		{/if}
		{#if total.bytes > 0}
			<p class="hint">
				{total.estimated
					? t('pwa.dictionaries.totalDevice', { size: formatApproxBytes(total.bytes) })
					: t('pwa.dictionaries.total', { size: formatBytes(total.bytes) })}
			</p>
		{/if}
		{#if waiting}<p class="hint">{t('pwa.dictionaries.updateHint')}</p>{/if}
		{#if offline.persistRefused}<p class="hint" role="status">{t('pwa.dictionaries.persistRefused')}</p>{/if}
	</Section>
{/if}

<style>
	.hint {
		margin: var(--space-2) 0;
		color: var(--readable-muted);
	}
</style>
