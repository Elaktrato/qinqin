<script lang="ts">
	// Server admin → Backups → Back up now (#233; AdminBackup board, #367): the parts to include as checkbox rows, one
	// primary that downloads the backup after the administrator confirms it's them in the confirm sheet (the file
	// holds password hashes and secrets; admin-reauth.json), and how to restore.
	//
	// API: <ServerBackup assign? />
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { apiErrorBody } from '#lib/api/client.ts';
	import { createServerBackup } from '#lib/api/backup.ts';
	import { useApp } from '#lib/context/context.ts';
	import { t } from '#lib/i18n/index.ts';
	import { downloadUrl } from '#lib/native/files.ts';
	import Msg from '#lib/ui/Msg.svelte';
	import { Button, SectionHeading, SwitchRow } from '#lib/ui/index.ts';
	import AdminConfirmSheet from './AdminConfirmSheet.svelte';
	import { ActionFailed, AdminConfirm, type AdminAction } from './adminConfirm.svelte.ts';
	import { adminSectionHref } from './sections';
	import { PARTS, backupError, includeBody, restoreSteps, securityNote } from './serverBackupView';

	let {
		assign = (u: string) => void downloadUrl(u, 'qinqin-server-backup.tar.gz')
	}: { assign?: (url: string) => void } = $props();

	const app = useApp();
	const confirm = new AdminConfirm({ here: () => adminSectionHref('backup'), mfa: () => app.auth.user?.mfa });
	let selected = $state(new Set(PARTS.map((p) => p.id)));
	let started = $state(false);

	onMount(() => confirm.resume(backupAction));

	function toggle(id: string, on: boolean): void {
		const next = new Set(selected);
		if (on) next.add(id);
		else next.delete(id);
		selected = next;
	}

	/** The backup ("backup"), also for the way back from a linked-account sign-in (with the parts chosen then). */
	function backupAction(id: string): AdminAction | null {
		if (id !== 'backup') return null;
		return {
			id,
			title: t('admin.backup.confirmTitle'),
			text: securityNote(),
			confirmLabel: t('admin.backup.create'),
			reauth: true,
			failed: t('admin.backup.error'),
			run: async (proof) => {
				try {
					const out = await createServerBackup({
						...(proof ?? { currentPassword: '' }),
						include: includeBody(selected)
					});
					started = true;
					assign(out.url);
				} catch (err) {
					const code = apiErrorBody(err)?.error;
					// The proof's own refusals are the sheet's; the backup's are said here.
					if (code === 'insufficient_storage' || code === 'backup_running' || code === 'forbidden')
						throw new ActionFailed(backupError(code, errorText(err, t('admin.backup.error'))));
					throw err;
				}
			}
		};
	}

	function create(): void {
		started = false;
		const a = backupAction('backup');
		if (a) confirm.ask(a);
	}
</script>

<section aria-labelledby="backup-now">
	<SectionHeading text={t('admin.backup.title')} id="backup-now" />
	<div role="group" aria-label={t('admin.backup.include')}>
		{#each PARTS as p (p.id)}
			<SwitchRow label={p.label} sub={p.hint} checked={selected.has(p.id)} onchange={(on) => toggle(p.id, on)} />
		{/each}
	</div>
	<Button variant="primary" wide disabled={selected.size === 0} onclick={create}>{t('admin.backup.create')}</Button>
	<p class="hint">{securityNote()}</p>
	{#if started}<p role="status">{t('admin.backup.started')}</p>{/if}
</section>

<section aria-labelledby="backup-restore">
	<SectionHeading text={t('admin.backup.restore.title')} id="backup-restore" />
	<p class="hint">{t('admin.backup.restore.intro')}</p>
	<ol>
		{#each restoreSteps() as s (s)}<li>{s}</li>{/each}
	</ol>
	<p class="hint">
		<Msg key="admin.backup.schedule" args={{ file: '<file>' }}>
			{#snippet code(text: string)}<code>{text}</code>{/snippet}
		</Msg>
	</p>
</section>

<AdminConfirmSheet {confirm} />

<style>
	section {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-2);
		margin-bottom: var(--space-5);
	}
	p,
	ol {
		margin: 0;
	}
	ol {
		padding-inline-start: var(--space-5);
		font-size: var(--font-size-s);
	}
	.hint {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
</style>
