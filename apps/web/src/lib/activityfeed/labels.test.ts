import { describe, expect, it } from 'vitest';
import en from '#lib/i18n/messages/en/index.ts';
import de from '#lib/i18n/messages/de/index.ts';
import ja from '#lib/i18n/messages/ja/index.ts';
import zhHans from '#lib/i18n/messages/zh-Hans/index.ts';
import es from '#lib/i18n/messages/es/index.ts';
import hr from '#lib/i18n/messages/hr/index.ts';
import ko from '#lib/i18n/messages/ko/index.ts';
import lt from '#lib/i18n/messages/lt/index.ts';
import ms from '#lib/i18n/messages/ms/index.ts';

// The group page shows the group settings form and the feed's "Your sharing" form together:
// two submit buttons with the same name are ambiguous for screen readers (and for e2e locators).
describe('group page button names', () => {
	for (const [lang, m] of Object.entries({ en, de, ja, 'zh-Hans': zhHans, es, hr, ko, lt, ms }) as [
		string,
		Record<string, string>
	][]) {
		it(`${lang}: the sharing save button is named apart from the group settings save button`, () => {
			expect(m['groups.feed.mine.save']).toBeTruthy();
			expect(m['groups.feed.mine.save']).not.toBe(m['groups.settings.save']);
		});
	}
});
