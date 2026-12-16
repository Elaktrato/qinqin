<script lang="ts">
	// Was it understood? (#430 stages 3 and 4): after a take, the learner may send it to a speech recogniser and see
	// what it heard, unit by unit, with sound-level hints. The recogniser and its model are named before anything is
	// sent; nothing is sent without the press, and the answer says that recognition can be wrong.
	import Button from '#lib/ui/Button.svelte';
	import { t } from '#lib/i18n/index.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import {
		checkTake,
		getHearing,
		type HearingAnswer,
		type HearingCapabilities,
		type HearingTarget,
		type HeardUnit,
		type Hint
	} from './hearing';

	interface Props {
		workspaceId: number;
		/** The study language (the heard units are written in it). */
		language: string;
		/** The take to check (a new one clears the last answer). */
		take: { samples: Float32Array; sampleRate: number };
		target: HearingTarget;
		/** True while a take is being recorded or played: the button waits. */
		disabled?: boolean;
		/** Test seams: the two routes. */
		capabilities?: (workspaceId: number) => Promise<HearingCapabilities>;
		check?: typeof checkTake;
	}

	let {
		workspaceId,
		language,
		take,
		target,
		disabled = false,
		capabilities = getHearing,
		check = checkTake
	}: Props = $props();

	const uid = $props.id();
	// Only Chinese and Japanese are compared by sound; elsewhere "compared as written" would point at nothing missing.
	const soundsCompared = $derived(/^(zh|ja)\b/i.test(language));
	let caps = $state<HearingCapabilities | null>(null);
	let answer = $state.raw<HearingAnswer | null>(null);
	let checking = $state(false);
	let failure = $state('');
	let checkedTake: unknown = null;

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

	$effect(() => {
		if (take !== checkedTake) {
			answer = null;
			failure = '';
		}
	});

	async function run(): Promise<void> {
		if (checking || disabled) return;
		checking = true;
		failure = '';
		const sent = take;
		try {
			const got = await check(workspaceId, sent, target);
			if (sent !== take) return;
			checkedTake = sent;
			if (got === null) failure = t('study.speaking.hearing.tooShort');
			else answer = got;
		} catch (err) {
			if (sent === take) failure = errorText(err, t('study.speaking.hearing.failed'));
		} finally {
			checking = false;
		}
	}

	function summary(a: HearingAnswer): string {
		switch (a.understood) {
			case 'all':
				return t('study.speaking.hearing.summary.all');
			case 'none':
				return t('study.speaking.hearing.summary.none');
			case 'nothing_heard':
				return t('study.speaking.hearing.summary.nothing');
			default:
				return t('study.speaking.hearing.summary.partly');
		}
	}

	function unitLine(u: HeardUnit): string {
		switch (u.status) {
			case 'same_sound':
				return t('study.speaking.hearing.unit.sameSound', { text: u.text, heard: u.heard });
			case 'tone':
			case 'different':
				return t('study.speaking.hearing.unit.different', { text: u.text, heard: u.heard });
			case 'missed':
				return t('study.speaking.hearing.unit.missed', { text: u.text });
			case 'extra':
				return t('study.speaking.hearing.unit.extra', { text: u.text });
			default:
				return '';
		}
	}

	function hintLine(h: Hint): string {
		const none = t('study.speaking.hearing.hint.none');
		const v = { expected: h.expected || none, heard: h.heard || none };
		switch (h.kind) {
			case 'initial':
				return t('study.speaking.hearing.hint.initial', v);
			case 'final':
				return t('study.speaking.hearing.hint.final', v);
			case 'tone':
				// Tone 5 is the neutral tone, which has a name rather than a number.
				if (h.heard === '5') return t('study.speaking.hearing.hint.toneNeutralHeard', v);
				if (h.expected === '5') return t('study.speaking.hearing.hint.toneNeutralExpected', v);
				return t('study.speaking.hearing.hint.tone', v);
			case 'length':
				return h.expected
					? t('study.speaking.hearing.hint.lengthShort')
					: t('study.speaking.hearing.hint.lengthLong');
			case 'geminate':
				return h.expected
					? t('study.speaking.hearing.hint.geminateMissed')
					: t('study.speaking.hearing.hint.geminateExtra');
			case 'moraic_n':
				return h.expected ? t('study.speaking.hearing.hint.nMissed') : t('study.speaking.hearing.hint.nExtra');
			case 'voicing':
				return t('study.speaking.hearing.hint.voicing', v);
			default:
				return t('study.speaking.hearing.hint.sound', v);
		}
	}

	function tipLine(tip: string): string {
		switch (tip) {
			case 'retroflex':
				return t('study.speaking.hearing.tip.retroflex');
			case 'palatal':
				return t('study.speaking.hearing.tip.palatal');
			case 'aspiration':
				return t('study.speaking.hearing.tip.aspiration');
			case 'n_l':
				return t('study.speaking.hearing.tip.nL');
			case 'r_l':
				return t('study.speaking.hearing.tip.rL');
			case 'f_h':
				return t('study.speaking.hearing.tip.fH');
			case 'nasal':
				return t('study.speaking.hearing.tip.nasal');
			case 'umlaut':
				return t('study.speaking.hearing.tip.umlaut');
			case 'tone':
				return t('study.speaking.hearing.tip.tone');
			case 'length':
				return t('study.speaking.hearing.tip.length');
			case 'geminate':
				return t('study.speaking.hearing.tip.geminate');
			case 'moraic_n':
				return t('study.speaking.hearing.tip.moraicN');
			case 'voicing':
				return t('study.speaking.hearing.tip.voicing');
			default:
				return '';
		}
	}

	/** The tips of an answer, each once, in the order they first come up. */
	const tips = $derived.by(() => {
		const seen: string[] = [];
		for (const u of answer?.units ?? [])
			for (const h of u.hints) if (h.tip && !seen.includes(h.tip)) seen.push(h.tip);
		return seen.map(tipLine).filter((s) => s !== '');
	});
	const issues = $derived((answer?.units ?? []).filter((u) => u.status !== 'ok'));
</script>

{#if caps?.available}
	<section class="hearing" aria-labelledby="{uid}-h" data-testid="speak-hearing">
		<h4 id="{uid}-h" class="visually-hidden">{t('study.speaking.hearing.title')}</h4>
		{#if !answer}
			<Button busy={checking} {disabled} onclick={() => void run()} data-testid="speak-hearing-check">
				{checking ? t('study.speaking.hearing.checking') : t('study.speaking.hearing.check')}
			</Button>
			<p class="note">{t('study.speaking.hearing.sends', { provider: caps.providerName, model: caps.model })}</p>
		{:else}
			<p
				class="summary"
				aria-live="polite"
				data-testid="speak-hearing-summary"
				data-understood={answer.understood}
			>
				{summary(answer)}
			</p>
			{#if answer.heard}
				<p class="heard" data-testid="speak-hearing-heard">
					{t('study.speaking.hearing.heard')}
					<span class="units" lang={language}>
						{#each answer.units as u, i (i)}
							<span class="unit" data-status={u.status}>
								{u.status === 'missed' ? u.text : u.heard || u.text}
							</span>
						{/each}
					</span>
				</p>
			{/if}
			{#if issues.length > 0}
				<ul class="issues" data-testid="speak-hearing-issues">
					{#each issues as u, i (i)}
						<li>
							{unitLine(u)}
							{#each u.hints as h, j (j)}
								{' '}{hintLine(h)}
							{/each}
						</li>
					{/each}
				</ul>
			{/if}
			{#each tips as tip, i (i)}
				<p class="tip">{tip}</p>
			{/each}
			<p class="note" data-testid="speak-hearing-caveat">
				{t('study.speaking.hearing.caveat', { provider: answer.providerName, model: answer.model })}
				{#if soundsCompared && !answer.byReading && answer.understood !== 'all' && answer.understood !== 'nothing_heard'}
					{' '}{t('study.speaking.hearing.asWritten')}
				{/if}
			</p>
		{/if}
		{#if failure}
			<p class="failure" role="alert" data-testid="speak-hearing-failure">{failure}</p>
		{/if}
	</section>
{:else if caps?.reason === 'no_hearing'}
	<p class="note" data-testid="speak-hearing-none">{t('study.speaking.hearing.unavailable')}</p>
{:else if caps?.reason === 'no_hearing_server'}
	<p class="note" data-testid="speak-hearing-none">{t('study.speaking.hearing.unavailableServer')}</p>
{/if}

<style>
	.hearing {
		display: grid;
		justify-items: center;
		gap: var(--space-1);
		max-width: 32rem;
	}
	.hearing p,
	.issues {
		margin: 0;
	}
	.summary {
		font-weight: var(--weight-strong);
	}
	.units {
		display: inline-flex;
		flex-wrap: wrap;
		gap: var(--space-1);
		font-size: var(--font-size-l);
	}
	.unit[data-status='ok'],
	.unit[data-status='same_sound'] {
		color: var(--readable-good);
	}
	.unit[data-status='tone'],
	.unit[data-status='different'] {
		color: var(--readable-bad);
		text-decoration: underline wavy;
	}
	.unit[data-status='missed'] {
		color: var(--readable-muted);
		text-decoration: line-through;
	}
	.unit[data-status='extra'] {
		color: var(--readable-muted);
		font-style: italic;
	}
	.issues {
		padding-left: var(--space-3);
		text-align: start;
	}
	.tip {
		color: var(--text);
		font-size: var(--font-size-label);
	}
	.note {
		color: var(--readable-muted);
		font-size: var(--font-size-label);
	}
	.failure {
		color: var(--readable-bad);
	}
</style>
