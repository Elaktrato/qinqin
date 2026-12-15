// The read text as tappable words (#467): the lines keep the sign's text exactly (no stray spaces between words), a
// matched word is a button that opens the lookup, the rest is plain text, and a failed segmentation still shows the
// text. The segmenter is mocked; the popups are left out.
import { render, screen } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { SegmentMatch } from '#lib/api/types.ts';
import { t } from '#lib/i18n/index.ts';
import { testContext } from '#lib/testing/context.ts';

vi.mock('#lib/api/segment.ts', () => ({ segmentBatch: vi.fn() }));
vi.mock('#lib/features/reader/PopupStackView.svelte', () => ({ default: () => ({}) }));
const opened = vi.hoisted(() => [] as [number, number][]);
vi.mock('#lib/features/reader/useLookup.svelte.ts', () => ({
	LookupController: class {
		attach = () => () => undefined;
		listen = () => () => undefined;
		close = () => undefined;
		openAt = async (p: number, offset: number) => void opened.push([p, offset]);
	}
}));

import { segmentBatch } from '#lib/api/segment.ts';
import PhotoWords from './PhotoWords.svelte';

const match = (surface: string, start: number): SegmentMatch => ({
	surface,
	start,
	end: start + surface.length,
	lemma: surface,
	reason: '',
	entries: [{ id: start + 1, kind: 'word' }]
});

afterEach(() => {
	opened.length = 0;
	vi.mocked(segmentBatch).mockReset();
});

function show(text: string) {
	return render(PhotoWords, { props: { text, language: 'ja', workspaceId: 3 }, context: testContext().context });
}

describe('PhotoWords', () => {
	it('shows each line as the photo has it, its words as buttons that open the lookup', async () => {
		vi.mocked(segmentBatch).mockResolvedValue([match('東京駅', 0), match('出口', 4), match('こちら', 7)]);
		show('東京駅\n出口はこちら');
		await screen.findByText(t('search.photo.tapWord'));
		const group = screen.getByRole('group', { name: t('search.photo.wordsLabel') });
		const lines = [...group.querySelectorAll('p')].map((p) => p.textContent);
		expect(lines).toEqual(['東京駅', '出口はこちら']);
		const words = screen.getAllByRole('button').map((b) => b.textContent);
		expect(words).toEqual(['東京駅', '出口', 'こちら']);
		screen.getByRole('button', { name: 'こちら' }).click();
		expect(opened).toEqual([[1, 3]]);
	});

	it('shows the text as read when the words cannot be found', async () => {
		vi.mocked(segmentBatch).mockRejectedValue(new TypeError('Failed to fetch'));
		show('出口');
		await screen.findByText(t('search.photo.wordsFailed'));
		expect(screen.queryAllByRole('button')).toEqual([]);
		expect(screen.getByRole('group', { name: t('search.photo.wordsLabel') }).textContent).toBe('出口');
	});
});
