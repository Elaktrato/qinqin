import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/offsite-backup/offsite-backup.json';
import { parseOffsite, type OffsiteAnswer, type OffsiteRun } from '#lib/api/adminOffsite.ts';
import {
	FIELD_TEXT,
	RUN_ERROR_TEXT,
	draftFrom,
	needsSecretAgain,
	offsiteError,
	passphraseProblem,
	payloadFrom,
	runLine,
	statusLines,
	weekdayOptions,
	zoneList
} from './offsiteView';

// docs/contracts/offsite-backup/offsite-backup.json: the answer the server sends, the run error codes and the
// setting fields it names.
const answer = fixture.answer as unknown as OffsiteAnswer;

describe('the contract', () => {
	it('decodes the answer', () => {
		expect(parseOffsite(fixture.answer)).not.toBeNull();
	});

	it('refuses what is not an answer', () => {
		for (const raw of [null, 'x', [], { settings: {} }, { ...fixture.answer, runs: [{ id: 'x' }] }])
			expect(parseOffsite(raw)).toBeNull();
		const badTarget = { ...fixture.answer, settings: { ...fixture.answer.settings, target: 'ftp' } };
		expect(parseOffsite(badTarget)).toBeNull();
	});

	it('words every run error code and every setting field', () => {
		expect(Object.keys(RUN_ERROR_TEXT).sort()).toEqual([...fixture.runErrors].sort());
		expect(Object.keys(FIELD_TEXT).sort()).toEqual([...fixture.settingFields].sort());
		for (const code of fixture.runErrors) expect(RUN_ERROR_TEXT[code]).not.toBe('');
	});
});

describe('the form', () => {
	it('starts from the saved settings and keeps the stored secret', () => {
		const d = draftFrom(answer.settings);
		expect(d.target).toBe('s3');
		expect(d.secretChoice).toBe('keep');
		const body = payloadFrom(d);
		expect(body).not.toHaveProperty('secret');
		expect(body.s3.bucket).toBe('qinqin-backups');
		expect(body.keep).toBe(7);
	});

	it('sends a new secret only when it is replaced', () => {
		const d = draftFrom(answer.settings);
		d.secretChoice = 'replace';
		d.secret = 'new-secret';
		expect(payloadFrom(d).secret).toBe('new-secret');
		const none = draftFrom({ ...answer.settings, secret: 'none' });
		expect(none.secretChoice).toBe('replace');
	});

	it('asks for the secret again when the target moves, as the server does', () => {
		const saved = answer.settings;
		const d = draftFrom(saved);
		expect(needsSecretAgain(saved, d)).toBe(false);
		d.s3.prefix = 'other/';
		expect(needsSecretAgain(saved, d)).toBe(false);
		for (const change of [
			(x: typeof d) => (x.s3.endpoint = 'https://elsewhere.example.com'),
			(x: typeof d) => (x.s3.bucket = 'other'),
			(x: typeof d) => (x.s3.region = 'us-east-1'),
			(x: typeof d) => (x.s3.accessKeyId = 'AK2'),
			(x: typeof d) => (x.s3.pathStyle = false),
			(x: typeof d) => (x.target = 'webdav')
		]) {
			const m = draftFrom(saved);
			change(m);
			expect(needsSecretAgain(saved, m)).toBe(true);
		}
		const local = draftFrom(saved);
		local.target = 'local';
		expect(needsSecretAgain(saved, local)).toBe(false);
		expect(needsSecretAgain({ ...saved, secret: 'undecryptable' }, draftFrom(saved))).toBe(true);
	});

	it('checks a new passphrase', () => {
		expect(passphraseProblem('short', 'short')).toBe('short');
		expect(passphraseProblem('   twelve   ', '   twelve   ')).toBe('short');
		expect(passphraseProblem('twelve chars', 'twelve charz')).toBe('mismatch');
		expect(passphraseProblem('x'.repeat(1025), 'x'.repeat(1025))).toBe('long');
		expect(passphraseProblem('一二三四五六七八九十一二', '一二三四五六七八九十一二')).toBe('');
		expect(passphraseProblem('twelve chars', 'twelve chars')).toBe('');
	});

	it('lists the time zones with UTC first and the saved one kept', () => {
		expect(zoneList(['Europe/Berlin', 'Asia/Tokyo'], 'America/Lima')).toEqual([
			'UTC',
			'America/Lima',
			'Asia/Tokyo',
			'Europe/Berlin'
		]);
		expect(zoneList(undefined, 'UTC')).toEqual(['UTC']);
	});

	it('names the weekdays from Sunday', () => {
		const w = weekdayOptions();
		expect(w.map((o) => o.value)).toEqual([0, 1, 2, 3, 4, 5, 6]);
		expect(w[0].label).toBe('Sunday');
		expect(w[1].label).toBe('Monday');
	});
});

describe('the status', () => {
	it('says the last success, the last failure when it is newer, and the next run', () => {
		const lines = statusLines(answer);
		expect(lines[0]).toContain('Last successful backup');
		expect(lines.some((l) => l.includes('Last failure'))).toBe(false); // older than the success
		expect(lines.some((l) => l.startsWith('Next scheduled backup'))).toBe(true);
		const failedLater: OffsiteAnswer = {
			...answer,
			status: {
				...answer.status,
				lastFailure: { ...answer.status.lastFailure!, id: 9, startedAt: '2026-12-01T05:00:00Z' }
			}
		};
		expect(statusLines(failedLater).some((l) => l.includes('The target refused the credentials'))).toBe(true);
		const off: OffsiteAnswer = { ...answer, status: { ...answer.status, lastSuccess: null, nextRunAt: null } };
		expect(statusLines(off)).toContain('No backup has succeeded yet.');
		expect(statusLines(off)).toContain('Scheduled backups are off.');
	});

	it('leads with a schedule a restore paused (#579)', () => {
		expect(statusLines(answer).some((l) => l.includes('restored from a server backup'))).toBe(false);
		const paused: OffsiteAnswer = {
			...answer,
			status: { ...answer.status, pausedByRestore: true, nextRunAt: null }
		};
		expect(statusLines(paused)[0]).toContain('restored from a server backup');
		const { pausedByRestore: _, ...older } = answer.status; // a server before contract 180
		expect(statusLines({ ...answer, status: older }).some((l) => l.includes('restored from a server backup'))).toBe(
			false
		);
		expect(parseOffsite({ ...fixture.answer, status: older })).not.toBeNull();
		expect(
			parseOffsite({ ...fixture.answer, status: { ...fixture.answer.status, pausedByRestore: 'yes' } })
		).toBeNull();
	});

	it('words a run', () => {
		const run = answer.runs[2] as OffsiteRun;
		const line = runLine(run);
		expect(line).toContain('Backup');
		expect(line).toContain('failed');
		expect(line).toContain('The target refused the credentials');
	});

	it('words an error answer by code, with the field or the reason', () => {
		expect(offsiteError('invalid_offsite_setting', { field: 'bucket' }, 'f')).toBe(FIELD_TEXT.bucket);
		expect(offsiteError('offsite_not_ready', { reason: 'no_key' }, 'f')).toContain(RUN_ERROR_TEXT.no_key);
		expect(offsiteError('invalid_offsite_setting', { field: 'nonsense' }, 'fallback')).toBe('fallback');
		expect(offsiteError(undefined, undefined, 'fallback')).toBe('fallback');
	});
});
