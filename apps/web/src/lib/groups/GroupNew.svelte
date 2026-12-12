<script lang="ts">
	// Start a group (#313; #364 GroupNew board), for server administrators only (only they create groups): a bottom
	// sheet with the name and the description, and one primary. The new group opens in Admin → Groups, where its
	// group admins, members and settings are set (#367).
	//
	// API: <GroupNew bind:open oncreated />
	import { errorText } from '#lib/api/apiErrors.ts';
	import { adminCreateGroup } from '#lib/api/groups.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Field, Sheet } from '#lib/ui/index.ts';

	let { open = $bindable(false), oncreated }: { open?: boolean; oncreated: (id: number) => void } = $props();
	let name = $state('');
	let description = $state('');
	let busy = $state(false);
	let error = $state('');

	async function submit(e: SubmitEvent): Promise<void> {
		e.preventDefault();
		if (busy || name.trim() === '') return;
		busy = true;
		error = '';
		try {
			const out = await adminCreateGroup(name.trim(), description.trim());
			open = false;
			name = '';
			description = '';
			oncreated(out.group.id);
		} catch (err) {
			error = errorText(err, t('groups.error.action'));
		} finally {
			busy = false;
		}
	}
</script>

<Sheet bind:open label={t('groups.start')} title={t('groups.start')}>
	<form class="new" onsubmit={submit}>
		<Field
			label={t('groups.field.name')}
			placeholder={t('groups.new.placeholder')}
			bind:value={name}
			maxlength={80}
			{error}
		/>
		<Field label={t('groups.field.description')} multiline bind:value={description} maxlength={500} />
		<p class="quiet">{t('groups.new.next')}</p>
		<Button type="submit" variant="primary" wide disabled={name.trim() === ''} {busy}>
			{t('groups.new.submit')}
		</Button>
	</form>
</Sheet>

<style>
	.new {
		display: grid;
		gap: var(--space-4);
	}
	.quiet {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
</style>
