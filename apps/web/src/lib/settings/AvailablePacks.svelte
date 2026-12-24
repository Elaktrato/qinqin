<script lang="ts">
	// Server admin → Packs → Available to install (docs/contracts/speech/fetch.json): the packs this server can fetch
	// from the pinned recipes in its binary (the natural voice's Kokoro and Piper packs). Each shows its name, language, download
	// size, licence and attribution as stated. Install opens the licence check; with the box ticked the server fetches,
	// checks every file and installs (progress with Cancel), then the pack reads Installed. A pack whose files are gone
	// (a restored backup) offers the reinstall. With QINQIN_PACK_FETCH=off the section says how to install from a folder.
	//
	// API: <AvailablePacks onlist? oninstalled? pollMs? />
	//   onlist       called with the listed packs (the installed list marks a speech pack whose files are missing)
	//   oninstalled  called after a pack was installed
	import { onDestroy, onMount } from 'svelte';
	import { formatBytes } from '#lib/i18n/format.ts';
	import { apiErrorText, errorText } from '#lib/api/apiErrors.ts';
	import {
		cancelFetch,
		fetchRunning,
		listAvailable,
		startFetch,
		waitForFetch,
		type AvailablePack,
		type AvailablePacks,
		type FetchProgress
	} from '#lib/api/adminSpeech.ts';

	import { languageLabel } from '#lib/languages/index.ts';
	import { t } from '#lib/i18n/index.ts';
	import Msg from '#lib/ui/Msg.svelte';
	import { Button, Panel, Row, SectionHeading, SwitchRow } from '#lib/ui/index.ts';
	import { fetchProgressText, licenceConfirmation, licenceLabel } from './packsView';

	let {
		onlist,
		oninstalled,
		pollMs = 1000
	}: { onlist?: (packs: AvailablePack[]) => void; oninstalled?: () => void; pollMs?: number } = $props();

	let list = $state<AvailablePacks | null>(null);
	let loading = $state(true);
	let loadFailed = $state(false);
	// The pack whose licence check is open, and whether its box is ticked.
	let checking = $state<string | null>(null);
	let confirmed = $state(false);
	// The running fetch (one at a time on the server) and its last progress.
	let running = $state<{ id: string; progress: FetchProgress } | null>(null);
	let notice = $state('');
	let error = $state('');
	let errorFor = $state('');
	let poll: AbortController | null = null;

	async function load(): Promise<void> {
		try {
			list = await listAvailable();
			loadFailed = false;
		} catch {
			list = null;
			loadFailed = true;
		} finally {
			loading = false;
		}
		onlist?.(list?.packs ?? []);
	}

	onMount(() => {
		void load().then(() => {
			// A fetch started before this page was opened: follow it.
			const busy = list?.packs.find((p) => fetchRunning(p.state));
			if (busy) void follow(busy, { state: busy.state, done: 0, total: busy.bytes });
		});
	});

	onDestroy(() => poll?.abort());

	function openCheck(pack: AvailablePack): void {
		notice = '';
		error = '';
		checking = pack.id;
		confirmed = false;
	}

	function closeCheck(): void {
		checking = null;
		confirmed = false;
	}

	async function install(pack: AvailablePack): Promise<void> {
		if (!confirmed || running !== null) return;
		notice = '';
		error = '';
		let started: FetchProgress;
		try {
			// The licence sent is the one shown in the check, exactly.
			started = await startFetch(pack.id, pack.license);
		} catch (err) {
			error = errorText(err, t('packs.available.startFailed'));
			errorFor = pack.id;
			return;
		}
		closeCheck();
		await follow(pack, started);
	}

	async function follow(pack: AvailablePack, first: FetchProgress): Promise<void> {
		running = { id: pack.id, progress: first };
		poll = new AbortController();
		try {
			const end = await waitForFetch(pack.id, {
				intervalMs: pollMs,
				signal: poll.signal,
				onProgress: (p) => {
					if (running?.id === pack.id) running = { id: pack.id, progress: p };
				}
			});
			running = null;
			if (end.state === 'done') {
				notice = t('packs.available.installed', { name: pack.name });
				await load();
				oninstalled?.();
			} else if (end.state === 'failed') {
				error = (end.error ? apiErrorText(end.error) : '') || t('packs.available.failed');
				errorFor = pack.id;
				await load();
			} else {
				notice = t('packs.available.cancelled');
				await load();
			}
		} catch (err) {
			if (err instanceof DOMException && err.name === 'AbortError') return;
			running = null;
			error = errorText(err, t('packs.error.lostContact'));
			errorFor = pack.id;
		} finally {
			poll = null;
		}
	}

	async function cancel(pack: AvailablePack): Promise<void> {
		try {
			await cancelFetch(pack.id);
		} catch (err) {
			error = errorText(err, t('packs.available.cancelFailed'));
			errorFor = pack.id;
		}
	}
</script>

<section class="available" aria-labelledby="packs-available">
	<SectionHeading text={t('packs.available.title')} id="packs-available" />
	{#if loading}
		<p class="hint">{t('packs.available.loading')}</p>
	{:else if loadFailed || list === null}
		<p class="hint">{t('packs.available.loadFailed')}</p>
	{:else if !list.enabled}
		<p class="hint">
			<Msg key="packs.available.off">{#snippet code(text: string)}<code>{text}</code>{/snippet}</Msg>
		</p>
	{:else if list.packs.length === 0}
		<p class="hint">{t('packs.available.none')}</p>
	{:else}
		<p class="hint">{t('packs.available.intro')}</p>
		{#if notice}<p class="notice" role="status">{notice}</p>{/if}
		<ul class="pack-list">
			{#each list.packs as pack (pack.id)}
				{@const mine = running?.id === pack.id ? running.progress : null}
				<li>
					<Row
						label={pack.name}
						sub={[pack.id, languageLabel(pack.language)].join(' · ')}
						value={[pack.version, formatBytes(pack.bytes)].join(' · ')}
					/>
					<p>
						<span class="label">{t('packs.list.licence', { label: licenceLabel() })}</span>
						{pack.license}
					</p>
					{#if pack.attribution}
						<p><span class="label">{t('packs.list.attribution')}</span> {pack.attribution}</p>
					{/if}
					{#if mine}
						<div class="progress" role="status">
							<p>{fetchProgressText(mine)}</p>
							{#if mine.state === 'fetching' && mine.total > 0}
								<progress
									max={mine.total}
									value={mine.done}
									aria-label={t('packs.available.progressLabel', { name: pack.name })}
								></progress>
							{:else}
								<progress aria-label={t('packs.available.progressLabel', { name: pack.name })}
								></progress>
							{/if}
							<div class="end">
								<Button
									variant="plain"
									onclick={() => void cancel(pack)}
									aria-label={t('packs.available.cancelNamed', { name: pack.name })}
								>
									{t('common.action.cancel')}
								</Button>
							</div>
						</div>
					{:else if checking === pack.id}
						<div class="check">
							<SectionHeading text={licenceLabel()} level={3} />
							<!-- Panel raised: the licence under review, read as one object (#106). -->
							<div class="licence"><Panel raised>{pack.license}</Panel></div>
							<SwitchRow label={licenceConfirmation()} bind:checked={confirmed} />
							<div class="actions">
								<Button onclick={() => void install(pack)} disabled={!confirmed || running !== null}>
									{t('packs.review.install')}
								</Button>
								<Button variant="plain" tone="muted" onclick={closeCheck}>
									{t('common.action.cancel')}
								</Button>
							</div>
						</div>
					{:else if pack.installed && !pack.filesMissing}
						<p class="state">{t('packs.available.isInstalled')}</p>
					{:else}
						{#if pack.filesMissing}
							<p class="caution">{t('packs.available.filesMissing')}</p>
						{/if}
						<div class="end">
							<Button
								onclick={() => openCheck(pack)}
								disabled={running !== null}
								aria-label={t('packs.available.installNamed', { name: pack.name })}
							>
								{pack.filesMissing ? t('packs.available.reinstall') : t('packs.review.install')}
							</Button>
						</div>
					{/if}
					{#if error && errorFor === pack.id}
						<p class="error" role="alert">{error}</p>
					{/if}
				</li>
			{/each}
		</ul>
	{/if}
</section>

<style>
	.available {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-2);
	}
	/* The gap and the heading's margin make its 1rem step to the content. */
	.available > :global(.section-heading),
	.check > :global(.section-heading) {
		margin-bottom: var(--space-2);
	}
	.pack-list {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.pack-list > li {
		min-width: 0;
		overflow-wrap: anywhere;
	}
	.pack-list p {
		margin-block: var(--space-1);
		font-size: var(--font-size-s);
	}
	.label {
		color: var(--readable-muted);
	}
	.hint {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.notice {
		margin: 0;
	}
	.check,
	.progress {
		display: grid;
		gap: var(--space-2);
	}
	.progress progress {
		width: 100%;
		max-width: 28rem;
	}
	.licence {
		overflow-wrap: anywhere;
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: center;
	}
	.end {
		display: flex;
		justify-content: flex-end;
	}
	.state {
		font-weight: var(--weight-medium);
	}
	.caution {
		font-weight: var(--weight-bold);
	}
	.error {
		color: var(--readable-bad);
		font-weight: var(--weight-medium);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
