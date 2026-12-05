<script lang="ts">
	// Settings → Appearance (design §7): mode, a theme and an accent per
	// light/dark slot, corners, spacing and the hanzi font; then Reading (#234):
	// text sizes, the Latin font, line, letter and word spacing, contrast and
	// the reader's reading ruler. Every change
	// paints right away (a preview through the theme store); Save writes the
	// user-global `appearance` row; leaving unsaved returns to the saved look.
	// Native radio groups: arrow keys move within a group.
	import { onDestroy } from 'svelte';
	import { t, type MessageKey } from '#lib/i18n/index.ts';
	import Msg from '#lib/ui/Msg.svelte';
	import {
		CONTRASTS,
		CORNERS,
		DEFAULT_APPEARANCE,
		HANZI_FONTS,
		LATIN_FONTS,
		LINE_SPACINGS,
		MODES,
		SLOTS,
		SPACINGS,
		STUDY_SIZES,
		TEXT_SPACINGS,
		UI_SIZES,
		highContrast,
		type Appearance,
		type Contrast,
		type Corners,
		type HanziFont,
		type LatinFont,
		type LineSpacing,
		type Mode,
		type Slot,
		type Spacing,
		type TextSpacing
	} from '#lib/theme/appearance.ts';
	import { UI_FONT_STACK, latinStack } from '#lib/theme/reading.ts';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import { fallbackTheme } from '#lib/theme/fallback.ts';
	import { type ThemeStore } from '#lib/theme/store.svelte.ts';
	import { HANZI_SAMPLES, READING_SAMPLE, hasPackFace, type HanziScript, type InstalledFaces } from '#lib/fonts/hanzi.ts';
	import { readingLang, studyLang } from '#lib/i18n/lang.ts';
	import { accentOptions, changeFrom, isDirty, previewOf, slotThemeGroups } from './appearanceForm';
	import { Button, Panel, Section, SwitchRow } from '#lib/ui/index.ts';
	import { useApp, useOptionalSession } from '#lib/context/context.ts';
	const app = useApp();
	// #319: the caller's groups may fix the theme choice (mode, themes, accents); the reading and accessibility
	// settings below stay free (the server compares the theme choice only).
	const optionalSession = useOptionalSession();
	const themeAllowed = $derived(optionalSession?.permissions.can('changeTheme') ?? true);

	let {
		store = app.theme,
		installed = undefined
	}: {
		store?: ThemeStore;
		/** The installed font pack faces (default: the app's packFaces). */
		installed?: InstalledFaces;
	} = $props();

	const roman = useRomanisation();

	const SAMPLE_LANG: Record<HanziScript, string | undefined> = {
		Hans: studyLang('zh'),
		Hant: studyLang('zh', { variant: 'traditional' }),
		Jpan: studyLang('ja')
	};

	function copy(a: Appearance): Appearance {
		return { ...a, light: { ...a.light }, dark: { ...a.dark } };
	}

	// svelte-ignore state_referenced_locally
	let draft = $state<Appearance>(copy(store.appearance));
	let editing = $state<Slot | null>(null);
	let touched = $state(false);
	let busy = $state(false);
	let status = $state('');
	let error = $state('');

	// Until the person edits, the form follows the saved row (it may arrive
	// after the page opened, or change from another device).
	$effect(() => {
		const saved = store.appearance;
		if (!touched) draft = copy(saved);
	});

	const dirty = $derived(isDirty(draft, store.appearance));
	const resolved = $derived(store.resolveFor(draft));
	const packFacesNow = $derived(installed ?? app.fonts.installed);
	// Without a pack for the chosen face, the device's fonts show it: say so.
	const systemOnly = $derived(!hasPackFace(draft.hanziFont, packFacesNow));

	const MODE_LABELS: Record<Mode, MessageKey> = {
		system: 'settings.appearance.mode.system',
		light: 'settings.appearance.mode.light',
		dark: 'settings.appearance.mode.dark'
	};
	const SLOT_LABELS: Record<Slot, MessageKey> = {
		light: 'settings.appearance.slot.light',
		dark: 'settings.appearance.slot.dark'
	};
	const CORNER_LABELS: Record<Corners, MessageKey> = {
		sharp: 'settings.appearance.corners.sharp',
		soft: 'settings.appearance.corners.soft',
		round: 'settings.appearance.corners.round'
	};
	const SPACING_LABELS: Record<Spacing, MessageKey> = {
		compact: 'settings.appearance.spacing.compact',
		comfortable: 'settings.appearance.spacing.comfortable'
	};
	const LATIN_LABELS: Record<LatinFont, MessageKey> = {
		default: 'settings.appearance.latinFont.default',
		legible: 'settings.appearance.latinFont.legible',
		dyslexic: 'settings.appearance.latinFont.dyslexic'
	};
	const LINE_LABELS: Record<LineSpacing, MessageKey> = {
		normal: 'settings.appearance.lineSpacing.normal',
		relaxed: 'settings.appearance.lineSpacing.relaxed',
		loose: 'settings.appearance.lineSpacing.loose'
	};
	const TEXT_SPACING_LABELS: Record<TextSpacing, MessageKey> = {
		normal: 'settings.appearance.textSpacing.normal',
		wide: 'settings.appearance.textSpacing.wide',
		wider: 'settings.appearance.textSpacing.wider'
	};
	const CONTRAST_LABELS: Record<Contrast, MessageKey> = {
		system: 'settings.appearance.contrast.system',
		standard: 'settings.appearance.contrast.standard',
		high: 'settings.appearance.contrast.high'
	};
	/** Each Latin font's label is set in that font (the device's copy when the server has none). */
	function latinLabelFont(font: LatinFont): string {
		return font === 'default' ? UI_FONT_STACK : latinStack(font, packFacesNow);
	}
	// The chosen Latin font has no pack on this server: the device's copy, or a similar font, shows.
	const latinSystemOnly = $derived(draft.latinFont !== 'default' && !packFacesNow.has(`${draft.latinFont}-Latn`));
	const contrastOn = $derived(highContrast(draft, store.prefersMore));

	const FONT_LABELS: Record<HanziFont, MessageKey> = {
		sans: 'settings.appearance.hanziFont.sans',
		serif: 'settings.appearance.hanziFont.serif',
		kai: 'settings.appearance.hanziFont.kai'
	};

	function update(next: Appearance, slot: Slot | null): void {
		touched = true;
		draft = next;
		editing = slot;
		status = '';
		error = '';
		store.setPreview(previewOf(next, slot));
	}

	function slotTheme(slot: Slot) {
		return store.themeOf(draft[slot].theme) ?? fallbackTheme(slot);
	}

	function pickTheme(slot: Slot, id: string): void {
		const theme = store.themeOf(id);
		const keep = draft[slot].accent;
		const accent = theme && keep !== null && store.accentChoicesOf(id).includes(keep) ? keep : null;
		update({ ...draft, [slot]: { theme: id, accent } }, slot);
	}

	function pickAccent(slot: Slot, key: string): void {
		update({ ...draft, [slot]: { ...draft[slot], accent: key } }, slot);
	}

	async function save(): Promise<void> {
		busy = true;
		error = '';
		status = '';
		try {
			await store.save(changeFrom(draft, store.appearance));
			touched = false;
			editing = null;
			store.setPreview(null);
			status = t('settings.appearance.saved');
		} catch {
			error = t('settings.appearance.saveFailed');
		} finally {
			busy = false;
		}
	}

	function discard(): void {
		touched = false;
		editing = null;
		draft = copy(store.appearance);
		store.setPreview(null);
		error = '';
		status = t('settings.appearance.discarded');
	}

	function reset(): void {
		update(copy(DEFAULT_APPEARANCE), null);
	}

	onDestroy(() => store.setPreview(null));
</script>

<section class="appearance" aria-labelledby="appearance-title">
	<h2 id="appearance-title">{t('settings.appearance.title')}</h2>
	<p class="hint">{t('settings.appearance.hint')}</p>
	{#if !store.themesLoaded}
		<p class="hint">{t('settings.appearance.themesOffline')}</p>
	{/if}

	{#if !themeAllowed}
		<p class="hint">{t('groups.permissions.off.changeTheme')}</p>
	{:else}
	<fieldset class="segmented">
		<legend>{t('settings.appearance.mode.legend')}</legend>
		{#each MODES as mode (mode)}
			<label
				><input
					type="radio"
					name="appearance-mode"
					value={mode}
					checked={draft.mode === mode}
					onchange={() => update({ ...draft, mode }, null)}
				/><span>{t(MODE_LABELS[mode])}</span></label
			>
		{/each}
		<p class="hint">{t('settings.appearance.mode.hint')}</p>
	</fieldset>

	{#each SLOTS as slot (slot)}
		<div class="slot">
			<fieldset class="themes">
				<legend>{t(SLOT_LABELS[slot])}</legend>
				{#each slotThemeGroups(store.themes, slot, draft[slot].theme) as group (group.own ? 'own' : `family:${group.family}`)}
					<div class="group">
						<span class="group-label" aria-hidden="true">{group.own ? t('settings.appearance.ownThemes') : group.family || t('settings.appearance.noFamily')}</span>
						{#each group.themes as theme (theme.id)}
							<label class="chip"
								><input
									type="radio"
									name="appearance-theme-{slot}"
									value={theme.id}
									checked={resolved[slot].theme === theme.id}
									onchange={() => pickTheme(slot, theme.id)}
								/><span class="swatch" aria-hidden="true" style:background={theme.colors.panel}
									><i style:background={theme.accents[theme.defaultAccent]}></i></span
								><span>{theme.name}</span></label
							>
						{/each}
					</div>
				{/each}
			</fieldset>

			<fieldset class="accents">
				<legend>{t('settings.appearance.accent.legend', { slot: t(SLOT_LABELS[slot]) })}</legend>
				{#each accentOptions(slotTheme(slot)) as option (option.key)}
					<label class="accent" title={option.key}
						><input
							type="radio"
							name="appearance-accent-{slot}"
							value={option.key}
							aria-label={t('settings.appearance.accent.option', { name: option.key })}
							checked={resolved[slot].accent === option.key}
							onchange={() => pickAccent(slot, option.key)}
						/><span class="dot" aria-hidden="true" style:background={option.color}></span></label
					>
				{/each}
				<p class="hint">{t('settings.appearance.accent.hint')}</p>
			</fieldset>
		</div>
	{/each}

	<p class="own-link"><a href="/settings/themes">{t('settings.appearance.makeTheme')}</a></p>
	{/if}

	<fieldset class="segmented">
		<legend>{t('settings.appearance.corners.legend')}</legend>
		{#each CORNERS as corners (corners)}
			<label
				><input
					type="radio"
					name="appearance-corners"
					value={corners}
					checked={draft.corners === corners}
					onchange={() => update({ ...draft, corners }, editing)}
				/><span>{t(CORNER_LABELS[corners])}</span></label
			>
		{/each}
	</fieldset>

	<fieldset class="segmented">
		<legend>{t('settings.appearance.spacing.legend')}</legend>
		{#each SPACINGS as spacing (spacing)}
			<label
				><input
					type="radio"
					name="appearance-spacing"
					value={spacing}
					checked={draft.spacing === spacing}
					onchange={() => update({ ...draft, spacing }, editing)}
				/><span>{t(SPACING_LABELS[spacing])}</span></label
			>
		{/each}
	</fieldset>

	<!-- Study text everywhere follows it (#97: lib/fonts/hanzi.css); the
	     preview below shows it live. -->
	<fieldset class="segmented" aria-describedby={systemOnly ? 'appearance-hanzi-font-system' : undefined}>
		<legend>{t('settings.appearance.hanziFont.legend')}</legend>
		{#each HANZI_FONTS as font (font)}
			<label
				><input
					type="radio"
					name="appearance-hanzi-font"
					value={font}
					checked={draft.hanziFont === font}
					onchange={() => update({ ...draft, hanziFont: font }, editing)}
				/><span>{t(FONT_LABELS[font])}</span></label
			>
		{/each}
		{#if systemOnly}
			<p class="hint" id="appearance-hanzi-font-system">{t('settings.appearance.hanziFont.system')}</p>
		{/if}
	</fieldset>

	<!-- The water (#357, design §7; the SettingsAppearance board): the koi behind Study and the course, and whether
	     the ripples and koi move (they are still under reduced motion either way). -->
	<Section title={t('settings.appearance.water.title')} level={3}>
		<SwitchRow
			label={t('settings.appearance.koi.label')}
			sub={t('settings.appearance.koi.sub')}
			checked={draft.koi}
			onchange={(on) => update({ ...draft, koi: on }, editing)}
		/>
		<SwitchRow
			label={t('settings.appearance.waterMotion.label')}
			sub={t('settings.appearance.waterMotion.sub')}
			checked={draft.waterMotion}
			onchange={(on) => update({ ...draft, waterMotion: on }, editing)}
		/>
	</Section>

	<Section title={t('settings.appearance.reading.title')} level={3}>
		<div class="reading">
			<p class="hint">{t('settings.appearance.reading.hint')}</p>

			<fieldset class="segmented">
				<legend>{t('settings.appearance.uiSize.legend')}</legend>
				{#each UI_SIZES as size (size)}
					<label
						><input
							type="radio"
							name="appearance-ui-size"
							value={size}
							checked={draft.uiSize === size}
							onchange={() => update({ ...draft, uiSize: size }, editing)}
						/><span>{t('settings.appearance.size.percent', { percent: size })}</span></label
					>
				{/each}
			</fieldset>

			<fieldset class="segmented" aria-describedby="appearance-study-size-hint">
				<legend>{t('settings.appearance.studySize.legend')}</legend>
				{#each STUDY_SIZES as size (size)}
					<label
						><input
							type="radio"
							name="appearance-study-size"
							value={size}
							checked={draft.studySize === size}
							onchange={() => update({ ...draft, studySize: size }, editing)}
						/><span>{t('settings.appearance.size.percent', { percent: size })}</span></label
					>
				{/each}
				<p class="hint" id="appearance-study-size-hint">{t('settings.appearance.studySize.hint')}</p>
			</fieldset>

			<fieldset class="segmented" aria-describedby="appearance-latin-font-hint">
				<legend>{t('settings.appearance.latinFont.legend')}</legend>
				{#each LATIN_FONTS as font (font)}
					<label
						><input
							type="radio"
							name="appearance-latin-font"
							value={font}
							checked={draft.latinFont === font}
							onchange={() => update({ ...draft, latinFont: font }, editing)}
						/><span style:font-family={latinLabelFont(font)}>{t(LATIN_LABELS[font])}</span></label
					>
				{/each}
				<p class="hint" id="appearance-latin-font-hint">
					{t('settings.appearance.latinFont.hint')}
					{#if latinSystemOnly}{t('settings.appearance.latinFont.system')}{/if}
				</p>
			</fieldset>

			<fieldset class="segmented">
				<legend>{t('settings.appearance.lineSpacing.legend')}</legend>
				{#each LINE_SPACINGS as spacing (spacing)}
					<label
						><input
							type="radio"
							name="appearance-line-spacing"
							value={spacing}
							checked={draft.lineSpacing === spacing}
							onchange={() => update({ ...draft, lineSpacing: spacing }, editing)}
						/><span>{t(LINE_LABELS[spacing])}</span></label
					>
				{/each}
			</fieldset>

			<fieldset class="segmented" aria-describedby="appearance-text-spacing-hint">
				<legend>{t('settings.appearance.letterSpacing.legend')}</legend>
				{#each TEXT_SPACINGS as spacing (spacing)}
					<label
						><input
							type="radio"
							name="appearance-letter-spacing"
							value={spacing}
							checked={draft.letterSpacing === spacing}
							onchange={() => update({ ...draft, letterSpacing: spacing }, editing)}
						/><span>{t(TEXT_SPACING_LABELS[spacing])}</span></label
					>
				{/each}
			</fieldset>

			<fieldset class="segmented" aria-describedby="appearance-text-spacing-hint">
				<legend>{t('settings.appearance.wordSpacing.legend')}</legend>
				{#each TEXT_SPACINGS as spacing (spacing)}
					<label
						><input
							type="radio"
							name="appearance-word-spacing"
							value={spacing}
							checked={draft.wordSpacing === spacing}
							onchange={() => update({ ...draft, wordSpacing: spacing }, editing)}
						/><span>{t(TEXT_SPACING_LABELS[spacing])}</span></label
					>
				{/each}
				<p class="hint" id="appearance-text-spacing-hint">{t('settings.appearance.textSpacing.hint')}</p>
			</fieldset>

			<fieldset class="segmented" aria-describedby="appearance-contrast-hint">
				<legend>{t('settings.appearance.contrast.legend')}</legend>
				{#each CONTRASTS as contrast (contrast)}
					<label
						><input
							type="radio"
							name="appearance-contrast"
							value={contrast}
							checked={draft.contrast === contrast}
							onchange={() => update({ ...draft, contrast }, editing)}
						/><span>{t(CONTRAST_LABELS[contrast])}</span></label
					>
				{/each}
				<p class="hint" id="appearance-contrast-hint">
					{contrastOn ? t('settings.appearance.contrast.active') : t('settings.appearance.contrast.hint')}
				</p>
			</fieldset>

			<div class="ruler">
				<label class="check"
					><input
						type="checkbox"
						checked={draft.readingRuler}
						aria-describedby="appearance-ruler-hint"
						onchange={(e) => update({ ...draft, readingRuler: e.currentTarget.checked }, editing)}
					/><span>{t('settings.appearance.readingRuler.label')}</span></label
				>
				<p class="hint" id="appearance-ruler-hint">{t('settings.appearance.readingRuler.hint')}</p>
			</div>
		</div>
	</Section>

	<Section title={t('settings.appearance.preview.title')} level={3}>
		<!-- Panel raised: the live sample is an inset that reads as one object (#106). -->
		<Panel raised><div class="sample">
			<p>{t('settings.appearance.preview.text')}</p>
			<p class="muted">{t('settings.appearance.preview.muted')}</p>
			<p class="hanzi">
				{#each HANZI_SAMPLES as sample (sample.script)}<span lang={SAMPLE_LANG[sample.script]}>{sample.text}</span>{/each}
			</p>
			<!-- The reading settings (#234) at work: study text at the study size and line spacing, its romanisation
			     and a translation in the Latin font and spacing. -->
			<div class="study-sample">
				<p lang={SAMPLE_LANG.Hans}>{READING_SAMPLE.text}</p>
				{#if roman.shows('pinyin')}<p lang={readingLang('pinyin', READING_SAMPLE.lang)} class="roman">{READING_SAMPLE.pinyin}</p>{/if}
				<p class="translation">{t('settings.appearance.preview.translation')}</p>
			</div>
			<p class="reading">
				<Msg key="settings.appearance.preview.reading"
					>{#snippet fresh(text: string)}<span class="w-new w-end">{text}</span>{/snippet}{#snippet learning(
						text: string
					)}<span class="w-learning w-end">{text}</span>{/snippet}</Msg
				>
			</p>
			<div class="row">
				<span class="primary">{t('settings.appearance.preview.action')}</span>
				<span class="grade again">{t('study.grade.again')}</span>
				<span class="grade hard">{t('study.grade.hard')}</span>
				<span class="grade good">{t('study.grade.good')}</span>
				<span class="grade easy">{t('study.grade.easy')}</span>
			</div>
		</div></Panel>
	</Section>

	{#if !store.rowLoaded}
		<p class="hint">{t('settings.appearance.notLoaded')}</p>
	{/if}
	<div class="actions">
		<Button variant="primary" busy={busy} disabled={!dirty || !store.rowLoaded} onclick={save}>
			{busy ? t('settings.appearance.saving') : t('settings.appearance.save')}
		</Button>
		{#if dirty}
			<Button disabled={busy} onclick={discard}>{t('settings.appearance.discard')}</Button>
		{/if}
		<Button variant="plain" disabled={busy} onclick={reset}>{t('settings.appearance.reset')}</Button>
	</div>
	<!-- Always in the DOM, so the save and discard results are announced. -->
	<p class="status" role="status">{status}</p>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
</section>

<style>
	.appearance {
		display: grid;
		gap: var(--space-4);
	}
	.appearance h2 {
		margin: 0;
	}
	.hint {
		margin: 0;
		color: var(--readable-muted);
	}
	fieldset {
		margin: 0;
		padding: 0;
		border: 0;
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2);
	}
	legend {
		font-weight: var(--weight-strong);
		margin-bottom: var(--space-2);
		padding: 0;
	}
	fieldset > .hint {
		flex-basis: 100%;
		font-size: var(--font-size-s);
	}
	/* The two slots are hairline groups, not boxes (#106). */
	.slot {
		display: grid;
		gap: var(--space-3);
		padding-top: var(--space-4);
		border-top: 1px solid var(--hair);
	}
	.group {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2);
		flex-basis: 100%;
	}
	.group-label {
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
		min-width: 5.5rem;
	}

	/* A radio inside a label: chips and segments. The native radio stays
	   visible (state without colour), tinted with the accent. */
	/* A radio inside a label: a chip wash, no bordered pill (§5, #106). */
	.segmented label,
	.chip {
		display: inline-flex;
		align-items: center;
		gap: var(--space-2);
		padding: var(--space-1) var(--space-3);
		border: 0;
		border-radius: var(--radius);
		background: var(--raised);
		color: var(--text);
		cursor: pointer;
	}
	.segmented label:has(input:checked),
	.chip:has(input:checked) {
		background: var(--selected-wash);
	}
	.swatch {
		display: inline-grid;
		place-items: center;
		width: 1.4rem;
		height: 1.4rem;
		border-radius: 50%;
		box-shadow: inset 0 0 0 1px var(--hair);
		forced-color-adjust: none;
	}
	.swatch i {
		width: 0.6rem;
		height: 0.6rem;
		border-radius: 50%;
	}

	/* Accent dots: the radio is visually hidden, the dot carries a ring when
	   checked and a focus ring from the radio's focus. */
	.accent {
		position: relative;
		display: inline-grid;
		place-items: center;
		cursor: pointer;
		border-radius: 50%;
	}
	.accent input {
		position: absolute;
		inset: 0;
		opacity: 0;
		margin: 0;
		cursor: pointer;
	}
	.dot {
		width: 1.75rem;
		height: 1.75rem;
		border-radius: 50%;
		border: 1px solid var(--hair);
		forced-color-adjust: none;
	}
	.accent:has(input:checked) .dot {
		outline: 2px solid var(--text);
		outline-offset: 2px;
	}
	.accent:has(input:focus-visible) {
		outline: var(--focus-ring);
		outline-offset: 4px;
	}
	.segmented label:has(input:focus-visible),
	.chip:has(input:focus-visible) {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	@media (forced-colors: active) {
		.accent:has(input:checked) .dot {
			outline: 3px solid Highlight;
			outline-offset: 2px;
		}
		.segmented label:has(input:checked),
		.chip:has(input:checked) {
			border-color: Highlight;
		}
	}

	.reading {
		display: grid;
		gap: var(--space-4);
	}
	.ruler {
		display: grid;
		gap: var(--space-1);
	}
	.check {
		display: inline-flex;
		align-items: center;
		gap: var(--space-2);
		cursor: pointer;
	}
	.study-sample {
		display: grid;
		gap: var(--space-1);
	}
	.study-sample p:first-child {
		font-size: calc(1.25rem * var(--study-scale, 1));
		line-height: calc(2.2 * var(--line-scale, 1));
	}
	.study-sample .roman,
	.study-sample .translation {
		line-height: var(--line-body);
	}
	.study-sample .roman {
		color: var(--reading-accent);
	}
	.sample .hanzi {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-4);
		margin: 0;
		font-size: var(--font-size-l);
	}
	.sample {
		display: grid;
		gap: var(--space-2);
		color: var(--text);
	}
	.sample p {
		margin: 0;
	}
	.sample .muted {
		color: var(--readable-muted);
	}
	.row {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
	}
	.primary,
	.grade {
		padding: var(--space-1) var(--space-3);
		border-radius: var(--radius);
		font-weight: var(--weight-strong);
	}
	.primary {
		background: var(--accent);
		color: var(--on-accent);
	}
	/* The grade preview is coloured text with a 2px underline, not a box (§9, #106). */
	.grade {
		text-decoration: underline;
		text-decoration-thickness: 2px;
		text-underline-offset: 0.25em;
	}
	.grade.again {
		color: var(--grade-again);
	}
	.grade.hard {
		color: var(--grade-hard);
	}
	.grade.good {
		color: var(--grade-good);
	}
	.grade.easy {
		color: var(--grade-easy);
	}

	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
	}
	.error {
		margin: 0;
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
		color: var(--readable-bad);
		font-weight: var(--weight-medium);
	}
	.status {
		margin: 0;
	}
	.own-link {
		margin: 0;
	}
</style>
