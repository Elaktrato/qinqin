<script lang="ts">
	// A moderator's warnings to the signed-in person (#329), each once as a banner at the top of the page: why, the
	// moderator's message, and who gave it (the server's administration or a group's admins); never who reported.
	import { errorText } from '#lib/api/apiErrors.ts';
	import type { Session } from '#lib/context/session.svelte.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Banner } from '#lib/ui/index.ts';
	import { reasonLabel } from './rules';

	let { session }: { session: Session } = $props();
	let error = $state('');

	async function seen(id: number): Promise<void> {
		error = '';
		try {
			await session.warnings.seen(id);
		} catch (err) {
			error = errorText(err, t('safety.warning.seenError'));
		}
	}
</script>

{#if session.warnings.list.length > 0 || error}
	<div class="safety-warnings">
		{#each session.warnings.list as w (w.id)}
			<Banner tone="important" heading={t('safety.warning.title')} dismissLabel={t('safety.warning.close')} ondismiss={() => void seen(w.id)}>
				<p class="line">{t('safety.warning.reason', { reason: reasonLabel(w.reason) })}</p>
				{#if w.message}<p class="line message">{w.message}</p>{/if}
				<p class="line from">
					{w.source === 'group' && w.group
						? t('safety.warning.fromGroup', { name: w.group.name })
						: w.source === 'group'
							? t('safety.warning.fromGroupGone')
							: t('safety.warning.fromServer')}
				</p>
			</Banner>
		{/each}
		{#if error}<p class="error" role="alert">{error}</p>{/if}
	</div>
{/if}

<style>
	.line {
		margin: 0;
	}

	.message {
		white-space: pre-line;
		overflow-wrap: anywhere;
	}

	.from {
		color: var(--readable-muted);
		font-size: var(--text-s, 0.875rem);
	}

	.error {
		margin: 0;
		padding: var(--space-2) var(--space-3);
		color: var(--readable-bad);
	}
</style>
