/**
 * The handwriting matcher's constants (contract 69, docs/contracts/handwriting/match.json `params`), tuned against
 * the hand model (scripts/handwriting-ink-model.mjs); see the README for what each does.
 */
export const HANDWRITING = {
	points: 6,
	minScale: 0.1,
	reversePenalty: 0.06,
	unmatched: 0.15,
	countWeight: 0.015,
	below: 2,
	above: 3,
	coarsePoints: [0, 3, 5],
	shortlist: 100,
	results: 20
};
