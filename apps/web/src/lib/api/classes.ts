// Classes (#187, docs/contracts/classes/README.md; server: handlers_classes.go). A class is a group; its group
// admins assign. A student's answers hold only their own done state; the teacher's hold done counts and, in the
// progress, which assignments each student finished. Never a score, a time or study content.
import { api } from './client';

export type AssignmentKind = 'deck' | 'text' | 'grammarLesson' | 'courseUnit';
export type DoneState = 'marked' | 'auto';

export interface Assignment {
	id: number;
	groupId: number;
	/** Assigned to me only. */
	groupName?: string;
	kind: AssignmentKind;
	target: string;
	title: string;
	/** A course unit's title per interface language; null for other kinds. */
	titles: Record<string, string> | null;
	available: boolean;
	note: string;
	dueDate: string | null;
	createdAt: string;
	done: DoneState | null;
	/** Group admins only. */
	doneCount?: number;
	studentCount?: number;
}

export interface AssignmentInput {
	kind: AssignmentKind;
	target: string;
	note: string;
	dueDate: string | null;
}

export interface StudentProgress {
	id: number;
	username: string;
	done: number[];
	doneCount: number;
}

export async function groupAssignments(groupId: number): Promise<Assignment[]> {
	return (
		(
			await api<{ assignments: Assignment[] }, 'GET /api/groups/{id}/assignments'>(
				`/api/groups/${groupId}/assignments`
			)
		).assignments ?? []
	);
}

export async function createAssignment(groupId: number, input: AssignmentInput): Promise<Assignment> {
	return (
		await api<{ assignment: Assignment }, 'POST /api/groups/{id}/assignments'>(
			`/api/groups/${groupId}/assignments`,
			{
				method: 'POST',
				body: input
			}
		)
	).assignment;
}

export async function editAssignment(
	groupId: number,
	id: number,
	patch: { note?: string; dueDate?: string | null }
): Promise<Assignment> {
	return (
		await api<{ assignment: Assignment }, 'PATCH /api/groups/{id}/assignments/{assignmentId}'>(
			`/api/groups/${groupId}/assignments/${id}`,
			{ method: 'PATCH', body: patch }
		)
	).assignment;
}

export function deleteAssignment(groupId: number, id: number): Promise<void> {
	return api<void, 'DELETE /api/groups/{id}/assignments/{assignmentId}'>(`/api/groups/${groupId}/assignments/${id}`, {
		method: 'DELETE'
	});
}

export async function markAssignment(groupId: number, id: number, done: boolean): Promise<Assignment> {
	return (
		await api<{ assignment: Assignment }, 'PUT /api/groups/{id}/assignments/{assignmentId}/done'>(
			`/api/groups/${groupId}/assignments/${id}/done`,
			{ method: 'PUT', body: { done } }
		)
	).assignment;
}

export async function assignmentProgress(groupId: number): Promise<StudentProgress[]> {
	return (
		(
			await api<{ students: StudentProgress[] }, 'GET /api/groups/{id}/assignments/progress'>(
				`/api/groups/${groupId}/assignments/progress`
			)
		).students ?? []
	);
}

export async function myAssignments(): Promise<Assignment[]> {
	return (await api<{ assignments: Assignment[] }, 'GET /api/assignments'>('/api/assignments')).assignments ?? [];
}
