<script lang="ts">
	// Settings → Report a problem (docs/contracts/problem-reports/): a person tells this server's administrators about
	// something that does not work, wrong content or an idea, without a GitHub account. The kind as a radio list, a
	// one-line summary, their own words (with a reminder that a report may become a public issue, so no personal
	// details), and "Attach app details" (on; the list under it says exactly what goes with it, and nothing goes when
	// it is off). Below, "Your reports": what they sent and what became of each (received, filed with its issue, closed).
	import { version } from '$app/env';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { myProblems, sendProblem, PROBLEM_KINDS, type OwnProblem, type ProblemKind } from '#lib/api/problems.ts';
	import { useSession } from '#lib/context/context.ts';
	import { recentErrors } from '#lib/errors/recent.ts';
	import { getLanguage, t } from '#lib/i18n/index.ts';
	import { formatDate } from '#lib/i18n/format.ts';
	import { isShell } from '#lib/native/shell.ts';
	import { Button, Field, RadioList, Section, Skeleton, StateNote, SwitchRow } from '#lib/ui/index.ts';
	import { kindLabel, ownStatusLabel } from './labels';
	import { buildDiagnostics, MAX_DETAILS, MAX_SUMMARY, problemInput } from './report';

	const session = useSession();

	let kind = $state<ProblemKind>('bug');
	let summary = $state('');
	let details = $state('');
	let attach = $state(true);
	let busy = $state(false);
	let error = $state('');
	let notice = $state('');
	let mine = $state<OwnProblem[]>([]);
	let phase = $state<'loading' | 'ready' | 'error'>('loading');

	function diagnostics() {
		const installed =
			isShell() ||
			(typeof matchMedia === 'function' && matchMedia('(display-mode: standalone)').matches === true);
		return buildDiagnostics({
			version,
			client: isShell() ? 'android' : 'web',
			userAgent: typeof navigator === 'undefined' ? '' : navigator.userAgent,
			width: typeof window === 'undefined' ? 0 : window.innerWidth,
			height: typeof window === 'undefined' ? 0 : window.innerHeight,
			language: getLanguage(),
			studyLanguage: session.workspaces.current?.language ?? null,
			online: typeof navigator === 'undefined' ? true : navigator.onLine,
			installed,
			errors: recentErrors()
		});
	}

	// What "Attach app details" sends: worked out when the form opens and again at each send, so the list shows
	// what the last body carried (or will carry).
	let preview = $state(diagnostics());
	const summaryLong = $derived(Array.from(summary).length > MAX_SUMMARY);
	const detailsLong = $derived(Array.from(details).length > MAX_DETAILS);
	const input = $derived(problemInput({ kind, summary, details, attach }, () => preview));

	/** merge: `fresh` first, then the rest without a second copy of any of them. */
	function merge(fresh: OwnProblem[], rest: OwnProblem[]): OwnProblem[] {
		const ids = new Set(fresh.map((r) => r.id));
		return [...fresh, ...rest.filter((r) => !ids.has(r.id))];
	}

	async function load(): Promise<void> {
		try {
			const list = await myProblems();
			// A report sent while the list was on its way stays.
			mine = merge(list, mine).sort((a, b) => b.id - a.id);
			phase = 'ready';
		} catch {
			phase = 'error';
		}
	}
	void load();

	async function submit(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (busy || input === null) return;
		busy = true;
		error = '';
		notice = '';
		preview = diagnostics();
		const body = problemInput({ kind, summary, details, attach }, () => preview);
		if (body === null) {
			busy = false;
			return;
		}
		try {
			const sent = await sendProblem(body);
			mine = merge([sent], mine);
			phase = 'ready';
			summary = '';
			details = '';
			notice = t('problems.form.sent');
		} catch (err) {
			error = errorText(err, t('problems.form.error'));
		} finally {
			busy = false;
		}
	}
</script>

<Section>
	<p class="muted">{t('problems.form.intro')}</p>
	<form class="form" onsubmit={submit}>
		<RadioList
			label={t('problems.form.kind')}
			bind:value={kind}
			options={PROBLEM_KINDS.map((k) => ({ value: k, label: kindLabel(k) }))}
		/>
		<Field
			label={t('problems.form.summary')}
			hint={t('problems.form.summaryHint')}
			maxlength={MAX_SUMMARY}
			bind:value={summary}
			error={summaryLong ? t('problems.form.tooLong', { max: MAX_SUMMARY }) : ''}
		/>
		<Field
			label={t('problems.form.details')}
			hint={t('problems.form.detailsHint')}
			multiline
			maxlength={MAX_DETAILS}
			bind:value={details}
			error={detailsLong ? t('problems.form.tooLong', { max: MAX_DETAILS }) : ''}
		/>
		<SwitchRow label={t('problems.form.attach')} sub={t('problems.form.attachSub')} bind:checked={attach} />
		{#if attach}
			<ul class="facts" aria-label={t('problems.form.attachList')}>
				<li>{t('problems.facts.app', { version: preview.version, client: preview.client })}</li>
				{#if preview.platform}<li>{t('problems.facts.platform', { platform: preview.platform })}</li>{/if}
				{#if preview.screen}<li>{t('problems.facts.screen', { screen: preview.screen })}</li>{/if}
				<li>
					{t('problems.facts.languages', {
						language: preview.language,
						study: preview.studyLanguage || '–'
					})}
				</li>
				<li>
					{preview.online ? t('problems.facts.online') : t('problems.facts.offline')} ·
					{preview.installed ? t('problems.facts.installed') : t('problems.facts.browser')}
				</li>
				<li>{t('problems.facts.errors', { count: preview.errors.length })}</li>
			</ul>
		{/if}
		{#if error}<p class="error" role="alert">{error}</p>{/if}
		<Button type="submit" variant="primary" wide disabled={input === null || busy} {busy}>
			{t('problems.form.send')}
		</Button>
		<p class="notice" role="status">{notice}</p>
	</form>
</Section>

<Section title={t('problems.mine.title')}>
	{#if phase === 'loading'}
		<Skeleton count={2} />
	{:else if phase === 'error'}
		<StateNote
			kind="error"
			layout="inline"
			text={t('problems.mine.loadError')}
			action={{ label: t('common.action.retry'), onclick: () => ((phase = 'loading'), void load()) }}
		/>
	{:else if mine.length === 0}
		<p class="muted">{t('problems.mine.none')}</p>
	{:else}
		<ul class="mine">
			{#each mine as r (r.id)}
				<li>
					<p class="summary">{r.summary}</p>
					<p class="muted">
						{kindLabel(r.kind)} · {formatDate(r.createdAt)} · {ownStatusLabel(r.status)}
						{#if r.issueUrl}
							· <a href={r.issueUrl} target="_blank" rel="noopener noreferrer">
								{t('problems.mine.issue')}
							</a>
						{/if}
					</p>
				</li>
			{/each}
		</ul>
	{/if}
</Section>

<style>
	.form {
		display: grid;
		gap: var(--space-3);
	}
	.muted,
	.error,
	.notice,
	.facts {
		margin: 0;
		font-size: var(--font-size-s);
	}
	.muted,
	.facts {
		color: var(--readable-muted);
	}
	.facts {
		padding-inline-start: var(--space-4);
	}
	.error {
		color: var(--readable-bad);
	}
	.mine {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		gap: var(--space-3);
	}
	.mine li {
		display: grid;
		gap: var(--space-1);
	}
	.summary {
		margin: 0;
		font-weight: 700;
		overflow-wrap: anywhere;
	}
	.mine .muted {
		overflow-wrap: anywhere;
	}
</style>
