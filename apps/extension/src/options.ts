// The options page (lib/features/reader/addon/AddonOptions.svelte).
import '../../web/src/app.css';
import { startOptions } from '$lib/features/reader/addon/optionsPage';
import { webExtension } from './browser';

void startOptions(webExtension(), document.getElementById('app')!, window);
