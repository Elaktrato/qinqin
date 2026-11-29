// The content script: the page side of the add-on (lib/features/reader/addon/pageAgent.ts).
import { startPage } from '$lib/features/reader/addon/pageAgent';
import { webExtension } from './browser';

void startPage(webExtension(), window);
