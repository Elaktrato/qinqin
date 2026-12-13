<script lang="ts">
	// The video player's study tools (#554): one bottom sheet behind the player's tools button, so the player itself
	// keeps a few controls. Pause after each line, the speed, the A–B loop, the second subtitle (chosen here, read by
	// the server's import that keeps nothing, kept on this device) and the way to the keyboard shortcuts. The player
	// owns every state; this only shows it and reports changes.
	import { formatNumber } from '#lib/i18n/format.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, InlineChoice, SectionHeading, Sheet, SwitchRow } from '#lib/ui/index.ts';
	import type { SecondSubtitle } from './secondSubtitle';
	import { SPEEDS, isSpeed, type Speed } from './studyTools';
	import { SUBTITLE_ACCEPT } from './video';

	let {
		open = $bindable(false),
		speed,
		pauseAfter,
		loop,
		second,
		alwaysSecond,
		secondBusy,
		secondError,
		onspeed,
		onpauseafter,
		onloop,
		onsecondfile,
		onsecondremove,
		onalways,
		onshortcuts,
		returnFocus
	}: {
		open?: boolean;
		speed: Speed;
		pauseAfter: boolean;
		/** The A–B loop: off, A set, or looping. */
		loop: 'off' | 'a' | 'on';
		second: SecondSubtitle | null;
		alwaysSecond: boolean;
		secondBusy: boolean;
		secondError: string;
		onspeed: (speed: Speed) => void;
		onpauseafter: (on: boolean) => void;
		/** line: loop the line on screen; start: A here; end: B here; stop: no loop. */
		onloop: (step: 'line' | 'start' | 'end' | 'stop') => void;
		onsecondfile: (file: File) => void;
		onsecondremove: () => void;
		onalways: (on: boolean) => void;
		onshortcuts: () => void;
		returnFocus?: () => HTMLElement | null;
	} = $props();

	const uid = $props.id();
	const speeds = SPEEDS.map((s) => ({
		value: String(s),
		label: t('reader.video.speedRate', { rate: formatNumber(s) })
	}));

	function pick(e: Event): void {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0] ?? null;
		input.value = '';
		if (file) onsecondfile(file);
	}

	/** Loop this line and Start a loop here close the sheet: the loop is played in the player. */
	function step(s: 'line' | 'start' | 'end' | 'stop'): void {
		onloop(s);
		if (s !== 'stop') open = false;
	}
</script>

<Sheet bind:open label={t('reader.video.tools')} title={t('reader.video.tools')} {returnFocus}>
	<div class="tools">
		<div class="rows">
			<SwitchRow
				label={t('reader.video.pauseAfter')}
				sub={t('reader.video.pauseAfterSub')}
				checked={pauseAfter}
				onchange={onpauseafter}
			/>
			<InlineChoice
				label={t('reader.video.speed')}
				value={String(speed)}
				options={speeds}
				onchange={(v) => {
					const n = Number(v);
					if (isSpeed(n)) onspeed(n);
				}}
			/>
		</div>

		<section aria-labelledby={`${uid}-loop`}>
			<SectionHeading level={3} id={`${uid}-loop`} text={t('reader.video.loop')} />
			<p class="sub">{t('reader.video.loopSub')}</p>
			<div class="actions">
				{#if loop === 'off'}
					<Button icon="replay" onclick={() => step('line')}>{t('reader.video.loopLine')}</Button>
					<Button variant="plain" onclick={() => step('start')}>{t('reader.video.loopStart')}</Button>
				{:else}
					{#if loop === 'a'}
						<Button onclick={() => step('end')}>{t('reader.video.loopEnd')}</Button>
					{/if}
					<Button variant="plain" onclick={() => step('stop')}>{t('reader.video.loopStop')}</Button>
				{/if}
			</div>
		</section>

		<section aria-labelledby={`${uid}-second`}>
			<SectionHeading level={3} id={`${uid}-second`} text={t('reader.video.second')} />
			{#if second}
				<p class="name">{second.name}</p>
				<SwitchRow
					label={t('reader.video.secondAlways')}
					sub={t('reader.video.secondAlwaysSub')}
					checked={alwaysSecond}
					onchange={onalways}
				/>
			{:else}
				<p class="sub">{t('reader.video.secondSub')}</p>
			{/if}
			<div class="actions">
				<label class="file" class:busy={secondBusy}>
					<span class="face">{second ? t('reader.video.secondOther') : t('reader.video.secondAdd')}</span>
					<input type="file" accept={SUBTITLE_ACCEPT} disabled={secondBusy} onchange={pick} />
				</label>
				{#if second}
					<Button variant="plain" tone="danger" onclick={onsecondremove}>
						{t('reader.video.secondRemove')}
					</Button>
				{/if}
			</div>
			{#if secondBusy}
				<p class="sub" role="status">{t('reader.video.secondReading')}</p>
			{:else if secondError}
				<p class="error" role="alert">{secondError}</p>
			{/if}
		</section>

		<Button variant="plain" onclick={onshortcuts}>{t('reader.video.shortcuts')}</Button>
	</div>
</Sheet>

<style>
	.tools {
		display: grid;
		gap: var(--space-5);
		justify-items: stretch;
		padding-bottom: var(--space-4);
	}

	.rows,
	section {
		display: grid;
		gap: var(--space-2);
	}

	p {
		margin: 0;
	}

	.sub,
	.name {
		font-size: var(--font-size-label);
		color: var(--readable-muted);
		overflow-wrap: anywhere;
	}

	.name {
		color: var(--text);
	}

	.error {
		color: var(--readable-bad);
	}

	.actions {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2);
	}

	/* The file picker drawn as a secondary button; the native input stays reachable (as on the video page). */
	.file {
		position: relative;
		display: block;
	}

	.file .face {
		display: flex;
		align-items: center;
		justify-content: center;
		min-height: var(--control-secondary);
		padding: 0 var(--space-4);
		border: var(--outline-width) solid var(--line);
		border-radius: var(--radius-button);
		color: var(--text);
		font-weight: var(--weight-strong);
		cursor: pointer;
	}

	.file.busy .face {
		color: var(--readable-muted);
		cursor: progress;
	}

	.file input {
		position: absolute;
		width: 1px;
		height: 1px;
		opacity: 0;
		overflow: hidden;
	}

	.file:focus-within .face {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
</style>
