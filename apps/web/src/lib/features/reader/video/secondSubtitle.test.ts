import 'fake-indexeddb/auto';
import { IDBFactory } from 'fake-indexeddb';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import fixture from '../../../../../../../docs/contracts/library/import.json';
import { bookPdfStore } from '../pdf/bookPdfs';
import {
	SECOND_SUBTITLES_MAX,
	forgetSecondSubtitles,
	readSecondSubtitle,
	secondSubtitleStore,
	type SecondSubtitle
} from './secondSubtitle';
import { parseSecond } from './studyTools';

const subs = (name: string, text = 'Hello'): SecondSubtitle => ({ name, lines: [{ start: 0, end: 1000, text }] });

describe('library/import.json subtitleLines: the answer the player reads', () => {
	it('every case’s answer parses to its lines', () => {
		expect(fixture.subtitleLines.cases.length).toBeGreaterThan(0);
		for (const c of fixture.subtitleLines.cases) expect(parseSecond(c.want), c.name).toEqual(c.want.lines);
	});
});

describe('reading a second subtitle (#554)', () => {
	beforeEach(() => vi.stubGlobal('fetch', vi.fn()));
	afterEach(() => vi.unstubAllGlobals());

	it('sends the file through the import with lines=1 and keeps its name with the lines', async () => {
		const answer = fixture.subtitleLines.cases[0].want;
		vi.mocked(fetch).mockResolvedValue(
			new Response(JSON.stringify(answer), { status: 200, headers: { 'content-type': 'application/json' } })
		);
		const file = new File(['1\n'], 'ep.en.srt');
		expect(await readSecondSubtitle(4, file)).toEqual({ name: 'ep.en.srt', lines: answer.lines });
		const [url, init] = vi.mocked(fetch).mock.calls[0] as [string, RequestInit];
		const form = init.body as FormData;
		expect([url, init.method]).toEqual(['/api/library/import', 'POST']);
		expect([form.get('workspace'), form.get('kind'), form.get('lines'), (form.get('file') as File).name]).toEqual([
			'4',
			'file',
			'1',
			'ep.en.srt'
		]);
		expect(form.has('preview') || form.has('videoName') || form.has('title')).toBe(false);
	});

	it('an answer without lines is refused', async () => {
		vi.mocked(fetch).mockResolvedValue(
			new Response(JSON.stringify({ lines: [] }), {
				status: 200,
				headers: { 'content-type': 'application/json' }
			})
		);
		await expect(readSecondSubtitle(4, new File(['x'], 'a.srt'))).rejects.toThrow();
	});
});

describe('the second subtitle kept on this device', () => {
	it('keeps one per video text of a user, apart from the PDFs, and reads it back checked', async () => {
		const idb = new IDBFactory();
		const mine = secondSubtitleStore({ indexedDB: idb, user: 1 });
		await mine.put(5, subs('ep.en.srt'), new Date('2026-12-13T10:00:00Z'));
		expect(await mine.get(5)).toEqual(subs('ep.en.srt'));
		expect(await secondSubtitleStore({ indexedDB: idb, user: 2 }).get(5)).toBeNull();
		expect(await bookPdfStore({ indexedDB: idb, user: 1 }).get(5)).toBeNull();
		await mine.delete(5);
		expect(await mine.get(5)).toBeNull();
	});

	it('keeps at most SECOND_SUBTITLES_MAX, forgets a user’s on sign-out, and works without IndexedDB', async () => {
		const idb = new IDBFactory();
		const mine = secondSubtitleStore({ indexedDB: idb, user: 1 });
		for (let i = 0; i <= SECOND_SUBTITLES_MAX; i++)
			await mine.put(i, subs(`${i}.srt`), new Date(Date.UTC(2026, 0, 1, 0, i)));
		expect(await mine.get(0)).toBeNull();
		expect((await mine.get(SECOND_SUBTITLES_MAX))?.name).toBe(`${SECOND_SUBTITLES_MAX}.srt`);
		await forgetSecondSubtitles(idb, 1);
		expect(await mine.get(SECOND_SUBTITLES_MAX)).toBeNull();
		const none = secondSubtitleStore({ indexedDB: null, user: 1 });
		await none.put(1, subs('a.srt'), new Date());
		expect(await none.get(1)).toBeNull();
	});
});
