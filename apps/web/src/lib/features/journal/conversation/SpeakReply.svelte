<script lang="ts">
	// Speak a reply to the conversation partner instead of typing it: a take of up to a minute is written down by the
	// speech recogniser of POST /api/hearing (#430: the person's provider that hears, or the server's), named before
	// anything is sent, and the text goes into the message field, where the learner reads and edits it before sending.
	// Nothing is sent without the Stop press and nothing is kept. Hidden when no provider here can hear.
	import { onDestroy } from 'svelte';
	import { t } from '#lib/i18n/index.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { IconButton } from '#lib/ui/index.ts';
	import { getHearing, transcribeTake, type HearingCapabilities } from '#lib/speaking/hearing.ts';
	import {
		browserMicrophone,
		type Microphone,
		type MicrophoneProblem,
		type MicrophoneState
	} from '#lib/speaking/microphone.ts';

	interface Props {
		workspaceId: number;
		/** True while a message is being sent or the conversation is full: the button waits. */
		disabled?: boolean;
		/** The written-down reply (never empty). */
		onheard: (text: string) => void;
		/** Called as recording starts, so nothing plays into the take. */
		onstart?: () => void;
		/** True while the microphone is open (bindable): nothing may start playing then. */
		listening?: boolean;
		/** Test seams: the microphone and the two routes. */
		microphone?: (onState: (s: MicrophoneState) => void) => Microphone;
		capabilities?: (workspaceId: number) => Promise<HearingCapabilities>;
		transcribe?: typeof transcribeTake;
	}

	let {
		workspaceId,
		disabled = false,
		onheard,
		onstart,
		listening = $bindable(false),
		microphone,
		capabilities = getHearing,
		transcribe = transcribeTake
	}: Props = $props();

	/** A take is written down by itself a little before the server's minute, so the encoded WAV always fits. */
	const MAX_SECONDS = 58;
	/** The microphone's own stop, a backstop behind the timer here (which also writes the take down). */
	const MIC_MAX_SECONDS = 60;

	const uid = $props.id();
	let caps = $state<HearingCapabilities | null>(null);
	let micState = $state<MicrophoneState>({ kind: 'idle' });
	let writing = $state(false);
	let note = $state('');
	let mic: Microphone | null = null;
	let limit: ReturnType<typeof setTimeout> | null = null;
	const aborter = new AbortController();

	function clearLimit(): void {
		if (limit !== null) clearTimeout(limit);
		limit = null;
	}

	// A send started: the last note ("Written down…") is about a message that is gone.
	$effect(() => {
		if (disabled) note = '';
	});

	$effect(() => {
		const ws = workspaceId;
		let live = true;
		capabilities(ws).then(
			(c) => {
				if (live) caps = c;
			},
			() => {
				if (live) caps = null;
			}
		);
		return () => {
			live = false;
		};
	});

	onDestroy(() => {
		clearLimit();
		aborter.abort();
		mic?.cancel();
	});

	const recording = $derived(micState.kind === 'recording');
	const asking = $derived(micState.kind === 'asking');
	$effect(() => {
		listening = recording || asking;
	});

	function problemText(problem: MicrophoneProblem): string {
		switch (problem) {
			case 'denied':
				return t('study.speaking.problem.denied');
			case 'blocked':
				return t('study.speaking.problem.blocked');
			case 'unavailable':
				return t('study.speaking.problem.unavailable');
			case 'busy':
				return t('study.speaking.problem.busy');
			case 'unsupported':
				return t('study.speaking.problem.unsupported');
			case 'insecure':
				return t('study.speaking.problem.insecure');
			default:
				return t('study.speaking.problem.failed');
		}
	}

	async function start(): Promise<void> {
		note = '';
		onstart?.();
		mic ??= (microphone ?? ((on) => browserMicrophone(on, MIC_MAX_SECONDS)))((s) => (micState = s));
		await mic.start();
		// The page went away while the browser asked: close the microphone it has just opened.
		if (aborter.signal.aborted) {
			mic.cancel();
			return;
		}
		if (micState.kind === 'problem') note = problemText(micState.problem);
		// At the limit the take is written down as if Stop was pressed, never left listening to nothing.
		else if (micState.kind === 'recording') limit = setTimeout(() => void stop(), MAX_SECONDS * 1000);
	}

	async function stop(): Promise<void> {
		clearLimit();
		if (!mic || micState.kind !== 'recording') return;
		writing = true;
		try {
			const take = await mic.stop();
			const got = await transcribe(workspaceId, take, aborter.signal);
			if (aborter.signal.aborted) return;
			if (got === null) note = t('journal.talk.speak.tooShort');
			else if (!got.text.trim()) note = t('journal.talk.speak.nothing');
			else {
				note = t('journal.talk.speak.heard');
				onheard(got.text.trim());
			}
		} catch (err) {
			if (aborter.signal.aborted) return;
			// The microphone's own state: a decoding failure turns it to a problem after the guard above.
			const now = mic.state;
			note = now.kind === 'problem' ? problemText(now.problem) : errorText(err, t('journal.talk.speak.failed'));
		} finally {
			writing = false;
		}
	}

	function toggle(): void {
		if (recording) void stop();
		else if (!writing && !asking && !disabled) void start();
	}
</script>

{#if caps?.available}
	<div class="speak">
		<IconButton
			label={recording ? t('journal.talk.speak.stop') : t('journal.talk.speak.record')}
			icon={recording ? 'stop' : 'mic'}
			tone="record"
			placement="above"
			disabled={writing || asking || (disabled && !recording)}
			aria-describedby="{uid}-via"
			onclick={toggle}
		/>
		<div class="words">
			<p class="via" id="{uid}-via">
				{t('journal.talk.speak.via', { provider: caps.providerName || caps.provider, model: caps.model })}
			</p>
			<p class="status" aria-live="polite">
				{#if writing}{t('journal.talk.speak.writing')}{:else if recording}{t(
						'journal.talk.speak.recording'
					)}{:else}{note}{/if}
			</p>
		</div>
	</div>
{/if}

<style>
	.speak {
		display: flex;
		align-items: center;
		gap: var(--space-3);
	}
	.words {
		display: grid;
		gap: var(--space-1);
		min-width: 0;
	}
	.via,
	.status {
		margin: 0;
		font-size: var(--font-size-label);
		color: var(--readable-muted);
	}
	.status:empty {
		display: none;
	}
</style>
