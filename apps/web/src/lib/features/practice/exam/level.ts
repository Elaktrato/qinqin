// Which level the practice exams open on (#659, usability run 2026-12-24): not the first pack (N1, the hardest), but
// the learner's own level. In order: the level of the exam handed in last; else the level after the one the learner
// declared known (Setup's "I know some already", the level check: a known mark's batch scope ends in the level's name,
// "JLPT words (approximate) · ≈ N4"); else the easiest level. Pure.

/** A level's place from easy to hard, by its name: JLPT counts down (N5 = 1 … N1 = 5), CEFR goes A1 = 1 … C2 = 6,
 * others count up (HSK 1 = 1); null for a name without a number. */
export function levelRank(level: string): { scale: 'jlpt' | 'cefr' | 'plain'; rank: number } | null {
	const jlpt = /\bN\s?([1-5])\b/iu.exec(level);
	if (jlpt !== null) return { scale: 'jlpt', rank: 6 - Number(jlpt[1]) };
	const cefr = /\b([ABC])([12])\b/iu.exec(level);
	if (cefr !== null) return { scale: 'cefr', rank: 'abc'.indexOf(cefr[1].toLowerCase()) * 2 + Number(cefr[2]) };
	const plain = /(\d+)(?!.*\d)/u.exec(level);
	return plain === null ? null : { scale: 'plain', rank: Number(plain[1]) };
}

/** The level name a declaration's scope ends in: the text after its last " · " (the scope is "<list> · <level>"). */
function scopeLevel(scope: string): string {
	const i = scope.lastIndexOf('·');
	return i < 0 ? scope : scope.slice(i + 1);
}

export interface ExamLevelFacts {
	/** The pack of the exam handed in last, if any. */
	lastPack: string | null;
	/** The scopes of the learner's known-mark declarations (KnownBatch.scope), any order. */
	declared: readonly string[];
}

/** defaultExamPack: the pack id the exams open on, from the packs of the language (any order); null without packs. */
export function defaultExamPack(
	packs: readonly { packId: string; level: string }[],
	facts: ExamLevelFacts
): string | null {
	if (packs.length === 0) return null;
	if (facts.lastPack !== null && packs.some((p) => p.packId === facts.lastPack)) return facts.lastPack;
	const ranked = packs
		.map((p) => ({ id: p.packId, r: levelRank(p.level) }))
		.filter((p): p is { id: string; r: NonNullable<ReturnType<typeof levelRank>> } => p.r !== null)
		.sort((a, b) => a.r.rank - b.r.rank);
	if (ranked.length === 0) return packs[0].packId;
	const scale = ranked[0].r.scale;
	let known = 0;
	for (const scope of facts.declared) {
		const r = levelRank(scopeLevel(scope));
		if (r !== null && r.scale === scale) known = Math.max(known, r.rank);
	}
	// The level after the known one, or the hardest when the learner knows that one too.
	const next = ranked.find((p) => p.r.rank > known) ?? ranked[ranked.length - 1];
	return next.id;
}
