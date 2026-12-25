<script lang="ts">
	// The AI voice of a workspace (#301, docs/contracts/audio/): off by default; the provider (one the learner holds
	// a working key for that has voices), the voice, the model, the speed, a sample, what is sent and kept, and the
	// learner's AI audio on the server with a button to clear it. Shown only with AI (the settings page checks aiReady)
	// and a provider that can speak; one switched on earlier stays shown so it can be switched off (the settings page
	// shows it then with the AI switch on but no AI key; with the AI switch off it is hidden).
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { clearSpeech, getAiProviders, getSpeechUsage, type ProviderInfo, type SpeechUsage } from '#lib/api/ai.ts';
	import {
		AI_VOICE_SPEEDS,
		aiVoicePatch,
		aiVoiceSample,
		readAiVoice,
		type AiVoiceSettings
	} from '#lib/audio/aiVoice.ts';
	import { aiClip } from '#lib/audio/player.ts';
	import { useSession } from '#lib/context/context.ts';
	import { t } from '#lib/i18n/index.ts';
	import { formatBytes, formatNumber } from '#lib/i18n/format.ts';
	import Button from '#lib/ui/Button.svelte';
	import Section from '#lib/ui/Section.svelte';
	import Select from '#lib/ui/Select.svelte';

	let {
		settings,
		language,
		onChange
	}: {
		settings: Record<string, unknown>;
		/** The workspace's study language: the sample is spoken in it. */
		language: string;
		/** Saves a settings patch of the workspace. */
		onChange: (patch: Record<string, unknown>) => Promise<void>;
	} = $props();

	const session = useSession();
	const current = $derived(readAiVoice(settings));
	// The values shown while a save is in flight; dropped on failure.
	let pending = $state<Partial<AiVoiceSettings>>({});
	const shown = $derived<AiVoiceSettings>({ ...current, ...pending });

	// Every provider the server knows (loaded once); which of them can speak follows the live AI status below.
	let all = $state.raw<ProviderInfo[] | null>(null);
	let loaded = $state(false);
	let usage = $state<SpeechUsage | null>(null);
	let saving = $state(false);
	let busy = $state(false);
	// Read live, so a key changed in Settings → AI on the same page updates the list.
	const st = $derived(session.ai.status);
	// #319: the caller's groups do not allow AI: no provider can speak.
	const denied = $derived(st?.reason === 'permission_denied');
	// #342: the providers the person's own readable keys speak for, and the server key's provider.
	const ownKeyed = $derived(
		new Set(
			st !== null && session.permissions.can('aiOwnKey')
				? st.keys.filter((k) => k.state === 'ok').map((k) => k.provider)
				: []
		)
	);
	const serverProvider = $derived(st?.server?.speech ? st.server.provider : '');
	const providers = $derived.by<ProviderInfo[]>(() => {
		if (all === null || st === null || denied) return [];
		return all.filter((p) => p.speech !== undefined && (ownKeyed.has(p.id) || p.id === serverProvider));
	});
	let error = $state('');
	let status = $state('');

	const provider = $derived(providers.find((p) => p.id === shown.provider) ?? null);
	const speech = $derived(provider?.speech ?? null);
	// The server's key speaks with the provider's default model: no model to choose then.
	const onServer = $derived(provider !== null && !ownKeyed.has(provider.id) && provider.id === serverProvider);
	const sample = $derived(aiVoiceSample(language));
	// No provider can speak (none keyed, or the groups do not allow AI): the section is left out, no hint, unless
	// the voice is on, so it can be switched off.
	const offered = $derived(loaded && (shown.enabled || (!denied && providers.length > 0)));

	onMount(async () => {
		try {
			const [list] = await Promise.all([getAiProviders(), session.ai.whenSettled()]);
			all = list.providers;
		} catch {
			all = null;
		}
		loaded = true;
		await refreshUsage();
	});

	async function refreshUsage(): Promise<void> {
		try {
			usage = await getSpeechUsage();
		} catch {
			usage = null;
		}
	}

	async function change(patch: Partial<AiVoiceSettings>): Promise<void> {
		error = '';
		status = '';
		saving = true;
		pending = { ...pending, ...patch };
		try {
			await onChange(aiVoicePatch(patch));
		} catch (err) {
			error = errorText(err, t('settings.saveFailed'));
		} finally {
			const rest = { ...pending };
			for (const k of Object.keys(patch) as (keyof AiVoiceSettings)[]) if (rest[k] === patch[k]) delete rest[k];
			pending = rest;
			saving = false;
		}
	}

	function toggle(on: boolean): void {
		// Switching on picks the first provider with voices when none is chosen yet.
		const first = providers[0]?.id ?? '';
		void change(on && shown.provider === '' && first !== '' ? { enabled: true, provider: first } : { enabled: on });
	}

	async function listen(): Promise<void> {
		error = '';
		status = '';
		busy = true;
		try {
			const url = await session.aiVoice.clipWith(shown, sample, language);
			status = t('settings.audio.ai.playing');
			await session.player.play([aiClip(url)], shown.speed);
			status = '';
			await refreshUsage();
		} catch (err) {
			status = '';
			error = errorText(err, t('settings.audio.ai.sampleFailed'));
		} finally {
			busy = false;
		}
	}

	async function clear(): Promise<void> {
		error = '';
		status = '';
		busy = true;
		try {
			await clearSpeech();
			status = t('settings.audio.ai.cleared');
			await refreshUsage();
		} catch (err) {
			error = errorText(err, t('settings.audio.ai.clearFailed'));
		} finally {
			busy = false;
		}
	}
</script>

{#if offered}<Section title={t('settings.audio.ai.title')}>
		<div class="ai-voice" aria-busy={saving || busy}>
			<p class="hint">{t(onServer ? 'settings.audio.ai.ledeServer' : 'settings.audio.ai.lede')}</p>
			<label class="switch">
				<input
					type="checkbox"
					checked={shown.enabled}
					disabled={providers.length === 0 && !shown.enabled}
					onchange={(event) => toggle(event.currentTarget.checked)}
				/>
				{t('settings.audio.ai.enable')}
			</label>
			{#if shown.enabled && providers.length > 0}
				<Select
					label={t('settings.audio.ai.provider')}
					value={shown.provider}
					options={[
						...(provider === null
							? [{ value: shown.provider, label: t('settings.audio.ai.choose'), disabled: true }]
							: []),
						...providers.map((p) => ({ value: p.id, label: p.name }))
					]}
					onchange={(event) => void change({ provider: event.currentTarget.value, model: '', voice: '' })}
				/>
				{#if speech}
					<Select
						label={t('settings.audio.ai.voice')}
						value={shown.voice || speech.defaultVoice}
						options={speech.voices.map((v) => ({ value: v.id, label: v.label }))}
						onchange={(event) => void change({ voice: event.currentTarget.value })}
					/>
					{#if onServer}
						<p class="hint">{t('settings.audio.ai.serverModel')}</p>
					{:else if speech.models.length > 1}
						<Select
							label={t('settings.audio.ai.model')}
							value={shown.model || speech.defaultModel}
							options={speech.models.map((m) => ({ value: m.id, label: m.label }))}
							onchange={(event) => void change({ model: event.currentTarget.value })}
						/>
					{/if}
					<Select
						label={t('settings.audio.ai.speed')}
						value={String(shown.speed)}
						options={AI_VOICE_SPEEDS.map((s) => ({
							value: String(s),
							label: t('settings.audio.ai.speedValue', { speed: formatNumber(s) })
						}))}
						onchange={(event) => void change({ speed: Number(event.currentTarget.value) })}
					/>
					{#if sample}
						<p>
							<Button onclick={() => void listen()} disabled={busy}>
								{t('settings.audio.ai.listen')}
							</Button>
						</p>
					{/if}
					<p class="note">
						{t(onServer ? 'settings.audio.ai.privacyServer' : 'settings.audio.ai.privacy', {
							provider: provider?.name ?? ''
						})}
					</p>
				{/if}
			{/if}
			<p class="note">{t('settings.audio.ai.madeByAi')}</p>
			<p class="note">{t('settings.audio.ai.storage')}</p>
			{#if usage}
				<p class="usage">
					{t('settings.audio.ai.usage', { used: formatBytes(usage.bytes), cap: formatBytes(usage.capBytes) })}
				</p>
				{#if usage.clips > 0}
					<p><Button onclick={() => void clear()} disabled={busy}>{t('settings.audio.ai.clear')}</Button></p>
				{/if}
			{/if}
			<p class="status" role="status">{status}</p>
			{#if error}
				<p class="error" role="alert">{error}</p>
			{/if}
		</div>
	</Section>{/if}

<style>
	.ai-voice {
		display: grid;
		gap: var(--space-2);
		min-width: 0;
	}

	.ai-voice p {
		margin: 0;
	}

	.switch {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		min-height: var(--hit);
	}

	.note,
	.usage {
		color: var(--readable-muted);
		overflow-wrap: anywhere;
	}

	.error {
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
