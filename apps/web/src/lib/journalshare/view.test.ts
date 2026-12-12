import { describe, expect, it } from 'vitest';
import type { ShareComment } from '#lib/api/journalShare.ts';
import { codePointSpan, noticeLine, placeCorrections } from './view';

const corr = (id: number, quote: string, prefix: string, suffix: string): ShareComment => ({
	id,
	author: { userId: 1, username: 'ana' },
	kind: 'correction',
	text: '',
	replyTo: null,
	annotation: {
		id: `p${id}`,
		quote,
		prefix,
		suffix,
		correction: 'x',
		explanation: '',
		category: '',
		kind: 'mistake'
	},
	status: 'open',
	createdAt: '',
	updatedAt: ''
});

describe('codePointSpan', () => {
	it('finds the quote after the selection hint, in code points', () => {
		const text = '😀 habe … habe';
		expect(codePointSpan(text, 'habe')).toEqual({ start: 2, end: 6 });
		expect(codePointSpan(text, 'habe', text.lastIndexOf('habe'))).toEqual({ start: 9, end: 13 });
		expect(codePointSpan(text, '  ')).toBeNull();
		expect(codePointSpan(text, 'nope')).toBeNull();
	});
});

describe('placeCorrections', () => {
	it('places corrections, keeps overlapping ones and lost quotes in the list', () => {
		const text = 'Ich habe gestern ins Kino gegangen.';
		const a = corr(1, 'habe', 'Ich ', ' gestern');
		const b = corr(2, 'habe gestern', 'Ich ', ' ins Kino');
		const c = corr(3, 'Theater', '', '');
		const out = placeCorrections(text, [a, b, c]);
		expect(out.placed.map((p) => p.annotation.id)).toEqual(['p1']);
		expect(out.apart.map((x) => x.id)).toEqual([2, 3]);
	});
});

describe('noticeLine', () => {
	it('words every kind', () => {
		for (const what of ['shared', 'comment', 'correction', 'reply', 'accepted', 'dismissed'] as const) {
			expect(noticeLine({ id: 1, shareId: 2, what, username: 'tom', title: 'Kino', createdAt: '' })).toContain(
				'tom'
			);
		}
	});
});
