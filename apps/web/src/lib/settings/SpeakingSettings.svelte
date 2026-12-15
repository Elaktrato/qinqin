<script lang="ts">
	// Settings → Sound and speaking, the Speaking part (#136, SettingsSound board): the microphone's state as the
	// browser reports it (nothing is asked here: the first Record on a speaking card asks), How strict and Keep my
	// recordings, settings of this device for this person. Turning Keep off with recordings kept asks first, then
	// deletes them.
	import { onMount } from 'svelte';
	import { t } from '#lib/i18n/index.ts';
	import { useSession } from '#lib/context/context.ts';
	import Row from '#lib/ui/Row.svelte';
	import SectionHeading from '#lib/ui/SectionHeading.svelte';
	import SwitchRow from '#lib/ui/SwitchRow.svelte';
	import ConfirmSheet from '#lib/ui/ConfirmSheet.svelte';
	import InlineChoice from '#lib/ui/InlineChoice.svelte';
	import { STRICTNESS_LEVELS, isStrictness, type Strictness } from '#lib/speaking/strictness.ts';
	import { queryMicrophone, type MicrophonePermission, type PermissionDeps } from '#lib/speaking/microphone.ts';

	let {
		permission: given
	}: { /** Test seam: the microphone state instead of asking the browser. */ permission?: MicrophonePermission } =
		$props();

	const session = useSession();
	const kept = session.recordings;
	let permission = $state<MicrophonePermission>('unknown');
	let count = $state(0);
	let confirming = $state(false);
	let busy = $state(false);
	let on = $state(kept.on);
	// How strict (#136 part 2): how clear a mistake must be before the feedback names it; a guide, never a grade.
	const strictness = session.speakingStrictness;
	let strict = $state<string>(strictness.level);
	const STRICT_LABEL: Record<Strictness, () => string> = {
		easy: () => t('settings.speaking.strict.easy'),
		normal: () => t('settings.speaking.strict.normal'),
		strict: () => t('settings.speaking.strict.strict')
	};
	const strictOptions = $derived(STRICTNESS_LEVELS.map((value) => ({ value, label: STRICT_LABEL[value]() })));

	async function recount(): Promise<void> {
		count = (await kept.store?.count()) ?? 0;
	}

	onMount(() => {
		if (given !== undefined) permission = given;
		else {
			const media = globalThis.navigator?.mediaDevices;
			void queryMicrophone({
				secure: globalThis.isSecureContext === true,
				getUserMedia: media?.getUserMedia ? (c) => media.getUserMedia(c) : undefined,
				permissions: globalThis.navigator?.permissions as PermissionDeps['permissions']
			}).then((p) => (permission = p));
		}
		void recount();
	});

	function micText(p: MicrophonePermission): string {
		switch (p) {
			case 'granted':
				return t('settings.speaking.mic.granted');
			case 'denied':
				return t('settings.speaking.mic.denied');
			case 'unsupported':
				return t('settings.speaking.mic.unsupported');
			case 'insecure':
				return t('settings.speaking.mic.insecure');
			default:
				return t('settings.speaking.mic.prompt');
		}
	}

	async function change(next: boolean): Promise<void> {
		if (next) {
			await kept.setOn(true);
			on = true;
			return;
		}
		if (count > 0) {
			// Ask first: turning it off deletes what was kept. The switch stays on until confirmed.
			on = true;
			confirming = true;
			return;
		}
		await kept.setOn(false);
		on = false;
	}

	async function turnOff(): Promise<void> {
		busy = true;
		try {
			await kept.setOn(false);
			on = false;
			await recount();
		} finally {
			busy = false;
			confirming = false;
		}
	}
</script>

<section class="speaking" aria-labelledby="settings-speaking-h" data-testid="speaking-settings">
	<SectionHeading id="settings-speaking-h" text={t('settings.speaking.title')} level={4} />
	<Row
		label={t('settings.speaking.microphone')}
		sub={t('settings.speaking.onDevice')}
		value={micText(permission)}
		tone={permission === 'denied' ? 'bad' : 'muted'}
	/>
	<InlineChoice
		label={t('settings.speaking.strict.label')}
		sub={t('settings.speaking.strict.sub')}
		bind:value={strict}
		options={strictOptions}
		onchange={(next) => isStrictness(next) && strictness.set(next)}
	/>
	<SwitchRow
		label={t('settings.speaking.keep')}
		sub={kept.available ? t('settings.speaking.keepSub') : t('settings.speaking.unavailable')}
		value={on && count > 0 ? t('settings.speaking.kept', { count }) : undefined}
		disabled={!kept.available || busy}
		bind:checked={on}
		onchange={(next) => void change(next)}
	/>
</section>

<ConfirmSheet
	bind:open={confirming}
	title={t('settings.speaking.deleteTitle')}
	text={t('settings.speaking.deleteText', { count })}
	confirmLabel={t('settings.speaking.deleteConfirm')}
	{busy}
	onconfirm={() => void turnOff()}
	oncancel={() => (on = true)}
/>

<style>
	.speaking {
		display: grid;
	}
</style>
