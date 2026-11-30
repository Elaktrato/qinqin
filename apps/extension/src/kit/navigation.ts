// `$app/navigation` in the add-on's pages: the web modules the frame bundles may import it, but the add-on has no
// app routes. A navigation opens the page on the learner's server in a new tab (the frame's click handler does the
// same for links); the rest does nothing.
export async function goto(url: string | URL): Promise<void> {
	window.dispatchEvent(new CustomEvent('qinqin-addon-goto', { detail: String(url) }));
}

export function beforeNavigate(): void {}
