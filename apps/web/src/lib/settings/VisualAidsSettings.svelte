<script lang="ts">
	import { errorText } from '#lib/api/apiErrors.ts';
	import { t } from '#lib/i18n/index.ts';
	import { useSession } from '#lib/context/context.ts';
	import { readingLang, studyLang } from '#lib/i18n/lang.ts';
	import GrammarDiagram from '#lib/aids/GrammarDiagram.svelte';
	import PitchAccentLine from '#lib/aids/PitchAccentLine.svelte';
	import type { ReadingPitch } from '#lib/pitch/answer.ts';
	import ToneText from '#lib/aids/ToneText.svelte';
	import GenderWord from '#lib/aids/GenderWord.svelte';
	import { useVisualAids } from '#lib/aids/useAids.ts';
	import type { DiagramPart } from '#lib/aids/diagrams.ts';
	import WordMap from '#lib/aids/WordMap.svelte';
	import type { MapBranch } from '#lib/aids/wordMap.ts';
	import { aidsFor, readVisualAids, visualAidPatch, type AidKey } from '#lib/aids/visualAids.ts';
	import Section from '#lib/ui/Section.svelte';

	// Settings > Study > Visual aids (#212, #276, #281, #429): one switch per aid, with a preview. Stored in the workspace's
	// settings (synced and part of a backup); the rules are in lib/aids/visualAids.ts.
	const session = useSession();
	const workspace = $derived(session.workspaces.current);
	const aids = $derived(readVisualAids(workspace?.settings));
	// Only the aids that can show something in the workspace's language (a Japanese workspace has no tone colours).
	const shown = $derived(aidsFor(workspace?.language));
	let pending = $state<Partial<Record<AidKey, boolean>>>({});
	let error = $state('');

	const LABELS: Record<AidKey, string> = {
		pictures: t('settings.aids.pictures'),
		toneColors: t('settings.aids.toneColors'),
		toneContour: t('settings.aids.toneContour'),
		anatomy: t('settings.aids.anatomy'),
		grammarDiagrams: t('settings.aids.grammarDiagrams'),
		wordMaps: t('settings.aids.wordMaps'),
		pitchAccent: t('settings.aids.pitchAccent'),
		genderColors: t('settings.aids.genderColors'),
		caseColors: t('settings.aids.caseColors')
	};
	const NOTES: Record<AidKey, string> = {
		pictures: t('settings.aids.picturesNote'),
		toneColors: t('settings.aids.toneColorsNote'),
		toneContour: t('settings.aids.toneContourNote'),
		anatomy: t('settings.aids.anatomyNote'),
		grammarDiagrams: t('settings.aids.grammarDiagramsNote'),
		wordMaps: t('settings.aids.wordMapsNote'),
		pitchAccent: t('settings.aids.pitchAccentNote'),
		genderColors: t('settings.aids.genderColorsNote'),
		caseColors: t('settings.aids.caseColorsNote')
	};

	// The case-colour preview: der Mann in its four cases, drawn whatever the switch says.
	const view = useVisualAids();
	const PREVIEW_CASES = [
		{ name: () => t('entry.inflection.case.nominative'), form: 'der Mann', key: 'nominative' },
		{ name: () => t('entry.inflection.case.genitive'), form: 'des Mannes', key: 'genitive' },
		{ name: () => t('entry.inflection.case.dative'), form: 'dem Mann', key: 'dative' },
		{ name: () => t('entry.inflection.case.accusative'), form: 'den Mann', key: 'accusative' }
	] as const;

	// The diagram preview: a first-level sentence (zh-grammar, hsk1-modal-verbs-3).
	const PREVIEW_DIAGRAM: DiagramPart[] = [
		{ text: '我', role: 'subject' },
		{ text: '想', role: 'auxiliary' },
		{ text: '去', role: 'predicate' },
		{ text: '中国', role: 'object' }
	];

	// The word-map preview: a few words around 好, drawn whatever the switch says.
	const PREVIEW_MAP: MapBranch[] = [
		{
			kind: 'compounds',
			groups: [
				{
					char: '好',
					words: [
						{ text: '你好', gloss: 'hello' },
						{ text: '好人', gloss: 'good person' }
					]
				}
			]
		},
		{ kind: 'opposites', groups: [{ char: null, words: [{ text: '坏', gloss: 'bad' }] }] }
	];

	// The pitch-accent preview (#281): はし with the drop at its end (odaka) beside さくら, whose line runs on to the
	// particle (heiban); drawn whatever the switch says, without a credit (no pack's data).
	const PREVIEW_SOURCE = { packId: 'preview', name: '', license: '' };
	const PREVIEW_PITCH: ReadingPitch[] = [
		{
			reading: 'はし',
			morae: ['は', 'し'],
			accents: [{ downstep: 2, kind: 'odaka', pattern: 'LHL' }],
			source: PREVIEW_SOURCE
		},
		{
			reading: 'さくら',
			morae: ['さ', 'く', 'ら'],
			accents: [{ downstep: 0, kind: 'heiban', pattern: 'LHHH' }],
			source: PREVIEW_SOURCE
		}
	];

	async function change(key: AidKey, on: boolean): Promise<void> {
		if (!workspace) return;
		error = '';
		pending = { ...pending, [key]: on };
		try {
			await session.workspaces.setSettings(workspace.id, visualAidPatch(key, on));
		} catch (err) {
			error = errorText(err, t('settings.saveFailed'));
		} finally {
			pending = { ...pending, [key]: undefined };
		}
	}
</script>

{#if workspace}
	<Section title={t('settings.aids.title')}>
		<p class="note">{t('settings.aids.intro')}</p>
		{#each shown as key (key)}
			<div class="aid" data-aid={key}>
				<label>
					<input
						type="checkbox"
						checked={pending[key] ?? aids[key]}
						onchange={(e) => change(key, e.currentTarget.checked)}
					/>
					{LABELS[key]}
				</label>
				<p class="note">{NOTES[key]}</p>
				{#if key === 'toneColors'}
					<p class="preview" role="group" data-testid="tone-preview" aria-label={t('settings.aids.preview')}>
						<span lang={readingLang('pinyin', 'zh')}>
							<ToneText colors={true} contour={false} value="mā má mǎ mà ma" />
						</span>
					</p>
				{:else if key === 'toneContour'}
					<p
						class="preview"
						role="group"
						data-testid="contour-preview"
						aria-label={t('settings.aids.preview')}
					>
						<span lang={readingLang('pinyin', 'zh')}>
							<ToneText colors={false} contour={true} value="mā má mǎ mà ma" />
						</span>
					</p>
				{:else if key === 'anatomy'}
					<p
						class="preview"
						role="group"
						data-testid="anatomy-preview"
						aria-label={t('settings.aids.preview')}
					>
						<span lang={studyLang('zh')} class="glyph">明</span>
						<span aria-hidden="true">=</span>
						<span lang={studyLang('zh')} class="glyph">日</span>
						{t('settings.aids.anatomySun')}
						<span aria-hidden="true">+</span>
						<span lang={studyLang('zh')} class="glyph">月</span>
						{t('settings.aids.anatomyMoon')}
					</p>
				{:else if key === 'grammarDiagrams'}
					<div
						class="preview"
						role="group"
						data-testid="diagram-preview"
						aria-label={t('settings.aids.preview')}
					>
						<GrammarDiagram
							text="我想去中国。"
							parts={PREVIEW_DIAGRAM}
							lang={studyLang('zh') ?? 'zh'}
							force
						/>
					</div>
				{:else if key === 'pitchAccent'}
					<div
						class="preview"
						role="group"
						data-testid="pitch-preview"
						aria-label={t('settings.aids.preview')}
					>
						<PitchAccentLine readings={PREVIEW_PITCH} credit={false} />
					</div>
				{:else if key === 'genderColors'}
					<p
						class="preview"
						role="group"
						data-testid="gender-preview"
						aria-label={t('settings.aids.preview')}
						lang={studyLang('de')}
					>
						<GenderWord text="der Tisch" gender="der" force />,
						<GenderWord text="die Lampe" gender="die" force />,
						<GenderWord text="das Buch" gender="das" force />
					</p>
				{:else if key === 'caseColors'}
					<p class="preview" role="group" data-testid="case-preview" aria-label={t('settings.aids.preview')}>
						{#each PREVIEW_CASES as c, i (c.key)}{#if i > 0}{' · '}{/if}{c.name()}
							<span lang={studyLang('de')} style:color={view.caseColors?.[c.key]}>{c.form}</span>{/each}
					</p>
				{:else if key === 'wordMaps'}
					<div
						class="preview"
						role="group"
						data-testid="word-map-preview"
						aria-label={t('settings.aids.preview')}
					>
						<WordMap entryId={null} entry={{ written: '好', language: 'zh' }} preview={PREVIEW_MAP} />
					</div>
				{/if}
			</div>
		{/each}
		{#if error}<p class="error" role="alert">{error}</p>{/if}
	</Section>
{/if}

<style>
	.aid {
		margin-bottom: var(--space-2);
	}
	label {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		min-height: var(--hit);
		font-weight: var(--weight-strong);
	}
	.note {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.preview {
		margin: var(--space-1) 0 0;
		padding: var(--space-1) var(--space-2);
		border: 1px solid var(--hair);
		border-radius: var(--radius);
		font-size: 1.25rem;
	}
	.glyph {
		font-family: var(--font-hanzi);
		font-size: 1.5rem;
	}
	.error {
		margin: 0;
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
