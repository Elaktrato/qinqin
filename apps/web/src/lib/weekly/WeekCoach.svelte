<script lang="ts">
	// Your week's coach (coach.ts, docs/contracts/weekly/ "The coach"): at the end of the current week, a short plan
	// for next week, each point with where to act on it. With an AI provider, "Write it up with AI" turns the same
	// points into a short note in the interface language (nothing stored; it is gone with the page).
	import { getAiStatus } from '#lib/api/ai.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { writeCoachNote, type CoachNote } from '#lib/api/coach.ts';
	import { useSession } from '#lib/context/context.ts';
	import { aiOn } from '#lib/features/index.ts';
	import { getLanguage, t } from '#lib/i18n/index.ts';
	import { onStudyChange, touches } from '#lib/studycore/data.ts';
	import Button from '#lib/ui/Button.svelte';
	import SectionHeading from '#lib/ui/SectionHeading.svelte';
	import { coachLine, type CoachLine } from './coachText';
	import { loadCoach } from './loadCoach';

	let { monday, active }: { monday: string; active: number } = $props();

	const session = useSession();
	const workspace = $derived(session.workspaces.current);
	const features = $derived(session.features.status === 'ready' ? session.features.list : []);

	let lines = $state.raw<CoachLine[] | null>(null);
	let available = $state(false);
	let note = $state.raw<CoachNote | null>(null);
	let writing = $state(false);
	let error = $state('');
	let seq = 0;
	// The points a note may be written for: a reload with other points (or another workspace) drops an answer still
	// on its way.
	let pointsKey = '';

	function load(): void {
		const ws = workspace;
		const mine = ++seq;
		if (ws === null) {
			lines = null;
			pointsKey = '';
			note = null;
			error = '';
			return;
		}
		loadCoach(session, { id: ws.id, language: ws.language }, features, monday, active).then(
			(items) => {
				if (mine !== seq) return;
				const next = items.map(coachLine);
				const key = `${ws.id}\n${next.map((l) => l.text).join('\n')}`;
				// The note (and a failure) were about the old points: they go when the points change.
				if (key !== pointsKey) {
					pointsKey = key;
					note = null;
					error = '';
					writing = false;
				}
				lines = next;
			},
			() => {
				if (mine !== seq) return;
				lines = null;
				pointsKey = '';
				note = null;
				error = '';
			}
		);
	}

	$effect(() => {
		void workspace;
		void features;
		void monday;
		void active;
		load();
	});
	$effect(() => {
		const id = workspace?.id ?? null;
		const again = (touched: number): void => {
			if (touches(touched, id)) load();
		};
		const offLog = session.events.onChange(again);
		const offWrite = onStudyChange(session.study, again);
		return () => {
			offLog();
			offWrite();
		};
	});
	$effect(() => {
		getAiStatus().then(
			(s) => (available = s.available),
			() => (available = false) // signed out, offline or an old server: no button
		);
	});

	async function write(): Promise<void> {
		const ws = workspace;
		const shown = lines;
		if (ws === null || shown === null || shown.length === 0) return;
		const key = pointsKey;
		writing = true;
		error = '';
		try {
			const written = await writeCoachNote(
				ws.language,
				shown.map((l) => l.text),
				getLanguage()
			);
			if (key === pointsKey) note = written;
		} catch (err) {
			if (key === pointsKey) error = errorText(err, t('weekly.coach.writeFailed'));
		} finally {
			if (key === pointsKey) writing = false;
		}
	}
</script>

{#if lines !== null && lines.length > 0}
	<section class="coach" aria-labelledby="week-coach">
		<SectionHeading id="week-coach" level={3} text={t('weekly.coach.title')} />
		<p class="quiet">{t('weekly.coach.intro')}</p>
		<ol>
			{#each lines as line (line.key)}
				<li>
					<span>{line.text}</span>
					{#if line.link}<a href={line.link.href}>{line.link.label}</a>{/if}
				</li>
			{/each}
		</ol>
		<!-- Announced when it arrives: the button it replaces had the focus. -->
		<div aria-live="polite">
			{#if note !== null}
				<figure>
					<blockquote>{note.text}</blockquote>
					<figcaption class="quiet">{t('weekly.coach.written', { model: note.model })}</figcaption>
				</figure>
			{/if}
		</div>
		{#if note === null && available && aiOn(session.features.list)}
			<div>
				<Button busy={writing} onclick={() => void write()}>
					{writing ? t('weekly.coach.writing') : t('weekly.coach.write')}
				</Button>
			</div>
		{/if}
		{#if error}<p class="error" role="alert">{error}</p>{/if}
	</section>
{/if}

<style>
	.coach {
		display: grid;
		gap: var(--space-2);
	}
	ol {
		display: grid;
		gap: var(--space-2);
		margin: 0;
		padding-inline-start: var(--space-5);
	}
	li {
		font-size: var(--font-size-m);
		line-height: 1.45;
	}
	li a {
		margin-inline-start: var(--space-2);
		font-size: var(--font-size-s);
		font-weight: var(--weight-bold);
		color: var(--reading-accent);
		white-space: nowrap;
	}
	.quiet {
		margin: 0;
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
	}
	figure {
		margin: 0;
		display: grid;
		gap: var(--space-1);
	}
	blockquote {
		margin: 0;
		padding: var(--space-3);
		border-inline-start: 1px solid var(--hair);
		white-space: pre-line;
	}
	.error {
		margin: 0;
		font-size: var(--font-size-s);
		color: var(--readable-bad);
	}
</style>
