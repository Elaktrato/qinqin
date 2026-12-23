<script lang="ts">
	// "Check my understanding" at the end of a chapter (#235, docs/contracts/comprehension/): up to five questions
	// about the chapter, written by the learner's own AI provider at their level, in the text's language with a
	// translation on tap, in the journal's explanation language of the workspace (English until the learner picks one).
	// A choice question is graded on the device, a short answer by the AI with a short, kind explanation (in that
	// language too) and the passage that answers it. Only the chapter's text is sent; nothing is stored.
	//
	// API: <ComprehensionCheck language text textLang workspaceId />
	import { tick } from 'svelte';
	import { getAiStatus } from '#lib/api/ai.ts';
	import { useSession } from '#lib/context/context.ts';
	import { aiOn } from '#lib/features/index.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import {
		askQuestions,
		judgeAnswer,
		type ComprehensionSet,
		type ComprehensionVerdict
	} from '#lib/api/comprehension.ts';
	import { EXAMPLE_LEVELS, type ExampleLevel } from '#lib/api/examples.ts';
	import { getJournalSettings } from '#lib/features/journal/store.ts';
	import { levelLabel } from '#lib/entry/examples/examples.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Field, Select } from '#lib/ui/index.ts';
	import { MAX_ANSWER, choiceRight, scoreOf } from './comprehension';

	let {
		language,
		text,
		textLang,
		workspaceId
	}: { language: string; text: string; textLang: string; workspaceId: number | null } = $props();

	/** Whether the learner can use their AI key here: the section shows only then (nothing happens without a key). */
	const session = useSession();
	let available = $state(false);
	// The learner's AI switch (Settings → Features): off, the check is not offered at all.
	const ai = $derived(aiOn(session.features.list));
	let level = $state<ExampleLevel>('beginner');
	/** The explanation language the questions were asked in: their translations and the verdicts are written in it. */
	let explanationLang = $state('en');
	let set = $state<ComprehensionSet | null>(null);
	let busy = $state(false);
	let error = $state('');
	/** Per question: the option picked (choice), the answer written and the verdict (short), translation shown. */
	let picked = $state<(number | null)[]>([]);
	let written = $state<string[]>([]);
	let verdicts = $state<(ComprehensionVerdict | null)[]>([]);
	let judging = $state<boolean[]>([]);
	let judgeErrors = $state<string[]>([]);
	let shown = $state<boolean[]>([]);
	/** Where focus goes when the view swaps (the focused button goes away): the questions, the Ask button. */
	let questionsList = $state<HTMLElement>();
	let askButton = $state<HTMLElement>();
	let section = $state<HTMLElement>();

	const results = $derived(
		set
			? set.questions.map((q, i) =>
					q.kind === 'choice'
						? picked[i] === null || picked[i] === undefined
							? null
							: choiceRight(q, picked[i])
						: (verdicts[i]?.correct ?? null)
				)
			: []
	);
	const score = $derived(scoreOf(results));

	$effect(() => {
		getAiStatus().then(
			(s) => (available = s.available),
			() => (available = false) // signed out, offline or an old server: hidden
		);
	});

	/** The workspace's journal explanation language, read when the learner asks (English without one or on failure). */
	async function explanationLanguageNow(): Promise<string> {
		if (workspaceId === null) return 'en';
		return getJournalSettings(workspaceId).then(
			(s) => s.explanationLanguage,
			() => 'en'
		);
	}

	async function ask(): Promise<void> {
		busy = true;
		error = '';
		try {
			explanationLang = await explanationLanguageNow();
			const s = await askQuestions(language, level, text, explanationLang);
			const n = s.questions.length;
			picked = Array(n).fill(null);
			written = Array(n).fill('');
			verdicts = Array(n).fill(null);
			judging = Array(n).fill(false);
			judgeErrors = Array(n).fill('');
			shown = Array(n).fill(false);
			set = s;
			await tick();
			questionsList?.focus();
		} catch (err) {
			error = errorText(err, t('reader.comprehension.failed'));
		} finally {
			busy = false;
		}
	}

	async function judge(i: number): Promise<void> {
		if (!set) return;
		judging[i] = true;
		judgeErrors[i] = '';
		try {
			verdicts[i] = await judgeAnswer(language, text, set.questions[i], written[i], explanationLang);
			await tick();
			section?.querySelector<HTMLElement>(`#comprehension-status-${i}`)?.focus(); // the Check button is gone
		} catch (err) {
			judgeErrors[i] = errorText(err, t('reader.comprehension.judgeFailed'));
		} finally {
			judging[i] = false;
		}
	}

	async function again(): Promise<void> {
		set = null;
		await tick();
		askButton?.focus();
	}
</script>

{#if available && ai}<section class="comprehension" aria-labelledby="comprehension-title" bind:this={section}>
		<h3 id="comprehension-title">{t('reader.comprehension.title')}</h3>
		{#if set === null}
			<p class="hint">{t('reader.comprehension.intro')}</p>
			<div class="ask">
				<Select
					label={t('reader.comprehension.level')}
					bind:value={level}
					options={EXAMPLE_LEVELS.map((value) => ({ value, label: levelLabel(value) }))}
				/>
				<Button {busy} disabled={busy} onclick={ask} bind:element={askButton}>
					{t('reader.comprehension.ask')}
				</Button>
			</div>
		{:else}
			<p class="hint">
				{t('reader.comprehension.by', { who: [set.model, set.provider].filter((s) => s !== '').join(' · ') })}
			</p>
			<ol class="questions" tabindex="-1" bind:this={questionsList} aria-label={t('reader.comprehension.title')}>
				{#each set.questions as q, i (i)}
					<li>
						<p class="question" lang={textLang}>{q.question}</p>
						{#if q.translation}
							<button
								type="button"
								class="link"
								aria-expanded={shown[i]}
								onclick={() => (shown[i] = !shown[i])}
							>
								{shown[i]
									? t('reader.comprehension.hideTranslation')
									: t('reader.comprehension.showTranslation')}
							</button>
							{#if shown[i]}<p class="translation" lang={explanationLang}>{q.translation}</p>{/if}
						{/if}
						{#if q.kind === 'choice'}
							<div class="options" role="group" aria-label={t('reader.comprehension.options')}>
								{#each q.options as option, o (o)}
									<Button
										variant={picked[i] === o ? 'primary' : 'secondary'}
										aria-pressed={picked[i] === o}
										aria-disabled={picked[i] !== null}
										onclick={() => {
											if (picked[i] === null) picked[i] = o;
										}}
									>
										<span lang={textLang}>{option}</span>
									</Button>
								{/each}
							</div>
							<!-- The live region is always there and filled later, so screen readers announce it. -->
							<p role="status">
								{#if picked[i] !== null}
									{choiceRight(q, picked[i] ?? -1)
										? t('reader.comprehension.right')
										: t('reader.comprehension.wrongChoice', {
												answer: q.options[q.correct ?? 0] ?? ''
											})}
								{/if}
							</p>
							{#if picked[i] !== null && q.quote}<blockquote lang={textLang}>{q.quote}</blockquote>{/if}
						{:else}
							<Field
								label={t('reader.comprehension.yourAnswer')}
								bind:value={written[i]}
								maxlength={MAX_ANSWER}
								disabled={verdicts[i] !== null || judging[i]}
							/>
							{#if verdicts[i] === null}
								<Button
									busy={judging[i]}
									disabled={judging[i] || written[i].trim() === ''}
									onclick={() => judge(i)}
								>
									{t('reader.comprehension.check')}
								</Button>
								{#if judgeErrors[i]}<p class="error" role="alert">{judgeErrors[i]}</p>{/if}
							{/if}
							<p role="status" id="comprehension-status-{i}" tabindex="-1">
								{#if verdicts[i]}
									{verdicts[i]?.correct
										? t('reader.comprehension.right')
										: t('reader.comprehension.notQuite')}
									<span lang={explanationLang}>{verdicts[i]?.explanation}</span>
								{/if}
							</p>
							{#if verdicts[i]?.quote}<blockquote lang={textLang}>{verdicts[i]?.quote}</blockquote>{/if}
						{/if}
					</li>
				{/each}
			</ol>
			<p class="score" role="status">
				{#if score.answered > 0}
					{t('reader.comprehension.score', { right: score.right, total: score.total })}
				{/if}
			</p>
			<Button variant="plain" onclick={again}>{t('reader.comprehension.again')}</Button>
		{/if}
		{#if error}<p class="error" role="alert">{error}</p>{/if}
	</section>{/if}

<style>
	.comprehension {
		margin-block: var(--space-6);
		padding-top: var(--space-4);
		border-top: 1px solid var(--line);
	}
	h3 {
		margin: 0 0 var(--space-2);
		font-size: var(--font-size-m);
	}
	.ask,
	.options {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: end;
	}
	.questions {
		display: grid;
		gap: var(--space-5);
		padding-inline-start: var(--space-5);
	}
	.question {
		margin: 0 0 var(--space-1);
	}
	.translation {
		margin: var(--space-1) 0;
		color: var(--readable-muted);
	}
	.link {
		background: none;
		border: none;
		padding: 0;
		min-height: var(--hit);
		color: var(--accent);
		cursor: pointer;
	}
	blockquote {
		margin: var(--space-2) 0 0;
		padding-inline-start: var(--space-3);
		border-inline-start: 1px solid var(--line);
	}
	.error {
		color: var(--danger, inherit);
	}
</style>
