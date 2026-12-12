<script lang="ts">
	// Say it outside a speaking card (#136 part 2): on the entry page, the vocab card's answer, the reader selection
	// and grammar examples. One "Say it" control (ShadowControl) that opens the recorder; it resolves its model only
	// when first opened, never at page load: a word's audio-pack clip (online), else the AI voice (online), the
	// server's natural voice (online) or the device voice, else none (the panel still records and plays back). The
	// model's wave is that sound when it can be had as audio (#519, modelSource.ts): the clip, the AI voice's clip, the
	// natural voice's clip, or the device voice spoken into a file in the Android app; the browser's device voice has
	// none. A word with readings is judged as on a speaking card (tones, the
	// downstep from its pitch accents); a sentence gets the pitch line only.
	// Free practice: no grade, no review, no statistic, nothing kept, nothing sent.
	import { onDestroy } from 'svelte';
	import ShadowControl from './ShadowControl.svelte';
	import type { PitchAccentPattern } from './japanese';
	import { getEntryAudio } from '#lib/api/audio.ts';
	import { getEntryPitch } from '#lib/api/pitch.ts';
	import type { Reading } from '#lib/api/types.ts';
	import { activate, headwordClips } from '#lib/audio/button.ts';
	import { naturalReading, type CardAudio } from '#lib/audio/cue.ts';
	import { readAudioSettings } from '#lib/audio/settings.ts';
	import { existingApp } from '#lib/context/context.ts';
	import {
		listeningSound,
		listeningSpeakText,
		voiceReady,
		type ListeningSound
	} from '#lib/features/flashcards/cards/listening.ts';
	import { profileOf } from '#lib/languages/profiles.ts';
	import { accentPatterns } from '#lib/pitch/answer.ts';
	import { modelLoader } from './modelSource';

	let {
		text,
		language,
		readings = [],
		entryId = null,
		align = 'start',
		compact = false,
		describedBy
	}: {
		/** What is said: a word or a sentence. */
		text: string;
		/** The study language (zh, ja, …). */
		language: string;
		/** A word's readings (tones are judged on clean toned pinyin); none for a sentence. */
		readings?: readonly Pick<Reading, 'type' | 'value'>[];
		/** The word's entry: its audio-pack clip and pitch accents. Absent for a sentence. */
		entryId?: number | null;
		align?: 'center' | 'start';
		/** In a 2rem row: the target overlaps the row's edges (ShadowControl). */
		compact?: boolean;
		/** The id of the sentence this control says (in a list). */
		describedBy?: string;
	} = $props();

	const app = existingApp();
	let sound = $state<ListeningSound>('none');
	let audio = $state.raw<CardAudio | null>(null);
	let accents = $state.raw<PitchAccentPattern[]>([]);
	let resolving: Promise<void> | null = null;
	let pending = $state(false);
	let mine = false;

	const entry = $derived({ written: text, language, readings: readings as Reading[] });

	async function clipsOf(id: number): Promise<CardAudio['clips']> {
		const session = app?.session;
		if (!session || !app?.offline.online || !app.auth.token) return [];
		try {
			return headwordClips(await getEntryAudio(session.caches.audio, id));
		} catch {
			return [];
		}
	}

	async function accentsOf(id: number): Promise<PitchAccentPattern[]> {
		if (!profileOf(language).kana || !app?.offline.online || !app.auth.token) return [];
		try {
			const pitch = await getEntryPitch(id);
			const said = pitch.find((r) => readings.some((x) => x.value === r.reading)) ?? pitch[0];
			return said ? accentPatterns(said) : [];
		} catch {
			return [];
		}
	}

	/** On the first open: what the model is, and a word's accents. */
	function resolve(): void {
		resolving ??= (async () => {
			pending = true;
			try {
				const session = app?.session ?? null;
				const online = app?.offline.online ?? false;
				const settings = readAudioSettings(session?.workspaces.current?.settings);
				// Whether the server speaks the language is known only once GET /api/speech answered (once per session):
				// ask it now, beside the clip, rather than leave the natural voice out because nothing was asked yet.
				const natural = session?.naturalVoice;
				const [clips, found] = await Promise.all([
					entryId === null ? Promise.resolve([]) : clipsOf(entryId),
					entryId === null ? Promise.resolve([]) : accentsOf(entryId),
					natural?.mayTry(language) ? natural.getSpeechStatus() : Promise.resolve(null)
				]);
				// The AI voice (#301) only online, as on the listening card.
				const ai = (session?.aiVoice.on ?? false) && online;
				// A word is spoken as the listening card speaks it (Japanese from its kana reading); a sentence as written.
				const speakText = entryId === null ? text : listeningSpeakText({ written: text, language, readings });
				// The natural voice reads a Chinese word with its pinyin (a sentence and a kana language: the text alone).
				const reading = entryId === null || profileOf(language).kana ? undefined : naturalReading(readings);
				// The natural voice when the server said it speaks the language (a play tries it in any case).
				const spoken = natural?.usable(language) ?? false;
				const next: CardAudio = {
					clips,
					speakText,
					lang: language,
					deviceVoice: settings.deviceVoice,
					...(ai ? { ai } : {}),
					...(spoken ? { natural: spoken } : {}),
					...(reading ? { reading } : {})
				};
				const voice = clips.length === 0 && next.deviceVoice ? await voiceReady(language) : false;
				audio = next;
				accents = found;
				sound = listeningSound(next, voice);
			} finally {
				pending = false;
			}
		})();
	}

	function playModel(): void {
		const session = app?.session;
		if (!session || !audio) return;
		mine = true;
		void activate(session.player, audio, language);
	}

	// Found once the model is resolved: undefined when no audio of it can be had here (the panel's note says why).
	const loadModel = $derived.by(() => {
		const session = app?.session;
		return audio && session
			? modelLoader({ audio, clips: session.caches.clips, ai: session.aiVoice, natural: session.naturalVoice })
			: undefined;
	});

	onDestroy(() => {
		if (mine) app?.session?.player.stop();
	});
</script>

<ShadowControl
	{entry}
	{sound}
	{accents}
	{align}
	{compact}
	{describedBy}
	{pending}
	practice
	onPlayModel={playModel}
	{loadModel}
	onOpen={resolve}
/>
