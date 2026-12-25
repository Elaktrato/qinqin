// Print the page, or save it as a PDF: the browser's print dialog, where "Save as PDF" is one of the printers. The
// Android WebView ignores window.print(), so in the shell the page goes to Android's print service instead (the
// QinqinPrint plugin, apps/android PrintPlugin.java), whose dialog has "Save as PDF" too. Both print the page with its
// print styles. A shell from before the plugin has no way to print: printPage says so and does nothing.
import { isShell } from './shell';

export interface PrintPlugin {
	print(options: { title: string }): Promise<void>;
}

const PLUGIN = 'QinqinPrint';

interface CapacitorWithPlugins {
	isPluginAvailable?: (name: string) => boolean;
	Plugins?: Record<string, unknown>;
}

/** The shell's print plugin; null in a browser and in a shell without it. */
function printPlugin(): PrintPlugin | null {
	if (!isShell()) return null;
	const cap = (window as unknown as { Capacitor?: CapacitorWithPlugins }).Capacitor;
	const listed = cap?.Plugins?.[PLUGIN];
	const available = cap?.isPluginAvailable?.(PLUGIN) ?? listed !== undefined;
	return available && listed !== undefined ? (listed as PrintPlugin) : null;
}

/** canPrint: whether printPage can open a print dialog here. */
export function canPrint(): boolean {
	if (isShell()) return printPlugin() !== null;
	return typeof window !== 'undefined' && typeof window.print === 'function';
}

/** printPage opens the print dialog for the page; `title` names the job (and the PDF's file). False when it could not. */
export async function printPage(title: string): Promise<boolean> {
	const shell = printPlugin();
	if (shell !== null) {
		try {
			await shell.print({ title: title.slice(0, 200) });
			return true;
		} catch {
			return false;
		}
	}
	if (!canPrint()) return false;
	window.print();
	return true;
}
