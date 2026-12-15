// The server's name in the browser tab (#339): every page's title ends with qinqin (lib/routing/pageTitle.ts); a
// server with its own name shows it next to qinqin (`Characters · Stats · Acme Chinese · qinqin`), so the tab says
// both whose server it is and which app.

/** brandTitle: the title with the server's name before the app's; unchanged without a name or when it has it. */
export function brandTitle(title: string, name: string, app: string): string {
	const brand = name.trim();
	if (brand === '' || title.endsWith(`${brand} · ${app}`)) return title;
	if (title === app) return `${brand} · ${app}`;
	const tail = ` · ${app}`;
	if (title.endsWith(tail)) return `${title.slice(0, -tail.length)} · ${brand} · ${app}`;
	return title;
}

/** unbrandTitle: brandTitle undone, so a new name replaces the old one rather than joining it. */
export function unbrandTitle(title: string, name: string, app: string): string {
	const brand = name.trim();
	if (brand === '') return title;
	if (title === `${brand} · ${app}`) return app;
	const tail = ` · ${brand} · ${app}`;
	return title.endsWith(tail) ? `${title.slice(0, -tail.length)} · ${app}` : title;
}

/** What watchTitle needs of the page. */
export interface TitleDocument {
	title: string;
	head: Node;
}

/**
 * watchTitle keeps the document's title branded while it runs: now, and each time a page sets its own title.
 * Returns the stop, which takes the name out of the title again. Without a name it does nothing.
 */
export function watchTitle(doc: TitleDocument, name: string, app: string): () => void {
	if (name.trim() === '' || typeof MutationObserver === 'undefined') return () => undefined;
	const apply = (): void => {
		const next = brandTitle(doc.title, name, app);
		if (next !== doc.title) doc.title = next;
	};
	apply();
	const observer = new MutationObserver(apply);
	observer.observe(doc.head, { childList: true, characterData: true, subtree: true });
	return () => {
		observer.disconnect();
		// The name changed or went: take it out, and the next watch puts the new one in.
		const plain = unbrandTitle(doc.title, name, app);
		if (plain !== doc.title) doc.title = plain;
	};
}
