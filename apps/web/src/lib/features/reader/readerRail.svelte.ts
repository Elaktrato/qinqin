// The book reader's side rail (#418, from BookView): wide screens show icons at the right edge with the open
// tab's panel beside the text (expanded or collapsed, remembered); narrow ones one button (in the row above the
// text) that opens the rail as a bottom sheet that always starts closed. The column is sticky, so using it never
// scrolls the text. Built by BookReader at the place its effects had in BookView (saving the state, the window
// width, closing the sheet on a wide window).
import { browserStorage } from './prefs';
import { loadRailState, railMode, saveRailState, type RailTab } from './railState';

/** The reader's side rail: a column on wide screens, a drawer on narrow ones, with the open tab remembered. */
export class ReaderRailState {
	railState = $state(loadRailState(browserStorage()));
	viewportWidth = $state(typeof window === 'undefined' ? 0 : window.innerWidth);
	readonly mode = $derived.by(() => railMode(this.viewportWidth));
	drawerOpen = $state(false);
	readonly railOpen = $derived.by(() => (this.mode === 'column' ? this.railState.open : this.drawerOpen));
	// The button that opens the sheet (in the row above the text; the phone top bar has no page actions, #356).
	pageButton = $state<HTMLElement | undefined>(undefined);
	// The Words tab is shown: it needs the matches and the known index.
	readonly wordsPanelOpen = $derived.by(() => this.railOpen && this.railState.tab === 'words');

	constructor() {
		$effect(() => saveRailState(browserStorage(), { open: this.railState.open, tab: this.railState.tab }));
		$effect(() => {
			const onResize = (): void => void (this.viewportWidth = window.innerWidth);
			window.addEventListener('resize', onResize, { passive: true });
			return () => window.removeEventListener('resize', onResize);
		});
		// Back to a wide window: the drawer is gone; coming back starts closed.
		$effect(() => {
			if (this.mode === 'column') this.drawerOpen = false;
		});
	}

	sheetOpener = (): HTMLElement | null => {
		return this.pageButton?.isConnected ? this.pageButton : null;
	};

	toggleRail = (open: boolean): void => {
		if (this.mode === 'column') this.railState.open = open;
		else this.drawerOpen = open;
	};

	selectTab = (tab: RailTab): void => {
		this.railState.tab = tab;
	};

	// The modal sheet covers the text: a jump closes it so the place shows
	// (focus goes to the paragraph, as with every jump).
	closeSheet = (): void => {
		if (this.mode === 'sheet') this.drawerOpen = false;
	};
}
