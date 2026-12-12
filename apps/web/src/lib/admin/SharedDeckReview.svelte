<script lang="ts">
	// Server admin → Moderation → Shared decks (#367; AdminReview board, milestone plan §7 SharedDecks): the approval
	// switch and the decks waiting for it, moved here from Flashcards → Shared decks. Each waiting deck is a row that
	// opens its preview, with Approve as text and Decline (taking it down) as red text; taking a deck down removes it for
	// everyone and goes through the confirm sheet with the administrator's re-authentication (admin-reauth.json,
	// contract 149).
	//
	// API: <SharedDeckReview />
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import {
		approveSharedDeck,
		setRequireApproval,
		sharedDecksAdmin,
		takeDownSharedDeck,
		type SharedDecksAdmin
	} from '#lib/api/sharedDecks.ts';
	import { useApp } from '#lib/context/context.ts';
	import { flashcardsHref } from '#lib/features/flashcards/route.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Row, Skeleton, StateNote, SwitchRow } from '#lib/ui/index.ts';
	import AdminConfirmSheet from './AdminConfirmSheet.svelte';
	import { AdminConfirm, type AdminAction } from './adminConfirm.svelte.ts';
	import { adminSectionHref } from './sections';

	const app = useApp();
	const confirm = new AdminConfirm({ here: () => adminSectionHref('reports'), mfa: () => app.auth.user?.mfa });

	let view = $state.raw<SharedDecksAdmin | null>(null);
	let error = $state('');
	let notice = $state('');
	let busy = $state(false);

	async function load(): Promise<void> {
		try {
			view = await sharedDecksAdmin();
			error = '';
		} catch (err) {
			error = errorText(err, t('flashcards.shared.admin.loadFailed'));
		}
	}

	onMount(() => {
		void load().then(() => confirm.resume(actionFor));
	});

	async function act(run: () => Promise<unknown>, done: string): Promise<void> {
		busy = true;
		error = '';
		notice = '';
		try {
			await run();
			notice = done;
			await load();
		} catch (err) {
			error = errorText(err, t('flashcards.shared.admin.failed'));
		} finally {
			busy = false;
		}
	}

	/** Taking `id` ("decline:<deck>") down, also for the way back from a linked-account sign-in. */
	function actionFor(id: string): AdminAction | null {
		const d = view?.pending.find((x) => `decline:${x.id}` === id);
		if (!d) return null;
		return {
			id,
			title: t('admin.review.decline.title', { name: d.name }),
			text: t('admin.review.decline.text'),
			confirmLabel: t('admin.review.decline'),
			reauth: true,
			failed: t('flashcards.shared.admin.failed'),
			run: async (proof) => {
				await takeDownSharedDeck(d.id ?? 0, proof ?? { currentPassword: '' });
				notice = t('admin.review.declined', { name: d.name });
				await load();
			}
		};
	}

	function decline(id: number | undefined): void {
		notice = '';
		const a = actionFor(`decline:${id}`);
		if (a) confirm.ask(a);
	}
</script>

{#if error}<p class="error" role="alert">{error}</p>{/if}
<p class="notice" role="status">{notice}</p>
{#if view === null && !error}
	<Skeleton count={2} />
{:else if view}
	<SwitchRow
		label={t('flashcards.shared.admin.requireApproval')}
		checked={view.requireApproval}
		disabled={busy}
		onchange={(on) => void act(() => setRequireApproval(on), '')}
	/>
	{#if view.pending.length === 0}
		<StateNote kind="empty" layout="inline" level={3} title={t('flashcards.shared.admin.noneWaiting')} />
	{:else}
		<ul class="decks" aria-label={t('flashcards.shared.admin.waiting')}>
			{#each view.pending as d (d.id)}
				<li>
					<Row
						label={d.name}
						sub={t('flashcards.shared.byline', { author: d.author, version: d.version })}
						href={flashcardsHref({ view: 'shared-deck', id: d.id ?? 0 })}
					/>
					<div class="actions">
						<Button
							variant="plain"
							disabled={busy}
							aria-label={t('admin.review.approveNamed', { name: d.name })}
							onclick={() =>
								void act(
									() => approveSharedDeck(d.id ?? 0),
									t('admin.review.approved', { name: d.name })
								)}
						>
							{t('flashcards.shared.admin.approve')}
						</Button>
						<Button
							variant="plain"
							tone="danger"
							disabled={busy}
							aria-label={t('admin.review.declineNamed', { name: d.name })}
							onclick={() => decline(d.id)}
						>
							{t('admin.review.decline')}
						</Button>
					</div>
				</li>
			{/each}
		</ul>
	{/if}
{/if}

<AdminConfirmSheet {confirm} />

<style>
	.decks {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.actions {
		display: flex;
		justify-content: flex-end;
		gap: var(--space-1);
	}
	.notice {
		margin: 0;
	}
	.notice:empty {
		display: none;
	}
	.error {
		margin: 0;
		color: var(--readable-bad);
	}
</style>
