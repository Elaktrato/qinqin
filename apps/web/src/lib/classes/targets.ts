// What a group admin can assign to the group (#187), from the lists the app already has: published decks for
// everyone or this group (#142), books shared with this group (#322), installed grammar lessons and course units.
// The server checks the choice again (assignment_target_unknown).
import type { AssignmentKind } from '#lib/api/classes.ts';
import { course, courses } from '#lib/api/courses.ts';
import { loadSharedBooks } from '#lib/api/libraryShare.ts';
import { listSharedDecks } from '#lib/api/sharedDecks.ts';
import { listGrammar } from '#lib/features/grammar/api.ts';
import { pointOf, shownPacks } from '#lib/features/grammar/explanation.ts';

export interface TargetOption {
	value: string;
	label: string;
}

export interface TargetGroup {
	label: string;
	options: TargetOption[];
}

const pick = (titles: Record<string, string>, language: string) =>
	titles[language] ?? titles.en ?? Object.values(titles)[0] ?? '';

/** loadTargets lists the choices of one kind, in groups (a pack or a course per group; one group otherwise). */
export async function loadTargets(kind: AssignmentKind, groupId: number, language: string): Promise<TargetGroup[]> {
	switch (kind) {
		case 'deck': {
			const decks = await listSharedDecks();
			const options = decks
				.filter(
					(d) =>
						d.id !== undefined &&
						d.status === 'published' &&
						!d.hidden &&
						(d.group === null || d.group.id === groupId)
				)
				.map((d) => ({ value: String(d.id), label: d.name }));
			return [{ label: '', options }];
		}
		case 'text': {
			const books = await loadSharedBooks();
			const seen = new Set<number>();
			const options: TargetOption[] = [];
			for (const b of [...books.mine, ...books.withMe]) {
				if (seen.has(b.bookId) || !b.groups.some((g) => g.id === groupId)) continue;
				seen.add(b.bookId);
				options.push({ value: String(b.bookId), label: b.title });
			}
			return [{ label: '', options }];
		}
		case 'grammarLesson': {
			// A lesson in several explanation languages is one point, the source pack's (#766): listed once.
			const packs = shownPacks(await listGrammar(), null);
			return packs
				.map((p) => ({
					label: p.name,
					options: (p.lessons ?? []).map((l) => ({
						value: pointOf(p, l.id),
						label: l.level ? `${l.level} · ${l.title}` : l.title
					}))
				}))
				.filter((g) => g.options.length > 0);
		}
		case 'courseUnit': {
			const out: TargetGroup[] = [];
			for (const info of await courses()) {
				const c = await course(info.id);
				if (!c) continue;
				const options = c.sections.flatMap((s) =>
					s.units.map((u) => ({ value: `${info.id}/${u.id}`, label: pick(u.title, language) }))
				);
				if (options.length > 0) out.push({ label: pick(info.title, language) || info.name, options });
			}
			return out;
		}
	}
}
