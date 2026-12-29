<script lang="ts">
	// Setup's server step: on a fresh server the bundled packs wait for the first administrator to pick the languages
	// people learn here (GET/POST /api/admin/setup/languages). Each study language brings its packs with English
	// meanings; a meaning language besides English adds the dictionaries in it, for the languages picked. The packs
	// install on the server while this screen shows the progress in packs; once done, `ondone` goes on to the steps.
	//
	// Props: `initial` is the state read before (SetupScreen shows this screen only while waiting or running);
	// `deps` replaces the requests and the wait between reads (tests).
	import { onDestroy } from 'svelte';
	import AuthScreen from '#lib/account/AuthScreen.svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { ApiError } from '#lib/api/client.ts';
	import {
		getServerLanguages,
		installServerLanguages,
		type SeedLanguage,
		type ServerLanguages
	} from '#lib/api/adminSetup.ts';
	import Flag from '#lib/components/Flag.svelte';
	import { getLanguage, t } from '#lib/i18n/index.ts';
	import { formatBytes, formatList, languageName } from '#lib/i18n/format.ts';
	import { languageLabel } from '#lib/languages/index.ts';
	import { reloadPage } from '#lib/i18n/reloadPage.ts';
	import { Button, ProgressLine, SectionHeading, SwitchRow } from '#lib/ui/index.ts';
	import { byLabel, defaultServerLanguages, meaningsFor, seedSize } from './setupServer';

	type Deps = {
		get: () => Promise<ServerLanguages>;
		install: (languages: string[], meanings: string[]) => Promise<ServerLanguages>;
		wait: (ms: number) => Promise<void>;
	};
	let {
		initial,
		ondone,
		deps: given
	}: { initial: ServerLanguages; ondone: () => void; deps?: Partial<Deps> } = $props();
	const deps: Deps = $derived({
		get: getServerLanguages,
		install: installServerLanguages,
		wait: (ms) => new Promise((resolve) => setTimeout(resolve, ms)),
		...given
	});

	// The state as last read (the props' copy first).
	let current = $state.raw<ServerLanguages | null>(null);
	const shown = $derived(current ?? initial);
	const defaults = $derived(defaultServerLanguages(initial, getLanguage()));
	let picked = $state<string[] | null>(null);
	let meaningsPicked = $state<string[] | null>(null);
	const languages = $derived(picked ?? defaults.languages);
	const meanings = $derived(byLabel(meaningsFor(shown, languages), (m) => languageName(m.code), getLanguage()));
	// Listed by name in the interface language, as the learner's own Setup lists them.
	const offered = $derived(byLabel(shown.languages, (l) => languageLabel(l.code), getLanguage()));
	const meaningsOn = $derived(
		(meaningsPicked ?? defaults.meanings).filter((m) => meanings.some((x) => x.code === m))
	);
	const total = $derived(seedSize(shown, languages, meaningsOn));
	let busy = $state(false);
	let error = $state('');
	let stopped = false;
	onDestroy(() => (stopped = true));

	function toggle(list: string[], code: string, on: boolean): string[] {
		return on ? [...list.filter((c) => c !== code), code] : list.filter((c) => c !== code);
	}

	// Reads the state until the install ends: done goes on; a failure shows and the choice is offered again. A read
	// that fails is tried again, up to LOST reads in a row (the session may be gone, the server down): then the screen
	// says so and stops asking.
	const LOST = 10;
	let lost = $state(false);
	async function follow(): Promise<void> {
		let misses = 0;
		while (!stopped) {
			await deps.wait(1000);
			if (stopped) return;
			let next: ServerLanguages;
			try {
				next = await deps.get();
				misses = 0;
			} catch {
				if (++misses >= LOST) {
					lost = true;
					error = t('app.setup.server.lost');
					return;
				}
				continue;
			}
			current = next;
			if (next.state === 'running') continue;
			if (next.state === 'waiting') {
				error = t('app.setup.server.failed');
				return;
			}
			ondone();
			return;
		}
	}

	async function install(): Promise<void> {
		if (busy || languages.length === 0) return;
		busy = true;
		error = '';
		try {
			current = await deps.install(languages, meaningsOn);
			await follow();
		} catch (err) {
			// Started from another tab, or already done: follow the server's state instead.
			if (err instanceof ApiError && (err.code === 'seed_running' || err.code === 'nothing_to_seed')) {
				const now = await deps.get().catch(() => null);
				if (now !== null) {
					current = now;
					if (now.state === 'running') await follow();
					else if (now.state !== 'waiting') ondone();
					return;
				}
			}
			error = errorText(err, t('app.setup.server.startFailed'));
		} finally {
			busy = false;
		}
	}

	// Opened after an install from Setup failed (a reload, another tab): say so.
	let toldFailed = false;
	$effect(() => {
		if (initial.failed && initial.state === 'waiting' && !toldFailed) {
			toldFailed = true;
			error = t('app.setup.server.failed');
		}
	});

	// Opened while the server installs (a reload, another tab): follow it.
	let following = false;
	$effect(() => {
		if (initial.state === 'running' && !following) {
			following = true;
			busy = true;
			void follow().finally(() => (busy = false));
		}
	});

	function sizeOf(l: SeedLanguage): string {
		return t('app.setup.server.size', { size: formatBytes(l.bytes) });
	}
	const running = $derived(shown.state === 'running');
	const progress = $derived(shown.progress);
</script>

<AuthScreen title={t('app.setup.server.title')} sub={t('app.setup.server.sub')}>
	{#if running}
		<div class="progress" role="status">
			{#if progress !== null && progress.total > 0}
				<ProgressLine
					label={t('app.setup.server.installing')}
					value={progress.done}
					max={progress.total}
					text={t('app.setup.server.progress', { done: progress.done, total: progress.total })}
					showText
				/>
			{:else}
				<p>{t('app.setup.server.installing')}</p>
			{/if}
			<p class="hint">{t('app.setup.server.wait')}</p>
		</div>
	{:else}
		<section aria-labelledby="setup-server-languages">
			<SectionHeading id="setup-server-languages" text={t('app.setup.server.languages')} />
			<ul class="rows">
				{#each offered as l (l.code)}
					<li class="row">
						<Flag code={l.code} size={24} decorative />
						<SwitchRow
							label={languageLabel(l.code)}
							sub={sizeOf(l)}
							checked={languages.includes(l.code)}
							disabled={busy}
							onchange={(on) => (picked = toggle(languages, l.code, on))}
						/>
					</li>
				{/each}
			</ul>
		</section>
		{#if meanings.length > 0}
			<section aria-labelledby="setup-server-meanings">
				<SectionHeading id="setup-server-meanings" text={t('app.setup.server.meanings')} />
				<p class="hint">{t('app.setup.server.meaningsNote')}</p>
				<ul class="rows">
					{#each meanings as m (m.code)}
						<li>
							<SwitchRow
								label={languageName(m.code)}
								sub={t('app.setup.server.meaningFor', {
									languages: formatList(m.languages.map((c) => languageLabel(c))),
									size: formatBytes(m.bytes)
								})}
								checked={meaningsOn.includes(m.code)}
								disabled={busy}
								onchange={(on) => (meaningsPicked = toggle(meaningsOn, m.code, on))}
							/>
						</li>
					{/each}
				</ul>
			</section>
		{/if}
		<p class="hint">
			{languages.length === 0
				? t('app.setup.server.pickOne')
				: t('app.setup.server.total', { size: formatBytes(total) })}
		</p>
	{/if}

	{#if error}<p class="error" role="alert">{error}</p>{/if}

	{#snippet footer()}
		{#if lost}
			<Button variant="primary" wide onclick={() => reloadPage()}>{t('app.setup.server.reload')}</Button>
		{:else if !running}
			<Button variant="primary" wide {busy} disabled={languages.length === 0} onclick={install}>
				{t('app.setup.server.install')}
			</Button>
		{/if}
	{/snippet}
</AuthScreen>

<style>
	.rows {
		display: grid;
		gap: var(--space-2);
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.row {
		display: flex;
		align-items: center;
		gap: var(--space-2);
	}
	.row > :global(:last-child) {
		flex: 1;
	}
	.progress {
		display: grid;
		gap: var(--space-2);
	}
	.progress p {
		margin: 0;
	}
	.hint {
		margin: var(--space-2) 0 0;
		font-size: var(--font-size-xs);
		line-height: var(--line-body);
		color: var(--readable-muted);
	}
	.error {
		margin: 0;
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
		color: var(--readable-bad);
	}
</style>
