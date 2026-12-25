<script lang="ts">
	// The exam report (#659): the estimated result first, then where points went (part scores, question types), what
	// to do about it (an AI tutor's note when AI is set up, words to add, grammar to repeat), every missed question
	// with the right answer and why, and the way to print it or save it as a PDF. Reopened from the reports list.
	import { getAiStatus } from '#lib/api/ai.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { useSession } from '#lib/context/context.ts';
	import { aiOn } from '#lib/features/index.ts';
	import { addCard } from '#lib/features/flashcards/commands/cards.ts';
	import { getStudyData } from '#lib/studycore/data.ts';
	import { listGrammar } from '#lib/features/grammar/api.ts';
	import { grammarHref } from '#lib/features/grammar/route.ts';
	import { getLanguage, t } from '#lib/i18n/index.ts';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import { settingsHref } from '#lib/settings/tabs.ts';
	import {
		BarRow,
		Button,
		Icon,
		IconButton,
		PointRow,
		ResultHead,
		Row,
		Section,
		StateNote,
		Tag,
		WordRow
	} from '#lib/ui/index.ts';
	import { practiceHref } from '../route';
	import { resolveExamWords, writeTutorNote, type ExamWordEntry } from './api';
	import { minutesOf, reportDate } from './dates';
	import type { ExamNote, ExamRecord } from './exam';
	import ExamPassage from './ExamPassage.svelte';
	import ExamStem from './ExamStem.svelte';
	import { choiceMark, examTitle, markStyle, sectionLabel, typeLabel } from './labels';
	import {
		COMBINED_MAX,
		HSK_PART_MAX,
		PART_MAX,
		PART_MINIMUM,
		byType,
		explanationOf,
		missedGrammar,
		missedQuestions,
		missedWords,
		scoreExam,
		type Missed
	} from './report';
	import type { ExamQuestion } from './pack';
	import { tutorFacts } from './tutor';

	let {
		record,
		note,
		lang,
		installed,
		paper = false,
		onnote
	}: {
		record: ExamRecord;
		note: ExamNote | null;
		/** The studied language: the questions' `lang`. */
		lang: string;
		/** The installed pack's questions by id, for the explanations the exam's own copy lacks. */
		installed: ReadonlyMap<string, ExamQuestion>;
		/** The printed report: no buttons, every missed question open. */
		paper?: boolean;
		onnote?: (note: Omit<ExamNote, 'ts'>) => Promise<boolean>;
	} = $props();
	const roman = useRomanisation();

	const session = useSession();
	const s = $derived(scoreExam(record));
	const types = $derived(byType(record));
	const wrong = $derived(missedQuestions(record));
	const words = $derived(missedWords(record));
	const grammar = $derived(missedGrammar(record));
	const marks = $derived(markStyle(record.scoring));
	const mark = (i: number) => choiceMark(i, marks);
	// The line under a missed question: what was chosen or written, and the answer.
	function missedSub(m: Missed): string {
		const answer = m.q.accept !== undefined ? m.q.accept[0] : mark(m.q.answer);
		if (m.chosen === null || m.chosen === '') return t('practice.exam.report.notAnswered', { answer });
		if (typeof m.chosen === 'string') return t('practice.exam.report.youWrote', { written: m.chosen, answer });
		return t('practice.exam.report.youChose', { chosen: mark(m.chosen), answer });
	}

	const title = $derived(
		s.scoring === 'topik'
			? s.topikLevel !== null
				? t('practice.exam.report.topikLevel', { level: s.topikLevel, score: s.total, max: s.max })
				: t('practice.exam.report.topikBelow', { level: s.topikMarks[0].level, score: s.total, max: s.max })
			: t(
					s.passed
						? s.partOnly
							? 'practice.exam.report.onTrack'
							: 'practice.exam.report.likelyPass'
						: 'practice.exam.report.notYet',
					{ score: s.total, max: s.max }
				)
	);
	const underMinimum = $derived(
		!s.partOnly && !s.combined && s.total >= s.passMark && !s.passed
			? s.knowledge.scaled < PART_MINIMUM
				? t('practice.exam.report.underKnowledge', { min: PART_MINIMUM })
				: t('practice.exam.report.underReading', { min: PART_MINIMUM })
			: ''
	);
	const line = $derived(
		s.scoring === 'topik'
			? t('practice.exam.report.topikLine', {
					marks: s.topikMarks
						.map((m) => t('practice.exam.report.topikMark', { level: m.level, mark: m.mark }))
						.join(' · '),
					right: s.right,
					questions: s.questions,
					minutes: minutesOf(record.seconds)
				})
			: underMinimum ||
					t('practice.exam.report.line', {
						mark: s.passMark,
						right: s.right,
						questions: s.questions,
						minutes: minutesOf(record.seconds)
					})
	);

	// Grammar lesson titles, from the installed grammar packs (the lesson id until they load or when it is gone).
	let titles = $state.raw<ReadonlyMap<string, string>>(new Map());
	$effect(() => {
		if (grammar.length === 0) return;
		listGrammar(lang).then(
			(packs) =>
				(titles = new Map(
					packs.flatMap((p) =>
						(p.lessons ?? []).map((l) => [`${p.packId}:${l.id}`, l.title] as [string, string])
					)
				)),
			() => {}
		);
	});
	const lessonOf = (ref: string) => {
		const at = ref.indexOf(':');
		return { pack: ref.slice(0, at), lesson: ref.slice(at + 1) };
	};

	// The words, resolved to dictionary entries so they can be added as cards.
	let entries = $state.raw<(ExamWordEntry | null)[] | null>(null);
	$effect(() => {
		const list = words;
		if (paper || list.length === 0) return;
		resolveExamWords(lang, list).then(
			(e) => (entries = e),
			() => (entries = list.map(() => null))
		);
	});
	let added = $state<Record<number, boolean>>({});
	let addError = $state('');
	async function add(ids: number[]) {
		const ws = session.workspaces.current;
		if (ws === null) return;
		addError = '';
		try {
			for (const id of ids) {
				if (added[id]) continue;
				await addCard(session.study, ws.id, id);
				added[id] = true;
			}
		} catch (err) {
			addError = errorText(err, t('practice.exam.report.addFailed'));
		}
	}
	// Words the learner marked known are left out; a word with a card already shows as added.
	let known = $state.raw<ReadonlySet<number>>(new Set());
	let carded = $state.raw<ReadonlySet<number>>(new Set());
	$effect(() => {
		const ws = session.workspaces.current;
		if (paper || ws === null) return;
		getStudyData(session.study, ws.id).then(
			(data) => {
				known = new Set(data.known ?? []);
				carded = new Set(data.cards.flatMap((c) => (c.kind === 'vocab' ? [c.entryId] : [])));
			},
			() => {}
		);
	});
	const shownWords = $derived(
		words.flatMap((w, i) => {
			const entry = entries?.[i] ?? null;
			return entry !== null && known.has(entry.id) ? [] : [{ w, entry }];
		})
	);
	const isAdded = (id: number) => added[id] === true || carded.has(id);
	const addable = $derived(
		shownWords.flatMap(({ entry }) => (entry === null || carded.has(entry.id) ? [] : [entry.id]))
	);

	// The tutor: with AI set up and switched on, one call writes the note; it is kept as an `exam.note` event.
	let aiAvailable = $state(false);
	$effect(() => {
		if (paper) return;
		getAiStatus().then(
			(st) => (aiAvailable = st.available),
			() => (aiAvailable = false)
		);
	});
	const aiSwitch = $derived(aiOn(session.features.list));
	let writing = $state(false);
	let tutorError = $state('');
	async function askTutor() {
		if (onnote === undefined) return;
		writing = true;
		tutorError = '';
		try {
			const answer = await writeTutorNote(
				lang,
				record.level,
				tutorFacts(record, (ref) => titles.get(ref) ?? lessonOf(ref).lesson),
				getLanguage()
			);
			const kept = await onnote({
				exam: record.id,
				text: answer.text,
				words,
				grammar: grammar.map((g) => g.lesson),
				provider: answer.provider,
				model: answer.model
			});
			if (!kept) tutorError = t('practice.exam.report.tutorNotKept');
		} catch (err) {
			tutorError = errorText(err, t('practice.exam.report.tutorFailed'));
		} finally {
			writing = false;
		}
	}

	let openQ = $state<Record<string, boolean>>({});
</script>

<div class="report" class:paper>
	{#if !paper}
		<div class="back no-print">
			<IconButton href={practiceHref({ view: 'exam' })} icon="back" label={t('practice.exam.title')} />
			<span class="grow"></span>
			<IconButton
				href={practiceHref({ view: 'examPrint', id: record.id })}
				icon="download"
				label={t('practice.exam.report.print')}
			/>
		</div>
	{/if}

	<ResultHead
		kicker={t('practice.exam.report.kicker', {
			exam: examTitle(record.level, record.mode, record.part),
			date: reportDate(record.ts)
		})}
		{title}
		{line}
		score={{ value: s.total, max: s.max, text: t('practice.exam.report.points', { score: s.total, max: s.max }) }}
	/>
	<p class="estimate">
		{s.scoring === 'topik'
			? t('practice.exam.report.estimateTopik')
			: s.scoring === 'hsk'
				? t('practice.exam.report.estimateHsk')
				: s.partOnly
					? t('practice.exam.report.estimatePart')
					: s.combined
						? t('practice.exam.report.estimateCombined')
						: t('practice.exam.report.estimate')}
	</p>

	<Section title={t('practice.exam.report.byPart')}>
		{#each s.hskParts as p (p.section)}
			<BarRow
				label={sectionLabel(p.section)}
				value={t('practice.exam.report.ofMax', { score: p.scaled, max: HSK_PART_MAX })}
				share={p.scaled / HSK_PART_MAX}
				sub={p.section === 'writing'
					? t('practice.exam.report.writingSub', { right: p.right, total: p.total })
					: t('practice.exam.report.partRight', { right: p.right, total: p.total })}
			/>
		{/each}
		{#if s.combined && s.questions > 0}
			<BarRow
				label={s.knowledge.total === 0
					? t('practice.exam.report.reading')
					: s.reading.total === 0
						? t('practice.exam.report.knowledge')
						: t('practice.exam.report.combined')}
				value={t('practice.exam.report.ofMax', { score: s.total, max: COMBINED_MAX })}
				share={s.total / COMBINED_MAX}
				sub={t('practice.exam.report.partRight', {
					right: s.knowledge.right + s.reading.right,
					total: s.knowledge.total + s.reading.total
				})}
			/>
		{/if}
		{#if s.scoring === 'jlpt' && !s.combined && s.knowledge.total > 0}
			<BarRow
				label={t('practice.exam.report.knowledge')}
				value={t('practice.exam.report.ofMax', { score: s.knowledge.scaled, max: PART_MAX })}
				share={s.knowledge.scaled / PART_MAX}
				sub={t('practice.exam.report.knowledgeSub', {
					vocab: s.sections.vocab.right,
					vocabTotal: s.sections.vocab.total,
					grammar: s.sections.grammar.right,
					grammarTotal: s.sections.grammar.total,
					min: PART_MINIMUM
				})}
			/>
		{/if}
		{#if s.scoring === 'jlpt' && !s.combined && s.reading.total > 0}
			<BarRow
				label={t('practice.exam.report.reading')}
				value={t('practice.exam.report.ofMax', { score: s.reading.scaled, max: PART_MAX })}
				share={s.reading.scaled / PART_MAX}
				sub={t('practice.exam.report.readingSub', {
					right: s.reading.right,
					total: s.reading.total,
					min: PART_MINIMUM
				})}
			/>
		{/if}
		<Row
			label={t('practice.exam.report.listening')}
			value={t('practice.exam.report.notTaken')}
			sub={t('practice.exam.report.listeningSub')}
		/>
	</Section>

	<Section title={t('practice.exam.report.byType')}>
		{#each types as row (row.type)}
			<BarRow
				label={typeLabel(row.type)}
				value={t('practice.exam.report.rightOf', { right: row.right, total: row.total })}
				share={row.total === 0 ? 0 : row.right / row.total}
				tone={row.right === row.total ? 'good' : 'muted'}
				sub={sectionLabel(row.section)}
			/>
		{/each}
	</Section>

	{#if note !== null || !paper}
		<Section title={t('practice.exam.report.tutor')}>
			{#snippet actions()}<span class="ai-mark">
					<Icon name="ai" size="s" />
					{t('practice.exam.report.aiMark')}
				</span>{/snippet}
			<div aria-live="polite">
				{#if note !== null}
					<div class="tutor">
						{#each note.text.split('\n\n') as para, i (i)}<p>{para}</p>{/each}
						<p class="small">{t('practice.exam.report.tutorBy', { model: note.model })}</p>
					</div>
				{:else if aiAvailable && aiSwitch}
					<p class="small">{t('practice.exam.report.tutorIntro')}</p>
					<div class="ask">
						<Button busy={writing} onclick={() => void askTutor()}>
							{writing ? t('practice.exam.report.tutorWriting') : t('practice.exam.report.tutorAsk')}
						</Button>
					</div>
				{:else if aiSwitch}
					<StateNote
						kind="off"
						layout="inline"
						icon="ai"
						title={t('practice.exam.report.tutorOffTitle')}
						text={t('practice.exam.report.tutorOff')}
						action={{ label: t('practice.exam.report.tutorSetUp'), href: settingsHref('ai') }}
					/>
				{:else}
					<p class="small">{t('practice.exam.report.tutorSwitchedOff')}</p>
				{/if}
			</div>
			{#if tutorError}<p class="error" role="alert">{tutorError}</p>{/if}
		</Section>
	{/if}

	{#if shownWords.length > 0}
		<Section title={t('practice.exam.report.words')}>
			{#snippet actions()}
				{#if !paper && addable.length > 0}
					<Button
						variant="plain"
						onclick={() => void add(addable)}
						disabled={addable.every((id) => added[id])}
					>
						{t('practice.exam.report.addAll')}
					</Button>
				{/if}
			{/snippet}
			<ul class="rows">
				{#each shownWords as { w, entry } (`${w.form}|${w.reading ?? ''}`)}
					<li class="word">
						<div class="grow">
							<WordRow
								word={w.form}
								{lang}
								reading={roman.text(w.reading ?? entry?.reading ?? '', lang) || undefined}
								readingLang={lang}
								gloss={entry?.gloss}
								href={entry === null ? undefined : `/entry/${entry.id}`}
							/>
						</div>
						{#if !paper && entry !== null}
							<span class="no-print">
								<IconButton
									icon={isAdded(entry.id) ? 'check' : 'add'}
									label={isAdded(entry.id)
										? t('practice.exam.report.added', { word: w.form })
										: t('practice.exam.report.add', { word: w.form })}
									tone="accent"
									disabled={isAdded(entry.id)}
									onclick={() => void add([entry.id])}
								/>
							</span>
						{/if}
					</li>
				{/each}
			</ul>
			{#if addError}<p class="error" role="alert">{addError}</p>{/if}
			{#if !paper}<p class="small">{t('practice.exam.report.wordsNote')}</p>{/if}
		</Section>
	{/if}

	{#if grammar.length > 0}
		<Section title={t('practice.exam.report.grammar')}>
			<ul class="rows">
				{#each grammar as g (g.lesson)}
					{@const ref = lessonOf(g.lesson)}
					<li>
						<PointRow
							pattern={titles.get(g.lesson) ?? ref.lesson}
							{lang}
							note={t('practice.exam.report.grammarMissed', { count: g.missed })}
							href={grammarHref({ view: 'lesson', pack: ref.pack, lesson: ref.lesson })}
						/>
					</li>
				{/each}
			</ul>
		</Section>
	{/if}

	<Section title={t('practice.exam.report.missed', { count: wrong.length })}>
		{#if wrong.length === 0}
			<p class="small">{t('practice.exam.report.noneMissed')}</p>
		{:else}
			<ul class="rows">
				{#each wrong as m (m.q.id)}
					<li>
						<Row
							label={t('practice.exam.report.missedLabel', { n: m.n, type: typeLabel(m.item.type) })}
							sub={missedSub(m)}
							onclick={paper ? undefined : () => (openQ[m.q.id] = !openQ[m.q.id])}
							chevron={!paper}
							expanded={paper ? undefined : !!openQ[m.q.id]}
						/>
						{#if openQ[m.q.id] || paper}
							{@const why = explanationOf(m.q, installed.get(m.q.id), getLanguage())}
							<div class="detail">
								{#if m.item.texts.length > 0 && (m.item.type === 'text-grammar' || m.item.type === 'cloze' || m.item.type === 'cloze-long' || m.item.type === 'passage-sentences' || m.q.stem.trim() === '')}
									<ExamPassage texts={m.item.texts} {lang} />
								{/if}
								{#if m.q.stem.trim()}<ExamStem
										text={m.q.stem}
										{lang}
										size="m"
									/>{:else if m.item.type === 'paragraph-order'}
									<p class="place">
										{t('practice.exam.run.place', { n: m.item.questions.indexOf(m.q) + 1 })}
									</p>
								{/if}
								{#if m.q.accept !== undefined}
									<ol class="answers" {lang}>
										<li class="right">
											<span class="c">{m.q.accept.join(' / ')}</span>
											<Tag>{t('practice.exam.report.answer')}</Tag>
										</li>
										{#if typeof m.chosen === 'string' && m.chosen !== ''}
											<li class="wrong">
												<span class="c">{m.chosen}</span>
												<Tag>{t('practice.exam.report.yourPick')}</Tag>
											</li>
										{/if}
									</ol>
								{:else}
									<ol class="answers" {lang}>
										{#each m.q.choices as c, i (i)}
											<li
												class:right={i === m.q.answer}
												class:wrong={i === m.chosen && i !== m.q.answer}
											>
												<span class="n">{mark(i)}</span>
												<span class="c"><ExamStem text={c} {lang} size="inline" /></span>
												{#if i === m.q.answer}<Tag>
														{t('practice.exam.report.answer')}
													</Tag>{:else if i === m.chosen}<Tag>
														{t('practice.exam.report.yourPick')}
													</Tag>{/if}
											</li>
										{/each}
									</ol>
								{/if}
								{#if why}
									<p class="why">{why}</p>
								{/if}
							</div>
						{/if}
					</li>
				{/each}
			</ul>
		{/if}
	</Section>

	{#if !paper}
		<div class="actions no-print">
			<Button variant="primary" wide icon="download" href={practiceHref({ view: 'examPrint', id: record.id })}>
				{t('practice.exam.report.printLong')}
			</Button>
			<Button wide href={practiceHref({ view: 'exam' })}>{t('practice.exam.report.another')}</Button>
			<Button variant="plain" href={practiceHref({ view: 'examReports' })}>
				{t('practice.exam.home.allReports')}
			</Button>
		</div>
	{/if}
</div>

<style>
	.report {
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
		max-width: 40rem;
		margin: 0 auto;
		padding: var(--space-6) var(--space-5) var(--space-6);
	}
	.back {
		display: flex;
		align-items: center;
	}
	.grow {
		flex: 1;
		min-width: 0;
	}
	.estimate,
	.place,
	.small {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
		line-height: var(--line-body);
	}
	.estimate {
		text-align: center;
		margin-bottom: var(--space-3);
	}
	.error {
		margin: var(--space-2) 0 0;
		font-size: var(--font-size-s);
		color: var(--readable-bad);
	}
	.rows {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.word {
		display: flex;
		align-items: center;
		gap: var(--space-2);
	}
	.tutor p {
		margin: 0 0 var(--space-3);
		line-height: var(--line-body);
	}
	.ask {
		margin-top: var(--space-2);
	}
	.ai-mark {
		display: inline-flex;
		align-items: center;
		gap: var(--space-1);
		font-size: var(--font-size-xs);
		font-weight: var(--weight-bold);
		color: var(--readable-muted);
	}
	.detail {
		display: grid;
		gap: var(--space-3);
		padding: var(--space-3) 0 var(--space-4);
		border-bottom: 1px solid var(--hair);
	}
	.answers {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		gap: var(--space-1);
		font-family: var(--font-hanzi);
	}
	.answers li {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		padding: var(--space-1) var(--space-2);
		border-inline-start: 1px solid transparent;
		line-height: 1.6;
	}
	.answers li.right {
		border-inline-start-color: var(--good);
		font-weight: var(--weight-bold);
	}
	.answers li.wrong {
		border-inline-start-color: var(--bad);
		color: var(--readable-bad);
	}
	.answers .n {
		flex: none;
		width: 1.2rem;
		color: var(--readable-muted);
		font-family: var(--font-ui);
		font-variant-numeric: tabular-nums;
	}
	.answers .c {
		flex: 1;
	}
	.why {
		margin: 0;
		line-height: var(--line-body);
		color: var(--readable-muted);
	}
	.actions {
		display: grid;
		justify-items: center;
		gap: var(--space-2);
		margin-top: var(--space-5);
	}
	@media (max-width: 719.98px) {
		.report {
			padding: var(--space-3) var(--space-3) var(--space-5);
		}
	}
	.paper {
		max-width: none;
		padding: 0;
	}
	.paper :global(.no-print) {
		display: none;
	}
	@media print {
		.report {
			max-width: none;
			padding: 0;
		}
		.no-print {
			display: none;
		}
	}
</style>
