// The weekly group board (docs/contracts/group-board/): members of a group who opt in see each other's week (days
// active, reviews, study minutes), ranked per measure. Opt-in per group, off by default, and mutual: only someone on
// the board sees the people on it. Both routes need the `social` permission; the server leaves out people across a
// block. Rules for showing it live in lib/groups/board.ts.
import { api } from './client';

export type BoardWeek = 'current' | 'last';
export type BoardMeasure = 'days' | 'reviews' | 'minutes';

export interface BoardRanks {
	days: number | null;
	reviews: number | null;
	minutes: number | null;
}

export interface BoardPerson {
	userId: number;
	username: string;
	me: boolean;
	/** The person's own learner week, YYYY-MM-DD. */
	from: string;
	to: string;
	daysActive: number;
	reviews: number;
	studyMinutes: number;
	ranks: BoardRanks;
}

export interface Board {
	on: boolean;
	week: BoardWeek;
	/** How many other people are on the board (that the caller may see). */
	others: number;
	/** Empty while the caller is not on the board. */
	people: BoardPerson[];
}

/** loadBoard: a group's weekly board for `week`. */
export async function loadBoard(groupId: number, week: BoardWeek): Promise<Board> {
	return api<Board, 'GET /api/groups/{id}/board'>(`/api/groups/${groupId}/board?week=${week}`);
}

/** setOnBoard: puts the signed-in person on the group's board or takes them off; the answer is the stored choice. */
export async function setOnBoard(groupId: number, on: boolean): Promise<boolean> {
	return (
		await api<{ on: boolean }, 'PUT /api/groups/{id}/board/me'>(`/api/groups/${groupId}/board/me`, {
			method: 'PUT',
			body: { on }
		})
	).on;
}
