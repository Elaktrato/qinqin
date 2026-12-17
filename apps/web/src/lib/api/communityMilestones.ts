// The Community achievements' counts (docs/contracts/milestones/README.md "Community"): per social family the
// instants of its units (friends made, claps received, people who imported the caller's decks, challenges joined and
// completed), oldest first, from the caller's own rows. Needs the `social` permission; online only.
import { api } from './client';

export type CommunityInstants = Record<string, string[]>;

export async function loadCommunityInstants(): Promise<CommunityInstants> {
	return (await api<{ instants: CommunityInstants }, 'GET /api/milestones/community'>('/api/milestones/community'))
		.instants;
}
