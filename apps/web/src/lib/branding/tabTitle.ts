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

/** What watchTitle needs of the page. */
export interface TitleDocument {
	title: string;
	head: Node;
}

/**
 * watchTitle keeps the document's title branded while it runs: now, and each time a page sets its own title.
 * Returns the stop. Without a name it does nothing.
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
	return () => observer.disconnect();
}
