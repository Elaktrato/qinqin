// The Community achievements' counts (docs/contracts/milestones/README.md "Community"): per social family the
// learner days of its units (friends made, claps received, people who imported the caller's decks, challenges joined and
// completed), oldest first, from the caller's own rows. Needs the `social` permission; online only.
import { api } from './client';

export type CommunityDays = Record<string, string[]>;

/** loadCommunityDays: the learner days of each community family's units. */
export async function loadCommunityDays(): Promise<CommunityDays> {
	return (await api<{ days: CommunityDays }, 'GET /api/milestones/community'>('/api/milestones/community')).days;
}
