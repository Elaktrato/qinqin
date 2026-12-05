// The reader's widget. The reader is a core feature at /reader
// (lib/features); the text sources it fetches from and the conversion
// library it bundles are core credits (lib/sources/coreCredits.ts).
import { t } from '#lib/i18n/index.ts';
import type { FeatureDef } from '#lib/features/index.ts';
import ReadingTimeWidget from '#lib/widgets/ReadingTimeWidget.svelte';
import ReadNextWidget from './readNext/ReadNextWidget.svelte';
import { wordCountsSupported } from './wordsPanel';

export const readerDef: FeatureDef = {
	widgets: [
		{
			id: 'reading-time',
			get title() {
				return t('reader.widget.title');
			},
			get description() {
				return t('reader.widget.description');
			},
			owner: 'reader',
			size: 'normal',
			surfaces: ['stats', 'home'],
			component: ReadingTimeWidget
		},
		{
			// Optional (#183): not in the default layout.
			id: 'read-next',
			get title() {
				return t('reader.readNext.widget.title');
			},
			get description() {
				return t('reader.readNext.widget.description');
			},
			owner: 'reader',
			size: 'normal',
			appliesTo: wordCountsSupported,
			surfaces: ['home'],
			component: ReadNextWidget
		}
	]
};
