<script lang="ts">
	// Edit profile (#364, ProfileEdit board; docs/contracts/profiles/): the photo (the account's profile picture,
	// #189), the face colour behind the initial, the shown name, the user name (fixed), a short text about you and the
	// languages on the profile (one per workspace language). "Who sees these" opens the audience table at the about
	// part's audience. One primary: Save.
	//
	// API: <ProfileEditor mine onsaved? />
	import { untrack } from 'svelte';
	import { goto } from '$app/navigation';
	import ProfilePicture from '#lib/account/ProfilePicture.svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { PROFILE_LIMITS, saveProfile, type MineView } from '#lib/api/profiles.ts';
	import { t, type MessageKey } from '#lib/i18n/index.ts';
	import { languageLabel } from '#lib/languages/index.ts';
	import { Button, Face, Field, PageHead, RadioList, Row, SectionHeading, SwitchRow } from '#lib/ui/index.ts';
	import { audienceLabel, displayName } from './view.ts';

	let { mine }: { mine: MineView } = $props();

	const COLOURS: MessageKey[] = [
		'profile.edit.colour0',
		'profile.edit.colour1',
		'profile.edit.colour2',
		'profile.edit.colour3'
	];

	// The form starts from the loaded profile once; the page remounts it on a new load.
	const initial = untrack(() => $state.snapshot(mine.profile));
	const languagesOf = untrack(() => mine.workspaceLanguages);
	let name = $state(initial.name);
	let about = $state(initial.about);
	let tint = $state(initial.tint === null ? 'auto' : String(initial.tint));
	let shown = $state<Record<string, boolean>>(
		Object.fromEntries(languagesOf.map((l) => [l, initial.languages.includes(l)]))
	);
	let busy = $state(false);
	let error = $state('');

	const aboutLength = $derived(Array.from(about.trim()).length);
	const tooLong = $derived(aboutLength > PROFILE_LIMITS.aboutMax);
	const nameTooLong = $derived(Array.from(name.trim()).length > PROFILE_LIMITS.nameMax);
	const previewName = $derived(displayName({ name, username: initial.username }));
	const colourOptions = $derived([
		{ value: 'auto', label: t('profile.edit.colourAuto') },
		...COLOURS.map((key, i) => ({ value: String(i), label: t(key) }))
	]);

	async function save(e: Event): Promise<void> {
		e.preventDefault();
		if (busy || tooLong || nameTooLong) return;
		busy = true;
		error = '';
		try {
			await saveProfile({
				name: name.trim(),
				about: about.trim(),
				tint: tint === 'auto' ? null : Number(tint),
				languages: mine.workspaceLanguages.filter((l) => shown[l])
			});
			await goto('/profile');
		} catch (err) {
			error = errorText(err, t('profile.edit.error'));
		} finally {
			busy = false;
		}
	}
</script>

<form class="editor" onsubmit={save} novalidate>
	<PageHead title={t('profile.edit.title')} back="/profile" />

	<div class="face">
		<Face name={previewName} size="xxl" tint={tint === 'auto' ? undefined : Number(tint)} />
	</div>
	<ProfilePicture />

	<section aria-labelledby="edit-colour">
		<SectionHeading id="edit-colour" text={t('profile.edit.colour')} />
		<RadioList label={t('profile.edit.colour')} bind:value={tint} options={colourOptions} />
	</section>

	<Field
		label={t('profile.edit.name')}
		bind:value={name}
		maxlength={PROFILE_LIMITS.nameMax}
		autocomplete="nickname"
		hint={t('profile.edit.nameHint')}
	/>
	<Row label={t('profile.edit.username')} sub={t('profile.edit.usernameFixed')} value={`@${initial.username}`} />
	<Field
		label={t('profile.edit.about')}
		bind:value={about}
		multiline
		hint={t('profile.edit.aboutCount', { count: aboutLength, max: PROFILE_LIMITS.aboutMax })}
		error={tooLong ? t('profile.edit.aboutCount', { count: aboutLength, max: PROFILE_LIMITS.aboutMax }) : undefined}
	/>

	{#if mine.workspaceLanguages.length > 0}
		<section aria-labelledby="edit-languages">
			<SectionHeading id="edit-languages" text={t('profile.edit.languages')} />
			{#each mine.workspaceLanguages as code (code)}
				<SwitchRow label={languageLabel(code)} bind:checked={shown[code]} />
			{/each}
			<p class="quiet">{t('profile.edit.languagesHint')}</p>
		</section>
	{/if}

	<Row label={t('profile.edit.audience')} value={audienceLabel(mine.privacy.about)} href="/profile/privacy" />

	{#if error}<p class="error" role="alert">{error}</p>{/if}
	<Button variant="primary" type="submit" wide {busy} disabled={tooLong || nameTooLong}>
		{t('profile.edit.save')}
	</Button>
</form>

<style>
	.editor {
		display: grid;
		gap: var(--space-4);
	}
	.face {
		display: flex;
		justify-content: center;
	}
	.quiet,
	.error {
		margin: var(--space-2) 0 0;
		font-size: var(--font-size-s);
	}
	.quiet {
		color: var(--readable-muted);
	}
	.error {
		color: var(--readable-bad);
	}
</style>
