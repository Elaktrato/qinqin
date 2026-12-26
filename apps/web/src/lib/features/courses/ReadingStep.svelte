<script lang="ts">
	// The unit's reading text (#222, Ruling 23; v0.11.0 LessonReading board, #360): the kicker "Read · title", the
	// text, where every word the learner has not reached carries its reading (as the workspace's romanisation setting
	// allows, #284) and a dotted accent underline, "Show the translation" as a text action, and NEW WORDS IN THIS TEXT
	// with their glosses. Words are found with the server's segmenter; offline the text shows plain. A Russian text draws
	// its stress marks from the course's stressed reading (#725), and a reading written in the word is never ruby.
	import { getEntry } from '#lib/api/entries.ts';
	import StressedText from '#lib/components/StressedText.svelte';
	import { isBracketReading, isInWordReading } from '#lib/languages/profiles.ts';
	import { stressMarks } from '#lib/languages/stress.ts';
	import { segmentWithReadings } from '#lib/api/segment.ts';
	import type { CourseText } from '#lib/api/courses.ts';
	import { studyLang, type ScriptVariant } from '#lib/i18n/lang.ts';
	import { getLanguage, t } from '#lib/i18n/index.ts';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import { Button, SectionHeading, Skeleton } from '#lib/ui/index.ts';
	import { existingApp } from '#lib/context/context.ts';
	import { shortGloss } from './flow';
	import { partMarks, readingParts, unreachedEntries, type Reached, type ReadingPart } from './readingText';
	import { translationText } from './uiText';

	let {
		text,
		language,
		reached,
		variant
	}: { text: CourseText; language: string; reached: Reached; variant?: ScriptVariant } = $props();

	const roman = useRomanisation();
	// The glosses come from the first dictionary of the person's order (none without a session: the server's order);
	// the senses are kept, so the glosses follow the order when it changes (the installed dictionaries arrive).
	const dictionarySession = existingApp()?.session;
	const order = $derived(dictionarySession?.dictionaries.prefs(dictionarySession.workspaces.current).order ?? []);
	const lang = $derived(studyLang(language, { variant }) ?? language);
	let parts = $state<ReadingPart[] | null>(null);
	let senses = $state.raw<Record<number, readonly { gloss: string; dictionaryId?: number }[]>>({});
	const glosses = $derived(
		Object.fromEntries(Object.entries(senses).map(([id, list]) => [id, shortGloss(list, order)])) as Record<
			number,
			string | null
		>
	);
	let showTranslation = $state(false);

	$effect(() => {
		let cancelled = false;
		void segmentWithReadings(language, text.body).then(
			(matches) => {
				if (cancelled) return;
				parts = readingParts(text.body, matches, reached);
				for (const w of unreachedEntries(parts)) {
					void getEntry(w.entryId).then(
						(e) => !cancelled && (senses = { ...senses, [w.entryId]: e.senses ?? [] }),
						() => undefined
					);
				}
			},
			() => {
				if (!cancelled) parts = [{ text: text.body, entryId: null, reading: null }];
			}
		);
		return () => {
			cancelled = true;
		};
	});

	const unreached = $derived(parts ? unreachedEntries(parts) : []);
	// A reading shown with the text: not hidden, not written in the word (stress), and not a Korean pronunciation,
	// which is the dictionary form's sound and not the sound of the form in the text (plan K7).
	const overText = (type: string): boolean => roman.shows(type) && !isInWordReading(type) && !isBracketReading(type);
	// The stress marks of the text (code points of the body), each part's own (#725); none without a stressed reading.
	const marks = $derived(text.reading ? (stressMarks(text.body, text.reading) ?? []) : []);
	const marksOf = $derived(parts ? partMarks(parts, marks) : []);
	const wordMarks = $derived(
		new Map(
			unreached.map((w) => [w.entryId, marksOf[parts?.findIndex((p) => p.entryId === w.entryId) ?? -1] ?? []])
		)
	);
	const translation = $derived(text.translation ? translationText(text.translation, getLanguage()) : null);
</script>

<section class="reading-text" aria-labelledby="text-title">
	<h2 id="text-title" class="kicker">
		{t('courses.reading.kicker')} ·
		<span {lang}><StressedText text={text.title} stressed={text.titleReading} /></span>
	</h2>
	{#if parts === null}
		<Skeleton shape="text" count={4} />
	{:else}
		<p class="body" {lang}>
			{#each parts as part, i (i)}{#if part.reading}<span class="new">
						{#if overText(part.reading.type)}<ruby>
								{part.text}<rt>{part.reading.value}</rt>
							</ruby>{:else}<StressedText text={part.text} marks={marksOf[i]} />{/if}
					</span>{:else}<StressedText text={part.text} marks={marksOf[i]} />{/if}{/each}
		</p>
		{#if translation}
			{#if showTranslation}
				<p class="translation">{translation}</p>
			{:else}
				<div class="show">
					<Button variant="plain" onclick={() => (showTranslation = true)}>
						{t('courses.reading.showTranslation')}
					</Button>
				</div>
			{/if}
		{/if}
		{#if unreached.length > 0}
			<SectionHeading level={3} text={t('courses.reading.newWords')} />
			<ul class="new-words">
				{#each unreached as w (w.entryId)}
					<li>
						<b {lang}><StressedText text={w.text} marks={wordMarks.get(w.entryId)} /></b>
						{#if overText(w.reading.type)}<span class="muted">
								{w.reading.value}
							</span>{/if}
						{#if glosses[w.entryId]}<span>{glosses[w.entryId]}</span>{/if}
					</li>
				{/each}
			</ul>
		{/if}
	{/if}
</section>

<style>
	.reading-text p,
	h2 {
		margin-block: 0 var(--space-2);
		overflow-wrap: anywhere;
	}

	.kicker {
		color: var(--readable-muted);
		font-size: var(--font-size-label);
		font-weight: var(--weight-bold);
	}

	/* The study font comes from the text's lang (lib/fonts/hanzi.css): the hanzi face, or Russian's Cyrillic one. */
	.body {
		font-size: var(--font-size-l);
		line-height: 2;
		/* A text's lines (a dialogue) stay lines. */
		white-space: pre-line;
	}

	.new {
		text-decoration: underline dotted var(--accent);
		text-decoration-thickness: 2.5px;
		text-underline-offset: 0.3em;
	}

	rt {
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
	}

	.show {
		margin-block: 0 var(--space-3);
	}

	.new-words {
		list-style: none;
		margin: 0 0 var(--space-3);
		padding: 0;
	}

	.new-words li {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		padding-block: var(--space-2);
		border-block-end: 1px solid var(--hair);
		overflow-wrap: anywhere;
	}

	.muted,
	.translation {
		color: var(--readable-muted);
	}
</style>
