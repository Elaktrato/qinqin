<script lang="ts">
	// Server admin → Natural voice (docs/contracts/speech/fetch.json `speech`, plan D4): the switch "Offer the natural voice",
	// the engine this server found at start (or why it has none), QINQIN_SECRET's state, each language's state
	// (installed, engine, process running or idle), what the voice costs in memory and CPU, and the clip cache with
	// Empty cache behind a confirm sheet. The voices themselves are installed under Packs → Available to install.
	import { onMount } from 'svelte';
	import { formatBytes } from '#lib/i18n/format.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { clearSpeechCache, getSpeechAdmin, putSpeechAdmin, type SpeechAdmin } from '#lib/api/adminSpeech.ts';
	import { languageLabel } from '#lib/languages/index.ts';
	import { t } from '#lib/i18n/index.ts';
	import Msg from '#lib/ui/Msg.svelte';
	import { Button, ConfirmSheet, Row, Section, SwitchRow } from '#lib/ui/index.ts';
	import { adminSectionHref } from './sections';

	import { engineLine, engineMissingText, languageLine, secretText } from './speechView';

	let speech = $state<SpeechAdmin | null>(null);
	let loading = $state(true);
	let loadError = $state('');
	let saving = $state(false);
	let error = $state('');
	let notice = $state('');
	let confirmEmpty = $state(false);
	let emptying = $state(false);

	async function load(): Promise<void> {
		try {
			speech = await getSpeechAdmin();
			loadError = '';
		} catch (err) {
			speech = null;
			loadError = errorText(err, t('admin.speech.loadFailed'));
		} finally {
			loading = false;
		}
	}

	onMount(() => void load());

	async function toggle(on: boolean): Promise<void> {
		if (speech === null) return;
		const before = speech;
		error = '';
		notice = '';
		saving = true;
		speech = { ...speech, enabled: on };
		try {
			speech = await putSpeechAdmin(on);
			notice = on ? t('admin.speech.switchedOn') : t('admin.speech.switchedOff');
		} catch (err) {
			speech = before;
			error = errorText(err, t('settings.saveFailed'));
		} finally {
			saving = false;
		}
	}

	async function empty(): Promise<void> {
		emptying = true;
		error = '';
		notice = '';
		try {
			await clearSpeechCache();
			confirmEmpty = false;
			notice = t('admin.speech.cacheEmptied');
			await load();
		} catch (err) {
			confirmEmpty = false;
			error = errorText(err, t('admin.speech.cacheEmptyFailed'));
		} finally {
			emptying = false;
		}
	}
</script>

<Section title={t('admin.speech.title')}>
	<div class="speech" aria-busy={saving || emptying}>
		<p class="hint">{t('admin.speech.intro')}</p>
		{#if loading}
			<p class="hint">{t('admin.speech.loading')}</p>
		{:else if loadError || speech === null}
			<p class="error" role="alert">{loadError}</p>
			<div><Button variant="plain" onclick={load}>{t('packs.list.retry')}</Button></div>
		{:else}
			{#if !speech.engine.available}
				<p class="problem">
					{#if speech.engine.reason === 'missing'}
						<Msg key="admin.speech.engineMissing">
							{#snippet code(text: string)}<code>{text}</code>{/snippet}
						</Msg>
					{:else}
						{engineMissingText(speech.engine.reason)}
					{/if}
				</p>
			{/if}
			{#if speech.secret !== 'ok'}
				<p class="problem">{secretText(speech.secret)}</p>
			{/if}
			<SwitchRow
				label={t('admin.speech.offer')}
				sub={t('admin.speech.offerSub')}
				checked={speech.enabled}
				disabled={saving}
				onchange={(on) => void toggle(on)}
			/>
			{#if speech.engine.available}
				<p class="note">{engineLine(speech.engine)}</p>
			{/if}
			<ul class="languages" aria-label={t('admin.speech.languages')}>
				{#each speech.languages as lang (lang.lang)}
					<li><Row label={languageLabel(lang.lang)} value={languageLine(lang, speech.engine)} /></li>
				{/each}
			</ul>
			<Row label={t('admin.speech.whereToInstall')} href={adminSectionHref('packs')} />
			<p class="note">{t('admin.speech.memory')}</p>
			<p class="note">{t('admin.speech.cpu')}</p>
			<p class="note">{t('admin.speech.cacheNote')}</p>
			<Row label={t('admin.speech.cache')} value={formatBytes(speech.cacheBytes)} />
			{#if speech.cacheBytes > 0}
				<div class="end">
					<Button variant="plain" tone="danger" onclick={() => (confirmEmpty = true)} disabled={emptying}>
						{t('admin.speech.empty')}
					</Button>
				</div>
			{/if}
		{/if}
		{#if notice}<p class="notice" role="status">{notice}</p>{/if}
		{#if error}<p class="error" role="alert">{error}</p>{/if}
	</div>
</Section>

<ConfirmSheet
	bind:open={confirmEmpty}
	title={t('admin.speech.emptyTitle')}
	text={t('admin.speech.emptyText')}
	confirmLabel={t('admin.speech.empty')}
	busy={emptying}
	onconfirm={() => void empty()}
/>

<style>
	.speech {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-2);
	}
	.speech p {
		margin: 0;
		overflow-wrap: anywhere;
	}
	.hint,
	.note {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.problem {
		font-weight: var(--weight-bold);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--warn);
	}
	.languages {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.end {
		display: flex;
		justify-content: flex-end;
	}
	.notice {
		margin: 0;
	}
	.error {
		color: var(--readable-bad);
		font-weight: var(--weight-medium);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
