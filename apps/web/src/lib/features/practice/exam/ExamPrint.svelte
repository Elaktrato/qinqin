<script lang="ts">
	// "Print or save as PDF" (#659): the report on paper, every missed question opened, with a small header and the
	// estimate's caveat. Print opens the browser's print dialog, where "Save as PDF" is one of the printers (in the
	// Android app, Android's print service: lib/native print.ts); on paper only
	// the sheet shows, in dark text on white whatever the theme.
	import { t } from '#lib/i18n/index.ts';
	import { APP_NAME } from '#lib/frame/app.ts';
	import { canPrint, printPage } from '#lib/native/print.ts';
	import { Button } from '#lib/ui/index.ts';
	import { practiceHref } from '../route';
	import { reportDate } from './dates';
	import type { ExamRecord } from './exam';
	import type { ExamQuestion } from './pack';
	import ExamReport from './ExamReport.svelte';

	let {
		record,
		lang,
		installed
	}: { record: ExamRecord; lang: string; installed: ReadonlyMap<string, ExamQuestion> } = $props();

	let problem = $state('');

	async function print(): Promise<void> {
		problem = '';
		if (!canPrint()) problem = t('practice.exam.print.noPrint');
		else if (!(await printPage(`${APP_NAME} – ${t('practice.exam.report.title')}`)))
			problem = t('practice.exam.print.failed');
	}
</script>

<div class="tools no-print">
	<p>{t('practice.exam.print.hint')}</p>
	<div class="buttons">
		<Button variant="primary" icon="download" onclick={() => void print()}>
			{t('practice.exam.print.print')}
		</Button>
		<Button href={practiceHref({ view: 'examReport', id: record.id })}>{t('practice.exam.print.close')}</Button>
	</div>
	{#if problem}<p class="problem" role="alert">{problem}</p>{/if}
</div>

<div class="exam-print-sheet">
	<header>
		<span class="brand">{APP_NAME}</span>
		<span class="meta">{t('practice.exam.print.meta', { date: reportDate(record.ts) })}</span>
	</header>
	<ExamReport {record} note={null} {lang} {installed} paper />
	<footer>{t('practice.exam.print.foot')}</footer>
</div>

<style>
	.tools {
		display: grid;
		justify-items: center;
		gap: var(--space-3);
		max-width: 40rem;
		margin: 0 auto;
		padding: var(--space-5) var(--space-4) var(--space-3);
		text-align: center;
		color: var(--readable-muted);
	}
	.tools p {
		margin: 0;
	}
	.problem {
		color: var(--readable-bad);
		font-weight: var(--weight-strong);
	}
	.buttons {
		display: flex;
		gap: var(--space-2);
		flex-wrap: wrap;
		justify-content: center;
	}
	.exam-print-sheet {
		box-sizing: border-box;
		width: min(210mm, calc(100% - 2rem));
		margin: 0 auto var(--space-6);
		padding: var(--space-6) var(--space-6) var(--space-5);
		background: var(--panel);
		color: var(--text);
		border: 1px solid var(--hair);
		border-radius: var(--radius-large);
		font-size: var(--font-size-s);
	}
	header {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-3);
		padding-bottom: var(--space-3);
		margin-bottom: var(--space-4);
		border-bottom: 1px solid var(--line);
		flex-wrap: wrap;
	}
	.brand {
		font-weight: var(--weight-heavy);
		color: var(--accent);
	}
	.meta,
	footer {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	footer {
		margin-top: var(--space-5);
		padding-top: var(--space-3);
		border-top: 1px solid var(--hair);
		text-align: center;
	}
	@media (max-width: 719.98px) {
		.exam-print-sheet {
			padding: var(--space-4);
		}
	}
	@media print {
		/* Not while a printable sheet's print view is open (it prints alone, flashcards/print). */
		:global(html:not(.qq-print-sheet) body *) {
			visibility: hidden;
		}
		.exam-print-sheet,
		.exam-print-sheet :global(*) {
			visibility: visible;
		}
		.exam-print-sheet {
			position: absolute;
			inset: 0 0 auto 0;
			width: auto;
			margin: 0;
			padding: 0;
			border: 0;
			background: Canvas;
			color: CanvasText;
			color-scheme: light;
		}
		.exam-print-sheet :global(*) {
			color: inherit;
			background: transparent;
		}
	}
</style>
