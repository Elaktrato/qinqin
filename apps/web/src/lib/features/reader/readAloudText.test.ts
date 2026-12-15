import { afterEach, describe, expect, it } from 'vitest';
import { installCatalogue, resetCatalogue } from '#lib/i18n/index.ts';
import ja from '#lib/i18n/messages/ja/index.ts';
import { problemText } from './readAloudText';

afterEach(resetCatalogue);

describe('problemText (#232)', () => {
	it('joins the no-voice sentences with a space in English', () => {
		expect(problemText('missing', 'Japanese')).toBe(
			'There’s no Japanese voice on this device, so the text can’t be read aloud. Install one in the device’s text-to-speech settings, then try again.'
		);
	});

	it('joins them without a space after 。 in Japanese (joinSentences)', () => {
		installCatalogue('ja', ja);
		const text = problemText('missing', '日本語');
		expect(text).toContain('。端末の');
		expect(text).not.toMatch(/。\s/);
	});
});
