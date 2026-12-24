// Routing inside /flashcards: `rest` is what follows the slug.
import { t, type MessageKey } from '#lib/i18n/index.ts';

export type FlashcardsRoute =
	| { view: 'list' }
	| { view: 'cards' }
	| { view: 'deck'; deckId: string }
	| { view: 'settings'; deckId: string }
	| { view: 'word'; deckId: string; entryId: number }
	| { view: 'system-level'; packId: string; level: string }
	| { view: 'system-frequency'; packId: string; size: 500 | 1000 | 2000 }
	| { view: 'system-theme'; packId: string; deckId: string }
	| { view: 'shared' }
	| { view: 'shared-deck'; id: number }
	| { view: 'anki' }
	| { view: 'ready' }
	| { view: 'listen' };

const STARTER_SIZES: Record<string, 500 | 1000 | 2000> = { '500': 500, '1000': 1000, '2000': 2000 };

const LIST: FlashcardsRoute = { view: 'list' };

/** Anything unknown or malformed is the list; segments are percent-decoded one by one. */
export function parseFlashcardsRoute(rest: string): FlashcardsRoute {
	let parts: string[];
	try {
		parts = rest
			.split('/')
			.filter((s) => s !== '')
			.map((s) => decodeURIComponent(s));
	} catch {
		return LIST;
	}
	if (parts.length === 1 && parts[0] === 'cards') return { view: 'cards' };
	if (parts.length === 1 && parts[0] === 'shared') return { view: 'shared' };
	if (parts.length === 1 && parts[0] === 'anki') return { view: 'anki' };
	if (parts.length === 1 && parts[0] === 'ready') return { view: 'ready' };
	if (parts.length === 1 && parts[0] === 'listen') return { view: 'listen' };
	if (parts.length === 2 && parts[0] === 'shared' && /^[1-9][0-9]{0,15}$/.test(parts[1])) {
		return { view: 'shared-deck', id: Number(parts[1]) };
	}
	if (parts.length === 2 && parts[0] === 'deck') return { view: 'deck', deckId: parts[1] };
	if (parts.length === 4 && parts[0] === 'deck' && parts[2] === 'word' && /^[1-9][0-9]{0,15}$/.test(parts[3])) {
		return { view: 'word', deckId: parts[1], entryId: Number(parts[3]) };
	}
	if (parts.length === 3 && parts[0] === 'deck' && parts[2] === 'settings') {
		return { view: 'settings', deckId: parts[1] };
	}
	if (parts.length === 4 && parts[0] === 'system' && parts[1] === 'level') {
		return { view: 'system-level', packId: parts[2], level: parts[3] };
	}
	if (parts.length === 4 && parts[0] === 'system' && parts[1] === 'theme') {
		return { view: 'system-theme', packId: parts[2], deckId: parts[3] };
	}
	if (parts.length === 4 && parts[0] === 'system' && parts[1] === 'frequency') {
		const size = STARTER_SIZES[parts[3]];
		if (size !== undefined) return { view: 'system-frequency', packId: parts[2], size };
	}
	return LIST;
}

/**
 * The page receives SvelteKit's rest parameter, which is already percent-decoded:
 * encode its segments again so a name containing '%' is not decoded twice.
 */
export function parseDecodedFlashcardsRoute(rest: string): FlashcardsRoute {
	return parseFlashcardsRoute(
		rest
			.split('/')
			.map((segment) => encodeURIComponent(segment))
			.join('/')
	);
}

const enc = encodeURIComponent;

/** The URL of a flashcards view. */
export function flashcardsHref(route: FlashcardsRoute): string {
	switch (route.view) {
		case 'list':
			return '/flashcards';
		case 'cards':
			return '/flashcards/cards';
		case 'deck':
			return `/flashcards/deck/${enc(route.deckId)}`;
		case 'settings':
			return `/flashcards/deck/${enc(route.deckId)}/settings`;
		case 'word':
			return `/flashcards/deck/${enc(route.deckId)}/word/${route.entryId}`;
		case 'system-level':
			return `/flashcards/system/level/${enc(route.packId)}/${enc(route.level)}`;
		case 'system-frequency':
			return `/flashcards/system/frequency/${enc(route.packId)}/${route.size}`;
		case 'system-theme':
			return `/flashcards/system/theme/${enc(route.packId)}/${enc(route.deckId)}`;
		case 'shared':
			return '/flashcards/shared';
		case 'shared-deck':
			return `/flashcards/shared/${route.id}`;
		case 'anki':
			return '/flashcards/anki';
		case 'ready':
			return '/flashcards/ready';
		case 'listen':
			return '/flashcards/listen';
	}
}

const VIEW_TITLES: Record<FlashcardsRoute['view'], MessageKey> = {
	list: 'flashcards.title.decks',
	cards: 'flashcards.title.cards',
	deck: 'flashcards.title.deck',
	settings: 'flashcards.title.settings',
	word: 'flashcards.title.word',
	'system-level': 'flashcards.title.levelDeck',
	'system-frequency': 'flashcards.title.starterDeck',
	'system-theme': 'flashcards.title.themeDeck',
	shared: 'flashcards.title.shared',
	'shared-deck': 'flashcards.title.sharedDeck',
	anki: 'flashcards.title.anki',
	ready: 'flashcards.title.ready',
	listen: 'flashcards.title.listen'
};

/** flashcardsTitle is the document title of a flashcards view, most specific first (pageTitle adds the app name). */
export function flashcardsTitle(route: FlashcardsRoute): string[] {
	return [t(VIEW_TITLES[route.view]), t('flashcards.title.flashcards')];
}
