<script lang="ts">
	// Server admin → Problem reports → Reader keys (docs/contracts/problem-reports/): keys an administrator gives a
	// program of their choice, such as an AI agent that turns reports into GitHub issues. A key lists the reports
	// (without the senders) and sets their status, issue address and note; nothing else. The list shows each key's name, its first
	// characters and when it was last used, with Revoke. A new key is shown once, with the address the program reads
	// and an example request, ready to copy. Making a key re-authenticates the administrator (admin-reauth.json): a key
	// outlives sessions. The name is typed on the page, so the linked-account way (which leaves it) is not offered.
	import AdminConfirmSheet from '#lib/admin/AdminConfirmSheet.svelte';
	import { AdminConfirm, type AdminAction } from '#lib/admin/adminConfirm.svelte.ts';
	import { adminSectionHref } from '#lib/admin/sections.ts';
	import { useApp } from '#lib/context/context.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { createReaderKey, readerKeys, revokeReaderKey, type ReaderKey } from '#lib/api/problems.ts';
	import { serverOrigin } from '#lib/api/origin.ts';
	import { t } from '#lib/i18n/index.ts';
	import { formatDate } from '#lib/i18n/format.ts';
	import { Button, Field, IconButton, Panel, Row, Section } from '#lib/ui/index.ts';

	/** The server's limit (reports.json): five keys. */
	const MAX_KEYS = 5;
	const MAX_NAME = 60;

	const app = useApp();
	const confirm = new AdminConfirm({ here: () => adminSectionHref('problems'), mfa: () => app.auth.user?.mfa });

	let keys = $state<ReaderKey[]>([]);
	let loaded = $state(false);
	let name = $state('');
	let created = $state<string | null>(null);
	let busy = $state(false);
	let error = $state('');
	let copied = $state('');

	const endpoint = $derived(`${serverOrigin()}/api/problem-reports/reader`);
	const example = $derived(created ? `curl -H "Authorization: Bearer ${created}" "${endpoint}?status=open"` : '');

	async function load(): Promise<void> {
		try {
			keys = await readerKeys();
		} catch (err) {
			error = errorText(err, t('problems.keys.loadError'));
		} finally {
			loaded = true;
		}
	}
	void load();

	function create(event: SubmitEvent): void {
		event.preventDefault();
		const n = name.trim();
		if (busy || confirm.busy || n === '') return;
		error = '';
		copied = '';
		const action: AdminAction = {
			id: 'reader-key',
			title: t('problems.keys.createConfirm', { name: n }),
			confirmLabel: t('problems.keys.create'),
			reauth: true,
			staysOnPage: true,
			failed: t('problems.keys.createError'),
			run: async (proof) => {
				const made = await createReaderKey(n, proof ?? { currentPassword: '' });
				created = made.key;
				keys = [...keys, made.info];
				name = '';
			}
		};
		confirm.ask(action);
	}

	async function revoke(key: ReaderKey): Promise<void> {
		if (busy) return;
		busy = true;
		error = '';
		try {
			await revokeReaderKey(key.id);
			keys = keys.filter((k) => k.id !== key.id);
		} catch (err) {
			error = errorText(err, t('problems.keys.revokeError'));
		} finally {
			busy = false;
		}
	}

	async function copy(text: string, what: string): Promise<void> {
		try {
			await navigator.clipboard.writeText(text);
			copied = what;
		} catch {
			error = t('problems.keys.copyError');
		}
	}
</script>

<Section title={t('problems.keys.title')}>
	<p class="muted">{t('problems.keys.intro')}</p>
	{#if loaded && keys.length > 0}
		<ul class="keys" aria-label={t('problems.keys.title')}>
			{#each keys as k (k.id)}
				<li>
					<Row
						label={k.name}
						sub={[
							`qq_prk_${k.hint}…`,
							t('problems.keys.made', { date: formatDate(k.createdAt) }),
							k.lastUsedAt
								? t('problems.keys.used', { date: formatDate(k.lastUsedAt) })
								: t('problems.keys.unused')
						].join(' · ')}
					/>
					<Button
						variant="plain"
						tone="danger"
						disabled={busy}
						aria-label={t('problems.keys.revokeNamed', { name: k.name })}
						onclick={() => void revoke(k)}
					>
						{t('problems.keys.revoke')}
					</Button>
				</li>
			{/each}
		</ul>
	{/if}

	{#if created}
		<div class="created" role="group" aria-label={t('problems.keys.newKey')}>
			<Panel raised>
				<p>{t('problems.keys.shownOnce')}</p>
				<Field
					label={t('problems.keys.key')}
					readonly
					value={created}
					onfocus={(e) => e.currentTarget.select()}
				/>
				<Field
					label={t('problems.keys.address')}
					readonly
					value={endpoint}
					onfocus={(e) => e.currentTarget.select()}
				/>
				<Field
					label={t('problems.keys.example')}
					readonly
					multiline
					value={example}
					onfocus={(e) => e.currentTarget.select()}
				/>
				<div class="actions">
					<IconButton
						icon="copy"
						label={t('problems.keys.copyKey')}
						onclick={() => void copy(created ?? '', 'key')}
					/>
					<Button variant="plain" onclick={() => void copy(example, 'example')}>
						{t('problems.keys.copyExample')}
					</Button>
					<Button variant="plain" onclick={() => (created = null)}>{t('problems.keys.close')}</Button>
				</div>
				<p class="muted" role="status">
					{copied === 'key'
						? t('problems.keys.copiedKey')
						: copied === 'example'
							? t('problems.keys.copiedExample')
							: ''}
				</p>
			</Panel>
		</div>
	{/if}

	{#if keys.length < MAX_KEYS}
		<form class="new" onsubmit={create}>
			<Field
				label={t('problems.keys.name')}
				hint={t('problems.keys.nameHint')}
				maxlength={MAX_NAME}
				bind:value={name}
			/>
			<Button type="submit" variant="plain" disabled={busy || confirm.busy || name.trim() === ''}>
				{t('problems.keys.create')}
			</Button>
		</form>
	{:else}
		<p class="muted">{t('problems.keys.full', { max: MAX_KEYS })}</p>
	{/if}
	{#if error}<p class="error" role="alert">{error}</p>{/if}
</Section>

<AdminConfirmSheet {confirm} />

<style>
	.muted,
	.error {
		margin: 0;
		font-size: var(--font-size-s);
	}
	.muted {
		color: var(--readable-muted);
	}
	.error {
		color: var(--readable-bad);
	}
	.keys {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		gap: var(--space-2);
	}
	.keys li {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-2);
	}
	.created p {
		margin: 0;
	}
	.created :global(.panel) {
		display: grid;
		gap: var(--space-3);
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: center;
	}
	.new {
		display: grid;
		gap: var(--space-2);
	}
</style>
