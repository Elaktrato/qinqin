// A full reload after the interface language changed: the catalogue is chosen once, before the app mounts (spec
// Ruling: `t` is no store). Its own module so tests can replace it. The scroll height is kept, so the page opens in
// the new language where the person was (lib/i18n/reloadScroll.ts); a switch to another workspace passes
// keepPlace false, its pages open at their top.
import { keepReloadScroll } from './reloadScroll';

export function reloadPage(o: { keepPlace?: boolean } = {}): void {
	if (o.keepPlace === false) {
		location.reload();
		return;
	}
	let session: Storage | null = null;
	try {
		session = sessionStorage;
	} catch {
		// Storage blocked: the reload opens at the top.
	}
	keepReloadScroll(session, location, scrollY);
	location.reload();
}
