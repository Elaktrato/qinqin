<script lang="ts">
	import { t, type MessageKey } from '#lib/i18n/index.ts';
	import type { ReaderDisplay, ReadingsMode } from './displaySettings';
	import { RUBY_SCALES, THRESHOLD_MAX, THRESHOLD_MIN } from './displaySettings';
	import type { ReaderFont } from './displaySettings';
	import type { Variant } from './variants';
	import type { WritingMode } from './vertical';
	import type { HanziFont } from '#lib/theme/appearance.ts';
	import { Button, InlineChoice, RadioList, SectionHeading, SliderRow, SwitchRow } from '#lib/ui/index.ts';
	import { useApp, useSession } from '#lib/context/context.ts';
	import { STATS_ID, featureKnownOff } from '#lib/features/index.ts';
	const app = useApp();
	const session = useSession();

	// `default` follows the app-wide hanzi font (#97); its label names the current one.
	const APP_FONT_LABELS: Record<HanziFont, MessageKey> = {
		sans: 'settings.appearance.hanziFont.sans',
		serif: 'settings.appearance.hanziFont.serif',
		kai: 'settings.appearance.hanziFont.kai'
	};

	// The reader's display settings, the rail's Display panel (#102). Controlled:
	// every change goes up as a patch, the parent owns the state and saves it.
	// `script` (Chinese books only) is the simplified / traditional choice that
	// sat above the text before; it is a browser preference, not a setting.
	let {
		display,
		hasBookRuby,
		stress = false,
		showAll,
		onchange,
		ontoggleAll,
		script,
		writing,
		error,
		notice
	}: {
		display: ReaderDisplay;
		/** The open book has ruby of its own. */
		hasBookRuby: boolean;
		/**
		 * The book's language writes its reading in the word (Russian stress, #719): the readings choice is about stress
		 * marks, and the ruby size and the Han fonts do not apply (unless the book has ruby of its own).
		 */
		stress?: boolean;
		showAll: boolean;
		onchange: (change: Partial<ReaderDisplay>) => void;
		ontoggleAll: () => void;
		script?: { value: Variant; error?: string; onchange: (value: Variant) => void };
		/** Japanese books (#150): the writing direction, remembered per book; `declared`: the book is set vertically. */
		writing?: { mode: WritingMode; declared: boolean; onchange: (mode: WritingMode) => void };
		/** A failed display save, shown here because the page alert sits behind the phone sheet. */
		error?: string;
		/** A status (the readings failed), likewise unreachable behind the sheet. */
		notice?: string;
	} = $props();

	const id = $props.id();

	const MODES: { value: ReadingsMode; label: string }[] = $derived([
		{ value: 'never', label: t('reader.display.never') },
		{ value: 'always', label: t('reader.display.always') },
		{ value: 'smart', label: stress ? t('reader.display.smartStress') : t('reader.display.smart') }
	]);
	const SIZE_NAMES = [
		t('reader.display.small'),
		t('reader.display.medium'),
		t('reader.display.large'),
		t('reader.display.extraLarge')
	];
	const FONTS: { value: ReaderFont; label: string }[] = $derived([
		{
			value: 'default',
			label: t('reader.display.fontApp', { font: t(APP_FONT_LABELS[app.theme.appearance.hanziFont]) })
		},
		{ value: 'sans', label: t('reader.display.fontSans') },
		{ value: 'serif', label: t('reader.display.fontSerif') },
		{ value: 'kai', label: t('reader.display.fontKai') }
	]);
	// A Russian book (#721, R7.4's follow-up): Cyrillic has a sans and a serif face (PT Sans, PT Serif) and no Kai, which
	// draws its text in the serif (lib/fonts hanziStack); the app setting names the face it gives Cyrillic.
	const CYRILLIC_FONTS: { value: ReaderFont; label: string }[] = $derived([
		{
			value: 'default',
			label: t('reader.display.fontApp', {
				font: t(app.theme.appearance.hanziFont === 'sans' ? APP_FONT_LABELS.sans : APP_FONT_LABELS.serif)
			})
		},
		{ value: 'sans', label: t('reader.display.fontSans') },
		{ value: 'serif', label: t('reader.display.fontSerif') }
	]);
</script>

<!-- #362 part 2 (ReaderDisplay board): the reader's own settings in the library's parts — underline choices for the
     script, readings, ruby size and writing direction, switches for the book's ruby, marking words and saving
     sentences, the known-from score as a slider row, the font as a radio list. -->
<div class="display">
	<div id="{id}-panel" class="panel" role="group" aria-label={t('reader.display.panel')}>
		{#if error}<p class="error" role="alert">{error}</p>{/if}
		{#if notice}<p class="notice" role="status">{notice}</p>{/if}
		{#if script}
			<div class="script">
				<InlineChoice
					label={t('reader.book.script')}
					bind:value={() => script.value, (v) => script.onchange(v as Variant)}
					options={[
						{ value: 'original', label: t('reader.book.original') },
						{ value: 'simplified', label: t('reader.book.simplified') },
						{ value: 'traditional', label: t('reader.book.traditional') }
					]}
				/>
				{#if script.error}<p class="error" role="alert">{script.error}</p>{/if}
			</div>
		{/if}
		{#if hasBookRuby}
			<SwitchRow
				label={t('reader.display.bookRuby')}
				bind:checked={() => display.bookRuby, (on) => onchange({ bookRuby: on })}
			/>
		{/if}

		<InlineChoice
			label={stress ? t('reader.display.stress') : t('reader.display.readings')}
			bind:value={() => display.readings, (v) => onchange({ readings: v as ReadingsMode })}
			options={MODES}
		/>
		{#if display.readings === 'smart'}
			<span class="show-all">
				<Button variant="plain" aria-pressed={showAll} onclick={ontoggleAll}>
					{t('reader.display.showAll')}
				</Button>
			</span>
		{/if}

		<div class="mark-words">
			<SwitchRow
				label={t('reader.display.markWords')}
				bind:checked={() => display.highlightWords, (on) => onchange({ highlightWords: on })}
			/>
			{#if display.highlightWords}
				<ul id="{id}-legend" class="legend">
					<li><span class="w-new w-end" aria-hidden="true">字</span> {t('reader.display.legendNew')}</li>
					<li>
						<span class="w-learning w-end" aria-hidden="true">字</span>
						{t('reader.display.legendLearning')}
					</li>
					<li class="hint">{t('reader.display.legendKnown')}</li>
				</ul>
			{/if}
		</div>

		{#if display.readings === 'smart' || display.highlightWords}
			<div class="threshold">
				<SliderRow
					label={t('reader.display.knownScore')}
					bind:value={() => display.smartThreshold, (v) => onchange({ smartThreshold: v })}
					min={THRESHOLD_MIN}
					max={THRESHOLD_MAX}
					step={5}
				/>
				<p id="{id}-hint" class="hint">
					{#if display.readings === 'smart'}
						{stress
							? t('reader.display.hideStress', { score: display.smartThreshold })
							: t('reader.display.hideReadings', { score: display.smartThreshold })}
					{/if}
					{t('reader.display.markedKnown')}
					<!-- The character map is a Stats page: no link while Stats is switched off (#295). -->
					{#if !featureKnownOff(STATS_ID, session.features)}<a href="/stats/characters">
							{t('reader.display.whatScore')}
						</a>{/if}
				</p>
			</div>
		{/if}

		{#if !stress || hasBookRuby}
			<InlineChoice
				label={t('reader.display.rubySize')}
				bind:value={() => String(display.rubyScale), (v) => onchange({ rubyScale: Number(v) })}
				options={RUBY_SCALES.map((scale, i) => ({ value: String(scale), label: SIZE_NAMES[i] }))}
			/>
		{/if}
		{#if !stress || hasBookRuby}
			<div class="font">
				<SectionHeading text={t('reader.display.font')} level={3} />
				<RadioList
					label={t('reader.display.font')}
					bind:value={() => display.font, (v) => onchange({ font: v as ReaderFont })}
					options={FONTS}
				/>
			</div>
		{:else}
			<div class="font">
				<SectionHeading text={t('reader.display.font')} level={3} />
				<RadioList
					label={t('reader.display.font')}
					bind:value={
						() => (display.font === 'kai' ? 'serif' : display.font),
						(v) => onchange({ font: v as ReaderFont })
					}
					options={CYRILLIC_FONTS}
				/>
			</div>
		{/if}

		{#if writing}
			<div class="writing">
				<InlineChoice
					label={t('reader.display.writing')}
					bind:value={() => writing.mode, (v) => writing.onchange(v as WritingMode)}
					options={[
						{ value: 'horizontal', label: t('reader.display.horizontal') },
						{ value: 'vertical', label: t('reader.display.vertical') }
					]}
				/>
				{#if writing.declared}<p id="{id}-writing-hint" class="hint">
						{t('reader.display.declaredVertical')}
					</p>{/if}
			</div>
		{/if}

		<!-- Saved sentences (#279): off by default; the popup's Save this sentence works either way. -->
		<SwitchRow
			label={t('reader.display.saveSentences')}
			sub={t('reader.display.saveSentencesHint')}
			bind:checked={() => display.saveSentences, (on) => onchange({ saveSentences: on })}
		/>
	</div>
</div>

<style>
	.display {
		min-width: 0;
		max-width: 100%;
	}

	/* A rail panel (design §5): no box; the rows bring their own hairlines. */
	.panel {
		box-sizing: border-box;
		max-width: 100%;
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
	}

	.font,
	.threshold {
		margin-top: var(--space-2);
	}

	.show-all {
		display: flex;
		justify-content: flex-end;
	}

	.hint {
		margin: var(--space-1) 0;
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
	}

	.legend {
		margin: var(--space-1) 0;
		padding: 0;
		list-style: none;
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-1) var(--space-4);
		font-size: var(--font-size-xs);
	}

	.error {
		margin: var(--space-1) 0 0;
		color: var(--readable-bad);
	}

	.notice {
		margin: var(--space-1) 0 0;
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
	}
</style>
