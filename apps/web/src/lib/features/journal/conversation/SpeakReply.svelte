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
		microphone,
		capabilities = getHearing,
		transcribe = transcribeTake
	}: Props = $props();

	/** A take ends by itself a little before the server's minute, so the encoded WAV always fits. */
	const MAX_SECONDS = 58;

	const uid = $props.id();
	let caps = $state<HearingCapabilities | null>(null);
	let micState = $state<MicrophoneState>({ kind: 'idle' });
	let writing = $state(false);
	let note = $state('');
	let mic: Microphone | null = null;
	const aborter = new AbortController();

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
		aborter.abort();
		mic?.cancel();
	});

	const recording = $derived(micState.kind === 'asking' || micState.kind === 'recording');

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
		mic ??= (microphone ?? ((on) => browserMicrophone(on, MAX_SECONDS)))((s) => (micState = s));
		await mic.start();
		if (micState.kind === 'problem') note = problemText(micState.problem);
	}

	async function stop(): Promise<void> {
		if (!mic) return;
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
			note =
				micState.kind === 'problem'
					? problemText(micState.problem)
					: errorText(err, t('journal.talk.speak.failed'));
		} finally {
			writing = false;
		}
	}

	function toggle(): void {
		if (recording) void stop();
		else if (!writing && !disabled) void start();
	}
</script>

{#if caps?.available}
	<div class="speak">
		<IconButton
			label={recording ? t('journal.talk.speak.stop') : t('journal.talk.speak.record')}
			icon={recording ? 'stop' : 'mic'}
			tone="record"
			placement="above"
			pressed={recording}
			disabled={writing || (disabled && !recording)}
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
