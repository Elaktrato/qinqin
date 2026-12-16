import { describe, expect, it, vi } from 'vitest';
import { ApiError } from '#lib/api/client.ts';
import { t } from '#lib/i18n/index.ts';
import { runEntryReview, type ReviewRunDeps } from './reviewRun';
import type { Review } from './types';

function review(createdAt: string): Review {
	return {
		entryId: 'e1',
		textHash: 'h',
		annotations: [],
		overall: { summary: '', strengths: [], focus: [] },
		model: 'm',
		dropped: { notFound: 0, wrongScript: 0, noChange: 0, overlap: 0, empty: 0, tooMany: 0 },
		createdAt
	};
}

function deps(over: Partial<ReviewRunDeps> = {}) {
	const log: string[] = [];
	const d = {
		flush: vi.fn(async () => {
			log.push('flush');
			return true;
		}),
		request: vi.fn(async () => {
			log.push('request');
			return review('2');
		}),
		stored: vi.fn(async () => null as Review | null),
		since: () => {
			log.push('since');
			return '1';
		},
		signal: new AbortController().signal,
		destroyed: () => false,
		current: () => true,
		busy: vi.fn((on: boolean) => log.push(`busy ${on}`)),
		status: vi.fn((s: string) => log.push(`status ${s}`)),
		failure: vi.fn(),
		apply: vi.fn(),
		gone: vi.fn(),
		poll: { sleep: async () => {}, intervalMs: 1, timeoutMs: 3 },
		...over
	};
	return { d, log };
}

describe('runEntryReview', () => {
	it('saves, says it is reviewing and applies the review', async () => {
		const { d, log } = deps();
		await runEntryReview(d);
		expect(d.failure).toHaveBeenCalledWith(null);
		expect(d.apply).toHaveBeenCalledWith(review('2'));
		expect(log).toEqual([
			'status ',
			'flush',
			'busy true',
			`status ${t('journal.editor.reviewing')}`,
			'since',
			'request',
			'busy false'
		]);
	});

	it('a failed save sends nothing and says so', async () => {
		const { d } = deps({ flush: vi.fn(async () => false) });
		await runEntryReview(d);
		expect(d.request).not.toHaveBeenCalled();
		expect(d.busy).not.toHaveBeenCalled();
		expect(d.failure).toHaveBeenLastCalledWith(expect.objectContaining({ text: t('journal.editor.notSent') }));
	});

	it('a review for an entry no longer shown is dropped', async () => {
		const { d } = deps({ current: () => false });
		await runEntryReview(d);
		expect(d.apply).not.toHaveBeenCalled();
	});

	it('a cut answer polls for the stored review newer than the one on screen', async () => {
		const stored = vi.fn().mockResolvedValueOnce(review('1')).mockResolvedValueOnce(review('3'));
		const { d } = deps({ request: vi.fn(async () => Promise.reject(new TypeError('network'))), stored });
		await runEntryReview(d);
		expect(d.status).toHaveBeenCalledWith(t('journal.editor.stillWaiting'));
		expect(d.apply).toHaveBeenCalledWith(review('3'));
		expect(d.failure).toHaveBeenCalledTimes(1);
		expect(d.busy).toHaveBeenLastCalledWith(false);
	});

	it('a poll that finds nothing shows the failure', async () => {
		const { d } = deps({ request: vi.fn(async () => Promise.reject(new TypeError('network'))) });
		await runEntryReview(d);
		expect(d.apply).not.toHaveBeenCalled();
		expect(d.status).toHaveBeenLastCalledWith('');
		expect(d.failure).toHaveBeenLastCalledWith(expect.objectContaining({ poll: true }));
	});

	it('a deleted entry stops the saving and shows why', async () => {
		const gone = new ApiError(404, 'not found');
		const { d } = deps({ request: vi.fn(async () => Promise.reject(gone)) });
		await runEntryReview(d);
		expect(d.gone).toHaveBeenCalled();
		expect(d.failure).toHaveBeenLastCalledWith(expect.objectContaining({ text: t('journal.ai.entryGone') }));
	});

	it('reports nothing after the editor is destroyed', async () => {
		const { d } = deps({
			request: vi.fn(async () => Promise.reject(new TypeError('network'))),
			destroyed: () => true
		});
		await runEntryReview(d);
		expect(d.failure).toHaveBeenCalledTimes(1);
		expect(d.stored).not.toHaveBeenCalled();
		expect(d.busy).toHaveBeenLastCalledWith(false);
	});
});
