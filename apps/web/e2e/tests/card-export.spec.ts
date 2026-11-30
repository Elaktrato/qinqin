// Flow: the card export (#141, docs/contracts/export/). From the card browser the learner exports the cards the
// filters show as CSV with the schedule, and the test reads the downloaded file back (header, one row per card, the
// schedule of the reviewed card); then the selection as an Anki package, whose dialog says which card stays out
// (listening cards are CSV only), and the download is a zip holding the Anki collection.

import { expect, test } from '../support/fixtures';
import { msg } from '../support/messages';
import { addCards } from '../support/study';

/** parseCsv: RFC 4180 rows (quoted cells, doubled quotes, CRLF). */
function parseCsv(text: string): string[][] {
	const rows: string[][] = [];
	let row: string[] = [];
	let cell = '';
	let quoted = false;
	for (let i = 0; i < text.length; i++) {
		const ch = text[i];
		if (quoted) {
			if (ch === '"' && text[i + 1] === '"') {
				cell += '"';
				i++;
			} else if (ch === '"') quoted = false;
			else cell += ch;
		} else if (ch === '"') quoted = true;
		else if (ch === ',') {
			row.push(cell);
			cell = '';
		} else if (ch === '\r' && text[i + 1] === '\n') {
			row.push(cell);
			rows.push(row);
			row = [];
			cell = '';
			i++;
		} else cell += ch;
	}
	if (cell !== '' || row.length > 0) rows.push([...row, cell]);
	return rows;
}

async function readAll(stream: NodeJS.ReadableStream): Promise<Buffer> {
	const parts: Buffer[] = [];
	for await (const chunk of stream) parts.push(Buffer.from(chunk as Buffer));
	return Buffer.concat(parts);
}

test('export the shown cards as CSV and read it back; the selection as an Anki package', async ({ page, learner }) => {
	await addCards(learner, 'ja', [
		{ kind: 'vocab', written: '学校', reviewedDaysAgo: 3 },
		{ kind: 'vocab', written: '水' },
		{ kind: 'listening', written: '水' }
	]);
	const school = await learner.entryId('ja', '学校');

	await page.goto('/flashcards/cards');
	await expect(page.getByText(msg('flashcards.browse.count', { count: 3, shown: '3' }))).toBeVisible();

	// CSV of every shown card, with the schedule.
	await page.getByRole('button', { name: msg('flashcards.browse.export.open') }).click();
	const dialog = page.getByRole('dialog', { name: msg('flashcards.browse.export.title', { count: 3 }) });
	await expect(dialog).toBeVisible();
	await expect(dialog.getByRole('radio', { name: new RegExp(msg('flashcards.browse.export.csv')) })).toBeChecked();
	await dialog.getByRole('checkbox', { name: new RegExp(msg('flashcards.browse.export.scheduling')) }).check();
	const csvDownload = page.waitForEvent('download');
	await dialog.getByRole('button', { name: msg('flashcards.browse.export.confirm') }).click();
	const csv = await csvDownload;
	expect(csv.suggestedFilename()).toMatch(/^qinqin-cards-.+\.csv$/);
	await expect(page.getByText(msg('flashcards.browse.export.started'))).toBeVisible();
	const text = (await readAll((await csv.createReadStream())!)).toString('utf8');
	expect(text.startsWith('\u{FEFF}card_id,entry_id,kind,written,')).toBe(true);
	const [header, ...rows] = parseCsv(text.slice(1));
	expect(header).toHaveLength(21);
	expect(rows).toHaveLength(3);
	const col = (row: string[], name: string): string => row[header.indexOf(name)];
	const byId = new Map(rows.map((r) => [col(r, 'card_id'), r]));
	const reviewed = byId.get(`c-vocab-${school}`)!;
	expect(col(reviewed, 'written')).toBe('学校');
	expect(col(reviewed, 'state')).not.toBe('new');
	expect(col(reviewed, 'due')).toMatch(/^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\dZ$/);
	expect(Number(col(reviewed, 'reviews'))).toBeGreaterThan(0);
	expect(rows.map((r) => col(r, 'kind')).sort()).toEqual(['listening', 'vocab', 'vocab']);
	for (const r of rows) expect(col(r, 'decks')).not.toBe('');

	// The selection as an Anki package: the listening card stays out, and the dialog says so.
	await page.getByRole('button', { name: msg('flashcards.browse.select'), exact: true }).click();
	await page.getByLabel(msg('flashcards.browse.selectAll', { count: 3 })).check();
	await page.getByRole('button', { name: msg('flashcards.browse.export.open') }).click();
	const anki = page.getByRole('dialog', { name: msg('flashcards.browse.export.title', { count: 3 }) });
	await anki.getByRole('radio', { name: new RegExp(msg('flashcards.browse.export.apkg').replace(/[().]/g, '\\$&')) }).check();
	await expect(anki.locator('[data-export-note]')).toHaveText(
		msg('flashcards.browse.export.csvOnly', { count: 1, kinds: msg('study.cardType.listening') })
	);
	const apkgDownload = page.waitForEvent('download');
	await anki.getByRole('button', { name: msg('flashcards.browse.export.confirm') }).click();
	const apkg = await apkgDownload;
	expect(apkg.suggestedFilename()).toMatch(/^qinqin-cards-.+\.apkg$/);
	const zip = await readAll((await apkg.createReadStream())!);
	expect(zip.subarray(0, 2).toString('latin1')).toBe('PK');
	expect(zip.includes(Buffer.from('collection.anki2'))).toBe(true);
	expect(zip.includes(Buffer.from('media'))).toBe(true);
});
