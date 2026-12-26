<script lang="ts">
	// Settings → Workspaces → Audio: autoplay, the device voice and, when the server offers it for the workspace's
	// language, the natural voice (docs/contracts/speech/): Female, Male or Device voice only, a sample, the line that
	// it needs the server (offline the device voice speaks) and the credit of the voice models.
	//
	// API: <AudioSettings settings onChange language? natural? player? />
	//   natural  the session's NaturalVoice; absent: no natural-voice choice
	//   player   plays the sample (the session's player)
	import { errorText } from '#lib/api/apiErrors.ts';
	import { t } from '#lib/i18n/index.ts';
	import { aiVoiceSample } from '#lib/audio/aiVoice.ts';
	import type { NaturalVoice } from '#lib/audio/naturalVoice.svelte.ts';
	import { naturalClip, otherVariantTag, otherVariantVoice, taughtRegion, type Player } from '#lib/audio/player.ts';
	import {
		AUDIO_AUTOPLAY_KEY,
		AUDIO_DEVICE_VOICE_KEY,
		NATURAL_VOICE_CHOICES,
		NATURAL_VOICE_KEY,
		readAudioSettings,
		readNaturalVoice,
		type NaturalVoiceChoice
	} from '#lib/audio/settings.ts';
	import { onMount } from 'svelte';
	import { languageLabel } from '#lib/languages/index.ts';
	import { openVoiceSettings, probeVoice, nativeSpeech, voiceTag } from '#lib/native/speech.ts';
	import Section from '#lib/ui/Section.svelte';
	import Button from '#lib/ui/Button.svelte';
	import RadioList from '#lib/ui/RadioList.svelte';
	import Row from '#lib/ui/Row.svelte';

	let {
		settings,
		onChange,
		language = '',
		natural = null,
		player = null
	}: {
		settings: Record<string, unknown>;
		/** Saves a settings patch of the workspace. */
		onChange: (patch: Record<string, unknown>) => Promise<void>;
		/** The workspace's study language: the natural voice is offered per language. */
		language?: string;
		natural?: NaturalVoice | null;
		player?: Pick<Player, 'play'> | null;
	} = $props();

	const current = $derived(readAudioSettings(settings));
	let error = $state('');
	let saving = $state(false);
	// The value shown while a save is in flight; dropped on failure, so the box
	// goes back to the stored setting instead of showing a change that never saved. One typed field per setting.
	interface PendingAudio {
		[AUDIO_AUTOPLAY_KEY]?: boolean;
		[AUDIO_DEVICE_VOICE_KEY]?: boolean;
		[NATURAL_VOICE_KEY]?: NaturalVoiceChoice;
	}
	let pending = $state<PendingAudio>({});

	// In the Android app the device voice is the phone's text-to-speech engine, and it may have no Chinese or
	// Japanese voice installed: say so, with where to fix it. Nothing is asked in a browser.
	// Asked again when the learner comes back from the system's voice settings (#594): a voice installed there shows.
	let missing = $state<string[]>([]);
	// Portuguese (#735, plan ruling 8.9): the device voice that would speak is Brazilian, not the European Portuguese
	// taught. It still speaks (silence would be worse), and this says so.
	let otherVariant = $state(false);
	async function checkVoices(): Promise<void> {
		if (nativeSpeech() === null) {
			checkBrowserVoices();
			return;
		}
		const out: string[] = [];
		// Chinese and Japanese always; a language that teaches one country's variety (Portuguese) when it is the workspace's.
		const asked = taughtRegion(language) === undefined ? ['zh', 'ja'] : ['zh', 'ja', language];
		for (const lang of asked) if ((await probeVoice(lang)) === 'missing') out.push(lang);
		missing = out;
		otherVariant =
			language !== '' &&
			taughtRegion(language) !== undefined &&
			(await probeVoice(language)) === 'ok' &&
			otherVariantTag(language, voiceTag(language) ?? '');
	}
	/** In a browser, the page's voices answer (they may arrive after the first ask: voiceschanged). */
	function checkBrowserVoices(): void {
		const synth = typeof speechSynthesis === 'undefined' ? null : speechSynthesis;
		otherVariant = synth !== null && language !== '' && otherVariantVoice(language, synth.getVoices());
	}
	onMount(() => {
		void natural?.getSpeechStatus();
		void checkVoices();
		if (nativeSpeech() !== null || typeof speechSynthesis === 'undefined') return;
		const synth = speechSynthesis;
		synth.addEventListener?.('voiceschanged', checkBrowserVoices);
		return () => synth.removeEventListener?.('voiceschanged', checkBrowserVoices);
	});

	// The natural voice: shown only while the server offers it for this language (GET /api/speech).
	const offered = $derived(natural !== null && language !== '' && natural.available(language));
	const voice = $derived(pending[NATURAL_VOICE_KEY] ?? readNaturalVoice(settings));
	const credit = $derived(natural?.pack(language, voice === 'off' ? undefined : voice) ?? null);
	const sample = $derived(aiVoiceSample(language));
	// Why the device voice speaks now although a natural voice is chosen: offline, or the server failed just now.
	const fallback = $derived(
		!offered || voice === 'off' || natural === null
			? ''
			: !natural.online
				? t('settings.audio.natural.offlineNow')
				: natural.cooling
					? t('settings.audio.natural.unavailableNow')
					: ''
	);
	let sampleBusy = $state(false);
	let sampleStatus = $state('');
	let sampleError = $state('');

	async function playSample(): Promise<void> {
		if (natural === null || voice === 'off' || sample === '') return;
		sampleError = '';
		sampleStatus = '';
		sampleBusy = true;
		try {
			const url = await natural.speak({ lang: language, text: sample, voice });
			if (url === null) {
				sampleError = t('settings.audio.natural.sampleFailed');
				return;
			}
			sampleStatus = t('settings.audio.natural.playing');
			await player?.play([naturalClip(url)]);
			sampleStatus = '';
		} catch {
			sampleStatus = '';
			sampleError = t('settings.audio.natural.sampleFailed');
		} finally {
			sampleBusy = false;
		}
	}

	async function change<K extends keyof PendingAudio>(key: K, value: NonNullable<PendingAudio[K]>): Promise<void> {
		error = '';
		saving = true;
		const next: PendingAudio = { ...pending };
		next[key] = value;
		pending = next;
		try {
			await onChange({ [key]: value });
		} catch (err) {
			error = errorText(err, t('settings.saveFailed'));
		} finally {
			settle(key);
			saving = false;
		}
	}

	/** settle drops the value shown while `key` was saving. */
	function settle(key: keyof PendingAudio): void {
		const rest: PendingAudio = { ...pending };
		delete rest[key];
		pending = rest;
	}

	/** The radio list hands a string: only a known choice is saved. */
	function chooseVoice(value: string): void {
		const choice = NATURAL_VOICE_CHOICES.find((c) => c === value);
		if (choice !== undefined) void change(NATURAL_VOICE_KEY, choice);
	}
</script>

<Section title={t('settings.audio.title')}>
	<div class="audio" aria-busy={saving}>
		<label>
			<input
				type="checkbox"
				checked={pending[AUDIO_AUTOPLAY_KEY] ?? current.autoplay}
				onchange={(event) => change(AUDIO_AUTOPLAY_KEY, event.currentTarget.checked)}
			/>
			{t('settings.audio.autoplay')}
		</label>
		<label>
			<input
				type="checkbox"
				checked={pending[AUDIO_DEVICE_VOICE_KEY] ?? current.deviceVoice}
				onchange={(event) => change(AUDIO_DEVICE_VOICE_KEY, event.currentTarget.checked)}
			/>
			{t('settings.audio.deviceVoice')}
		</label>
		{#each missing as lang (lang)}
			<p class="hint" role="status">{t('settings.audio.voiceMissing', { language: languageLabel(lang) })}</p>
		{/each}
		{#if otherVariant}
			<p class="hint" role="status">
				{taughtRegion(language) === 'es'
					? t('settings.audio.voiceLatinAmericanOnly')
					: t('settings.audio.voiceBrazilianOnly')}
			</p>
		{/if}
		{#if missing.length > 0}
			<p>
				<Button onclick={() => void openVoiceSettings({ onReturn: () => void checkVoices() })}>
					{t('settings.audio.voiceSettings')}
				</Button>
			</p>
		{/if}
		{#if error}
			<p class="error" role="alert">{error}</p>
		{/if}
	</div>
</Section>

{#if offered}
	<Section title={t('settings.audio.natural.title')}>
		<div class="natural" aria-busy={saving || sampleBusy}>
			<RadioList
				label={t('settings.audio.natural.title')}
				value={voice}
				options={[
					{ value: 'female', label: t('settings.audio.natural.female') },
					{ value: 'male', label: t('settings.audio.natural.male') },
					{ value: 'off', label: t('settings.audio.natural.off') }
				]}
				onchange={chooseVoice}
			/>
			<p class="note">{t('settings.audio.natural.needsServer')}</p>
			{#if fallback}
				<p class="fallback">{fallback}</p>
			{/if}
			{#if voice !== 'off' && sample !== ''}
				<p>
					<Button onclick={() => void playSample()} disabled={sampleBusy || natural?.online === false}>
						{t('settings.audio.natural.sample')}
					</Button>
				</p>
			{/if}
			{#if credit}
				<p class="note">
					{t('settings.audio.natural.credit', { attribution: credit.attribution, licence: credit.licence })}
				</p>
			{/if}
			<Row label={t('settings.audio.natural.sources')} href="/sources#sources-speech" />
			<p class="status" role="status">{sampleStatus}</p>
			{#if sampleError}
				<p class="error" role="alert">{sampleError}</p>
			{/if}
		</div>
	</Section>
{/if}

<style>
	.audio {
		display: grid;
		gap: var(--space-2);
	}

	.natural {
		display: grid;
		gap: var(--space-2);
		min-width: 0;
	}

	.natural p {
		margin: 0;
	}

	.note {
		color: var(--readable-muted);
		overflow-wrap: anywhere;
	}

	.fallback {
		font-weight: var(--weight-medium);
		overflow-wrap: anywhere;
	}

	label {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		min-height: var(--hit);
	}

	.error {
		margin: 0;
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
