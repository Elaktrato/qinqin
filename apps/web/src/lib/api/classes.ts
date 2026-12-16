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

const base = (groupId: number) => `/api/groups/${groupId}/assignments`;

export async function groupAssignments(groupId: number): Promise<Assignment[]> {
	return (await api<{ assignments: Assignment[] }>(base(groupId))).assignments ?? [];
}

export async function createAssignment(groupId: number, input: AssignmentInput): Promise<Assignment> {
	return (await api<{ assignment: Assignment }>(base(groupId), { method: 'POST', body: input })).assignment;
}

export async function editAssignment(
	groupId: number,
	id: number,
	patch: { note?: string; dueDate?: string | null }
): Promise<Assignment> {
	return (await api<{ assignment: Assignment }>(`${base(groupId)}/${id}`, { method: 'PATCH', body: patch }))
		.assignment;
}

export function deleteAssignment(groupId: number, id: number): Promise<void> {
	return api<void>(`${base(groupId)}/${id}`, { method: 'DELETE' });
}

export async function markAssignment(groupId: number, id: number, done: boolean): Promise<Assignment> {
	return (await api<{ assignment: Assignment }>(`${base(groupId)}/${id}/done`, { method: 'PUT', body: { done } }))
		.assignment;
}

export async function assignmentProgress(groupId: number): Promise<StudentProgress[]> {
	return (await api<{ students: StudentProgress[] }>(`${base(groupId)}/progress`)).students ?? [];
}

export async function myAssignments(): Promise<Assignment[]> {
	return (await api<{ assignments: Assignment[] }, 'GET /api/assignments'>('/api/assignments')).assignments ?? [];
}
