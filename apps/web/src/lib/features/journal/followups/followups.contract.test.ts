import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { describe, expect, it } from 'vitest';
import type { Annotation } from '../types';
import { FOLLOWUP_LIMITS, askGate, askableText, followupCounts, isOlder, parseFollowups } from './followups';

type FxString = string | { repeat: string; times: number };
const str = (s: FxString): string => (typeof s === 'string' ? s : s.repeat.repeat(s.times));

const fixture = JSON.parse(
	readFileSync(resolve(__dirname, '../../../../../../../docs/contracts/journal/followups.json'), 'utf8')
) as {
	limits: Record<string, number>;
	document: unknown;
	ask: {
		why: string;
		source: string;
		annotationId: string;
		text: FxString;
		threadQuestions: number;
		documentQuestions: number;
		code: string;
	}[];
	marks: { why: string; kind: string; notMistake: boolean; code: string }[];
	older: { why: string; text: string; textHash: string; older: boolean }[];
	counts: {
		why: string;
		kinds: string[];
		notMistakes: string[];
		expect: { mistakes: number; suggestions: number; notMistakes: number };
	}[];
	reads: { why: string; doc: unknown; expect: unknown }[];
};

const ready = { available: true, banner: null, busy: false };

describe('docs/contracts/journal/followups.json', () => {
	it('knows the limits the server applies', () => {
		expect(FOLLOWUP_LIMITS).toEqual(fixture.limits);
	});

	it('decodes the document as the server answers it', () => {
		expect(parseFollowups(fixture.document)).toEqual(fixture.document);
	});

	it.each(fixture.ask)(
		'ask: $why ($code)',
		({ source, annotationId, text, threadQuestions, documentQuestions, code }) => {
			const gate = askGate({ ...ready, text: str(text), threadQuestions, documentQuestions });
			if (source === 'conversation' && annotationId === '') {
				// The client never offers a whole-review thread on a conversation (no Ask there).
				expect(code).toBe('bad_request');
				return;
			}
			if (code === '') expect(gate.enabled).toBe(true);
			else if (code === 'bad_request') {
				// The client sends the text without the control characters the server refuses.
				expect(askableText(str(text))).not.toMatch(/[\u0000-\u0008]/);
				expect(gate.enabled).toBe(true);
			} else expect(gate.enabled).toBe(false);
			if (code === 'too_long' || code === 'thread_full' || code === 'followups_full')
				expect(gate.hint).not.toBeNull();
		}
	);

	it.each(fixture.older)('older: $why', ({ text, textHash, older }) => {
		expect(isOlder({ textHash }, text)).toBe(older);
	});

	it.each(fixture.counts)('counts: $why', ({ kinds, notMistakes, expect: want }) => {
		const annotations = kinds.map(
			(kind, i) =>
				({
					id: `a${i + 1}`,
					quote: 'q',
					prefix: '',
					suffix: '',
					correction: 'c',
					explanation: '',
					category: '',
					kind
				}) as Annotation
		);
		expect(followupCounts(annotations, notMistakes)).toEqual(want);
	});

	it('marks: the client offers "not a mistake" only on a mistake', () => {
		for (const c of fixture.marks) if (c.notMistake && c.code !== '') expect(c.kind, c.why).not.toBe('mistake');
	});

	it.each(fixture.reads)('reads: $why', ({ doc, expect: want }) => {
		expect(parseFollowups(doc)).toEqual(want);
	});
});
