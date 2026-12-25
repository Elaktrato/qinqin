<script lang="ts">
	import { primaryLanguage } from '#lib/languages/primary.ts';
	// "Shared mnemonics" on the entry page (#332, docs/contracts/shared-notes/), under the learner's own note: the notes
	// others shared with the server or the learner's groups, in the interface language first, then by votes. Upvote,
	// copy into my note (keeping copiedFrom), report and block; share one's own (named or anonymous, to everyone or a
	// group), edit and withdraw it. Plain text only: rendered with text interpolation, never as HTML. Shown only when
	// the session may use shared notes (#319 shareNotes).
	//
	// API: <SharedNotes entryId entryLanguage workspaceId oncopied />
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { myGroups, type GroupView } from '#lib/api/groups.ts';
	import {
		editSharedNote,
		loadSharedNotes,
		publishSharedNote,
		voteSharedNote,
		withdrawSharedNote,
		type SharedNote
	} from '#lib/api/sharedNotes.ts';
	import { getLanguage, t } from '#lib/i18n/index.ts';
	import BlockDialog from '#lib/safety/BlockDialog.svelte';
	import ReportDialog from '#lib/safety/ReportDialog.svelte';
	import { Button, CheckRow, Field, RadioList, Section, Select, Sheet, Skeleton, StateNote } from '#lib/ui/index.ts';
	import { cleanSharedText, copyIntoNote, orderByLocale, SHARED_NOTE_LIMITS } from './sharedNotes';
	import { loadNote, NoteTooLongError, saveNote } from './store';
	import { isUnreachable } from '#lib/offline/fallback.ts';

	let {
		entryId,
		entryLanguage,
		workspaceId,
		oncopied
	}: { entryId: number; entryLanguage: string; workspaceId: number; oncopied?: () => void } = $props();
	const uid = $props.id();
	const locale = getLanguage();

	let notes = $state<SharedNote[]>([]);
	let view = $state<'loading' | 'ready' | 'error' | 'offline'>('loading');
	let groups = $state<GroupView[]>([]);
	let busy = $state(false);
	let error = $state('');
	let notice = $state('');
	let reporting = $state<SharedNote | null>(null);
	let blocking = $state<SharedNote | null>(null);
	let confirming = $state<number | null>(null);

	// The form: null closed; 0 a new note; an id editing that note.
	let editing = $state<number | null>(null);
	let text = $state('');
	let language = $state('');
	let audience = $state('server');
	let anonymous = $state(false);

	const ordered = $derived(orderByLocale(notes, locale));
	const chars = $derived(Array.from(text).length);
	const cleaned = $derived(cleanSharedText(text));
	const audienceGroup = $derived(groups.find((g) => String(g.id) === audience) ?? null);
	const audienceOptions = $derived([
		{ value: 'server', label: t('notes.shared.everyone') },
		...(groups.length > 0 || audience === 'groups'
			? [{ value: 'groups', label: t('notes.shared.allGroups') }]
			: []),
		...groups.map((g) => ({ value: String(g.id), label: t('notes.shared.group', { name: g.name }) }))
	]);
	const formOpen = $derived(editing !== null);

	function languageName(tag: string): string {
		try {
			return new Intl.DisplayNames([locale], { type: 'language' }).of(tag) ?? tag;
		} catch {
			return tag;
		}
	}
	const languageChoices = $derived([...new Set([primaryLanguage(locale), entryLanguage, 'en', 'de', 'ja', 'zh'])]);

	async function load(): Promise<void> {
		view = 'loading';
		try {
			notes = await loadSharedNotes(entryId);
			view = 'ready';
		} catch (err) {
			// The server cannot be reached (#455): a calm "needs a connection", not an error with Retry.
			view = isUnreachable(err) ? 'offline' : 'error';
		}
	}

	/** Back online: mnemonics that waited for the connection load again. */
	function online(): void {
		if (view === 'offline') void load();
	}

	onMount(() => {
		void load();
		myGroups()
			.then((g) => (groups = g.filter((x) => x.status === 'active')))
			.catch(() => (groups = []));
	});

	async function run(work: () => Promise<void>, done: string): Promise<void> {
		if (busy) return;
		busy = true;
		error = '';
		notice = '';
		try {
			await work();
			notice = done;
		} catch (err) {
			error =
				err instanceof NoteTooLongError
					? t('notes.shared.copyTooLong')
					: errorText(err, t('notes.shared.actionFailed'));
		} finally {
			busy = false;
		}
	}

	function openForm(n: SharedNote | null): void {
		editing = n ? n.id : 0;
		text = n?.text ?? '';
		language = n?.language ?? languageChoices[0];
		audience = n?.group ? String(n.group.id) : n?.allGroups ? 'groups' : 'server';
		anonymous = n?.anonymous ?? false;
		error = '';
		notice = '';
	}

	function replace(n: SharedNote): void {
		notes = notes.some((x) => x.id === n.id) ? notes.map((x) => (x.id === n.id ? n : x)) : [n, ...notes];
	}

	const submit = (event: SubmitEvent) => {
		event.preventDefault();
		if (cleaned === null || editing === null) return;
		const input = {
			text: cleaned,
			language,
			anonymous,
			...(audienceGroup ? { groupId: audienceGroup.id } : audience === 'groups' ? { allGroups: true } : {})
		};
		const id = editing;
		void run(
			async () => {
				replace(id === 0 ? await publishSharedNote(entryId, input) : await editSharedNote(id, input));
				editing = null;
			},
			id === 0 ? t('notes.shared.published') : t('notes.shared.saved')
		);
	};

	const vote = (n: SharedNote) =>
		run(async () => {
			const v = await voteSharedNote(n.id, !n.voted);
			notes = notes.map((x) => (x.id === n.id ? { ...x, ...v } : x));
		}, '');

	const withdraw = (id: number) =>
		run(async () => {
			await withdrawSharedNote(id);
			notes = notes.filter((x) => x.id !== id);
			confirming = null;
		}, t('notes.shared.withdrawn'));

	const copy = (n: SharedNote) =>
		run(async () => {
			const own = await loadNote(workspaceId, entryId);
			const next = copyIntoNote(own?.text ?? null, n.text);
			await saveNote(workspaceId, entryId, next, {
				entryId,
				text: own?.text ?? '',
				extra: { ...(own?.extra ?? {}), copiedFrom: n.id }
			});
			oncopied?.();
		}, t('notes.shared.copied'));
</script>

<svelte:window ononline={online} />

<!-- MnemonicsShared and MnemonicShare boards (#369): the mnemonics as open rows with their actions as quiet text
     (withdrawing in red), sharing one in a bottom sheet: the text, its language, who can see it, the name or not. -->
<div class="shared-notes">
	<Section title={t('notes.shared.title')} headingId="{uid}-heading">
		{#if view === 'loading'}
			<Skeleton count={2} label={t('notes.shared.loading')} />
		{:else if view === 'error'}
			<StateNote
				kind="error"
				layout="inline"
				text={t('notes.shared.loadFailed')}
				action={{ label: t('common.action.retry'), onclick: () => void load() }}
			/>
		{:else if view === 'offline'}
			<p class="hint" role="status" data-offline>{t('notes.shared.offline')}</p>
		{:else}
			{#if ordered.length === 0}
				<p class="hint">{t('notes.shared.none')}</p>
			{:else}
				<ul class="list">
					{#each ordered as n (n.id)}
						<li id="shared-note-{n.id}">
							<p class="text" lang={n.language}>{n.text}</p>
							<p class="meta">
								{n.author && !n.anonymous
									? t('notes.shared.by', { name: n.author.username })
									: t('notes.shared.anonymous')}
								· {n.group
									? t('notes.shared.group', { name: n.group.name })
									: n.allGroups
										? n.mine
											? t('notes.shared.allGroups')
											: t('notes.shared.sharedGroups')
										: t('notes.shared.everyone')}
								· {languageName(n.language)}
								· {t('notes.shared.votes', { count: n.votes })}
							</p>
							{#if n.mine && n.anonymous}<p class="meta">{t('notes.shared.mineAnonymous')}</p>{/if}
							{#if n.hidden}<p class="meta warn">{t('notes.shared.hidden')}</p>{/if}
							<div class="buttons">
								{#if !n.mine}
									<Button
										variant="plain"
										icon={n.voted ? 'check' : undefined}
										aria-pressed={n.voted}
										disabled={busy}
										onclick={() => vote(n)}
									>
										{t('notes.shared.upvote')}
									</Button>
								{/if}
								<Button variant="plain" disabled={busy} onclick={() => copy(n)}>
									{t('notes.shared.copy')}
								</Button>
								{#if n.mine}
									{#if confirming === n.id}
										<span class="confirm">{t('notes.shared.confirmWithdraw')}</span>
										<Button
											variant="plain"
											tone="danger"
											disabled={busy}
											onclick={() => withdraw(n.id)}
										>
											{t('notes.shared.withdraw')}
										</Button>
										<Button
											variant="plain"
											tone="muted"
											disabled={busy}
											onclick={() => (confirming = null)}
										>
											{t('common.action.cancel')}
										</Button>
									{:else}
										<Button variant="plain" disabled={busy} onclick={() => openForm(n)}>
											{t('notes.shared.edit')}
										</Button>
										<Button
											variant="plain"
											tone="danger"
											disabled={busy}
											onclick={() => (confirming = n.id)}
										>
											{t('notes.shared.withdraw')}
										</Button>
									{/if}
								{:else}
									<Button
										variant="plain"
										tone="muted"
										disabled={busy}
										onclick={() => (reporting = n)}
									>
										{t('notes.shared.report')}
									</Button>
									{#if n.author && !n.anonymous}
										<Button
											variant="plain"
											tone="muted"
											disabled={busy}
											onclick={() => (blocking = n)}
										>
											{t('notes.shared.block')}
										</Button>
									{/if}
								{/if}
							</div>
						</li>
					{/each}
				</ul>
			{/if}
			<Button variant="plain" icon="add" onclick={() => openForm(null)}>{t('notes.shared.share')}</Button>
		{/if}
		<p class="notice" role="status">{notice}</p>
		{#if error && !formOpen}<p class="error" role="alert">{error}</p>{/if}
	</Section>
</div>

{#if formOpen}
	<Sheet open label={t('notes.shared.share')} title={t('notes.shared.share')} onclose={() => (editing = null)}>
		<form class="form" onsubmit={submit}>
			<Field
				multiline
				label={t('notes.shared.form.text')}
				bind:value={text}
				hint={`${t('notes.shared.form.plain')} ${chars} / ${SHARED_NOTE_LIMITS.maxChars}`}
				error={chars > SHARED_NOTE_LIMITS.maxChars ? `${chars} / ${SHARED_NOTE_LIMITS.maxChars}` : undefined}
			/>
			<Select
				label={t('notes.shared.form.language')}
				bind:value={language}
				options={languageChoices.map((tag) => ({ value: tag, label: languageName(tag) }))}
			/>
			<div>
				<p class="label">{t('notes.shared.form.audience')}</p>
				<RadioList label={t('notes.shared.form.audience')} bind:value={audience} options={audienceOptions} />
				<p class="hint">
					{audienceGroup
						? t('notes.shared.form.whoGroup', { name: audienceGroup.name })
						: audience === 'groups'
							? t('notes.shared.form.whoAllGroups')
							: t('notes.shared.form.whoServer')}
				</p>
			</div>
			<CheckRow
				label={t('notes.shared.form.anonymous')}
				bind:checked={anonymous}
				sub={anonymous ? t('notes.shared.form.anonymousHint') : t('notes.shared.form.namedHint')}
			/>
			{#if error}<p class="error" role="alert">{error}</p>{/if}
			<Button type="submit" variant="primary" wide {busy} disabled={cleaned === null}>
				{editing === 0 ? t('notes.shared.form.publish') : t('common.action.save')}
			</Button>
		</form>
	</Sheet>
{/if}

{#if reporting}
	<ReportDialog
		target={{ kind: 'note', id: reporting.id }}
		name={t('notes.shared.reportName')}
		groupId={reporting.anonymous ? undefined : reporting.group?.id}
		onclose={(done) => {
			reporting = null;
			if (done.sent) notice = t('safety.report.sent');
		}}
	/>
{/if}
{#if blocking?.author}
	<BlockDialog
		userId={blocking.author.userId}
		name={blocking.author.username}
		onclose={(blocked) => {
			blocking = null;
			if (blocked) void load();
		}}
	/>
{/if}

<style>
	.list {
		list-style: none;
		padding: 0;
		margin: 0 0 var(--space-2);
	}
	.list li {
		padding: var(--space-3) 0 var(--space-1);
		border-bottom: 1px solid var(--hair);
	}
	.text {
		white-space: pre-wrap;
		overflow-wrap: anywhere;
		margin: 0 0 var(--space-1);
	}
	.meta,
	.hint {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
		margin: 0 0 var(--space-1);
		overflow-wrap: anywhere;
	}
	.warn {
		color: var(--readable-bad);
	}
	.buttons {
		display: flex;
		flex-wrap: wrap;
		gap: 0 var(--space-3);
		align-items: center;
	}
	.confirm {
		color: var(--text);
	}
	.form {
		display: grid;
		gap: var(--space-4);
		padding-bottom: var(--space-4);
	}
	.label {
		margin: 0 0 var(--space-1);
		font-size: var(--font-size-label);
		font-weight: var(--weight-strong);
		color: var(--readable-muted);
	}
	.notice:empty {
		display: none;
	}
	.error {
		margin: 0;
		color: var(--readable-bad);
		font-weight: var(--weight-strong);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
