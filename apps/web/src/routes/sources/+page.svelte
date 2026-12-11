<script lang="ts">
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { t } from '#lib/i18n/index.ts';
	import Msg from '#lib/ui/Msg.svelte';
	import { onMount } from 'svelte';
	import { api, getToken } from '#lib/api/client.ts';
	import { fetchSpeechStatus, type SpeechStatus } from '#lib/api/speech.ts';
	import { Button, PageHead, Section } from '#lib/ui/index.ts';
	import type { ComponentPack, Dictionary, FrequencyPack, LemmaPack, Scheme, StrokePack } from '#lib/api/types.ts';
	import { getComponentPacks, getLemmaPacks } from '#lib/api/components.ts';
	import { getOriginPacks, type OriginPack } from '#lib/api/origins.ts';
	import { getPitchPacks, type PitchPack } from '#lib/api/pitch.ts';
	import { getStrokePacks } from '#lib/api/packages.ts';
	import { imagePacks, type ImagePackInfo } from '#lib/api/images.ts';
	import { imagesSection } from '#lib/sources/imagesSection.ts';
	import { getFonts, type FontList } from '#lib/api/fonts.ts';
	import { audioSection, type AudioPackInfo } from '#lib/sources/audioSection.ts';
	import { languageLabel } from '#lib/languages/index.ts';
	import { coreFeatures } from '#lib/features/index.ts';
	import { listGrammar } from '#lib/features/grammar/api.ts';
	import type { PackInfo } from '#lib/features/grammar/types.ts';
	import { coreCredits, speechCredits } from '#lib/sources/coreCredits.ts';
	import { cjkLang, scriptRuns, type NoticeParagraph } from '#lib/sources/notice.ts';
	import { listSentencePacks, type SentencePack } from '#lib/api/packs.ts';
	import { getThemes, type ThemesAnswer } from '#lib/api/themes.ts';
	import {
		componentsSection,
		lemmaSection,
		originsSection,
		pitchSection,
		creditView,
		fontsSection,
		packTable,
		featureCredits,
		sentencePackSources,
		speechSection,
		strokesSection,
		themesSection,
		type CreditView,
		type PackTable
	} from '#lib/sources/sections.ts';

	// Credits declared in code: the app's own, and each core feature's.
	const coreViews = coreCredits.map(creditView);
	const features = featureCredits(coreFeatures, coreCredits);

	let dictionaries = $state<Dictionary[]>([]);

	// The local packs (#299, docs/contracts/yomitan/): the server's own copies of a user's Yomitan files.
	function localNames(list: readonly { name: string; local?: boolean }[]): string {
		return list
			.filter((p) => p.local)
			.map((p) => p.name)
			.join(', ');
	}
	let loading = $state(true);
	let error = $state('');
	const dictionaryTable = $derived(packTable('dictionaries', dictionaries));

	let sentencePacks = $state<SentencePack[]>([]);
	let sentencesError = $state('');
	const sentencesTable = $derived(packTable('sentences', sentencePackSources(sentencePacks)));

	async function loadSentences(): Promise<void> {
		sentencesError = '';
		try {
			sentencePacks = await listSentencePacks();
		} catch (err) {
			sentencePacks = [];
			sentencesError = message(err, t('sources.error.sentences'));
		}
	}

	let frequencyPacks = $state<FrequencyPack[]>([]);
	let frequencyLoading = $state(true);
	let frequencyError = $state('');
	const frequencyTable = $derived(packTable('frequency', frequencyPacks));

	// The Audio section exists only while an audio pack is installed.
	let audioPacks = $state<AudioPackInfo[]>([]);
	let audioError = $state('');
	const audio = $derived(audioSection(audioPacks));

	async function loadAudio(): Promise<void> {
		audioError = '';
		try {
			audioPacks = await api<AudioPackInfo[]>('/api/audio-packs', { auth: false });
		} catch (err) {
			audioPacks = [];
			audioError = message(err, t('sources.error.audio'));
		}
	}

	// The Natural voice section is always there (the speech front ends are part of every server); its table lists the
	// speech packs GET /api/speech offers, which needs a session, so a signed-out visitor sees only the credits.
	let speechStatus = $state<SpeechStatus | null>(null);
	let speechError = $state('');
	let speechSignedIn = $state(true);
	const speech = $derived(speechSection(speechStatus, speechCredits));

	async function loadSpeech(): Promise<void> {
		speechError = '';
		speechSignedIn = Boolean(getToken());
		if (!speechSignedIn) {
			speechStatus = null;
			return;
		}
		try {
			speechStatus = await fetchSpeechStatus();
		} catch (err) {
			speechStatus = null;
			speechError = message(err, t('sources.error.speech'));
		}
	}

	const message = errorText;

	async function load(): Promise<void> {
		loading = true;
		error = '';
		try {
			// The list endpoint is public; a stale token must not turn a
			// credits page into a login redirect.
			dictionaries = await api<Dictionary[]>('/api/dictionaries', { auth: false });
		} catch (err) {
			dictionaries = [];
			error = message(err, t('sources.error.dictionaries'));
		} finally {
			loading = false;
		}
	}

	async function loadFrequency(): Promise<void> {
		frequencyLoading = true;
		frequencyError = '';
		try {
			frequencyPacks = await api<FrequencyPack[]>('/api/frequency-packs', { auth: false });
		} catch (err) {
			frequencyPacks = [];
			frequencyError = message(err, t('sources.error.frequency'));
		} finally {
			frequencyLoading = false;
		}
	}

	// The Character components section exists only while a pack is installed.
	let componentPacks = $state<ComponentPack[]>([]);
	let componentsError = $state('');
	const components = $derived(componentsSection(componentPacks, componentsError));

	// The Lemmatizer rules section exists only while a rule-table pack is installed.
	let lemmaPacks = $state<LemmaPack[]>([]);
	let lemmaError = $state('');
	const lemmaRules = $derived(lemmaSection(lemmaPacks, lemmaError));

	async function loadLemma(): Promise<void> {
		lemmaError = '';
		try {
			lemmaPacks = await getLemmaPacks();
		} catch (err) {
			lemmaPacks = [];
			lemmaError = message(err, t('sources.error.lemma'));
		}
	}

	async function loadComponents(): Promise<void> {
		componentsError = '';
		try {
			componentPacks = await getComponentPacks();
		} catch (err) {
			componentPacks = [];
			componentsError = message(err, t('sources.error.components'));
		}
	}

	// The Character origins section (#230) exists only while an origins pack is installed.
	let originPacks = $state<OriginPack[]>([]);
	let originsError = $state('');
	const origins = $derived(originsSection(originPacks, originsError));

	async function loadOrigins(): Promise<void> {
		originsError = '';
		try {
			originPacks = await getOriginPacks();
		} catch (err) {
			originPacks = [];
			originsError = message(err, t('sources.error.origins'));
		}
	}

	// The Pitch accent section (#182) exists only while a pitch pack is installed.
	let pitchPacks = $state<PitchPack[]>([]);
	let pitchError = $state('');
	const pitch = $derived(pitchSection(pitchPacks, pitchError));

	async function loadPitch(): Promise<void> {
		pitchError = '';
		try {
			pitchPacks = await getPitchPacks();
		} catch (err) {
			pitchPacks = [];
			pitchError = message(err, t('sources.error.pitch'));
		}
	}

	// The Stroke data section exists only while a stroke pack is installed.
	let strokePacks = $state<StrokePack[]>([]);
	let strokesError = $state('');
	const strokes = $derived(strokesSection(strokePacks, strokesError));

	async function loadStrokes(): Promise<void> {
		strokesError = '';
		try {
			strokePacks = await getStrokePacks();
		} catch (err) {
			strokePacks = [];
			strokesError = message(err, t('sources.error.strokes'));
		}
	}

	// The Pictures section exists only while an images pack is installed (#216).
	let imagePackList = $state<ImagePackInfo[]>([]);
	let imagesError = $state('');
	const images = $derived(imagesSection(imagePackList, imagesError));

	async function loadImages(): Promise<void> {
		imagesError = '';
		try {
			imagePackList = await imagePacks();
		} catch (err) {
			imagePackList = [];
			imagesError = message(err, t('sources.error.images'));
		}
	}

	// Theme packs (#96): the built-in ones are always listed.
	let themesAnswer = $state<ThemesAnswer>({ themes: [], packs: [] });
	let themesError = $state('');
	const themes = $derived(themesSection(themesAnswer, themesError));

	async function loadThemes(): Promise<void> {
		themesError = '';
		try {
			themesAnswer = await getThemes();
		} catch (err) {
			themesAnswer = { themes: [], packs: [] };
			themesError = message(err, t('sources.error.themes'));
		}
	}

	// The Fonts section exists only while a font pack is installed; the list
	// needs a session, so a signed-out visitor sees none.
	let fontList = $state<FontList>({ faces: [], packs: [] });
	let fontsError = $state('');
	const fonts = $derived(fontsSection(fontList, fontsError));

	async function loadFonts(): Promise<void> {
		fontsError = '';
		try {
			fontList = await getFonts();
		} catch (err) {
			fontList = { faces: [], packs: [] };
			fontsError = message(err, t('sources.error.fonts'));
		}
	}

	let schemes = $state<Scheme[]>([]);
	let schemesLoading = $state(true);
	let schemesError = $state('');
	const levelTable = $derived(packTable('levels', schemes));

	async function loadSchemes(): Promise<void> {
		schemesLoading = true;
		schemesError = '';
		try {
			schemes = await api<Scheme[]>('/api/schemes', { auth: false });
		} catch (err) {
			schemes = [];
			schemesError = message(err, t('sources.error.levels'));
		} finally {
			schemesLoading = false;
		}
	}

	let grammarPacks = $state<PackInfo[]>([]);
	let grammarLoading = $state(true);
	let grammarError = $state('');
	const grammarTable = $derived(
		packTable(
			'grammar',
			grammarPacks.map((pack, id) => ({ ...pack, id, name: pack.name }))
		)
	);

	async function loadGrammar(): Promise<void> {
		grammarLoading = true;
		grammarError = '';
		try {
			grammarPacks = await listGrammar();
		} catch (err) {
			grammarPacks = [];
			grammarError = message(err, t('sources.error.grammar'));
		} finally {
			grammarLoading = false;
		}
	}

	onMount(() => {
		loadGrammar();
		load();
		loadFrequency();
		loadSentences();
		loadAudio();
		loadSpeech();
		loadSchemes();
		loadComponents();
		loadOrigins();
		loadPitch();
		loadLemma();
		loadStrokes();
		loadImages();
		loadThemes();
		loadFonts();
	});
</script>

<svelte:head>
	<title>{pageTitle(t('sources.title'))}</title>
</svelte:head>

{#snippet text(value: string, lang: string)}{#each scriptRuns(value, lang) as run, i (i)}{#if run.lang}<span
				lang={run.lang}>{run.text}</span
			>{:else}{run.text}{/if}{/each}{/snippet}

{#snippet cell(value: string, language: string)}{@render text(value, cjkLang(value, language))}{/snippet}

{#snippet paragraphs(list: NoticeParagraph[], lang: string)}
	{#each list as paragraph, i (i)}
		<p>
			{#each paragraph.parts as part, j (j)}{#if part.type === 'link'}<a
						href={part.href}
						rel="noreferrer">{@render text(part.text, lang)}</a
					>{:else}{@render text(part.text, lang)}{/if}{/each}
		</p>
	{/each}
{/snippet}

<!-- The note link sits in a cell of its own, so the row header (announced
     with every cell) holds only the pack name. -->
{#snippet noteHeader(table: PackTable)}
	{#if table.notes.length > 0}<th scope="col"><span class="visually-hidden">{t('sources.note')}</span></th>{/if}
{/snippet}

{#snippet noteCell(table: PackTable, noteId: string | undefined, name: string)}
	{#if table.notes.length > 0}
		<td class="note-cell">
			{#if noteId}<a href={`#${noteId}`}
					>{t('sources.note')}<span class="visually-hidden">{` ${t('sources.noteOn', { name })}`}</span></a
				>{/if}
		</td>
	{/if}
{/snippet}

<!-- The visible "Notes" heading names the list: a dl has no role that
     aria-labelledby could reliably name. -->
{#snippet notes(table: PackTable)}
	{#if table.notes.length > 0}
		<h3 class="notes-heading">{t('sources.notes')}</h3>
		<dl class="notes">
			{#each table.notes as note (note.id)}
				<dt id={note.id} tabindex="-1">{note.name}</dt>
				<dd>
					{@render paragraphs(note.paragraphs, note.lang)}
					{#each note.sharedWith as shared (shared.id)}
						<p class="shared">
							<Msg key="sources.shared" args={{ name: shared.name }}
								>{#snippet link(text: string)}<a href={`#${shared.id}`}>{text}</a>{/snippet}</Msg
							>
						</p>
					{/each}
				</dd>
			{/each}
		</dl>
	{/if}
{/snippet}

{#snippet credit(view: CreditView, level: 'h3' | 'h4')}
	<li class="credit">
		<svelte:element this={level} class="credit-name">
			{#if view.href}<a href={view.href} rel="noreferrer">{view.name}</a>{:else}{view.name}{/if}
		</svelte:element>
		{#if view.license || view.attribution}
			<dl class="facts">
				{#if view.license}
					<dt>{t('sources.license')}</dt>
					<dd>{@render text(view.license, view.lang)}</dd>
				{/if}
				{#if view.attribution}
					<dt>{t('sources.attribution')}</dt>
					<dd>{@render text(view.attribution, view.lang)}</dd>
				{/if}
			</dl>
		{/if}
		<div class="credit-notice">{@render paragraphs(view.paragraphs, view.lang)}</div>
		{#if view.licenseTexts.length > 0}
			<p class="license-texts">
				{#each view.licenseTexts as licence, i (licence.path)}{#if i > 0}{', '}{/if}<a
						href={licence.path}
						data-sveltekit-reload>{licence.label}</a
					>{/each}
			</p>
		{/if}
	</li>
{/snippet}

<div class="page-body sources">
	<!-- Sources board (#369): the screen head with the way back to Settings → About, each kind of pack under a section
	     heading. The tables stay (Ruling: a licence's notice and text links do not fit a row's sub line). -->
	<PageHead title={t('sources.title')} back="/settings?tab=about" />
	<p class="lede">
		{t('sources.lede')}
	</p>

	<Section title={t('sources.dictionaries.title')} headingId="sources-dictionaries">

		{#if loading}
			<p>{t('sources.dictionaries.loading')}</p>
		{:else if error}
			<p class="error" role="alert">{error}</p>
			<Button onclick={load}>{t('sources.retry')}</Button>
		{:else if dictionaries.length === 0}
			<p>{t('sources.dictionaries.none')}</p>
			<p class="hint">
				<Msg key="sources.dictionaries.hint">{#snippet code(text: string)}<code>{text}</code>{/snippet}</Msg>
			</p>
		{:else}
			<!-- svelte-ignore a11y_no_noninteractive_tabindex (a scrollable region is keyboard reachable, WCAG 2.1.1) -->
			<div class="ui-table-scroll" tabindex="0" role="region" aria-labelledby="sources-dictionaries">
				<table class="ui-table" aria-labelledby="sources-dictionaries">
					<thead>
						<tr>
							<th scope="col">{t('sources.col.name')}</th>
							{@render noteHeader(dictionaryTable)}
							<th scope="col">{t('sources.col.version')}</th>
							<th scope="col">{t('sources.license')}</th>
							<th scope="col">{t('sources.attribution')}</th>
						</tr>
					</thead>
					<tbody>
						{#each dictionaryTable.rows as row (row.key)}
							<tr>
								<th scope="row" class="name">{@render cell(row.name, row.language)}</th>
								{@render noteCell(dictionaryTable, row.noteId, row.name)}
								<td>{row.version}</td>
								<td class="licence">{@render cell(row.license, row.language)}</td>
								<td class="attribution">{@render cell(row.attribution, row.language)}</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
			{@render notes(dictionaryTable)}
			{@const local = localNames(dictionaries)}
			{#if local}<p class="notice local">{t('sources.local.note', { names: local })}</p>{/if}
		{/if}

		<p class="notice">
			<Msg key="sources.dictionaries.notice">{#snippet code(text: string)}<code>{text}</code>{/snippet}</Msg>
		</p>
	</Section>

	<Section title={t('sources.frequency.title')} headingId="sources-frequency">

		{#if frequencyLoading}
			<p>{t('sources.frequency.loading')}</p>
		{:else if frequencyError}
			<p class="error" role="alert">{frequencyError}</p>
			<Button onclick={loadFrequency}>{t('sources.retry')}</Button>
		{:else if frequencyPacks.length === 0}
			<p>{t('sources.frequency.none')}</p>
		{:else}
			<!-- svelte-ignore a11y_no_noninteractive_tabindex (a scrollable region is keyboard reachable, WCAG 2.1.1) -->
			<div class="ui-table-scroll" tabindex="0" role="region" aria-labelledby="sources-frequency">
				<table class="ui-table" aria-labelledby="sources-frequency">
					<thead>
						<tr>
							<th scope="col">{t('sources.col.name')}</th>
							{@render noteHeader(frequencyTable)}
							<th scope="col">{t('sources.col.language')}</th>
							<th scope="col">{t('sources.col.version')}</th>
							<th scope="col">{t('sources.license')}</th>
							<th scope="col">{t('sources.attribution')}</th>
						</tr>
					</thead>
					<tbody>
						{#each frequencyTable.rows as row (row.key)}
							<tr>
								<th scope="row" class="name">{@render cell(row.name, row.language)}</th>
								{@render noteCell(frequencyTable, row.noteId, row.name)}
								<td title={row.language}>{languageLabel(row.language)}</td>
								<td>{row.version}</td>
								<td class="licence">{@render cell(row.license, row.language)}</td>
								<td class="attribution">{@render cell(row.attribution, row.language)}</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
			{@render notes(frequencyTable)}
			{@const localFrequency = localNames(frequencyPacks)}
			{#if localFrequency}<p class="notice local">{t('sources.local.note', { names: localFrequency })}</p>{/if}
		{/if}

		<p class="notice">
			{t('sources.frequency.notice')}
		</p>
	</Section>

	{#if sentencesError}
		<Section title={t('sources.sentences.title')} headingId="sources-sentences">
			<p class="error" role="alert">{sentencesError}</p>
			<Button onclick={loadSentences}>{t('sources.retry')}</Button>
		</Section>
	{:else if sentencePacks.length > 0}
		<Section title={t('sources.sentences.title')} headingId="sources-sentences">
			<!-- svelte-ignore a11y_no_noninteractive_tabindex (a scrollable region is keyboard reachable, WCAG 2.1.1) -->
			<div class="ui-table-scroll" tabindex="0" role="region" aria-labelledby="sources-sentences">
				<table class="ui-table" aria-labelledby="sources-sentences">
					<thead>
						<tr>
							<th scope="col">{t('sources.col.name')}</th>
							{@render noteHeader(sentencesTable)}
							<th scope="col">{t('sources.col.language')}</th>
							<th scope="col">{t('sources.col.version')}</th>
							<th scope="col">{t('sources.license')}</th>
							<th scope="col">{t('sources.attribution')}</th>
						</tr>
					</thead>
					<tbody>
						{#each sentencesTable.rows as row (row.key)}
							<tr>
								<th scope="row" class="name">{@render cell(row.name, row.language)}</th>
								{@render noteCell(sentencesTable, row.noteId, row.name)}
								<td title={row.language}>{languageLabel(row.language)}</td>
								<td>{row.version}</td>
								<td class="licence">{@render cell(row.license, row.language)}</td>
								<td class="attribution">{@render cell(row.attribution, row.language)}</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
			{@render notes(sentencesTable)}
		</Section>
	{/if}

	{#if components.show}
		<Section title={t('sources.components.title')} headingId="sources-components">
			{#if componentsError}
				<p class="error" role="alert">{componentsError}</p>
				<Button onclick={loadComponents}>{t('sources.retry')}</Button>
			{:else}
				<!-- svelte-ignore a11y_no_noninteractive_tabindex (a scrollable region is keyboard reachable, WCAG 2.1.1) -->
				<div class="ui-table-scroll" tabindex="0" role="region" aria-labelledby="sources-components">
					<table class="ui-table" aria-labelledby="sources-components">
						<thead>
							<tr>
								<th scope="col">{t('sources.col.name')}</th>
								{@render noteHeader(components.table)}
								<th scope="col">{t('sources.col.language')}</th>
								<th scope="col">{t('sources.col.version')}</th>
								<th scope="col">{t('sources.license')}</th>
								<th scope="col">{t('sources.attribution')}</th>
							</tr>
						</thead>
						<tbody>
							{#each components.table.rows as row (row.key)}
								<tr>
									<th scope="row" class="name">{@render cell(row.name, row.language)}</th>
									{@render noteCell(components.table, row.noteId, row.name)}
									<td title={row.language}>{languageLabel(row.language)}</td>
									<td>{row.version}</td>
									<td class="licence">{@render cell(row.license, row.language)}</td>
									<td class="attribution">{@render cell(row.attribution, row.language)}</td>
								</tr>
							{/each}
						</tbody>
					</table>
				</div>
				{@render notes(components.table)}
			{/if}
			<p class="notice">
				{t('sources.components.notice')}
			</p>
		</Section>
	{/if}

	{#if origins.show}
		<Section title={t('sources.origins.title')} headingId="sources-origins">
			{#if originsError}
				<p class="error" role="alert">{originsError}</p>
				<Button onclick={loadOrigins}>{t('sources.retry')}</Button>
			{:else}
				<!-- svelte-ignore a11y_no_noninteractive_tabindex (a scrollable region is keyboard reachable, WCAG 2.1.1) -->
				<div class="ui-table-scroll" tabindex="0" role="region" aria-labelledby="sources-origins">
					<table class="ui-table" aria-labelledby="sources-origins">
						<thead>
							<tr>
								<th scope="col">{t('sources.col.name')}</th>
								{@render noteHeader(origins.table)}
								<th scope="col">{t('sources.col.language')}</th>
								<th scope="col">{t('sources.col.version')}</th>
								<th scope="col">{t('sources.license')}</th>
								<th scope="col">{t('sources.attribution')}</th>
							</tr>
						</thead>
						<tbody>
							{#each origins.table.rows as row (row.key)}
								<tr>
									<th scope="row" class="name">{@render cell(row.name, row.language)}</th>
									{@render noteCell(origins.table, row.noteId, row.name)}
									<td title={row.language}>{languageLabel(row.language)}</td>
									<td>{row.version}</td>
									<td class="licence">{@render cell(row.license, row.language)}</td>
									<td class="attribution">{@render cell(row.attribution, row.language)}</td>
								</tr>
							{/each}
						</tbody>
					</table>
				</div>
				{@render notes(origins.table)}
			{/if}
			<p class="notice">
				{t('sources.origins.notice')}
			</p>
		</Section>
	{/if}

	{#if pitch.show}
		<Section title={t('sources.pitch.title')} headingId="sources-pitch">
			{#if pitchError}
				<p class="error" role="alert">{pitchError}</p>
				<Button onclick={loadPitch}>{t('sources.retry')}</Button>
			{:else}
				<!-- svelte-ignore a11y_no_noninteractive_tabindex (a scrollable region is keyboard reachable, WCAG 2.1.1) -->
				<div class="ui-table-scroll" tabindex="0" role="region" aria-labelledby="sources-pitch">
					<table class="ui-table" aria-labelledby="sources-pitch">
						<thead>
							<tr>
								<th scope="col">{t('sources.col.name')}</th>
								{@render noteHeader(pitch.table)}
								<th scope="col">{t('sources.col.language')}</th>
								<th scope="col">{t('sources.col.version')}</th>
								<th scope="col">{t('sources.license')}</th>
								<th scope="col">{t('sources.attribution')}</th>
							</tr>
						</thead>
						<tbody>
							{#each pitch.table.rows as row (row.key)}
								<tr>
									<th scope="row" class="name">{@render cell(row.name, row.language)}</th>
									{@render noteCell(pitch.table, row.noteId, row.name)}
									<td title={row.language}>{languageLabel(row.language)}</td>
									<td>{row.version}</td>
									<td class="licence">{@render cell(row.license, row.language)}</td>
									<td class="attribution">{@render cell(row.attribution, row.language)}</td>
								</tr>
							{/each}
						</tbody>
					</table>
				</div>
				{@render notes(pitch.table)}
			{/if}
		</Section>
	{/if}

	{#if lemmaRules.show}
		<Section title={t('sources.lemma.title')} headingId="sources-lemma">
			{#if lemmaError}
				<p class="error" role="alert">{lemmaError}</p>
				<Button onclick={loadLemma}>{t('sources.retry')}</Button>
			{:else}
				<!-- svelte-ignore a11y_no_noninteractive_tabindex (a scrollable region is keyboard reachable, WCAG 2.1.1) -->
				<div class="ui-table-scroll" tabindex="0" role="region" aria-labelledby="sources-lemma">
					<table class="ui-table" aria-labelledby="sources-lemma">
						<thead>
							<tr>
								<th scope="col">{t('sources.col.name')}</th>
								{@render noteHeader(lemmaRules.table)}
								<th scope="col">{t('sources.col.language')}</th>
								<th scope="col">{t('sources.col.version')}</th>
								<th scope="col">{t('sources.license')}</th>
								<th scope="col">{t('sources.attribution')}</th>
							</tr>
						</thead>
						<tbody>
							{#each lemmaRules.table.rows as row (row.key)}
								<tr>
									<th scope="row" class="name">{@render cell(row.name, row.language)}</th>
									{@render noteCell(lemmaRules.table, row.noteId, row.name)}
									<td title={row.language}>{languageLabel(row.language)}</td>
									<td>{row.version}</td>
									<td class="licence">{@render cell(row.license, row.language)}</td>
									<td class="attribution">{@render cell(row.attribution, row.language)}</td>
								</tr>
							{/each}
						</tbody>
					</table>
				</div>
				{@render notes(lemmaRules.table)}
			{/if}
			<p class="notice">
				{t('sources.lemma.notice')}
			</p>
		</Section>
	{/if}

	{#if themes.show}
		<Section title={t('sources.themes.title')} headingId="sources-themes">
			{#if themesError}
				<p class="error" role="alert">{themesError}</p>
				<Button onclick={loadThemes}>{t('sources.retry')}</Button>
			{:else}
				<!-- svelte-ignore a11y_no_noninteractive_tabindex (a scrollable region is keyboard reachable, WCAG 2.1.1) -->
				<div class="ui-table-scroll" tabindex="0" role="region" aria-labelledby="sources-themes">
					<table class="ui-table" aria-labelledby="sources-themes">
						<thead>
							<tr>
								<th scope="col">{t('sources.col.name')}</th>
								{@render noteHeader(themes.table)}
								<th scope="col">{t('sources.themes.colThemes')}</th>
								<th scope="col">{t('sources.themes.colOrigin')}</th>
								<th scope="col">{t('sources.col.version')}</th>
								<th scope="col">{t('sources.license')}</th>
								<th scope="col">{t('sources.attribution')}</th>
							</tr>
						</thead>
						<tbody>
							{#each themes.table.rows as row (row.key)}
								<tr>
									<th scope="row" class="name">{@render cell(row.name, row.language)}</th>
									{@render noteCell(themes.table, row.noteId, row.name)}
									<td>{themes.themeNames[row.key]}</td>
									<td>{themes.builtin[row.key] ? t('sources.themes.builtin') : t('sources.themes.installed')}</td>
									<td>{row.version}</td>
									<td class="licence">{@render cell(row.license, row.language)}</td>
									<td class="attribution">{@render cell(row.attribution, row.language)}</td>
								</tr>
							{/each}
						</tbody>
					</table>
				</div>
				{@render notes(themes.table)}
				{#each themes.licenseTexts as licence (licence.key)}
					<details class="licence-text">
						<summary>{licence.label}</summary>
						<pre>{licence.text}</pre>
					</details>
				{/each}
			{/if}
			<p class="notice">
				{t('sources.themes.notice')}
			</p>
		</Section>
	{/if}

	{#if strokes.show}
		<Section title={t('sources.strokes.title')} headingId="sources-strokes">
			{#if strokesError}
				<p class="error" role="alert">{strokesError}</p>
				<Button onclick={loadStrokes}>{t('sources.retry')}</Button>
			{:else}
				<!-- svelte-ignore a11y_no_noninteractive_tabindex (a scrollable region is keyboard reachable, WCAG 2.1.1) -->
				<div class="ui-table-scroll" tabindex="0" role="region" aria-labelledby="sources-strokes">
					<table class="ui-table" aria-labelledby="sources-strokes">
						<thead>
							<tr>
								<th scope="col">{t('sources.col.name')}</th>
								{@render noteHeader(strokes.table)}
								<th scope="col">{t('sources.col.language')}</th>
								<th scope="col">{t('sources.col.version')}</th>
								<th scope="col">{t('sources.license')}</th>
								<th scope="col">{t('sources.attribution')}</th>
							</tr>
						</thead>
						<tbody>
							{#each strokes.table.rows as row (row.key)}
								<tr>
									<th scope="row" class="name">{@render cell(row.name, row.language)}</th>
									{@render noteCell(strokes.table, row.noteId, row.name)}
									<td title={row.language}>{languageLabel(row.language)}</td>
									<td>{row.version}</td>
									<td class="licence">
										{#if strokes.licenseHref[row.key]}
											<a href={strokes.licenseHref[row.key]} data-sveltekit-reload>{row.license}</a>
										{:else}
											{@render cell(row.license, row.language)}
										{/if}
									</td>
									<td class="attribution">{@render cell(row.attribution, row.language)}</td>
								</tr>
							{/each}
						</tbody>
					</table>
				</div>
				{@render notes(strokes.table)}
			{/if}
			<p class="notice">
				{t('sources.strokes.notice')}
			</p>
		</Section>
	{/if}

	{#if images.show}
		<Section title={t('sources.images.title')} headingId="sources-images">
			{#if imagesError}
				<p class="error" role="alert">{imagesError}</p>
				<Button onclick={loadImages}>{t('sources.retry')}</Button>
			{:else}
				<!-- svelte-ignore a11y_no_noninteractive_tabindex (a scrollable region is keyboard reachable, WCAG 2.1.1) -->
				<div class="ui-table-scroll" tabindex="0" role="region" aria-labelledby="sources-images">
					<table class="ui-table" aria-labelledby="sources-images">
						<thead>
							<tr>
								<th scope="col">{t('sources.col.name')}</th>
								{@render noteHeader(images.table)}
								<th scope="col">{t('sources.col.language')}</th>
								<th scope="col">{t('sources.col.version')}</th>
								<th scope="col">{t('sources.license')}</th>
								<th scope="col">{t('sources.attribution')}</th>
							</tr>
						</thead>
						<tbody>
							{#each images.table.rows as row (row.key)}
								<tr>
									<th scope="row" class="name">{@render cell(row.name, row.language)}</th>
									{@render noteCell(images.table, row.noteId, row.name)}
									<td title={(images.languages[row.key] ?? []).join(', ')}>{(images.languages[row.key] ?? []).map((code) => languageLabel(code)).join(', ')}</td>
									<td>{row.version}</td>
									<td class="licence">
										{#if images.licenseHref[row.key]}
											<a href={images.licenseHref[row.key]} rel="noopener">{row.license}</a>
										{:else}
											{@render cell(row.license, row.language)}
										{/if}
									</td>
									<td class="attribution">{@render cell(row.attribution, row.language)}</td>
								</tr>
							{/each}
						</tbody>
					</table>
				</div>
				{@render notes(images.table)}
			{/if}
			<p class="notice">
				{t('sources.images.notice')}
			</p>
		</Section>
	{/if}

	{#if fonts.show}
		<Section title={t('sources.fonts.title')} headingId="sources-fonts">
			{#if fontsError}
				<p class="error" role="alert">{fontsError}</p>
				<Button onclick={loadFonts}>{t('sources.retry')}</Button>
			{:else}
				<!-- svelte-ignore a11y_no_noninteractive_tabindex (a scrollable region is keyboard reachable, WCAG 2.1.1) -->
				<div class="ui-table-scroll" tabindex="0" role="region" aria-labelledby="sources-fonts">
					<table class="ui-table" aria-labelledby="sources-fonts">
						<thead>
							<tr>
								<th scope="col">{t('sources.col.name')}</th>
								{@render noteHeader(fonts.table)}
								<th scope="col">{t('sources.col.language')}</th>
								<th scope="col">{t('sources.col.version')}</th>
								<th scope="col">{t('sources.license')}</th>
								<th scope="col">{t('sources.attribution')}</th>
							</tr>
						</thead>
						<tbody>
							{#each fonts.table.rows as row (row.key)}
								<tr>
									<th scope="row" class="name">{@render cell(row.name, row.language)}</th>
									{@render noteCell(fonts.table, row.noteId, row.name)}
									<td title={row.language}>{languageLabel(row.language)}</td>
									<td>{row.version}</td>
									<td class="licence">
										{#if fonts.licenseHref[row.key]}
											<a href={fonts.licenseHref[row.key]} rel="noreferrer">{row.license}</a>
										{:else}
											{@render cell(row.license, row.language)}
										{/if}
									</td>
									<td class="attribution">{@render cell(row.attribution, row.language)}</td>
								</tr>
							{/each}
						</tbody>
					</table>
				</div>
				{#each fonts.modified as line, i (i)}
					<p>{line}</p>
				{/each}
				{@render notes(fonts.table)}
			{/if}
			<p class="notice">
				{t('sources.fonts.notice')}
			</p>
			{#if fonts.latinPacks}<p class="notice">{t('sources.fonts.readingNotice')}</p>{/if}
		</Section>
	{/if}

	{#if audio}
		<Section title={t('sources.audio.title')} headingId="sources-audio">

			<!-- svelte-ignore a11y_no_noninteractive_tabindex (a scrollable region is keyboard reachable, WCAG 2.1.1) -->
			<div class="ui-table-scroll" tabindex="0" role="region" aria-labelledby="sources-audio">
				<table class="ui-table" aria-labelledby="sources-audio">
					<thead>
						<tr>
							<th scope="col">{t('sources.col.name')}</th>
							{@render noteHeader(audio.table)}
							<th scope="col">{t('sources.col.language')}</th>
							<th scope="col">{t('sources.col.version')}</th>
							<th scope="col">{t('sources.license')}</th>
							<th scope="col">{t('sources.attribution')}</th>
							<th scope="col">{t('sources.col.credits')}</th>
						</tr>
					</thead>
					<tbody>
						{#each audio.table.rows as row (row.key)}
							<tr>
								<th scope="row" class="name">{@render cell(row.name, row.language)}</th>
								{@render noteCell(audio.table, row.noteId, row.name)}
								<td title={row.language}>{languageLabel(row.language)}</td>
								<td>{row.version}</td>
								<td class="licence">
									{#if audio.licenseHref[row.key]}
										<a href={audio.licenseHref[row.key]} rel="noopener">{row.license}</a>
									{:else}
										{@render cell(row.license, row.language)}
									{/if}
								</td>
								<td class="attribution">{@render cell(row.attribution, row.language)}</td>
								<td>
									{#each audio.creditsPages[row.key] ?? [] as link (link.href)}
										<a href={link.href}>{link.label}</a>{' '}
									{/each}
								</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
			{@render notes(audio.table)}

			<p class="notice">
				<Msg key="sources.audio.notice">{#snippet code(text: string)}<code>{text}</code>{/snippet}</Msg>
			</p>
			<!-- AI voices (#301) are marked as AI, as AI-written text is. -->
			<p class="notice">{t('sources.audio.aiVoice')}</p>
		</Section>
	{:else if audioError}
		<p class="error" role="alert">{audioError}</p>
	{/if}

	<Section title={t('sources.speech.title')} headingId="sources-speech">
		<p class="notice">{t('sources.speech.lede')}</p>
		{#if speechError}
			<p class="error" role="alert">{speechError}</p>
			<Button onclick={loadSpeech}>{t('sources.retry')}</Button>
		{:else if speech.offered}
			<!-- svelte-ignore a11y_no_noninteractive_tabindex (a scrollable region is keyboard reachable, WCAG 2.1.1) -->
			<div class="ui-table-scroll" tabindex="0" role="region" aria-labelledby="sources-speech">
				<table class="ui-table" aria-labelledby="sources-speech">
					<thead>
						<tr>
							<th scope="col">{t('sources.col.name')}</th>
							<th scope="col">{t('sources.col.language')}</th>
							<th scope="col">{t('sources.col.version')}</th>
							<th scope="col">{t('sources.license')}</th>
							<th scope="col">{t('sources.attribution')}</th>
						</tr>
					</thead>
					<tbody>
						{#each speech.table.rows as row (row.key)}
							<tr>
								<th scope="row" class="name">{@render cell(row.name, row.language)}</th>
								<td title={row.language}>{languageLabel(row.language)}</td>
								<td>{row.version}</td>
								<td class="licence">{@render cell(row.license, row.language)}</td>
								<td class="attribution">{@render cell(row.attribution, row.language)}</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
		{:else}
			{#if !speechSignedIn}<p>{t('sources.speech.signedOut')}</p>{:else if speechStatus !== null}<p>{t('sources.speech.none')}</p>{/if}
		{/if}
		<h3 class="feature-name" id="sources-speech-credits">{t('sources.speech.engine.title')}</h3>
		<ul class="credits" aria-labelledby="sources-speech-credits">
			{#each speech.credits as view (view.name)}
				{@render credit(view, 'h4')}
			{/each}
		</ul>
	</Section>

	<Section title={t('sources.levels.title')} headingId="sources-levels">

		{#if schemesLoading}
			<p>{t('sources.levels.loading')}</p>
		{:else if schemesError}
			<p class="error" role="alert">{schemesError}</p>
			<Button onclick={loadSchemes}>{t('sources.retry')}</Button>
		{:else if schemes.length === 0}
			<p>{t('sources.levels.none')}</p>
		{:else}
			<!-- svelte-ignore a11y_no_noninteractive_tabindex (a scrollable region is keyboard reachable, WCAG 2.1.1) -->
			<div class="ui-table-scroll" tabindex="0" role="region" aria-labelledby="sources-levels">
				<table class="ui-table" aria-labelledby="sources-levels">
					<thead>
						<tr>
							<th scope="col">{t('sources.col.name')}</th>
							{@render noteHeader(levelTable)}
							<th scope="col">{t('sources.col.language')}</th>
							<th scope="col">{t('sources.col.version')}</th>
							<th scope="col">{t('sources.license')}</th>
							<th scope="col">{t('sources.attribution')}</th>
						</tr>
					</thead>
					<tbody>
						{#each levelTable.rows as row (row.key)}
							<tr>
								<th scope="row" class="name">{@render cell(row.name, row.language)}</th>
								{@render noteCell(levelTable, row.noteId, row.name)}
								<td title={row.language}>{languageLabel(row.language)}</td>
								<td>{row.version}</td>
								<td class="licence">{@render cell(row.license, row.language)}</td>
								<td class="attribution">{@render cell(row.attribution, row.language)}</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
			{@render notes(levelTable)}
		{/if}

		<p class="notice">
			{t('sources.levels.notice')}
		</p>
	</Section>

	<Section title={t('sources.grammar.title')} headingId="sources-grammar">

		{#if grammarLoading}
			<p>{t('sources.grammar.loading')}</p>
		{:else if grammarError}
			<p class="error" role="alert">{grammarError}</p>
			<Button onclick={loadGrammar}>{t('sources.retry')}</Button>
		{:else if grammarPacks.length === 0}
			<p>{t('sources.grammar.none')}</p>
		{:else}
			<!-- svelte-ignore a11y_no_noninteractive_tabindex (a scrollable region is keyboard reachable, WCAG 2.1.1) -->
			<div class="ui-table-scroll" tabindex="0" role="region" aria-labelledby="sources-grammar">
				<table class="ui-table" aria-labelledby="sources-grammar">
					<thead>
						<tr>
							<th scope="col">{t('sources.col.name')}</th>
							{@render noteHeader(grammarTable)}
							<th scope="col">{t('sources.col.language')}</th>
							<th scope="col">{t('sources.col.version')}</th>
							<th scope="col">{t('sources.license')}</th>
							<th scope="col">{t('sources.attribution')}</th>
						</tr>
					</thead>
					<tbody>
						{#each grammarTable.rows as row (row.key)}
							<tr>
								<th scope="row" class="name">{@render cell(row.name, row.language)}</th>
								{@render noteCell(grammarTable, row.noteId, row.name)}
								<td title={row.language}>{languageLabel(row.language)}</td>
								<td>{row.version}</td>
								<td class="licence">{@render cell(row.license, row.language)}</td>
								<td class="attribution">{@render cell(row.attribution, row.language)}</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
			{@render notes(grammarTable)}
		{/if}

		<p class="notice">
			{t('sources.grammar.notice')}
		</p>
	</Section>

	{#if features.length > 0}
		<Section title={t('sources.features.title')} headingId="sources-features">
			<p class="lede">{t('sources.features.lede')}</p>
			{#each features as feature (feature.id)}
				<h3 class="feature-name">{feature.name}</h3>
				<ul class="credits" aria-label={t('sources.features.sources', { name: feature.name })}>
					{#each feature.credits as view (view.name)}
						{@render credit(view, 'h4')}
					{/each}
				</ul>
			{/each}
		</Section>
	{/if}

	<Section title={t('sources.core.title')} headingId="sources-core">
		<ul class="credits" aria-labelledby="sources-core">
			{#each coreViews as view (view.name)}
				{@render credit(view, 'h3')}
			{/each}
		</ul>
	</Section>

	<Section title={t('sources.more.title')}>
		<p>
			<Msg key="sources.more.text">{#snippet code(text: string)}<code>{text}</code>{/snippet}</Msg>
		</p>
	</Section>
</div>

<style>
	/* Sections keep today's order and ids; the hairline separates them. */
	.lede {
		margin-top: 0;
		color: var(--readable-muted);
	}

	.hint {
		color: var(--readable-muted);
	}

	.visually-hidden {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip-path: inset(50%);
		white-space: nowrap;
	}

	/* A wide table scrolls inside its own named region; no box (#106).
	   The row header keeps the cells' size and colour, not the column
	   header's label style, and wraps between words like the other cells.
	   It keeps room for about twenty characters a line, so a long pack name
	   takes two or three lines instead of five, and the minimums together
	   still fit the content column; on a phone the table scrolls inside its
	   region. */
	.name {
		min-inline-size: 12em;
		font-size: inherit;
		font-weight: var(--weight-strong);
		color: inherit;
	}

	/* A licence name ("Unicode License v3", "CC BY-SA 4.0") gets room for one
	   line; a longer licence wraps between words. */
	.licence {
		min-inline-size: 9em;
	}

	/* A long attribution wraps, URLs included, instead of widening the table
	   past the content column; the full text stays. */
	.attribution {
		min-inline-size: 10em;
		overflow-wrap: anywhere;
	}

	.note-cell {
		font-size: 0.85rem;
		white-space: nowrap;
	}

	.notice {
		margin: 0.9rem 0 0;
		font-size: 0.9rem;
		color: var(--readable-muted);
	}

	.notes-heading {
		margin: 1.2rem 0 0.4rem;
		font-size: 1rem;
	}

	.notes {
		margin: 0;
		font-size: 0.9rem;
	}

	.notes dt {
		font-weight: 600;
		margin-top: 0.8rem;
		scroll-margin-top: 4rem;
	}

	.notes dt:first-child {
		margin-top: 0;
	}

	.notes dt:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}

	.notes dd {
		margin: 0.2rem 0 0;
		padding-inline-start: var(--space-3);
		border-inline-start: 1px solid var(--hair);
	}

	.notes dd :global(p),
	.credit-notice :global(p) {
		margin: 0.4rem 0 0;
		overflow-wrap: anywhere;
	}

	.notes dd :global(p:first-child),
	.credit-notice :global(p:first-child) {
		margin-top: 0;
	}

	.feature-name {
		margin: 1.4rem 0 0.4rem;
	}

	.credits {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		gap: 0.8rem;
	}

	/* Credits are hairline rows, not a table and not a box (#106). */
	.credit {
		padding-block: var(--space-3);
		font-size: var(--font-size-s);
	}

	.credit + .credit {
		border-top: 1px solid var(--hair);
	}

	.credit-name {
		margin: 0 0 0.3rem;
		font-size: 1rem;
	}

	.facts {
		display: grid;
		grid-template-columns: max-content 1fr;
		gap: 0.15rem 0.7rem;
		margin: 0 0 0.4rem;
		font-size: 0.9rem;
	}

	.facts dt {
		color: var(--readable-muted);
	}

	.facts dd {
		margin: 0;
		overflow-wrap: anywhere;
	}

	.license-texts {
		margin: 0.4rem 0 0;
		font-size: 0.9rem;
	}

	.licence-text {
		margin: 0.4rem 0 0;
		font-size: 0.9rem;
	}

	.licence-text pre {
		box-sizing: border-box;
		max-width: 100%;
		/* break-spaces: a run of spaces may wrap too, also with the widest word spacing (#234). */
		white-space: break-spaces;
		overflow-wrap: anywhere;
		font-size: 0.8rem;
	}

	.error {
		margin: 0 0 0.6rem;
		color: var(--readable-bad);
		font-weight: 600;
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}

	/* Text links stay recognisable without colour (#106): accent text and an
	   underline; forced colours keep the underline and the system link colour. */
	a {
		color: var(--reading-accent);
		text-decoration: underline;
		text-underline-offset: 0.15em;
	}

	summary {
		cursor: pointer;
	}

	@media (forced-colors: active) {
		a {
			color: LinkText;
		}
		.notes dt:focus-visible {
			outline-color: Highlight;
		}
	}
</style>
