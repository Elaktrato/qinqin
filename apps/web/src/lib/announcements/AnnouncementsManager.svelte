<script lang="ts">
	// Managing announcements (#320): the list with its state (scheduled, showing, ended), a form to write one, and
	// editing and deleting. The server administrator (scope server) sees every announcement, the groups' own
	// included, and chooses the audience and email; a group's group admins (scope group) see and write the group's own.
	import { onMount, tick } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import {
		createAnnouncement,
		deleteAnnouncement,
		managedAnnouncements,
		updateAnnouncement,
		type Announcement,
		type AnnouncementScope
	} from '#lib/api/announcements.ts';
	import { getLanguage, t } from '#lib/i18n/index.ts';
	import { formatDateTime } from '#lib/i18n/format.ts';
	import { Button, Section, Tag } from '#lib/ui/index.ts';
	import AnnouncementBody from './AnnouncementBody.svelte';
	import AnnouncementEditor from './AnnouncementEditor.svelte';
	import { emptyForm, formOf, inputOf, type AnnouncementForm } from './editor';
	import { isActive } from './rules';

	let { scope, groups = [] }: { scope: AnnouncementScope; groups?: { id: number; name: string }[] } = $props();

	let list = $state<Announcement[]>([]);
	let mail = $state(false);
	let loaded = $state(false);
	let error = $state('');
	let busy = $state(false);
	let editing = $state<number | null>(null);
	let form = $state<AnnouncementForm>(emptyForm(getLanguage()));
	let confirmDelete = $state<number | null>(null);
	let top = $state<HTMLElement | undefined>(undefined);
	const kind = $derived(scope.kind);

	async function load(): Promise<void> {
		try {
			const out = await managedAnnouncements(scope);
			list = out.announcements;
			mail = out.mail;
			error = '';
		} catch (err) {
			error = errorText(err, t('announcements.error.load'));
		} finally {
			loaded = true;
		}
	}
	onMount(() => void load());

	function stateOf(a: Announcement): 'scheduled' | 'showing' | 'ended' {
		const now = Date.now();
		if (Date.parse(a.startsAt) > now) return 'scheduled';
		return isActive(a, now) ? 'showing' : 'ended';
	}

	function stateLabel(st: 'scheduled' | 'showing' | 'ended'): string {
		if (st === 'scheduled') return t('announcements.state.scheduled');
		return st === 'showing' ? t('announcements.state.showing') : t('announcements.state.ended');
	}

	async function save(): Promise<void> {
		if (busy) return;
		busy = true;
		error = '';
		try {
			if (editing === null) await createAnnouncement(scope, inputOf(form, kind, false));
			else await updateAnnouncement(scope, editing, inputOf(form, kind, true));
			editing = null;
			form = emptyForm(getLanguage());
			await load();
			await tick();
			top?.focus();
		} catch (err) {
			error = errorText(err, t('announcements.error.save'));
		} finally {
			busy = false;
		}
	}

	function edit(a: Announcement): void {
		editing = a.id;
		form = formOf(a);
	}

	function cancel(): void {
		editing = null;
		form = emptyForm(getLanguage());
	}

	async function remove(id: number): Promise<void> {
		busy = true;
		error = '';
		try {
			await deleteAnnouncement(scope, id);
			confirmDelete = null;
			if (editing === id) cancel();
			await load();
		} catch (err) {
			error = errorText(err, t('announcements.error.delete'));
		} finally {
			busy = false;
		}
	}
</script>

<Section title={t('announcements.manage.title')}>
	<p class="muted" tabindex="-1" bind:this={top}>
		{kind === 'server' ? t('announcements.manage.introServer') : t('announcements.manage.introGroup')}
	</p>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	{#if loaded && list.length === 0}
		<p class="muted">{t('announcements.manage.none')}</p>
	{:else if list.length > 0}
		<ul class="rows" aria-label={t('announcements.manage.title')}>
			{#each list as a (a.id)}
				{@const st = stateOf(a)}
				<li>
					<div class="head">
						<span class="name" lang={a.lang}>{a.title}</span>
						<div class="tags">
							<Tag>{stateLabel(st)}</Tag>
							{#if a.severity === 'important'}<Tag>{t('announcements.severity.important')}</Tag>{/if}
							{#if a.email}<Tag>
									{a.mailDone ? t('announcements.manage.mailed') : t('announcements.manage.mailing')}
								</Tag>{/if}
						</div>
					</div>
					<div lang={a.lang}><AnnouncementBody text={a.body} /></div>
					<p class="muted">
						{a.audience === 'all'
							? t('announcements.audience.all')
							: a.groups.map((g) => g.name).join(', ')} ·
						{formatDateTime(a.startsAt)}{a.endsAt ? ' – ' + formatDateTime(a.endsAt) : ''}
						{#if kind === 'server' && a.group}· {t('announcements.from.group', { name: a.group.name })}{/if}
						{#if a.author}· {t('announcements.manage.by', { name: a.author.name })}{/if}
					</p>
					<div class="actions">
						<Button
							onclick={() => edit(a)}
							aria-label={t('announcements.manage.editNamed', { title: a.title })}
						>
							{t('announcements.manage.edit')}
						</Button>
						{#if confirmDelete === a.id}
							<Button tone="danger" disabled={busy} onclick={() => void remove(a.id)}>
								{t('announcements.manage.confirmDelete')}
							</Button>
							<Button onclick={() => (confirmDelete = null)}>{t('announcements.editor.cancel')}</Button>
						{:else}
							<Button
								onclick={() => (confirmDelete = a.id)}
								aria-label={t('announcements.manage.deleteNamed', { title: a.title })}
							>
								{t('announcements.manage.delete')}
							</Button>
						{/if}
					</div>
				</li>
			{/each}
		</ul>
	{/if}
</Section>

<Section title={editing === null ? t('announcements.editor.new') : t('announcements.editor.edit')}>
	<AnnouncementEditor
		bind:form
		scope={kind}
		{groups}
		{mail}
		{busy}
		submitLabel={editing === null ? t('announcements.editor.publish') : t('announcements.editor.save')}
		onsubmit={() => void save()}
		oncancel={editing === null ? undefined : cancel}
	/>
</Section>

<style>
	.rows {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		gap: var(--space-4);
	}

	.rows li {
		display: grid;
		gap: var(--space-2);
		min-width: 0;
		overflow-wrap: anywhere;
	}

	.head {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: center;
		justify-content: space-between;
	}

	.name {
		font-weight: var(--weight-strong);
	}

	.tags,
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
	}

	.muted {
		margin: 0;
		color: var(--readable-muted);
	}

	.error {
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
