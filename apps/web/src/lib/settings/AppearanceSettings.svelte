<script lang="ts">
	// Settings → Appearance (design §7): mode, a theme and an accent per
	// light/dark slot, corners, spacing and the hanzi font; then Reading (#234):
	// text sizes, the Latin font, line, letter and word spacing, contrast and
	// the reader's reading ruler. Every change paints right away and is saved
	// to the user-global `appearance` row as it is made (owner report
	// 2026-12-18: on the phone the Save button sat far below the themes, so
	// Back after picking one quietly returned to the old theme). Saves run one
	// at a time, each of the newest choice; leaving while one runs keeps the
	// new look painted until it lands. A failed save says so and offers Try again.
	// Settings → Appearance and Easier reading (#366, the SettingsAppearance and SettingsAccess boards): the choices
	// are the library's underline choices and switches; the theme and accent pickers draw each theme's own colours.
	import { onDestroy, untrack } from 'svelte';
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
		SPACINGS,
		STUDY_SIZES,
		TEXT_SPACINGS,
		UI_SIZES,
		highContrast,
		parseAppearance,
		writeAppearance,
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
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import { fallbackTheme } from '#lib/theme/fallback.ts';
	import { type ThemeStore } from '#lib/theme/store.svelte.ts';
	import {
		HANZI_SAMPLES,
		READING_SAMPLE,
		hasPackFace,
		type HanziScript,
		type InstalledFaces
	} from '#lib/fonts/hanzi.ts';
	import { readingLang, studyLang } from '#lib/i18n/lang.ts';
	import { accentOptions, changeFrom, isDirty, previewOf, slotThemes, visibleSlotsFor } from './appearanceForm';
	import { ActionPair, Button, InlineChoice, Row, Section, SwitchRow } from '#lib/ui/index.ts';
	import { settingsHref } from './tabs.ts';
	import { homeEditHref } from '#lib/widgets/edit/editRequest.svelte.ts';
	import { useApp, useOptionalSession } from '#lib/context/context.ts';
	const app = useApp();
	// #319: the caller's groups may fix the theme choice (mode, themes, accents); the reading and accessibility
	// settings below stay free (the server compares the theme choice only).
	const optionalSession = useOptionalSession();
	const themeAllowed = $derived(optionalSession?.permissions.can('changeTheme') ?? true);

	let {
		store = app.theme,
		installed = undefined,
		part = 'look'
	}: {
		store?: ThemeStore;
		/** Which screen: Appearance (the look) or Easier reading (#234). */
		part?: 'look' | 'reading';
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

	// A save of an earlier visit (or of the other screen, Easier reading) may still run: start from what it writes.
	// svelte-ignore state_referenced_locally
	let draft = $state<Appearance>(copy(store.pending ?? store.appearance));
	// What the draft was built from: the person's own changes are the members where the draft differs from it.
	// svelte-ignore state_referenced_locally
	let base: Appearance = copy(store.pending ?? store.appearance);
	let editing = $state<Slot | null>(null);
	let touched = $state(false);
	let busy = $state(false);
	let status = $state('');
	let error = $state('');
	// What Reset to defaults replaced (it saves at once): Undo puts it back, until the next change.
	let undo = $state<Appearance | null>(null);
	// The page closed: its preview goes once no save of it is under way any more.
	let leaving = false;
	// The preview this page put up: only that one is taken down here (another page may have put up its own since).
	let mine: Appearance | null = null;

	function clearMine(): void {
		if (mine !== null && store.preview === mine) store.setPreview(null);
		mine = null;
	}

	// Until the person edits, the form follows the saved row (it may arrive
	// after the page opened, or change from another device).
	$effect(() => {
		const saved = store.pending ?? store.appearance;
		if (!touched) {
			draft = copy(saved);
			base = copy(saved);
		}
	});

	const dirty = $derived(isDirty(draft, store.appearance));
	const visibleSlots = $derived(visibleSlotsFor(draft.mode));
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
		undo = null;
		draft = next;
		editing = slot;
		status = '';
		error = '';
		mine = previewOf(next, slot);
		store.setPreview(mine);
		void save();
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

	/**
	 * save queues the draft's change against the saved row in the theme store, which writes one change at a time and
	 * always the newest (a save of another page still running goes first). Not before the saved row has loaded: then the
	 * change is only tried out (the notLoaded hint says so) and saved once the row arrives.
	 */
	async function save(): Promise<void> {
		if (!store.rowLoaded) return;
		const target = copy(draft);
		busy = true;
		error = '';
		try {
			await store.enqueue(target, (saved) => changeFrom(target, saved));
			status = t('settings.appearance.saved');
			// The form follows the saved row again (another device's change) unless a change waits; the saved row is
			// painted unless a slot other than the one in use is being shown (the store keeps the saved row as this device's
			// last look either way).
			if (!isDirty(draft, store.appearance)) {
				touched = false;
				if (editing === null || editing === store.resolveFor(draft).slot) clearMine();
			}
		} catch {
			status = '';
			error = t('settings.appearance.saveFailed');
		} finally {
			busy = false;
			if (leaving) clearMine();
		}
	}

	// Changes tried out before the saved row loaded are saved once it has: only the members the person changed, put
	// on the loaded row (the draft was built from the defaults, which must not overwrite their saved choices).
	$effect(() => {
		if (!store.rowLoaded) return;
		untrack(() => {
			if (!touched || busy) return;
			const own = changeFrom(draft, base);
			draft = parseAppearance(writeAppearance(store.row, own));
			base = copy(store.appearance);
			mine = previewOf(draft, editing);
			store.setPreview(mine);
			if (dirty) void save();
			else {
				touched = false;
				clearMine();
			}
		});
	});

	function reset(): void {
		const before = copy(draft);
		update(copy(DEFAULT_APPEARANCE), null);
		undo = before;
	}

	function undoReset(): void {
		const back = undo;
		if (back !== null) update(back, null);
	}

	onDestroy(() => {
		leaving = true;
		// A save under way paints its choice when it lands; until then the preview keeps it on screen.
		if (!busy) clearMine();
	});
</script>

<!-- One heading only: the screen's own (PageHead). Appearance (`part` look, the SettingsAppearance board) and Easier
     reading (`part` reading, the SettingsAccess board) edit the same appearance row and each saves it whole. -->
<div class="appearance">
	{#if part === 'look'}
		{#if !store.themesLoaded}
			<p class="hint">{t('settings.appearance.themesOffline')}</p>
		{/if}

		{#if !themeAllowed}
			<p class="hint">{t('groups.permissions.off.changeTheme')}</p>
		{:else}
			<InlineChoice
				label={t('settings.appearance.mode.legend')}
				value={draft.mode}
				options={MODES.map((mode) => ({ value: mode, label: t(MODE_LABELS[mode]) }))}
				onchange={(mode) => update({ ...draft, mode: mode as Mode }, null)}
			/>

			<!-- Only the themes the mode uses: Light shows the light themes, Dark the dark ones, System both. Each theme is a
			     tile, a square of its main colours (page, surface, text, accent) with its name under it. -->
			{#each visibleSlots as slot (slot)}
				<Section title={t(SLOT_LABELS[slot])}>
					<fieldset class="themes">
						<legend class="visually-hidden">{t(SLOT_LABELS[slot])}</legend>
						{#each slotThemes(store.themes, slot, draft[slot].theme) as theme (theme.id)}
							<label class="tile">
								<input
									type="radio"
									name="appearance-theme-{slot}"
									value={theme.id}
									checked={resolved[slot].theme === theme.id}
									onchange={() => pickTheme(slot, theme.id)}
								/><span class="square" aria-hidden="true" style:background={theme.colors.panel}>
									<i style:background={theme.colors.raised}></i>
									<i style:background={theme.colors.text}></i>
									<i style:background={theme.accents[theme.defaultAccent]}></i>
								</span><span class="name">{theme.name}</span>
							</label>
						{/each}
					</fieldset>

					<fieldset class="accents">
						<legend>{t('settings.appearance.accent.legend', { slot: t(SLOT_LABELS[slot]) })}</legend>
						{#each accentOptions(slotTheme(slot)) as option (option.key)}
							<label class="accent" title={option.key}>
								<input
									type="radio"
									name="appearance-accent-{slot}"
									value={option.key}
									aria-label={t('settings.appearance.accent.option', { name: option.key })}
									checked={resolved[slot].accent === option.key}
									onchange={() => pickAccent(slot, option.key)}
								/><span class="dot" aria-hidden="true" style:background={option.color}></span>
							</label>
						{/each}
					</fieldset>
				</Section>
			{/each}
		{/if}

		<!-- The water (#357, design §7; the SettingsAppearance board): the koi behind Study and the course, and whether
		     the ripples and koi move (they are still under reduced motion either way). -->
		<Section title={t('settings.appearance.water.title')}>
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

		<Section title={t('settings.appearance.layout.title')}>
			<InlineChoice
				label={t('settings.appearance.corners.legend')}
				value={draft.corners}
				options={CORNERS.map((c) => ({ value: c, label: t(CORNER_LABELS[c]) }))}
				onchange={(v) => update({ ...draft, corners: v as Corners }, editing)}
			/>
			<InlineChoice
				label={t('settings.appearance.spacing.legend')}
				value={draft.spacing}
				options={SPACINGS.map((v) => ({ value: v, label: t(SPACING_LABELS[v]) }))}
				onchange={(v) => update({ ...draft, spacing: v as Spacing }, editing)}
			/>
			<!-- Study text everywhere follows it (#97: lib/fonts/hanzi.css); the preview below shows it live. -->
			<InlineChoice
				label={t('settings.appearance.hanziFont.legend')}
				value={draft.hanziFont}
				options={HANZI_FONTS.map((f) => ({ value: f, label: t(FONT_LABELS[f]) }))}
				onchange={(v) => update({ ...draft, hanziFont: v as HanziFont }, editing)}
			/>
			{#if systemOnly}
				<p class="hint" id="appearance-hanzi-font-system">{t('settings.appearance.hanziFont.system')}</p>
			{/if}
		</Section>

		<Section title={t('settings.appearance.more.title')}>
			{#if themeAllowed}<Row label={t('settings.appearance.makeTheme')} href="/settings/themes" />{/if}
			<Row label={t('app.home.edit.title')} href={homeEditHref()} />
			<Row
				label={t('settings.screens.access')}
				value={contrastOn ? t('settings.account.rows.on') : undefined}
				href={settingsHref('access')}
			/>
		</Section>
	{:else}
		<p class="hint">{t('settings.appearance.reading.hint')}</p>
		<InlineChoice
			label={t('settings.appearance.uiSize.legend')}
			value={String(draft.uiSize)}
			options={UI_SIZES.map((size) => ({
				value: String(size),
				label: t('settings.appearance.size.percent', { percent: size })
			}))}
			onchange={(v) => update({ ...draft, uiSize: Number(v) as Appearance['uiSize'] }, editing)}
		/>
		<InlineChoice
			label={t('settings.appearance.studySize.legend')}
			value={String(draft.studySize)}
			options={STUDY_SIZES.map((size) => ({
				value: String(size),
				label: t('settings.appearance.size.percent', { percent: size })
			}))}
			onchange={(v) => update({ ...draft, studySize: Number(v) as Appearance['studySize'] }, editing)}
		/>
		<p class="hint" id="appearance-study-size-hint">{t('settings.appearance.studySize.hint')}</p>
		<InlineChoice
			label={t('settings.appearance.latinFont.legend')}
			value={draft.latinFont}
			options={LATIN_FONTS.map((f) => ({ value: f, label: t(LATIN_LABELS[f]) }))}
			onchange={(v) => update({ ...draft, latinFont: v as LatinFont }, editing)}
		/>
		<p class="hint" id="appearance-latin-font-hint">
			{t('settings.appearance.latinFont.hint')}
			{#if latinSystemOnly}{t('settings.appearance.latinFont.system')}{/if}
		</p>
		<InlineChoice
			label={t('settings.appearance.lineSpacing.legend')}
			value={draft.lineSpacing}
			options={LINE_SPACINGS.map((v) => ({ value: v, label: t(LINE_LABELS[v]) }))}
			onchange={(v) => update({ ...draft, lineSpacing: v as LineSpacing }, editing)}
		/>
		<InlineChoice
			label={t('settings.appearance.letterSpacing.legend')}
			value={draft.letterSpacing}
			options={TEXT_SPACINGS.map((v) => ({ value: v, label: t(TEXT_SPACING_LABELS[v]) }))}
			onchange={(v) => update({ ...draft, letterSpacing: v as TextSpacing }, editing)}
		/>
		<InlineChoice
			label={t('settings.appearance.wordSpacing.legend')}
			value={draft.wordSpacing}
			options={TEXT_SPACINGS.map((v) => ({ value: v, label: t(TEXT_SPACING_LABELS[v]) }))}
			onchange={(v) => update({ ...draft, wordSpacing: v as TextSpacing }, editing)}
		/>
		<p class="hint" id="appearance-text-spacing-hint">{t('settings.appearance.textSpacing.hint')}</p>
		<InlineChoice
			label={t('settings.appearance.contrast.legend')}
			value={draft.contrast}
			options={CONTRASTS.map((v) => ({ value: v, label: t(CONTRAST_LABELS[v]) }))}
			onchange={(v) => update({ ...draft, contrast: v as Contrast }, editing)}
		/>
		<p class="hint" id="appearance-contrast-hint">
			{contrastOn ? t('settings.appearance.contrast.active') : t('settings.appearance.contrast.hint')}
		</p>
		<SwitchRow
			label={t('settings.appearance.readingRuler.label')}
			sub={t('settings.appearance.readingRuler.hint')}
			checked={draft.readingRuler}
			onchange={(on) => update({ ...draft, readingRuler: on }, editing)}
		/>
	{/if}

	<Section title={t('settings.appearance.preview.title')}>
		<div class="sample">
			<p>{t('settings.appearance.preview.text')}</p>
			<p class="muted">{t('settings.appearance.preview.muted')}</p>
			<p class="hanzi">
				{#each HANZI_SAMPLES as sample (sample.script)}<span lang={SAMPLE_LANG[sample.script]}>
						{sample.text}
					</span>{/each}
			</p>
			<!-- The reading settings (#234) at work: study text at the study size and line spacing, its romanisation
			     and a translation in the Latin font and spacing. -->
			<div class="study-sample">
				<p lang={SAMPLE_LANG.Hans}>{READING_SAMPLE.text}</p>
				{#if roman.shows('pinyin')}<p lang={readingLang('pinyin', READING_SAMPLE.lang)} class="roman">
						{READING_SAMPLE.pinyin}
					</p>{/if}
				<p class="translation">{t('settings.appearance.preview.translation')}</p>
			</div>
			<p class="reading">
				<Msg key="settings.appearance.preview.reading">
					{#snippet fresh(text: string)}<span class="w-new w-end">{text}</span>{/snippet}{#snippet learning(
						text: string
					)}<span class="w-learning w-end">{text}</span>{/snippet}
				</Msg>
			</p>
			<div class="row">
				<span class="primary">{t('settings.appearance.preview.action')}</span>
				<span class="grade again">{t('study.grade.again')}</span>
				<span class="grade hard">{t('study.grade.hard')}</span>
				<span class="grade good">{t('study.grade.good')}</span>
				<span class="grade easy">{t('study.grade.easy')}</span>
			</div>
		</div>
	</Section>

	{#if !store.rowLoaded}
		<p class="hint">{t('settings.appearance.notLoaded')}</p>
	{/if}
	<!-- Always in the DOM, so each save is announced. -->
	<p class="status" role="status">{busy ? t('settings.appearance.saving') : status}</p>
	{#if error}
		<p class="error" role="alert">{error}</p>
		<Button variant="primary" wide disabled={!store.rowLoaded} onclick={save}>
			{t('common.action.retry')}
		</Button>
	{/if}
	{#if undo}
		<Button variant="plain" onclick={undoReset}>{t('common.action.undo')}</Button>
	{/if}
	<ActionPair quiet={{ label: t('settings.appearance.reset'), onclick: reset }} />
</div>

<style>
	.appearance {
		display: grid;
		gap: var(--space-4);
	}
	.hint {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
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
	/* The themes: a grid of tiles, each a square of the theme's main colours with its name under it. The chosen one
	   has a 2px ring in the text colour and its name in bold (the state without colour); focus adds the focus ring. */
	.themes {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(5.5rem, 1fr));
		gap: var(--space-3);
		align-items: start;
	}
	.accents {
		margin-top: var(--space-4);
	}
	.tile {
		position: relative;
		display: grid;
		justify-items: center;
		gap: var(--space-1);
		min-width: 0;
		padding: var(--space-1);
		border-radius: var(--radius);
		color: var(--readable-muted);
		font-size: var(--font-size-s);
		text-align: center;
		cursor: pointer;
	}
	/* The radio covers the whole tile, unseen, so a tap anywhere on it picks the theme. */
	.tile input {
		position: absolute;
		inset: 0;
		opacity: 0;
		margin: 0;
		cursor: pointer;
	}
	.square {
		display: grid;
		grid-template-columns: 1fr 1fr;
		align-content: end;
		gap: var(--space-1);
		width: 3.5rem;
		height: 3.5rem;
		padding: var(--space-2);
		box-sizing: border-box;
		border-radius: var(--radius);
		border: 1px solid var(--hair);
		forced-color-adjust: none;
	}
	.square i {
		height: 0.75rem;
		border-radius: calc(var(--radius) / 3);
	}
	.square i:first-child {
		grid-column: 1 / -1;
		height: 1.25rem;
	}
	.name {
		overflow-wrap: anywhere;
		line-height: var(--line-tight);
	}
	.tile:has(input:checked) {
		color: var(--text);
		font-weight: var(--weight-bold);
	}
	.tile:has(input:checked) .square {
		outline: 2px solid var(--text);
		outline-offset: 2px;
	}
	.tile:has(input:focus-visible) {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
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
	@media (forced-colors: active) {
		.accent:has(input:checked) .dot {
			outline: 3px solid Highlight;
			outline-offset: 2px;
		}
		.tile:has(input:checked) .square {
			outline: 3px solid Highlight;
		}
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
	/* The grade preview is coloured text with a 2px underline, not a box (§9, #106); the text in the grade's readable
	   colour (4.5:1 on the page, #369), the underline in the grade colour itself. */
	.grade {
		text-decoration: underline;
		text-decoration-thickness: 2px;
		text-underline-offset: 0.25em;
	}
	.grade.again {
		color: var(--readable-grade-again);
		text-decoration-color: var(--grade-again);
	}
	.grade.hard {
		color: var(--readable-grade-hard);
		text-decoration-color: var(--grade-hard);
	}
	.grade.good {
		color: var(--readable-grade-good);
		text-decoration-color: var(--grade-good);
	}
	.grade.easy {
		color: var(--readable-grade-easy);
		text-decoration-color: var(--grade-easy);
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
</style>
