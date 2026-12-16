import { describe, expect, it } from 'vitest';
import { api, type ApiPath } from '#lib/api/client.ts';
import type { ApplyStatus } from '#lib/api/adminUpdate.ts';
import type { AdminBranding, Branding, LegalPage } from '#lib/api/branding.ts';
import type { DashboardAnswer, GroupDashboardAnswer } from '#lib/api/dashboard.ts';
import type { LookupResult } from '#lib/api/types.ts';
import type { ApiAnswers } from './apiTypes';
import type { AnswerFits, AnswerFitsOne, Differences, Holds, Same, SameShape } from './shape';

// #458: the web's answer types against the Go answers, as server/tools/apitypes generates them from the route table.
// A Go struct change regenerates apiTypes.ts, and the type check (make lint-web) fails here, and at every api() call
// that names its route, until the web's type follows. These are compile-time checks; the tests below only make the
// file a suite.

/** false for a check that must not hold. */
type Not<T extends boolean> = T extends true ? false : true;

// Answer types the web pins exactly, nullable and optional members included.
type Pinned = [
	Holds<SameShape<AdminBranding, ApiAnswers['GET /api/admin/branding']>>,
	Holds<SameShape<Branding, ApiAnswers['GET /api/branding']>>,
	Holds<SameShape<LegalPage, ApiAnswers['GET /api/legal/{kind}']>>,
	Holds<SameShape<DashboardAnswer, ApiAnswers['GET /api/admin/dashboard']>>,
	Holds<SameShape<ApplyStatus, ApiAnswers['GET /api/admin/update/apply']>>,
	Holds<SameShape<GroupDashboardAnswer, ApiAnswers['GET /api/groups/{id}/dashboard']>>,
	Holds<SameShape<{ results: LookupResult[] }, ApiAnswers['GET /api/lookup']>>
];

// What a call may read an answer as (AnswerFits): less than Go sends, looser, narrower literals; never a member Go
// does not always send, nor a non-null value Go can send as null.
type Fits = [
	Holds<AnswerFits<{ a: string }, { a: string; b: number }>>,
	Holds<AnswerFits<{ a: 'x' | 'y' }, { a: string }>>,
	Holds<AnswerFits<{ a?: string; c?: number }, { a: string }>>,
	Holds<AnswerFits<{ a: string | null }, { a: string }>>,
	Holds<AnswerFits<{ a: Record<string, unknown> }, { a: unknown }>>,
	Holds<AnswerFits<{ p?: number; q?: string }, { p: number } | { q: string }>>,
	Holds<Not<AnswerFits<{ p: number }, { p: number } | { q: string }>>>,
	Holds<AnswerFitsOne<{ p: number }, { p: number } | { q: string }>>,
	Holds<Not<AnswerFits<{ a: string }, { a: string } | void>>>,
	Holds<AnswerFits<{ a: string } | void, { a: string } | void>>,
	Holds<AnswerFits<void, { a: string }>>,
	Holds<AnswerFits<unknown, { a: string }>>,
	Holds<Not<AnswerFits<{ a: string; c: number }, { a: string }>>>,
	Holds<Not<AnswerFits<{ a: string }, { a: string | null }>>>,
	Holds<Not<AnswerFits<{ a: string }, { a?: string }>>>,
	Holds<Not<AnswerFits<{ a: number }, { a: string }>>>,
	Holds<Not<AnswerFits<{ a: { b: string }[] }, { a: { b: number }[] }>>>,
	Holds<Not<AnswerFits<never, { a: string }>>>,
	Holds<Not<AnswerFits<[number, number], number[]>>>,
	Holds<AnswerFits<number[], number[]>>,
	Holds<Not<AnswerFits<{ a: true }, { a: boolean }>>>,
	Holds<AnswerFits<{ a: boolean }, { a: boolean }>>,
	Holds<Not<AnswerFits<{ a: () => void }, { a: string }>>>,
	Holds<AnswerFits<[number, number][], [number, number][]>>,
	Holds<AnswerFits<number[][], [number, number][]>>,
	Holds<Same<Differences<{ a: string; c: number }, { a: string }>, { c: 'not in the Go answer' }>>,
	Holds<Same<Differences<{ a: string }, { a?: string }>, { a: 'optional in Go' }>>,
	Holds<Same<Differences<{ a: string }, { a: string | null }>, { a: 'Go can send null' }>>,
	Holds<Same<ApiPath<{ results: LookupResult[] }, 'GET /api/lookup'>, string>>,
	Holds<Same<ApiPath<{ anything: number }, undefined>, string>>
];

/** A call that names its route and reads a member Go never sends fails the type check (never run). */
export function misreadProbe(): Promise<unknown> {
	// @ts-expect-error -- 'bogus' is not in the Go answer of GET /api/lookup
	return api<{ bogus: number }, 'GET /api/lookup'>('/api/lookup');
}

describe('generated API types', () => {
	it('the pinned answers have the Go answers’ shape (checked by the type check)', () => {
		const checks: Pinned = [true, true, true, true, true, true, true];
		expect(checks.every(Boolean)).toBe(true);
	});

	it('AnswerFits takes what a call may read the answer as (checked by the type check)', () => {
		const checks: Fits = [
			true,
			true,
			true,
			true,
			true,
			true,
			true,
			true,
			true,
			true,
			true,
			true,
			true,
			true,
			true,
			true,
			true,
			true,
			true,
			true,
			true,
			true,
			true,
			true,
			true,
			true,
			true,
			true,
			true,
			true
		];
		expect(checks.every(Boolean)).toBe(true);
	});
});
