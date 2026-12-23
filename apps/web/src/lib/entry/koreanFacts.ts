// What a Korean word page shows from the attrs of the ko-words pack (plan K8; the Basic Korean Dictionary, krdict):
// the word's origin (Hanja, Hanja with Hangul, or a loanword's source form), the dictionary's own learner level, its
// sample forms with their pronunciation, its related words and whether it is a grammar expression (-거든요).
// Pure, so the rules are tested without rendering; KoreanFacts and KoreanSections draw them.

/** The dictionary's learner level (krdict 초급, 중급, 고급): its own, not TOPIK's. */
export type KoreanLevel = 'beginner' | 'intermediate' | 'advanced';

/** One piece of an origin: a Han character (linked to its character page) or other text (Hangul, Latin). */
export interface OriginPart {
	text: string;
	han: boolean;
}

/** The word's origin (원어): Hanja (學校), Hanja with Hangul (加減하다), or a loanword's source form (television). */
export interface KoreanOrigin {
	kind: 'hanja' | 'loan';
	parts: OriginPart[];
}

/** A sample form (활용) and its standard pronunciation where it differs from the spelling. */
export interface KoreanForm {
	written: string;
	pron: string | null;
}

/** How a related word is related, as the page groups them. */
export type RelatedGroup =
	'synonym' | 'antonym' | 'derivative' | 'short' | 'full' | 'variant' | 'honorific' | 'humble' | 'see';

/** The related words of one group, in the dictionary's order, each once. */
export interface KoreanRelated {
	group: RelatedGroup;
	words: string[];
}

const LEVELS: ReadonlySet<string> = new Set(['beginner', 'intermediate', 'advanced']);

// krdict's relation types (server/tools/koreanpacks/words.go relationTypes) by the group the page shows them in:
// 작은말/큰말 and 여린말/센말 are sound variants of one word (반짝반짝, 번쩍번쩍).
const GROUP_OF: Readonly<Record<string, RelatedGroup>> = {
	synonym: 'synonym',
	antonym: 'antonym',
	derivative: 'derivative',
	short: 'short',
	full: 'full',
	small: 'variant',
	large: 'variant',
	soft: 'variant',
	strong: 'variant',
	honorific: 'honorific',
	humble: 'humble',
	see: 'see'
};

/** The order of the groups on the page: the closest relations first, "see also" last. */
export const RELATED_ORDER: readonly RelatedGroup[] = [
	'synonym',
	'antonym',
	'short',
	'full',
	'variant',
	'honorific',
	'humble',
	'derivative',
	'see'
];

const HAN = /\p{Script=Han}/u;

type Attrs = Readonly<Record<string, string>> | undefined;

/** dictionaryLevel: the krdict level of the attr `level`, or null without one (or with a value it does not know). */
export function dictionaryLevel(attrs: Attrs): KoreanLevel | null {
	const level = attrs?.level?.trim().toLowerCase() ?? '';
	return LEVELS.has(level) ? (level as KoreanLevel) : null;
}

/**
 * koreanOrigin: the attr `origin` split into its Han characters and the text between them, by `originKind`: hanja and
 * hanja-mixed are a Hanja line, loan a loanword line. Null without an origin or with a kind it does not know.
 */
export function koreanOrigin(attrs: Attrs): KoreanOrigin | null {
	const origin = attrs?.origin?.trim() ?? '';
	const kind = attrs?.originKind?.trim() ?? '';
	if (origin === '') return null;
	if (kind === 'loan') return { kind: 'loan', parts: [{ text: origin, han: false }] };
	if (kind !== 'hanja' && kind !== 'hanja-mixed') return null;
	const parts: OriginPart[] = [];
	for (const char of origin) {
		const han = HAN.test(char);
		const last = parts.at(-1);
		if (!han && last && !last.han) last.text += char;
		else parts.push({ text: char, han });
	}
	return { kind: 'hanja', parts };
}

/** hanjaOf: the distinct Han characters of an origin, in order (the ones a page looks up character pages for). */
export function hanjaOf(origin: KoreanOrigin | null): string[] {
	if (origin === null || origin.kind !== 'hanja') return [];
	return [...new Set(origin.parts.filter((p) => p.han).map((p) => p.text))];
}

function parseList(raw: string | undefined): unknown[] {
	if (!raw) return [];
	try {
		const value: unknown = JSON.parse(raw);
		return Array.isArray(value) ? value : [];
	} catch {
		return [];
	}
}

function field(value: unknown, key: string): string {
	if (typeof value !== 'object' || value === null) return '';
	const v = (value as Record<string, unknown>)[key];
	return typeof v === 'string' ? v.trim() : '';
}

/**
 * koreanForms: the sample forms of the attr `forms` (JSON [{w, p}]), each once; a pronunciation equal to the spelling
 * (spaces aside) is dropped, as everywhere (plan ruling 8.4).
 */
export function koreanForms(attrs: Attrs): KoreanForm[] {
	const out: KoreanForm[] = [];
	const seen = new Set<string>();
	for (const item of parseList(attrs?.forms)) {
		const written = field(item, 'w');
		if (written === '' || seen.has(written)) continue;
		seen.add(written);
		const pron = field(item, 'p');
		const same = pron.replace(/\s+/g, '') === written.replace(/\s+/g, '');
		out.push({ written, pron: pron === '' || same ? null : pron });
	}
	return out;
}

/**
 * koreanRelated: the related words of the attr `related` (JSON [{type, key, word}]) by group, in RELATED_ORDER, each
 * word once in its first group and never the headword itself; a type it does not know is left out.
 */
export function koreanRelated(attrs: Attrs, headword: string): KoreanRelated[] {
	const byGroup = new Map<RelatedGroup, string[]>();
	const seen = new Set<string>([headword]);
	for (const item of parseList(attrs?.related)) {
		const group = GROUP_OF[field(item, 'type')];
		const word = field(item, 'word');
		if (!group || word === '' || seen.has(word)) continue;
		seen.add(word);
		byGroup.set(group, [...(byGroup.get(group) ?? []), word]);
	}
	return RELATED_ORDER.filter((g) => byGroup.has(g)).map((group) => ({ group, words: byGroup.get(group) ?? [] }));
}

/** isGrammarExpression: the entry is one of krdict's grammar expressions (문법‧표현: -거든요), attr `unit` grammar. */
export function isGrammarExpression(attrs: Attrs): boolean {
	return attrs?.unit?.trim() === 'grammar';
}
