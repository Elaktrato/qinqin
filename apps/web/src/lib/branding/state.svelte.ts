// The server's branding as the tab knows it (#339, docs/contracts/branding/; record 0009: tab-wide, held by the app
// context): its own name, accent colour and logo, which legal pages it has and whether its terms must be accepted.
// Read once when the tab starts (GET /api/branding is public) and again after an administrator saves; a failed read
// keeps qinqin's own look.

import type { Api } from '../context/deps';
import type { Branding } from '../api/branding';

export interface BrandingDeps {
	api: Api;
}

/** The server's branding as the tab knows it (#339); a failed read keeps qinqin's own look. */
export class BrandingState implements Branding {
	readonly #deps: BrandingDeps;
	name = $state('');
	accentColor = $state('');
	logoUrl = $state<string | null>(null);
	pages = $state.raw<string[]>([]);
	termsRequired = $state(false);
	termsVersion = $state(0);
	/** True once an answer came in. */
	loaded = $state(false);

	constructor(deps: BrandingDeps) {
		this.#deps = deps;
	}

	/** load reads the branding; a failure keeps what is shown. */
	async load(): Promise<void> {
		try {
			this.adopt(await this.#deps.api<Branding, 'GET /api/branding'>('/api/branding'));
		} catch {
			// Offline or an older server: qinqin's own look stays.
		}
	}

	/** adopt shows an answer (the public one, or an administrator's after a save). */
	adopt(b: Branding): void {
		this.name = typeof b.name === 'string' ? b.name : '';
		this.accentColor =
			typeof b.accentColor === 'string' && /^#[0-9a-f]{6}$/.test(b.accentColor) ? b.accentColor : '';
		this.logoUrl = typeof b.logoUrl === 'string' && b.logoUrl.startsWith('/api/branding/logo') ? b.logoUrl : null;
		this.pages = Array.isArray(b.pages) ? b.pages.filter((p) => typeof p === 'string') : [];
		this.termsRequired = b.termsRequired === true;
		this.termsVersion = typeof b.termsVersion === 'number' ? b.termsVersion : 0;
		this.loaded = true;
	}

	/** hasPage: the server has this legal page. */
	hasPage(kind: string): boolean {
		return this.pages.includes(kind);
	}
}
