<script lang="ts">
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
	import { Button } from '#lib/ui/index.ts';
	import { cleanSharedText, copyIntoNote, orderByLocale, SHARED_NOTE_LIMITS } from './sharedNotes';
	import { loadNote, NoteTooLongError, saveNote } from './store';

	let {
		entryId,
		entryLanguage,
		workspaceId,
		oncopied
	}: { entryId: number; entryLanguage: string; workspaceId: number; oncopied?: () => void } = $props();
	const uid = $props.id();
	const locale = getLanguage();

	let notes = $state<SharedNote[]>([]);
	let view = $state<'loading' | 'ready' | 'error'>('loading');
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

	function languageName(tag: string): string {
		try {
			return new Intl.DisplayNames([locale], { type: 'language' }).of(tag) ?? tag;
		} catch {
			return tag;
		}
	}
	const languageChoices = $derived([...new Set([locale.split('-')[0].toLowerCase(), entryLanguage, 'en', 'de', 'ja', 'zh'])]);

	async function load(): Promise<void> {
		view = 'loading';
		try {
			notes = await loadSharedNotes(entryId);
			view = 'ready';
		} catch {
			view = 'error';
		}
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
			error = err instanceof NoteTooLongError ? t('notes.shared.copyTooLong') : errorText(err, t('notes.shared.actionFailed'));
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
		void run(async () => {
			replace(id === 0 ? await publishSharedNote(entryId, input) : await editSharedNote(id, input));
			editing = null;
		}, id === 0 ? t('notes.shared.published') : t('notes.shared.saved'));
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
			await saveNote(workspaceId, entryId, next, { entryId, text: own?.text ?? '', extra: { ...(own?.extra ?? {}), copiedFrom: n.id } });
			oncopied?.();
		}, t('notes.shared.copied'));
</script>

<section class="shared-notes" aria-labelledby="{uid}-heading">
	<h2 id="{uid}-heading">{t('notes.shared.title')}</h2>
	{#if view === 'loading'}
		<p class="hint">{t('notes.shared.loading')}</p>
	{:else if view === 'error'}
		<p class="hint">{t('notes.shared.loadFailed')}</p>
		<Button onclick={load}>{t('common.action.retry')}</Button>
	{:else}
		{#if ordered.length === 0}
			<p class="hint">{t('notes.shared.none')}</p>
		{:else}
			<ul class="list">
				{#each ordered as n (n.id)}
					<li id="shared-note-{n.id}">
						<p class="text" lang={n.language}>{n.text}</p>
						<p class="meta">
							{n.author && !n.anonymous ? t('notes.shared.by', { name: n.author.username }) : t('notes.shared.anonymous')}
							· {n.group ? t('notes.shared.group', { name: n.group.name }) : n.allGroups ? (n.mine ? t('notes.shared.allGroups') : t('notes.shared.sharedGroups')) : t('notes.shared.everyone')}
							· {languageName(n.language)}
							· {t('notes.shared.votes', { count: n.votes })}
						</p>
						{#if n.mine && n.anonymous}<p class="meta">{t('notes.shared.mineAnonymous')}</p>{/if}
						{#if n.hidden}<p class="meta warn">{t('notes.shared.hidden')}</p>{/if}
						<div class="buttons">
							{#if !n.mine}
								<Button aria-pressed={n.voted} disabled={busy} onclick={() => vote(n)}>{t('notes.shared.upvote')}</Button>
							{/if}
							<Button disabled={busy} onclick={() => copy(n)}>{t('notes.shared.copy')}</Button>
							{#if n.mine}
								{#if confirming === n.id}
									<span class="confirm">{t('notes.shared.confirmWithdraw')}</span>
									<Button tone="danger" disabled={busy} onclick={() => withdraw(n.id)}>{t('notes.shared.withdraw')}</Button>
									<Button disabled={busy} onclick={() => (confirming = null)}>{t('common.action.cancel')}</Button>
								{:else}
									<Button disabled={busy} onclick={() => openForm(n)}>{t('notes.shared.edit')}</Button>
									<Button tone="danger" disabled={busy} onclick={() => (confirming = n.id)}>{t('notes.shared.withdraw')}</Button>
								{/if}
							{:else}
								<Button disabled={busy} onclick={() => (reporting = n)}>{t('notes.shared.report')}</Button>
								{#if n.author && !n.anonymous}
									<Button disabled={busy} onclick={() => (blocking = n)}>{t('notes.shared.block')}</Button>
								{/if}
							{/if}
						</div>
					</li>
				{/each}
			</ul>
		{/if}

		{#if editing !== null}
			<form class="form" onsubmit={submit}>
				<label for="{uid}-text">{t('notes.shared.form.text')}</label>
				<textarea id="{uid}-text" bind:value={text} rows="4" aria-describedby="{uid}-plain {uid}-count"></textarea>
				<p id="{uid}-plain" class="hint">{t('notes.shared.form.plain')}</p>
				<p id="{uid}-count" class="hint" class:over={chars > SHARED_NOTE_LIMITS.maxChars}>{chars} / {SHARED_NOTE_LIMITS.maxChars}</p>
				<label for="{uid}-lang">{t('notes.shared.form.language')}</label>
				<select id="{uid}-lang" bind:value={language}>
					{#each languageChoices as tag (tag)}<option value={tag}>{languageName(tag)}</option>{/each}
				</select>
				<label for="{uid}-who">{t('notes.shared.form.audience')}</label>
				<select id="{uid}-who" bind:value={audience}>
					<option value="server">{t('notes.shared.everyone')}</option>
					{#if groups.length > 0 || audience === 'groups'}<option value="groups">{t('notes.shared.allGroups')}</option>{/if}
					{#each groups as g (g.id)}<option value={String(g.id)}>{t('notes.shared.group', { name: g.name })}</option>{/each}
				</select>
				<p class="hint">
					{audienceGroup
						? t('notes.shared.form.whoGroup', { name: audienceGroup.name })
						: audience === 'groups'
							? t('notes.shared.form.whoAllGroups')
							: t('notes.shared.form.whoServer')}
				</p>
				<label class="check"><input type="checkbox" bind:checked={anonymous} /> {t('notes.shared.form.anonymous')}</label>
				<p class="hint">{anonymous ? t('notes.shared.form.anonymousHint') : t('notes.shared.form.namedHint')}</p>
				<div class="buttons">
					<Button type="submit" disabled={busy || cleaned === null}>{editing === 0 ? t('notes.shared.form.publish') : t('common.action.save')}</Button>
					<Button disabled={busy} onclick={() => (editing = null)}>{t('common.action.cancel')}</Button>
				</div>
			</form>
		{:else}
			<Button onclick={() => openForm(null)}>{t('notes.shared.share')}</Button>
		{/if}
	{/if}
	<p class="notice" role="status">{notice}</p>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
</section>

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
	.shared-notes {
		margin-top: 1.5rem;
	}
	.list {
		list-style: none;
		padding: 0;
		margin: 0 0 var(--space-3);
		display: grid;
		gap: var(--space-3);
	}
	.text {
		white-space: pre-wrap;
		overflow-wrap: anywhere;
		margin: 0 0 0.25rem;
	}
	.meta,
	.hint {
		color: var(--readable-muted);
		font-size: 0.9rem;
		margin: 0 0 0.25rem;
		overflow-wrap: anywhere;
	}
	.warn,
	.over {
		color: var(--readable-bad);
	}
	.buttons {
		display: flex;
		flex-wrap: wrap;
		gap: 0.5rem;
		align-items: center;
	}
	.form {
		display: grid;
		gap: 0.35rem;
		margin-top: var(--space-2);
	}
	textarea,
	select {
		width: 100%;
		box-sizing: border-box;
		font: inherit;
		padding: 0.5rem;
		border: 1px solid color-mix(in srgb, currentColor 35%, transparent);
		border-radius: 0.4rem;
		background: transparent;
		color: inherit;
	}
	.check {
		display: flex;
		gap: 0.5rem;
		align-items: center;
	}
	.notice:empty {
		display: none;
	}
	.error {
		color: var(--readable-bad);
		font-weight: 600;
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
