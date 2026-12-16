// Dictionary corrections (#333, docs/contracts/corrections/): a learner suggests a correction of one field of an
// entry for the server or one of their groups; server admins (the server's) or a group's group admins (the group's)
// approve, edit and approve, reject or revert. Rules live in lib/corrections/corrections.ts.
import { api } from './client';
import type { AppliedCorrection } from './types';

export type CorrectionKind = AppliedCorrection['kind'];
export const CORRECTION_KINDS: readonly CorrectionKind[] = [
	'reading',
	'meaning',
	'partOfSpeech',
	'measureWord',
	'example'
];

export interface ReadingValue {
	type: string;
	value: string;
}

export interface SensePatch {
	dictionaryId: number;
	/** 0-based position among the dictionary's senses on the entry; -1 adds a sense. */
	ord: number;
	pos: string[];
	glosses: string[];
}

export interface CorrectionPatch {
	readings?: ReadingValue[];
	sense?: SensePatch;
	example?: { text: string; translation: string };
}

/** The value a correction changes: readings, a sense (null/absent for an added one), nothing for an example. */
export interface CorrectionBase {
	readings?: ReadingValue[];
	sense?: { pos: string[]; glosses: string[] } | null;
}

export type CorrectionStatus = 'pending' | 'approved' | 'rejected' | 'reverted';

export interface Correction {
	id: number;
	entry: { id: number; language: string; written: string };
	kind: CorrectionKind;
	group: { id: number; name: string } | null;
	before: CorrectionBase;
	after: CorrectionPatch;
	/** On an approved correction a pack update changed (conflict): the pack's current value. */
	now?: CorrectionBase;
	conflict: boolean;
	reason: string;
	source: string;
	license: string;
	status: CorrectionStatus;
	note: string;
	/** In the review queues only. */
	author?: { userId: number; username: string };
	createdAt: string;
	decidedAt: string | null;
}

export interface CorrectionInput {
	kind: CorrectionKind;
	groupId?: number;
	patch: CorrectionPatch;
	reason: string;
	source: string;
}

export type CorrectionScope = { kind: 'server' } | { kind: 'group'; groupId: number };
export type QueueStatus = 'pending' | 'approved' | 'closed';
export type DecisionAction = 'approve' | 'reject' | 'revert';

function base(scope: CorrectionScope): string {
	return scope.kind === 'server' ? '/api/admin/corrections' : `/api/groups/${scope.groupId}/corrections`;
}

/** POST /api/entries/{id}/corrections: suggests a correction to a dictionary entry. */
export function suggestCorrection(entryId: number, input: CorrectionInput): Promise<Correction> {
	return api<Correction, 'POST /api/entries/{id}/corrections'>(`/api/entries/${entryId}/corrections`, {
		method: 'POST',
		body: input
	});
}

/** GET /api/corrections/mine: the corrections the person suggested. */
export async function myCorrections(): Promise<Correction[]> {
	return (
		(await api<{ corrections?: Correction[] }, 'GET /api/corrections/mine'>('/api/corrections/mine')).corrections ??
		[]
	);
}

/** DELETE /api/corrections/{id}: withdraws the person's own suggestion. */
export function withdrawCorrection(id: number): Promise<void> {
	return api<void, 'DELETE /api/corrections/{id}'>(`/api/corrections/${id}`, { method: 'DELETE' });
}

/** The corrections to review with the given status: server-wide (admin) or in a group. */
export async function correctionQueue(scope: CorrectionScope, status: QueueStatus): Promise<Correction[]> {
	type Out = { corrections?: Correction[] };
	const out =
		scope.kind === 'server'
			? await api<Out, 'GET /api/admin/corrections'>(`/api/admin/corrections?status=${status}`)
			: await api<Out, 'GET /api/groups/{id}/corrections'>(
					`/api/groups/${scope.groupId}/corrections?status=${status}`
				);
	return out.corrections ?? [];
}

/** POST a decision on a correction on the admin or group route, by scope; returns it as decided. */
export function decideCorrection(
	scope: CorrectionScope,
	id: number,
	decision: { action: DecisionAction; patch?: CorrectionPatch; note: string }
): Promise<Correction> {
	return scope.kind === 'server'
		? api<Correction, 'POST /api/admin/corrections/{id}/decision'>(`/api/admin/corrections/${id}/decision`, {
				method: 'POST',
				body: decision
			})
		: api<Correction, 'POST /api/groups/{id}/corrections/{correctionId}/decision'>(
				`/api/groups/${scope.groupId}/corrections/${id}/decision`,
				{ method: 'POST', body: decision }
			);
}

/** The scope's approved corrections as the export file's JSON. */
export function exportCorrections(scope: CorrectionScope): Promise<unknown> {
	return api<unknown>(`${base(scope)}/export`);
}
