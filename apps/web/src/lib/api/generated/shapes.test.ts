import { describe, expect, it } from 'vitest';
import type { ApplyStatus } from '#lib/api/adminUpdate.ts';
import type { AdminBranding, Branding, LegalPage } from '#lib/api/branding.ts';
import type { DashboardAnswer, GroupDashboardAnswer } from '#lib/api/dashboard.ts';
import type { LookupResult } from '#lib/api/types.ts';
import type { ApiAnswers } from './apiTypes';
import type { Holds, SameShape } from './shape';

// #458: each hand-written answer type has the shape of the Go answer, as server/internal/api/apitypes_test.go
// generates it. A Go struct change regenerates apiTypes.ts, and the type check (make lint-web) fails here until the
// hand type follows. These are compile-time checks; the test below only makes the file a suite.
type Checks = [
	Holds<SameShape<AdminBranding, ApiAnswers['GET /api/admin/branding']>>,
	Holds<SameShape<Branding, ApiAnswers['GET /api/branding']>>,
	Holds<SameShape<LegalPage, ApiAnswers['GET /api/legal/{kind}']>>,
	Holds<SameShape<DashboardAnswer, ApiAnswers['GET /api/admin/dashboard']>>,
	Holds<SameShape<ApplyStatus, ApiAnswers['GET /api/admin/update/apply']>>,
	Holds<SameShape<GroupDashboardAnswer, ApiAnswers['GET /api/groups/{id}/dashboard']>>,
	Holds<SameShape<{ results: LookupResult[] }, ApiAnswers['GET /api/lookup']>>
];

describe('generated API types', () => {
	it('the hand-written answers have the Go answers’ shape (checked by the type check)', () => {
		const checks: Checks = [true, true, true, true, true, true, true];
		expect(checks.every(Boolean)).toBe(true);
	});
});
