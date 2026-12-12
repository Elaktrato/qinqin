<script lang="ts">
	// What others see (#364, ProfilePrivacy board; docs/contracts/profiles/): one row per part of the profile with its
	// audience as the value; a row opens a bottom sheet with the four audiences (only me, friends, friends and groups,
	// everyone). Each change saves at once. "Finding you" says how people find you and holds the switch for friend
	// requests from group members; "See your profile as" opens the preview.
	//
	// API: <PrivacyTable privacy />
	import { untrack } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import {
		AUDIENCES,
		PROFILE_PARTS,
		savePrivacy,
		type Audience,
		type Privacy,
		type ProfilePart
	} from '#lib/api/profiles.ts';
	import { t, type MessageKey } from '#lib/i18n/index.ts';
	import { PageHead, RadioList, Row, SectionHeading, Sheet, SwitchRow } from '#lib/ui/index.ts';
	import { audienceLabel } from './view.ts';

	let { privacy }: { privacy: Privacy } = $props();

	const PART_LABEL: Record<ProfilePart, MessageKey> = {
		about: 'profile.privacy.part.about',
		streak: 'profile.privacy.part.streak',
		goal: 'profile.privacy.part.goal',
		week: 'profile.privacy.part.week',
		course: 'profile.privacy.part.course',
		shared: 'profile.privacy.part.shared'
	};
	const AUDIENCE_SUB: Record<Audience, MessageKey> = {
		me: 'profile.audience.meSub',
		friends: 'profile.audience.friendsSub',
		groups: 'profile.audience.groupsSub',
		everyone: 'profile.audience.everyoneSub'
	};

	// The table starts from the loaded audiences once; each change saves and keeps the server's answer.
	let current = $state<Privacy>(untrack(() => $state.snapshot(privacy)));
	let editing = $state<ProfilePart | null>(null);
	let sheetOpen = $state(false);
	let choice = $state<string>('me');
	let notice = $state('');
	let error = $state('');

	const options = $derived(AUDIENCES.map((a) => ({ value: a, label: audienceLabel(a), sub: t(AUDIENCE_SUB[a]) })));

	async function store(next: Privacy): Promise<void> {
		const before = current;
		current = next;
		error = '';
		try {
			current = await savePrivacy(next);
			notice = t('profile.privacy.saved');
		} catch (err) {
			current = before;
			error = errorText(err, t('profile.privacy.error'));
		}
	}

	function open(part: ProfilePart): void {
		editing = part;
		choice = current[part];
		sheetOpen = true;
	}

	function pick(value: string): void {
		const part = editing;
		sheetOpen = false;
		if (part === null || value === current[part]) return;
		void store({ ...current, [part]: value as Audience });
	}
</script>

<div class="privacy">
	<PageHead title={t('profile.action.privacy')} back="/profile" />
	<p class="intro">{t('profile.privacy.intro')}</p>

	<section aria-labelledby="privacy-parts">
		<SectionHeading id="privacy-parts" text={t('profile.privacy.parts')} />
		{#each PROFILE_PARTS as part (part)}
			<Row
				label={t(PART_LABEL[part])}
				value={audienceLabel(current[part])}
				tone={current[part] === 'me' ? 'muted' : 'accent'}
				chevron
				onclick={() => open(part)}
			/>
		{/each}
	</section>

	<section aria-labelledby="privacy-finding">
		<SectionHeading id="privacy-finding" text={t('profile.privacy.finding')} />
		<Row label={t('profile.privacy.exact')} sub={t('profile.privacy.exactSub')} />
		<SwitchRow
			label={t('profile.privacy.groupRequests')}
			sub={current.groupRequests ? t('profile.privacy.groupRequestsOn') : t('profile.privacy.groupRequestsOff')}
			checked={current.groupRequests}
			onchange={(on) => void store({ ...current, groupRequests: on })}
		/>
	</section>

	<section aria-labelledby="privacy-preview">
		<SectionHeading id="privacy-preview" text={t('profile.privacy.preview')} />
		<Row label={t('profile.preview.friend')} href="/profile/preview?as=friend" />
		<Row label={t('profile.preview.group')} href="/profile/preview?as=group" />
		<Row label={t('profile.preview.requester')} href="/profile/preview?as=requester" />
	</section>

	<p class="status" role="status">{notice}</p>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
</div>

{#if editing !== null}
	{@const label = t(PART_LABEL[editing])}
	<Sheet
		bind:open={sheetOpen}
		label={t('profile.privacy.sheet', { part: label })}
		title={t('profile.privacy.sheet', { part: label })}
		onclose={() => (sheetOpen = false)}
	>
		<RadioList label={t('profile.privacy.sheet', { part: label })} bind:value={choice} {options} onchange={pick} />
	</Sheet>
{/if}

<style>
	.privacy {
		display: grid;
		gap: var(--space-4);
	}
	.intro,
	.status,
	.error {
		margin: 0;
	}
	.intro,
	.status {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.status:empty {
		display: none;
	}
	.error {
		color: var(--readable-bad);
	}
</style>
