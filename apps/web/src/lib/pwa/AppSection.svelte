<script lang="ts">
	import { onMount } from 'svelte';
	import { getToken } from '#lib/api/client.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Section } from '#lib/ui/index.ts';
	import { appSectionView, clearOfflineData, type Held } from './appSectionView';
	import { PackageStore, platformCaches } from '#lib/packages/store.ts';
	import OfflineDictionariesSection from './OfflineDictionariesSection.svelte';
	import { ownPartition } from './partitions';
	import { currentIos, currentStandalone } from './install';
	import { readReceipt } from './prepareOffline';
	import { useApp } from '#lib/context/context.ts';
	import { useSession } from '#lib/context/context.ts';
	const session = useSession();
	const app = useApp();

	const secure = typeof window !== 'undefined' && window.isSecureContext === true;
	let usage = $state<{ usage: number; quota: number } | null>(null);
	let cleared = $state(false);
	let busy = $state(false);
	// The credential's cache partition, when the worker really holds it.
	let partition = $state<string | null>(null);

	async function refreshPartition(): Promise<void> {
		const token = getToken();
		try {
			const name = token === null ? null : await ownPartition(token);
			partition = name !== null && typeof caches !== 'undefined' && (await caches.has(name)) ? name : null;
		} catch {
			partition = null;
		}
	}

	// What was prepared: this session's result, else the receipt of the active workspace.
	const prepared = $derived.by(() => {
		if (app.offline.prepared !== null && partition !== null) return app.offline.prepared;
		const ws = session.workspaces.current;
		if (!app.auth.user || !ws || cleared) return null;
		return readReceipt(
			typeof localStorage === 'undefined' ? null : localStorage,
			app.auth.user.id,
			ws.id,
			partition
		);
	});

	// What the device keeps (#455): the kept dictionaries and stroke files (the session's offline store), and the
	// picture packages (read once, and again after Clear).
	let pictures = $state<Held | null>(null);
	const heldOf = (rows: readonly { active: { bytes: number } | null }[]): Held => ({
		count: rows.length,
		bytes: rows.reduce((n, r) => n + (r.active?.bytes ?? 0), 0)
	});
	const device = $derived(
		pictures === null
			? undefined
			: {
					dictionaries: heldOf(session.offlineDictionaries.kept),
					strokes: heldOf(session.offlineDictionaries.strokes),
					pictures
				}
	);

	async function readPictures(): Promise<void> {
		const cache = platformCaches();
		try {
			const kept = cache === undefined ? [] : await new PackageStore(cache, location.origin).list();
			pictures = { count: kept.length, bytes: kept.reduce((n, p) => n + p.bytes, 0) };
		} catch {
			pictures = { count: 0, bytes: 0 };
		}
	}

	const view = $derived(
		appSectionView({
			secure,
			standalone: currentStandalone(),
			ios: currentIos(),
			canPrompt: app.install.available,
			prepared,
			usage,
			device,
			queued: app.offline.queuedKinds
		})
	);

	async function readUsage(): Promise<void> {
		try {
			const estimate = await navigator.storage?.estimate?.();
			usage =
				estimate && typeof estimate.usage === 'number' && typeof estimate.quota === 'number'
					? { usage: estimate.usage, quota: estimate.quota }
					: null;
		} catch {
			usage = null;
		}
	}

	async function clear(): Promise<void> {
		busy = true;
		await clearOfflineData(
			typeof caches === 'undefined' ? undefined : caches,
			typeof localStorage === 'undefined' ? null : localStorage
		);
		app.offline.setPrepared(null);
		await session.offlineDictionaries.load();
		cleared = true;
		await refreshPartition();
		await readUsage();
		await readPictures();
		busy = false;
	}

	onMount(() => {
		if (secure) {
			void readUsage();
			void refreshPartition();
			void readPictures();
		}
	});
</script>

<Section title={t('pwa.app.title')}>
	{#if view.httpsNote}
		<p class="hint">{view.httpsNote}</p>
		{#if view.httpOffline}<p class="hint">{view.httpOffline}</p>{/if}
		<p class="hint" data-testid="offline-waiting">{view.waitingLine}</p>
	{:else}
		{#if view.showInstall}
			<p><Button onclick={() => void app.install.prompt()}>{t('pwa.app.install')}</Button></p>
		{/if}
		{#if view.installedNote}
			<p class="hint">{t('pwa.app.installed')}</p>
		{/if}
		{#if view.iosHint}
			<p class="hint">{t('pwa.app.iosHint')}</p>
		{/if}
		{#if view.offlineLine}<p>{view.offlineLine}</p>{/if}
		{#if view.storageLine}<p class="hint">{view.storageLine}</p>{/if}
		{#if device !== undefined}
			<Section title={t('pwa.device.title')} level={3}>
				{#if view.deviceNothing}
					<p class="hint">{view.deviceNothing}</p>
				{:else}
					<ul class="device" data-testid="offline-device">
						{#each view.deviceLines as line (line.text)}
							<li>
								{line.text}{#if line.size}<span class="hint"> · {line.size}</span>{/if}
							</li>
						{/each}
					</ul>
				{/if}
				<p class="hint" data-testid="offline-waiting">{view.waitingLine}</p>
			</Section>
		{/if}
		<OfflineDictionariesSection />
		{#if view.showClear}
			<p>
				<Button variant="plain" tone="danger" onclick={() => void clear()} disabled={busy}>
					{t('pwa.app.clear')}
				</Button>
			</p>
			<p class="hint" role="status">
				{cleared ? t('pwa.app.cleared') : ''}
			</p>
		{/if}
	{/if}
</Section>

<style>
	/* Sections carry the spacing; the view brings no box (#106). */
	.device {
		margin: 0;
		padding-inline-start: var(--space-5);
	}
</style>
