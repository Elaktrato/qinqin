import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/auth/email-change.json';
import type { EmailChange, EmailChangeLinkResult, EmailChangeState, PutEmailResult } from '#lib/api/account.ts';
import { emailChangeSteps, linkOutcomeText } from './emailChangeView';

// docs/contracts/auth/email-change.json (#378): the web types decode every case.
describe('email change contract (#378)', () => {
	it('decodes the pending change, the answers and the link results', () => {
		const start = fixture.start.body as PutEmailResult;
		expect(start.emailChange?.newEmail).toBe('new@example.org');
		expect(start.email).toBe('old@example.org');
		const removal = fixture.start_removal.body as PutEmailResult;
		expect(removal.emailChange?.newEmail).toBeNull();
		expect((fixture.direct.body as PutEmailResult).emailChange).toBeNull();
		expect((fixture.pending.body as EmailChangeState).emailChange?.oldConfirmed).toBe(false);
		expect((fixture.none.body as EmailChangeState).emailChange).toBeNull();
		for (const name of ['confirm_waiting', 'confirm_changed', 'cancel'] as const) {
			const r = fixture[name].body as EmailChangeLinkResult;
			expect(['confirmed', 'changed', 'cancelled']).toContain(r.status);
		}
		expect(fixture.token_invalid.body.error).toBe('token_invalid');
		expect(fixture.confirm_required.body.error).toBe('email_required');
	});
});

const change = (o: Partial<EmailChange> = {}): EmailChange => ({
	newEmail: 'new@example.org',
	newConfirmed: false,
	oldConfirmed: false,
	createdAt: '2026-12-04T10:00:00Z',
	expiresAt: '2026-12-05T10:00:00Z',
	...o
});

describe('email change steps', () => {
	it('names the new address and both steps while both wait', () => {
		const s = emailChangeSteps(change(), 'old@example.org');
		expect(s.title).toContain('new@example.org');
		expect(s.old.done).toBe(false);
		expect(s.old.text).toContain('old@example.org');
		expect(s.needsCode).toBe(true);
	});
	it('marks the old address done and stops asking for the code once proven', () => {
		const s = emailChangeSteps(change({ oldConfirmed: true, newConfirmed: true }), 'old@example.org');
		expect(s.old.done).toBe(true);
		expect(s.needsCode).toBe(false);
	});
	it('words a removal and never asks for a code', () => {
		const s = emailChangeSteps(change({ newEmail: null, newConfirmed: true }), 'old@example.org');
		expect(s.title).not.toContain('@example.org');
		expect(s.needsCode).toBe(false);
	});
});

describe('link page outcome', () => {
	it('says what happened for each status', () => {
		const texts = (['confirmed', 'changed', 'cancelled'] as const).map(linkOutcomeText);
		expect(new Set(texts).size).toBe(3);
		for (const t of texts) expect(t.length).toBeGreaterThan(0);
	});
});
